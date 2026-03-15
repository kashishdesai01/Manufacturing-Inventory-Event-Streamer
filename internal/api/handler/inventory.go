package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/models"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/service"
)

type InventoryHandler struct {
	svc *service.InventoryService
}

func NewInventoryHandler(svc *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

type receiveRequest struct {
	SKU           string  `json:"sku" binding:"required"`
	Quantity      float64 `json:"quantity" binding:"required,gt=0"`
	ReferenceDoc  string  `json:"reference_doc"`
}

func (h *InventoryHandler) Receive(c *gin.Context) {
	var req receiveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event, err := h.svc.RecordInventoryChange(c.Request.Context(), models.EventPartReceived, req.SKU, req.Quantity, req.ReferenceDoc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"status": "published", "event_id": event.ID})
}

type consumeRequest struct {
	SKU           string  `json:"sku" binding:"required"`
	Quantity      float64 `json:"quantity" binding:"required,gt=0"`
	ReferenceDoc  string  `json:"reference_doc"`
}

func (h *InventoryHandler) Consume(c *gin.Context) {
	var req consumeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event, err := h.svc.RecordInventoryChange(c.Request.Context(), models.EventPartConsumed, req.SKU, req.Quantity, req.ReferenceDoc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"status": "published", "event_id": event.ID})
}
