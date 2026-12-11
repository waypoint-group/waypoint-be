package workspace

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

func (h *Handler) CreateWorkspace(c *gin.Context) {
	var req api.CreateWorkspaceRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.Fail(c, err)
		return
	}

	ctx := c.Request.Context()
	actor, ok := authn.ActorID(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingActor)
		return
	}

	result, err := h.service.CreateWorkspace(
		ctx,
		CreateWorkspaceRequest{WorkspaceName: req.Name, By: actor},
	)
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	c.JSON(http.StatusCreated, workspaceResponse(result))
}

func (h *Handler) GetWorkspace(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("workspace_id"))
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
	result, err := h.service.ReadWorkspace(
		ctx,
		ReadWorkspaceRequest{WorkspaceID: workspaceID, By: actor},
	)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, workspaceResponse(result))
}

func (h *Handler) AddWorkspaceMember(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("workspace_id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}
	userID, err := uuid.Parse(c.Param("user_id"))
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
	result, err := h.service.AddWorkspaceMember(
		ctx,
		AddWorkspaceMemberRequest{
			WorkspaceID: workspaceID,
			NewMemberID: userID,
			By:          actor,
		},
	)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, &api.WorkspaceMember{
		WorkspaceID: result.WorkspaceID,
		UserID:      result.UserID,
		Role:        api.WorkspaceMemberRole(result.Role),
	})
}

func (h *Handler) RemoveWorkspaceMember(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("workspace_id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}
	userID, err := uuid.Parse(c.Param("user_id"))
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

	if err := h.service.RemoveWorkspaceMember(
		ctx,
		RemoveWorkspaceMemberRequest{
			WorkspaceID: workspaceID,
			MemberID:    userID,
			By:          actor,
		},
	); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) DeleteWorkspace(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("workspace_id"))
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

	if err := h.service.DeleteWorkspace(
		ctx,
		DeleteWorkspaceRequest{WorkspaceID: workspaceID, By: actor},
	); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// workspaceResponse maps domain values to the wire contract.
func workspaceResponse(workspace *Workspace) api.Workspace {
	members := make([]api.WorkspaceMemberSummary, 0, len(workspace.Members))
	for _, member := range workspace.Members {
		members = append(members, api.WorkspaceMemberSummary{
			UserID: member.UserID,
			Role:   api.WorkspaceMemberSummaryRole(member.Role),
		})
	}
	return api.Workspace{
		ID: workspace.ID, Name: workspace.Name.value.String(),
		CreatedAt: workspace.CreatedAt, Members: members,
	}
}
