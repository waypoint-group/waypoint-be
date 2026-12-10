package workspace

import "uuid"

// WorkspaceRole determines a member’s permissions within a workspace.
//
// NOTE: The admin role should be ignored for now; only owners can manage a workspace.
type WorkspaceRole string

const (
	// WorkspaceRoleOwner may add and remove members and delete the workspace.
	WorkspaceRoleOwner WorkspaceRole = "owner"
	// WorkspaceRoleMember may view the workspace.
	WorkspaceRoleMember WorkspaceRole = "member"
)

type WorkspaceMember struct {
	WorkspaceID uuid.UUID
	UserID      uuid.UUID
	Role        WorkspaceRole
}

type WorkspaceMemberSummary struct {
	UserID uuid.UUID
	Role   WorkspaceRole
}
