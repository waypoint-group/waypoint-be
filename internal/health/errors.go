package health

import (
	"net/http"

	"github.com/waypoint-group/waypoint-be/internal/domainerr"
)

var ErrDatabaseUnavailable = domainerr.New(http.StatusServiceUnavailable, "database unavailable")
