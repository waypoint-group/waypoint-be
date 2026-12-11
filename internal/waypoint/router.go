package waypoint

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/waypoint-group/waypoint-be/internal/db"
	"github.com/waypoint-group/waypoint-be/internal/health"
	"github.com/waypoint-group/waypoint-be/internal/httpx"
	"github.com/waypoint-group/waypoint-be/internal/user"
	"github.com/waypoint-group/waypoint-be/internal/workspace"
)

func newRouter(database *db.Database, services *Services, cfg *Config) *gin.Engine {
	router := gin.New()
	router.HandleMethodNotAllowed = true
	router.RedirectTrailingSlash = false
	router.Use(httpx.Errors(), gin.CustomRecovery(func(c *gin.Context, _ any) {
		httpx.Fail(
			c,
			&httpx.HTTPError{
				Status:  http.StatusInternalServerError,
				Message: "internal server error",
			},
		)
	}))
	router.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	})

	health := health.NewHandler(database)
	users := user.NewHandler(services.Users)
	workspaces := workspace.NewHandler(services.Workspaces)

	security := &apiSecurity{users: services.Users, jwtConfig: cfg.JWT}

	identity := router.Group("", security.authenticate)
	actor := identity.Group("", security.resolveActor)

	// Health
	router.GET("/healthz", health.Healthz)
	router.GET("/readyz", health.Readyz)

	// Profile
	identity.GET("/me", users.Me)

	// Users
	identity.POST("/users", users.CreateUser)
	router.GET("/users/:id", users.GetUser)
	// TODO: Should be removed or only included in test builds.
	router.GET("/users", users.ListUsers)
	actor.DELETE("/users/:id", users.DeleteUser)

	// Workspaces
	actor.POST("/workspaces", workspaces.CreateWorkspace)
	actor.GET("/workspaces/:workspace_id", workspaces.GetWorkspace)
	actor.DELETE("/workspaces/:workspace_id", workspaces.DeleteWorkspace)

	// Workspace membership
	actor.POST(
		"/workspaces/:workspace_id/users/:user_id",
		workspaces.AddWorkspaceMember,
	)
	actor.DELETE(
		"/workspaces/:workspace_id/users/:user_id",
		workspaces.RemoveWorkspaceMember,
	)

	return router
}
