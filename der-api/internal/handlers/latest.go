package handlers

import (
	"net/http"

	"github.com/der-api/internal/models"
	"github.com/gin-gonic/gin"
)

// GetLatestMMXU godoc
// @Summary  Get latest MMXU measurement for a device
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key  header string true "API Key"
// @Param    device_id  path   string true "Device ID"
// @Success  200 {object} models.APIResponse
// @Failure  404 {object} models.ErrorResponse
// @Router   /api/v1/devices/{device_id}/latest/mmxu [get]
func (h *PQMHandler) GetLatestMMXU(c *gin.Context) {
	deviceID := c.Param("device_id")
	f := models.TimeRangeFilter{DeviceID: deviceID, Limit: 1, Offset: 0}
	rows, _, err := h.svc.QueryMMXU(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	if len(rows) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Success: false, Error: "no data found", Code: "NOT_FOUND"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows[0]})
}

// GetLatestMSQI godoc
// @Summary  Get latest MSQI measurement for a device
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key  header string true "API Key"
// @Param    device_id  path   string true "Device ID"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/devices/{device_id}/latest/msqi [get]
func (h *PQMHandler) GetLatestMSQI(c *gin.Context) {
	deviceID := c.Param("device_id")
	f := models.TimeRangeFilter{DeviceID: deviceID, Limit: 1}
	rows, _, err := h.svc.QueryMSQI(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	if len(rows) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Success: false, Error: "no data found", Code: "NOT_FOUND"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows[0]})
}

// GetLatestMHAN godoc
// @Summary  Get latest MHAN measurement for a device
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key  header string true "API Key"
// @Param    device_id  path   string true "Device ID"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/devices/{device_id}/latest/mhan [get]
func (h *PQMHandler) GetLatestMHAN(c *gin.Context) {
	deviceID := c.Param("device_id")
	f := models.TimeRangeFilter{DeviceID: deviceID, Limit: 1}
	rows, _, err := h.svc.QueryMHAN(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	if len(rows) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Success: false, Error: "no data found", Code: "NOT_FOUND"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows[0]})
}

// GetLatestEnergy godoc
// @Summary  Get latest Energy measurement for a device
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key  header string true "API Key"
// @Param    device_id  path   string true "Device ID"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/devices/{device_id}/latest/energy [get]
func (h *PQMHandler) GetLatestEnergy(c *gin.Context) {
	deviceID := c.Param("device_id")
	f := models.TimeRangeFilter{DeviceID: deviceID, Limit: 1}
	rows, _, err := h.svc.QueryEnergy(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	if len(rows) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Success: false, Error: "no data found", Code: "NOT_FOUND"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows[0]})
}

// GetLatestMMET godoc
// @Summary  Get latest MMET measurement for a device
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key  header string true "API Key"
// @Param    device_id  path   string true "Device ID"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/devices/{device_id}/latest/mmet [get]
func (h *PQMHandler) GetLatestMMET(c *gin.Context) {
	deviceID := c.Param("device_id")
	f := models.TimeRangeFilter{DeviceID: deviceID, Limit: 1}
	rows, _, err := h.svc.QueryMMET(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	if len(rows) == 0 {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Success: false, Error: "no data found", Code: "NOT_FOUND"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows[0]})
}
