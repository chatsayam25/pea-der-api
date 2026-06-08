package handlers

import (
	"net/http"

	"github.com/der-api/internal/models"
	"github.com/der-api/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

type EventHandler struct {
	svc *services.PQMService
}

func NewEventHandler(svc *services.PQMService) *EventHandler {
	return &EventHandler{svc: svc}
}

// IngestEvent godoc
// @Summary     Ingest state-change event from SCADA (XCBR, DPST)
// @Tags        scada
// @Accept      json
// @Produce     json
// @Param       X-API-Key header string                   true "API Key"
// @Param       payload   body   models.SCADAEventRequest true "Event payload"
// @Success     201 {object} models.APIResponse
// @Failure     400 {object} models.ErrorResponse
// @Router      /api/v1/scada/events [post]
func (h *EventHandler) IngestEvent(c *gin.Context) {
	var req models.SCADAEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false, Error: err.Error(), Code: "INVALID_PAYLOAD",
		})
		return
	}
	if err := h.svc.QueueEvent(c.Request.Context(), &req); err != nil {
		log.Error().Err(err).Str("ied", req.IEDName).Str("class", req.DataClass).Msg("event ingest failed")
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Success: false, Error: err.Error(), Code: "INGEST_ERROR",
		})
		return
	}
	status := http.StatusCreated
	msg := "event ingested successfully"
	if h.svc.IsAsync() {
		status = http.StatusAccepted
		msg = "event queued"
	}
	c.JSON(status, models.APIResponse{Success: true, Message: msg})
}

// BatchIngestEvent godoc
// @Summary     Batch ingest state-change events from SCADA
// @Tags        scada
// @Accept      json
// @Produce     json
// @Param       X-API-Key header string true "API Key"
// @Success     207 {object} models.APIResponse
// @Router      /api/v1/scada/events/batch [post]
func (h *EventHandler) BatchIngestEvent(c *gin.Context) {
	var req struct {
		Records []models.SCADAEventRequest `json:"records" binding:"required,min=1,max=500"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false, Error: err.Error(), Code: "INVALID_PAYLOAD",
		})
		return
	}

	type result struct {
		Index int    `json:"index"`
		Error string `json:"error,omitempty"`
		OK    bool   `json:"ok"`
	}

	results := make([]result, len(req.Records))
	successCount := 0
	for i, record := range req.Records {
		r := record
		if err := h.svc.QueueEvent(c.Request.Context(), &r); err != nil {
			log.Error().Err(err).Int("index", i).Msg("batch event ingest partial failure")
			results[i] = result{Index: i, Error: err.Error(), OK: false}
		} else {
			results[i] = result{Index: i, OK: true}
			successCount++
		}
	}

	status := http.StatusMultiStatus
	if successCount == len(req.Records) {
		if h.svc.IsAsync() {
			status = http.StatusAccepted
		} else {
			status = http.StatusCreated
		}
	}
	total := len(req.Records)
	c.JSON(status, models.APIResponse{
		Success: successCount > 0,
		Message: "batch event ingest completed",
		Data:    gin.H{"total": total, "success": successCount, "failed": total - successCount, "results": results},
		Total:   &total,
	})
}

// GetXCBR godoc
// @Summary  Query XCBR circuit breaker events
// @Tags     events
// @Produce  json
// @Param    X-API-Key   header string  true  "API Key"
// @Param    device_id   query  string  false "Device ID"
// @Param    start_time  query  string  false "RFC3339 start time"
// @Param    end_time    query  string  false "RFC3339 end time"
// @Param    limit       query  int     false "Max rows"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/events/xcbr [get]
func (h *EventHandler) GetXCBR(c *gin.Context) {
	var f models.TimeRangeFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	rows, total, err := h.svc.QueryXCBR(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows, Total: &total})
}

// GetDPST godoc
// @Summary  Query DPST DER plant status events
// @Tags     events
// @Produce  json
// @Param    X-API-Key   header string  true  "API Key"
// @Param    device_id   query  string  false "Device ID"
// @Param    start_time  query  string  false "RFC3339 start time"
// @Param    end_time    query  string  false "RFC3339 end time"
// @Param    limit       query  int     false "Max rows"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/events/dpst [get]
func (h *EventHandler) GetDPST(c *gin.Context) {
	var f models.TimeRangeFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	rows, total, err := h.svc.QueryDPST(c.Request.Context(), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{Success: false, Error: err.Error()})
		return
	}
	c.JSON(http.StatusOK, models.APIResponse{Success: true, Data: rows, Total: &total})
}

// GetLatestDPST godoc
// @Summary  Get latest DPST plant status for a device
// @Tags     events
// @Produce  json
// @Param    X-API-Key  header string true "API Key"
// @Param    device_id  path   string true "Device ID"
// @Success  200 {object} models.APIResponse
// @Router   /api/v1/devices/{device_id}/latest/dpst [get]
func (h *EventHandler) GetLatestDPST(c *gin.Context) {
	deviceID := c.Param("device_id")
	f := models.TimeRangeFilter{DeviceID: deviceID, Limit: 1}
	rows, _, err := h.svc.QueryDPST(c.Request.Context(), f)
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
