package api

import (
	"github.com/gin-gonic/gin"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/api/handler"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/api/middleware"
	"github.com/penglongli/gin-metrics/ginmetrics"
)

func SetupRouter(apiKey string, invHandler *handler.InventoryHandler, costHandler *handler.CostHandler) *gin.Engine {
	r := gin.Default()

	// Get global Monitor object
	m := ginmetrics.GetMonitor()
	m.SetMetricPath("/metrics")
	m.Use(r)

	// Health check for K8s readiness/liveness probe
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	// Enforce API Key
	v1.Use(middleware.APIKeyAuth(apiKey))
	{
		// Inventory write paths (publishes to Kafka)
		v1.POST("/inventory/receive", invHandler.Receive)
		v1.POST("/inventory/consume", invHandler.Consume)

		// Costing read paths (hits Redis + PG)
		v1.GET("/cost/:sku", costHandler.GetSKUCost)
		v1.GET("/cost/bom/:parent_sku", costHandler.GetBOMCost)
	}

	return r
}
