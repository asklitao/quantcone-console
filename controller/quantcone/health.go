// Package quantcone holds QuantCone-specific HTTP handlers.
//
// Add new endpoints under this package; do NOT modify upstream controllers.
// Wire them up in a dedicated router section to keep merges clean.
package quantcone

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Health is a liveness probe specific to QuantCone deployments.
// It is intentionally separate from new-api's /api/status to allow us to
// extend with QuantCone-specific signals (e.g. stripe ping, gateway region)
// without touching upstream code.
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"service": "quantcone-console",
	})
}
