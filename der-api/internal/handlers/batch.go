package handlers

import (
	"net/http"

	"github.com/der-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// SCADABatchRequest – ส่งข้อมูลหลาย records ในครั้งเดียว
type SCADABatchRequest struct {
	Records []models.SCADAIngestRequest `json:"records" binding:"required,min=1,max=500"`
}

// BatchIngestSCADA godoc
// @Summary     Batch ingest PQM data from SCADA
// @Description รับ array ของ IEC 61850 measurements สูงสุด 500 records ต่อ request
// @Tags        scada
// @Accept      json
// @Produce     json
// @Param       X-API-Key  header   string             true  "API Key"
// @Param       payload    body     SCADABatchRequest  true  "Batch payload"
// @Success     207 {object} models.APIResponse
// @Failure     400 {object} models.ErrorResponse
// @Router      /api/v1/scada/ingest/batch [post]
func (h *PQMHandler) BatchIngestSCADA(c *gin.Context) {
	var req SCADABatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Success: false,
			Error:   err.Error(),
			Code:    "INVALID_PAYLOAD",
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
		r := record // capture
		if err := h.svc.QueueIngest(c.Request.Context(), &r); err != nil {
			log.Error().Err(err).Int("index", i).Str("ied", record.IEDName).Msg("batch ingest partial failure")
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
		Message: "batch ingest completed",
		Data: gin.H{
			"total":   total,
			"success": successCount,
			"failed":  total - successCount,
			"results": results,
		},
		Total: &total,
	})
}
