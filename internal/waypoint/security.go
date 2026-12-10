package waypoint

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/waypoint-group/waypoint-be/internal/authn"
	"github.com/waypoint-group/waypoint-be/internal/httpx"
	"github.com/waypoint-group/waypoint-be/internal/user"
)

type apiSecurity struct {
	users     *user.Service
	jwtConfig authn.JWTConfig
}

func (s *apiSecurity) authenticate(c *gin.Context) {
	headers := c.Request.Header.Values("Authorization")
	if len(headers) != 1 {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}

	scheme, token, ok := strings.Cut(headers[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}

	_, claims, err := authn.ValidateJWT(token, s.jwtConfig)
	if err != nil {
		httpx.Fail(c, httpx.ErrUnauthorized)
		return
	}

	c.Request = c.Request.WithContext(authn.WithIdentityClaims(c.Request.Context(), claims))
}

// resolveActor is only installed on routes requiring an existing local profile.
func (s *apiSecurity) resolveActor(c *gin.Context) {
	ctx := c.Request.Context()
	claims, ok := authn.IdentityClaims(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingIdentity)
		return
	}

	actor, err := s.users.ReadUserByIdentity(ctx, claims.Issuer, claims.Subject)
	if errors.Is(err, user.ErrNotFound) {
		err = user.ErrForbidden
	}
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	c.Request = c.Request.WithContext(authn.WithActorID(ctx, actor.ID))
}
