package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/service"
)

type CostHandler struct {
	svc *service.CostService
}

func NewCostHandler(svc *service.CostService) *CostHandler {
	return &CostHandler{svc: svc}
}

func (h *CostHandler) GetSKUCost(c *gin.Context) {
	sku := c.Param("sku")
	
	metrics, err := h.svc.GetSKUCost(c.Request.Context(), sku)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "cost metrics not found"})
		return
	}

	c.JSON(http.StatusOK, metrics)
}

func (h *CostHandler) GetBOMCost(c *gin.Context) {
	parentSKU := c.Param("parent_sku")
	
	totalCost, err := h.svc.CalculateBOMCost(c.Request.Context(), parentSKU)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"parent_sku": parentSKU,
		"total_bom_cost": totalCost,
	})
}
