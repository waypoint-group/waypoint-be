package httpx

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/waypoint-group/waypoint-be/internal/domainerr"
)

// HTTPError contains a status and a message that is safe to expose to clients.
type HTTPError struct {
	Status  int
	Message string
}

func (e *HTTPError) Error() string { return e.Message }

func (e *HTTPError) HTTPStatus() int       { return e.Status }
func (e *HTTPError) PublicMessage() string { return e.Message }

var _ domainerr.DomainError = (*HTTPError)(nil)

// Shared transport errors keep the public status and message consistent.
var (
	ErrInvalidRequestBody       = domainerr.New(http.StatusBadRequest, "invalid request body")
	ErrInvalidRequestParameters = domainerr.New(http.StatusBadRequest, "invalid request parameters")
	ErrUnauthorized             = domainerr.New(http.StatusUnauthorized, "Unauthorized")
	ErrMissingActor             = errors.New("missing actor in context")
	ErrMissingIdentity          = errors.New("missing identity in context")
)

// Fail aborts the chain and lets Errors render the failure once.
func Fail(c *gin.Context, err error) {
	_ = c.Error(err)
	c.Abort()
}

// Errors renders errors that implement DomainError, including wrapped errors.
// Unexpected errors are logged and returned as a generic internal server error.
func Errors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}
		err := c.Errors.Last().Err
		if public, ok := errors.AsType[domainerr.DomainError](err); ok {
			http.Error(c.Writer, public.PublicMessage(), public.HTTPStatus())
			return
		}
		log.Printf("API error: %v", err)
		http.Error(c.Writer, "internal server error", http.StatusInternalServerError)
	}
}
