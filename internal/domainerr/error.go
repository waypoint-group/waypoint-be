// Package domainerr defines errors with an explicit public HTTP representation.
// It has no dependency on the HTTP framework.
package domainerr

// DomainError opts an error into being exposed to API clients. PublicMessage
// must contain only client-safe text; Error may contain diagnostic information.
type DomainError interface {
	error
	HTTPStatus() int
	PublicMessage() string
}

// Error is a reusable implementation for domain sentinel errors. Each New call
// creates a distinct identity, preserving errors.Is semantics.
type Error struct {
	status        int
	message       string
	publicMessage string
}

var _ DomainError = (*Error)(nil)

// New creates an error whose diagnostic and public messages are initially equal.
func New(status int, message string) *Error {
	return &Error{status: status, message: message, publicMessage: message}
}

func (e *Error) Error() string         { return e.message }
func (e *Error) HTTPStatus() int       { return e.status }
func (e *Error) PublicMessage() string { return e.publicMessage }

// WithPublicMessage returns a copy with a different client-facing message.
// Use it when declaring a sentinel; it does not mutate an existing error.
func (e *Error) WithPublicMessage(message string) *Error {
	copy := *e
	copy.publicMessage = message
	return &copy
}
