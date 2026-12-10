// Package user owns registration, user lookup and deletion.
package user

import (
	"context"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/waypoint-group/waypoint-be/internal/db"
	"github.com/waypoint-group/waypoint-be/internal/db/sqlc"
	"github.com/waypoint-group/waypoint-be/internal/text"
)

type Service struct{ database *db.Database }

func NewService(database *db.Database) *Service { return &Service{database: database} }

func (s *Service) RegisterUser(
	ctx context.Context,
	creds UserCredentials,
) (_ *User, registrationError error) {
	email, err := ParseEmail(creds.Email)
	if err != nil {
		return nil, err
	}
	username, err := ParseUsername(creds.UserName)
	if err != nil {
		return nil, err
	}
	name, err := ParseDisplayName(creds.DisplayName)
	if err != nil {
		return nil, err
	}
	if !creds.Identity.Valid() {
		return nil, ErrInvalidIdentity
	}

	tx, err := s.database.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			registrationError = errors.Join(
				registrationError,
				fmt.Errorf("rollback transaction: %w", err),
			)
		}
	}()

	row, err := tx.CreateUser(
		ctx,
		sqlc.CreateUserParams{
			ID:          uuid.NewV7(),
			Email:       email.String(),
			UserName:    username.String(),
			DisplayName: name.String(),
		},
	)
	if err != nil {
		if db.IsUniqueViolation(err, "users_email_unique") {
			return nil, ErrEmailTaken
		}
		if db.IsUniqueViolation(err, "users_user_name_unique") {
			return nil, ErrUserNameTaken
		}
		return nil, fmt.Errorf("create user: %w", err)
	}

	_, err = tx.CreateUserIdentity(
		ctx,
		sqlc.CreateUserIdentityParams{
			ID:      uuid.NewV7(),
			UserID:  row.ID,
			Issuer:  creds.Identity.Issuer(),
			Subject: creds.Identity.Subject(),
		},
	)
	if err != nil {
		if db.IsUniqueViolation(err, "user_identities_identity_unique") {
			return nil, ErrIdentityTaken
		}
		return nil, fmt.Errorf("create user identity: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit registration: %w", err)
	}

	return &User{
		ID:          row.ID,
		Email:       email,
		UserName:    username,
		DisplayName: name,
		CreatedAt:   row.CreatedAt.Time,
	}, nil
}

func (s *Service) DeleteUser(
	ctx context.Context,
	request UserDeletionRequest,
) (deletionError error) {
	if request.UserID != request.ActorID {
		return ErrForbidden
	}

	tx, err := s.database.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		if err := tx.RollbackUnlessClosed(ctx); err != nil {
			deletionError = errors.Join(
				deletionError,
				fmt.Errorf("rollback transaction: %w", err),
			)
		}
	}()

	// Preserve the shared user lock before deleting owned workspaces and the user.
	row, err := tx.LockUserRow(ctx, request.UserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("lock user: %w", err)
	}

	if err := tx.DeleteWorkspacesOwnedByUser(ctx, row.ID); err != nil {
		return fmt.Errorf("delete workspaces owned by user: %w", err)
	}
	count, err := tx.DeleteUser(ctx, row.ID)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	if count == 0 {
		return ErrNotFound
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit user deletion: %w", err)
	}
	return nil
}

func (s *Service) ReadUser(ctx context.Context, id uuid.UUID) (*User, error) {
	row, err := s.database.SelectUser(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("read user: %w", err)
	}
	return userFromRow(row)
}

func (s *Service) ReadUserByIdentity(
	ctx context.Context,
	issuer, subject string,
) (*User, error) {
	identity, err := NewExternalIdentity(issuer, subject)
	if err != nil {
		return nil, err
	}

	row, err := s.database.SelectUserByIdentity(
		ctx,
		sqlc.SelectUserByIdentityParams{Issuer: identity.Issuer(), Subject: identity.Subject()},
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("read user by identity: %w", err)
	}

	return userFromRow(row)
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.database.ListUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}

	result := make([]User, 0, len(rows))
	for _, row := range rows {
		user, err := userFromRow(row)
		if err != nil {
			return nil, err
		}
		result = append(result, *user)
	}

	return result, nil
}

func (s *Service) ReadUserProfile(
	ctx context.Context,
	issuer, subject string,
) (*UserProfile, error) {
	user, err := s.ReadUserByIdentity(ctx, issuer, subject)
	if err != nil {
		return nil, err
	}

	rows, err := s.database.ListUserWorkspaces(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("list user workspaces: %w", err)
	}

	memberships := make([]WorkspaceMembership, 0, len(rows))
	for _, row := range rows {
		memberships = append(
			memberships,
			WorkspaceMembership{WorkspaceID: row.ID, WorkspaceName: row.Name},
		)
	}

	return &UserProfile{User: *user, WorkspaceMemberships: memberships}, nil
}

// Decode stored text without reapplying registration normalization.
func userFromRow(row sqlc.User) (*User, error) {
	email, err := text.Parse(row.Email)
	if err != nil {
		return nil, fmt.Errorf("decode user email: %w", err)
	}
	username, err := text.Parse(row.UserName)
	if err != nil {
		return nil, fmt.Errorf("decode user name: %w", err)
	}
	name, err := text.Parse(row.DisplayName)
	if err != nil {
		return nil, fmt.Errorf("decode user display name: %w", err)
	}

	return &User{
		ID:          row.ID,
		Email:       Email{value: email},
		UserName:    Username{value: username},
		DisplayName: DisplayName{value: name},
		CreatedAt:   row.CreatedAt.Time,
	}, nil
}
