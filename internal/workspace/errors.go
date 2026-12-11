package workspace

import (
	"net/http"

	"github.com/waypoint-group/waypoint-be/internal/domainerr"
)

var (
	ErrInvalidWorkspaceName = domainerr.New(http.StatusBadRequest, "invalid workspace name")
	ErrAlreadyMember        = domainerr.New(
		http.StatusConflict,
		"user is already a workspace member",
	)
	ErrOwnerRemoval = domainerr.New(http.StatusConflict, "cannot remove workspace owner")

	ErrForbidden = domainerr.New(http.StatusForbidden, "insufficient workspace permissions")

	ErrWorkspaceNotFound       = domainerr.New(http.StatusNotFound, "workspace not found")
	ErrWorkspaceMemberNotFound = domainerr.New(http.StatusNotFound, "workspace member not found")
	ErrUserNotFound            = domainerr.New(http.StatusNotFound, "user not found")
)
