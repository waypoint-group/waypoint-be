package workspace

import (
	"errors"
)

var (
	// 400
	ErrInvalidWorkspaceName = errors.New("invalid workspace name")
	ErrAlreadyMember        = errors.New("user is already a workspace member")
	ErrOwnerRemoval         = errors.New("cannot remove workspace owner")

	// 403
	ErrForbidden = errors.New("insufficient workspace permissions")

	// 404
	ErrWorkspaceNotFound       = errors.New("workspace not found")
	ErrWorkspaceMemberNotFound = errors.New("workspace member not found")
	ErrUserNotFound            = errors.New("user not found")
)
