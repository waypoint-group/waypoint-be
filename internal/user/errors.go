package user

import "errors"

var (
	// 400
	ErrInvalidEmail       = errors.New("invalid email")
	ErrInvalidUserName    = errors.New("invalid user name")
	ErrInvalidDisplayName = errors.New("invalid display name")
	ErrInvalidIdentity    = errors.New("identity issuer and subject are required")

	// 403
	ErrForbidden = errors.New("insufficient user permissions")

	// 404
	ErrNotFound = errors.New("user not found")

	// 409
	ErrUserNameTaken = errors.New("user name already in use")
	ErrEmailTaken    = errors.New("email already in use")
	ErrIdentityTaken = errors.New("user identity already in use")
)
