// Package quantcone hosts the marketplace endpoint that surfaces the curated
// model catalog from quantcone-official's models.json. The handler is a stub
// for now; real implementation will read a local snapshot bundled at build
// time or proxied from quantcone.ai.
package quantcone

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ModelMarketplace returns the QuantCone-curated model catalog.
// TODO(step-4): load from constant/quantcone/models.json (synced from
// quantcone-official src/data/models.json) and intersect with the channels
// actually configured in new-api so we only show models that are reachable.
func ModelMarketplace(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"data":  []any{},
		"total": 0,
		"note":  "placeholder; populated in step 4 of QuantCone Console plan",
	})
}
