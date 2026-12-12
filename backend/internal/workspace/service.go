// Package workspace manages workspaces and their membership permissions.
package workspace

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/waypoint-group/waypoint-be/internal/db"
	"github.com/waypoint-group/waypoint-be/internal/db/sqlc"
)

// Service manages workspaces and workspace membership.
//
// Every workspace has exactly one owner and therefore at least one member.
// This invariant is preserved by the following rules:
//   - Workspace creation adds the owner atomically
//   - Workspace owners cannot be removed from the workspace
//   - Deleting the owner's user deletes their workspaces atomically
type Service struct {
	database *db.Database
}

// NewService constructs a workspace service.
func NewService(database *db.Database) *Service {
	return &Service{database: database}
}

// CreateWorkspace atomically creates a workspace and its owner membership.
func (s *Service) CreateWorkspace(
	ctx context.Context,
	request CreateWorkspaceRequest,
) (_ *Workspace, createWorkspaceError error) {
	name, err := ParseWorkspaceName(request.WorkspaceName)
	if err != nil {
		return nil, err
	}

	tx, err := s.database.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			createWorkspaceError = errors.Join(
				createWorkspaceError,
				fmt.Errorf("rollback transaction: %w", err),
			)
		}
	}()

	wsRow, err := tx.CreateWorkspace(
		ctx,
		sqlc.CreateWorkspaceParams{ID: uuid.NewV7(), Name: name.value.String()},
	)
	if err != nil {
		return nil, fmt.Errorf("create workspace: %w", err)
	}

	owner, err := tx.AddWorkspaceMember(
		ctx,
		sqlc.AddWorkspaceMemberParams{
			WorkspaceID: wsRow.ID,
			UserID:      request.By,
			Role:        string(WorkspaceRoleOwner),
		},
	)
	if err != nil {
		if db.IsForeignKeyViolation(err, "workspace_members_user_id_fkey") {
			return nil, fmt.Errorf("add workspace owner: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	ws, err := workspaceFromRows(wsRow, []sqlc.WorkspaceMember{owner})
	if err != nil {
		return nil, err
	}
	return ws, nil
}

// ReadWorkspace returns workspace details to a current member.
func (s *Service) ReadWorkspace(
	ctx context.Context,
	request ReadWorkspaceRequest,
) (_ *Workspace, readWorkspaceError error) {
	tx, err := s.database.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			readWorkspaceError = errors.Join(
				readWorkspaceError,
				fmt.Errorf("rollback transaction: %w", err),
			)
		}
	}()

	// Keep the permission check and returned membership list consistent with
	// concurrent additions, removals, and workspace deletion.
	wsRow, err := tx.LockWorkspaceRow(ctx, request.WorkspaceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrWorkspaceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock workspace: %w", err)
	}

	members, err := tx.ListWorkspaceMembers(ctx, request.WorkspaceID)
	if err != nil {
		return nil, fmt.Errorf("list workspace members: %w", err)
	}

	// TODO: Check this via SQL.
	isMember := false
	for _, m := range members {
		if m.UserID == request.By {
			isMember = true
			break
		}
	}
	if !isMember {
		return nil, ErrForbidden
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	ws, err := workspaceFromRows(wsRow, members)
	if err != nil {
		return nil, err
	}
	return ws, nil
}

// AddWorkspaceMember allows the owner to add a registered user as a member.
func (s *Service) AddWorkspaceMember(
	ctx context.Context,
	request AddWorkspaceMemberRequest,
) (_ *WorkspaceMember, addWorkspaceMemberError error) {
	tx, err := s.database.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			addWorkspaceMemberError = errors.Join(
				addWorkspaceMemberError,
				fmt.Errorf("rollback transaction: %w", err),
			)
		}
	}()

	// Lock before checking membership so concurrent workspace operations cannot
	// invalidate the permission or membership checks before commit.
	wsRow, err := tx.LockWorkspaceRow(ctx, request.WorkspaceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrWorkspaceNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock workspace: %w", err)
	}

	actor, err := tx.SelectWorkspaceMember(
		ctx,
		sqlc.SelectWorkspaceMemberParams{WorkspaceID: wsRow.ID, UserID: request.By},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrForbidden
		}

		return nil, fmt.Errorf("read actor membership: %w", err)
	}

	if actor.Role != string(WorkspaceRoleOwner) {
		return nil, ErrForbidden
	}

	member, err := tx.AddWorkspaceMember(
		ctx,
		sqlc.AddWorkspaceMemberParams{
			WorkspaceID: wsRow.ID,
			UserID:      request.NewMemberID,
			Role:        string(WorkspaceRoleMember),
		},
	)
	if err != nil {
		if db.IsUniqueViolation(err, "workspace_members_pkey") {
			return nil, ErrAlreadyMember
		}
		if db.IsForeignKeyViolation(err, "workspace_members_user_id_fkey") {
			return nil, ErrUserNotFound
		}

		return nil, fmt.Errorf("add workspace member: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	result := memberFromRow(member)
	return &result, nil
}

// RemoveWorkspaceMember allows the owner to remove another user and their channel memberships.
func (s *Service) RemoveWorkspaceMember(
	ctx context.Context,
	request RemoveWorkspaceMemberRequest,
) (removeWorkspaceMemberError error) {
	tx, err := s.database.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			removeWorkspaceMemberError = errors.Join(
				fmt.Errorf("rollback transaction: %w", err),
				removeWorkspaceMemberError,
			)
		}
	}()

	// Lock before checking membership so concurrent workspace operations cannot
	// invalidate the permission or membership checks before commit.
	wsRow, err := tx.LockWorkspaceRow(ctx, request.WorkspaceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrWorkspaceNotFound
		}

		return fmt.Errorf("lock workspace: %w", err)
	}

	// Make sure action was performed by the owner.
	actor, err := tx.SelectWorkspaceMember(
		ctx,
		sqlc.SelectWorkspaceMemberParams{
			WorkspaceID: wsRow.ID, UserID: request.By,
		},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrForbidden
		}

		return fmt.Errorf("read actor membership: %w", err)
	}

	if actor.Role != string(WorkspaceRoleOwner) {
		return ErrForbidden
	}

	// Prevent the owner from removing themselves, which would invalidate
	// the "a workspace always has at least one member (the owner) contract".
	if request.MemberID == request.By {
		return ErrOwnerRemoval
	}

	// Remove the workspace member.
	removed, err := tx.RemoveWorkspaceMember(
		ctx,
		sqlc.RemoveWorkspaceMemberParams{
			WorkspaceID: wsRow.ID, UserID: request.MemberID,
		},
	)
	if err != nil {
		return fmt.Errorf("remove workspace member: %w", err)
	}

	if removed == 0 {
		return ErrWorkspaceMemberNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// DeleteWorkspace allows the owner to delete a workspace, even when other members remain.
//
// Memberships, channels, and channel messages are deleted by cascading foreign keys.
func (s *Service) DeleteWorkspace(
	ctx context.Context,
	request DeleteWorkspaceRequest,
) (deleteWorkspaceError error) {
	tx, err := s.database.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			deleteWorkspaceError = errors.Join(
				deleteWorkspaceError,
				fmt.Errorf("rollback transaction: %w", err),
			)
		}
	}()

	// Lock before checking membership so concurrent workspace operations cannot
	// invalidate the permission or membership checks before commit.
	wsRow, err := tx.LockWorkspaceRow(ctx, request.WorkspaceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrWorkspaceNotFound
		}

		return fmt.Errorf("lock workspace: %w", err)
	}

	// Make sure action was performed by the owner.
	actor, err := tx.SelectWorkspaceMember(
		ctx,
		sqlc.SelectWorkspaceMemberParams{WorkspaceID: wsRow.ID, UserID: request.By},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrForbidden
		}

		return fmt.Errorf("read actor membership: %w", err)
	}

	if actor.Role != string(WorkspaceRoleOwner) {
		return ErrForbidden
	}

	// Delete the workspace.
	removed, err := tx.DeleteWorkspace(ctx, wsRow.ID)
	if err != nil {
		return fmt.Errorf("delete workspace: %w", err)
	}

	if removed == 0 {
		return ErrWorkspaceNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// memberFromRow converts a database membership into its public representation.
func memberFromRow(row sqlc.WorkspaceMember) WorkspaceMember {
	return WorkspaceMember{
		WorkspaceID: row.WorkspaceID,
		UserID:      row.UserID,
		Role:        WorkspaceRole(row.Role),
	}
}

// workspaceFromRows combines workspace details and an ordered membership list.
func workspaceFromRows(row sqlc.Workspace, members []sqlc.WorkspaceMember) (*Workspace, error) {
	Name, err := ParseWorkspaceName(row.Name)
	if err != nil {
		return nil, err
	}

	Members := make([]WorkspaceMemberSummary, 0, len(members))
	for _, member := range members {
		Members = append(Members, WorkspaceMemberSummary{
			UserID: member.UserID,
			Role:   WorkspaceRole(member.Role),
		})
	}

	return &Workspace{
		ID:        row.ID,
		Name:      Name,
		CreatedAt: row.CreatedAt.Time,
		Members:   Members,
	}, nil
}
