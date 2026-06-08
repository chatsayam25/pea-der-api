package handlers

import (
	"net/http"

	"github.com/der-api/internal/models"
	"github.com/der-api/internal/services"
	"github.com/gin-gonic/gin"
)

type ProtectionHandler struct {
	svc *services.PQMService
}

func NewProtectionHandler(svc *services.PQMService) *ProtectionHandler {
	return &ProtectionHandler{svc: svc}
}

// GetProtection godoc
// @Summary  Get protection settings for a device (PTOC)
// @Tags     protection
// @Produce  json
// @Param    X-API-Key  header string true "API Key"
// @Param    device_id  path   string true "Device ID"
// @Success  200 {object} models.APIResponse
// @Failure  404 {object} models.ErrorResponse
// @Router   /api/v1/devices/{device_id}/protection [get]
func (h *ProtectionHandler) GetProtection(c *gin.Context) {
	deviceID := c.Param("device_id")
	settings, err := h.svc.GetProtection(c.Request.Context(), deviceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: settings})
}

// PutProtection godoc
// @Summary  Upsert protection settings for a device (PTOC)
// @Tags     protection
// @Accept   json
// @Produce  json
// @Param    X-API-Key  header string                          true "API Key"
// @Param    device_id  path   string                          true "Device ID"
// @Param    payload    body   models.ProtectionSettingsRequest true "Protection settings"
// @Success  200 {object} models.APIResponse
// @Failure  400 {object} models.ErrorResponse
// @Failure  404 {object} models.ErrorResponse
// @Router   /api/v1/devices/{device_id}/protection [put]
func (h *ProtectionHandler) PutProtection(c *gin.Context) {
	deviceID := c.Param("device_id")
	var req models.ProtectionSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false, Error: err.Error(), Code: "INVALID_PAYLOAD",
		})
		return
	}
	if err := h.svc.UpsertProtection(c.Request.Context(), deviceID, &req); err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "device not found: "+err.Error() {
			status = http.StatusNotFound
		}
		c.JSON(status, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Message: "protection settings updated"})
}
