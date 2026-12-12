package user

import (
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"
	"github.com/waypoint-group/waypoint-be/internal/api"
	"github.com/waypoint-group/waypoint-be/internal/authn"
	"github.com/waypoint-group/waypoint-be/internal/httpx"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) CreateUser(c *gin.Context) {
	var req api.CreateUserRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.Fail(c, err)
		return
	}

	ctx := c.Request.Context()
	claims, ok := authn.IdentityClaims(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingIdentity)
		return
	}

	identity, err := NewExternalIdentity(claims.Issuer, claims.Subject)
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	result, err := h.service.RegisterUser(
		ctx,
		UserCredentials{
			Email:       claims.Email,
			UserName:    req.UserName,
			DisplayName: req.DisplayName,
			Identity:    identity,
		},
	)
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	c.JSON(http.StatusCreated, userResponse(result))
}

func (h *Handler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}

	user, err := h.service.ReadUser(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, userResponse(user))
}

func (h *Handler) ListUsers(c *gin.Context) {
	users, err := h.service.ListUsers(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	response := &api.ListUsersResponse{Users: make([]api.UserResponse, 0, len(users))}
	for i := range users {
		response.Users = append(response.Users, *userResponse(&users[i]))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) Me(c *gin.Context) {
	ctx := c.Request.Context()
	claims, ok := authn.IdentityClaims(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingIdentity)
		return
	}

	profile, err := h.service.ReadUserProfile(ctx, claims.Issuer, claims.Subject)
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	result := &api.MeResponse{
		User:                 *userResponse(&profile.User),
		WorkspaceMemberships: make([]api.WorkspaceMembership, 0, len(profile.WorkspaceMemberships)),
	}
	for _, m := range profile.WorkspaceMemberships {
		result.WorkspaceMemberships = append(
			result.WorkspaceMemberships,
			api.WorkspaceMembership{
				WorkspaceID:   m.WorkspaceID.String(),
				WorkspaceName: m.WorkspaceName,
			},
		)
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) DeleteUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}

	ctx := c.Request.Context()
	actor, ok := authn.ActorID(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingActor)
		return
	}

	if err := h.service.DeleteUser(
		ctx,
		DeleteUserRequest{UserID: id, By: actor},
	); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func userResponse(u *User) *api.UserResponse {
	return &api.UserResponse{
		ID:          u.ID.String(),
		Email:       u.Email.String(),
		UserName:    u.UserName.String(),
		DisplayName: u.DisplayName.String(),
		CreatedAt:   u.CreatedAt,
	}
}
