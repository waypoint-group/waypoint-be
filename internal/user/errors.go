package user

import (
	"net/http"

	"github.com/waypoint-group/waypoint-be/internal/domainerr"
)

var (
	ErrInvalidEmail       = invalidInput("invalid email")
	ErrInvalidUserName    = invalidInput("invalid user name")
	ErrInvalidDisplayName = invalidInput("invalid display name")
	ErrInvalidIdentity    = invalidInput("identity issuer and subject are required")

	ErrForbidden = domainerr.New(http.StatusForbidden, "insufficient user permissions")

	ErrNotFound = domainerr.New(http.StatusNotFound, "user not found")

	ErrUserNameTaken = domainerr.New(http.StatusConflict, "user name already in use")
	ErrEmailTaken    = domainerr.New(http.StatusConflict, "email already in use")
	ErrIdentityTaken = domainerr.New(http.StatusConflict, "user identity already in use")
)

func invalidInput(message string) *domainerr.Error {
	return domainerr.New(http.StatusBadRequest, message).
		WithPublicMessage("invalid request body: " + message)
}
