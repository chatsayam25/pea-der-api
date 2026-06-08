package handlers

import (
	"net/http"

	"github.com/der-api/internal/models"
	"github.com/der-api/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type PQMHandler struct {
	svc *services.PQMService
}

func New(svc *services.PQMService) *PQMHandler {
	return &PQMHandler{svc: svc}
}

// ─── Health ───────────────────────────────────────────────────────────────────

// HealthCheck godoc
// @Summary     Health check
// @Tags        system
// @Produce     json
// @Success     200 {object} models.APIResponse
// @Router      /health [get]
func (h *PQMHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Message: "DER API is running – IEC 61850 PQM Gateway",
	})
}

// ─── SCADA Ingest ─────────────────────────────────────────────────────────────

// IngestSCADA godoc
// @Summary     Ingest PQM data from SCADA
// @Description Accepts IEC 61850 structured PQM measurements from SCADA system
// @Tags        scada
// @Accept      json
// @Produce     json
// @Param       X-API-Key  header   string                    true  "API Key"
// @Param       payload    body     models.SCADAIngestRequest true  "SCADA payload"
// @Success     201 {object} models.APIResponse
// @Failure     400 {object} models.ErrorResponse
// @Failure     401 {object} models.ErrorResponse
// @Failure     500 {object} models.ErrorResponse
// @Router      /api/v1/scada/ingest [post]
func (h *PQMHandler) IngestSCADA(c *gin.Context) {
	var req models.SCADAIngestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    "INVALID_PAYLOAD",
		})
		return
	}

	if err := h.svc.QueueIngest(c.Request.Context(), &req); err != nil {
		log.Error().Err(err).Str("ied", req.IEDName).Msg("ingest failed")
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    "INGEST_ERROR",
		})
		return
	}

	status := http.StatusCreated
	msg := "data ingested successfully"
	if h.svc.IsAsync() {
		status = http.StatusAccepted
		msg = "data queued"
	}
	c.JSON(status, models.APIResponse{Success: true, Message: msg})
}

// ─── Devices ──────────────────────────────────────────────────────────────────

// ListDevices godoc
// @Summary  List all PQM devices
// @Tags     devices
// @Produce  json
// @Param    X-API-Key header string true "API Key"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/devices [get]
func (h *PQMHandler) ListDevices(c *gin.Context) {
	devices, err := h.svc.ListDevices(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: devices})
}

// GetDevice godoc
// @Summary  Get device by device_id
// @Tags     devices
// @Produce  json
// @Param    X-API-Key  header string true "API Key"
// @Param    device_id  path   string true "Device ID"
// @Success  200 {object} models.APIResponse
// @Failure  404 {object} models.ErrorResponse
// @Router   /api/v1/devices/{device_id} [get]
func (h *PQMHandler) GetDevice(c *gin.Context) {
	deviceID := c.Param("device_id")
	dev, err := h.svc.GetDevice(c.Request.Context(), deviceID)
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{Success: false, Error: "device not found", Code: "NOT_FOUND"})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: dev})
}

// ─── Query Endpoints (MMXU / MSQI / MHAN / Energy) ──────────────────────────

// GetMMXU godoc
// @Summary  Query MMXU measurements (voltage, current, power, frequency)
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key   header string  true  "API Key"
// @Param    device_id   query  string  false "Device ID"
// @Param    start_time  query  string  false "RFC3339 start time"
// @Param    end_time    query  string  false "RFC3339 end time"
// @Param    limit       query  int     false "Max rows (default 100)"
// @Param    offset      query  int     false "Offset"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/measurements/mmxu [get]
func (h *PQMHandler) GetMMXU(c *gin.Context) {
	var f models.TimeRangeFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	rows, total, err := h.svc.QueryMMXU(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows, Total: &total})
}

// GetMSQI godoc
// @Summary  Query MSQI measurements (sequence & imbalance)
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key   header string  true  "API Key"
// @Param    device_id   query  string  false "Device ID"
// @Param    start_time  query  string  false "RFC3339 start time"
// @Param    end_time    query  string  false "RFC3339 end time"
// @Param    limit       query  int     false "Max rows"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/measurements/msqi [get]
func (h *PQMHandler) GetMSQI(c *gin.Context) {
	var f models.TimeRangeFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	rows, total, err := h.svc.QueryMSQI(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows, Total: &total})
}

// GetMHAN godoc
// @Summary  Query MHAN measurements (harmonics / THD)
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key   header string  true  "API Key"
// @Param    device_id   query  string  false "Device ID"
// @Param    start_time  query  string  false "RFC3339 start time"
// @Param    end_time    query  string  false "RFC3339 end time"
// @Param    limit       query  int     false "Max rows"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/measurements/mhan [get]
func (h *PQMHandler) GetMHAN(c *gin.Context) {
	var f models.TimeRangeFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	rows, total, err := h.svc.QueryMHAN(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows, Total: &total})
}

// GetEnergy godoc
// @Summary  Query energy measurements (kWh / kVARh / kVAh)
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key   header string  true  "API Key"
// @Param    device_id   query  string  false "Device ID"
// @Param    start_time  query  string  false "RFC3339 start time"
// @Param    end_time    query  string  false "RFC3339 end time"
// @Param    limit       query  int     false "Max rows"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/measurements/energy [get]
func (h *PQMHandler) GetEnergy(c *gin.Context) {
	var f models.TimeRangeFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	rows, total, err := h.svc.QueryEnergy(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows, Total: &total})
}

// GetMMET godoc
// @Summary  Query MMET measurements (meteorological / weather)
// @Tags     measurements
// @Produce  json
// @Param    X-API-Key   header string  true  "API Key"
// @Param    device_id   query  string  false "Device ID"
// @Param    start_time  query  string  false "RFC3339 start time"
// @Param    end_time    query  string  false "RFC3339 end time"
// @Param    limit       query  int     false "Max rows"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/measurements/mmet [get]
func (h *PQMHandler) GetMMET(c *gin.Context) {
	var f models.TimeRangeFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	rows, total, err := h.svc.QueryMMET(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows, Total: &total})
}
