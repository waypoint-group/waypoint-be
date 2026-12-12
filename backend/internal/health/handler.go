package health

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/waypoint-group/waypoint-be/internal/db"
	"github.com/waypoint-group/waypoint-be/internal/httpx"
)

type Handler struct{ database *db.Database }

func NewHandler(database *db.Database) *Handler { return &Handler{database: database} }

func (h *Handler) Healthz(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}

func (h *Handler) Readyz(c *gin.Context) {
	if err := h.database.Ping(c.Request.Context()); err != nil {
		httpx.Fail(c, ErrDatabaseUnavailable)
		return
	}
	c.String(http.StatusOK, "READY")
}
