package webui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
	"github.com/scada-sim/internal/engine"
	"github.com/scada-sim/internal/publisher"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Hub manages WebSocket broadcast
type Hub struct {
	mu      sync.Mutex
	clients map[*websocket.Conn]struct{}
}

func NewHub() *Hub { return &Hub{clients: make(map[*websocket.Conn]struct{})} }

func (h *Hub) Register(c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clients[c] = struct{}{}
}

func (h *Hub) Unregister(c *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.clients, c)
}

func (h *Hub) Broadcast(msg interface{}) {
	data, _ := json.Marshal(msg)
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clients {
		_ = c.WriteMessage(websocket.TextMessage, data)
	}
}

// ─── State shared with main loop ─────────────────────────────────────────────

type SimState struct {
	Mu        sync.RWMutex
	Devices   []*engine.PQMDevice
	Snapshots map[string]*engine.Snapshot
	EventLog  []EventEntry
	Stats     Stats
	APIOnline bool

	// Global defaults (for display in management UI)
	DefaultAPIEndpoint  string
	DefaultAPIKey       string
	DefaultBearerToken  string
}

type EventEntry struct {
	Time      string `json:"time"`
	Device    string `json:"device"`
	DataClass string `json:"data_class"`
	Status    string `json:"status"`
	Latency   string `json:"latency"`
}

type Stats struct {
	TotalSent    int64   `json:"total_sent"`
	TotalFailed  int64   `json:"total_failed"`
	SuccessRate  float64 `json:"success_rate"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
}

func NewState(devs []*engine.PQMDevice, defaultEndpoint, defaultAPIKey, defaultBearerToken string) *SimState {
	return &SimState{
		Devices:            devs,
		Snapshots:          make(map[string]*engine.Snapshot),
		DefaultAPIEndpoint: defaultEndpoint,
		DefaultAPIKey:      defaultAPIKey,
		DefaultBearerToken: defaultBearerToken,
	}
}

func (s *SimState) UpdateSnapshot(ied string, snap *engine.Snapshot) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.Snapshots[ied] = snap
}

func (s *SimState) AddEvent(r publisher.Result) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	status := "ok"
	if !r.Success {
		status = "error"
		s.Stats.TotalFailed++
	} else {
		s.Stats.TotalSent++
	}
	total := float64(s.Stats.TotalSent + s.Stats.TotalFailed)
	if total > 0 {
		s.Stats.SuccessRate = float64(s.Stats.TotalSent) / total * 100
	}
	s.Stats.AvgLatencyMs = (s.Stats.AvgLatencyMs*0.95 + float64(r.Latency.Milliseconds())*0.05)

	entry := EventEntry{
		Time:      time.Now().Format("15:04:05.000"),
		Device:    r.DeviceID,
		DataClass: r.DataClass,
		Status:    status,
		Latency:   r.Latency.Round(time.Millisecond).String(),
	}
	if len(s.EventLog) >= 200 {
		s.EventLog = s.EventLog[1:]
	}
	s.EventLog = append(s.EventLog, entry)
}

// AddDevice appends a new device. Returns error if IEDName already exists.
func (s *SimState) AddDevice(dev *engine.PQMDevice) error {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	for _, d := range s.Devices {
		if d.IEDName == dev.IEDName {
			return fmt.Errorf("device %s already exists", dev.IEDName)
		}
	}
	s.Devices = append(s.Devices, dev)
	return nil
}

// RemoveDevice removes a device by IEDName. Returns false if not found.
func (s *SimState) RemoveDevice(iedName string) bool {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	for i, d := range s.Devices {
		if d.IEDName == iedName {
			s.Devices = append(s.Devices[:i], s.Devices[i+1:]...)
			delete(s.Snapshots, iedName)
			return true
		}
	}
	return false
}

// FindDevice returns the device pointer for iedName (nil if not found). Caller must not hold Mu.
func (s *SimState) FindDevice(iedName string) *engine.PQMDevice {
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	for _, d := range s.Devices {
		if d.IEDName == iedName {
			return d
		}
	}
	return nil
}

// ─── WebUI Server ─────────────────────────────────────────────────────────────

type Server struct {
	hub   *Hub
	state *SimState
}

func NewServer(state *SimState) *Server {
	return &Server{hub: NewHub(), state: state}
}

func (s *Server) Broadcast(msg interface{}) { s.hub.Broadcast(msg) }

func (s *Server) Run(port string) {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())

	// Dashboard
	r.GET("/", s.serveIndex)
	r.GET("/ws", s.serveWS)

	// Management page
	r.GET("/manage", s.serveManage)

	// REST — monitoring
	r.GET("/api/devices", s.apiDevices)
	r.GET("/api/events", s.apiEvents)
	r.GET("/api/stats", s.apiStats)
	r.POST("/api/fault", s.apiFault)

	// REST — device management
	r.POST("/api/devices", s.apiAddDevice)
	r.DELETE("/api/devices/:ied_name", s.apiRemoveDevice)

	// REST — plant config
	r.GET("/api/plant-config", s.apiGetPlantConfig)
	r.PUT("/api/plant-config/:ied_name", s.apiUpdatePlantConfig)

	log.Info().Str("port", port).Msg("SCADA WebUI started")
	if err := r.Run(":" + port); err != nil {
		log.Fatal().Err(err).Msg("webui failed")
	}
}

func (s *Server) serveWS(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	s.hub.Register(conn)
	defer s.hub.Unregister(conn)
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (s *Server) serveIndex(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(dashboardHTML))
}

func (s *Server) serveManage(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(manageHTML))
}

// ─── Monitoring API ───────────────────────────────────────────────────────────

func (s *Server) apiDevices(c *gin.Context) {
	s.state.Mu.RLock()
	defer s.state.Mu.RUnlock()
	type DeviceStatus struct {
		IEDName     string      `json:"ied_name"`
		LDName      string      `json:"ld_name"`
		Description string      `json:"description"`
		Location    string      `json:"location"`
		Type        string      `json:"type"`
		Snapshot    interface{} `json:"snapshot"`
	}
	out := make([]DeviceStatus, len(s.state.Devices))
	for i, d := range s.state.Devices {
		out[i] = DeviceStatus{
			IEDName: d.IEDName, LDName: d.LDName,
			Description: d.Description, Location: d.Location,
			Type:     string(d.Type),
			Snapshot: s.state.Snapshots[d.IEDName],
		}
	}
	c.JSON(200, out)
}

func (s *Server) apiEvents(c *gin.Context) {
	s.state.Mu.RLock()
	defer s.state.Mu.RUnlock()
	events := s.state.EventLog
	if len(events) > 50 {
		events = events[len(events)-50:]
	}
	c.JSON(200, events)
}

func (s *Server) apiStats(c *gin.Context) {
	s.state.Mu.RLock()
	defer s.state.Mu.RUnlock()
	c.JSON(200, gin.H{
		"stats":      s.state.Stats,
		"api_online": s.state.APIOnline,
		"devices":    len(s.state.Devices),
	})
}

func (s *Server) apiFault(c *gin.Context) {
	var req struct {
		IEDName   string `json:"ied_name"`
		FaultType string `json:"fault_type"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	dev := s.state.FindDevice(req.IEDName)
	if dev == nil {
		c.JSON(404, gin.H{"error": "device not found"})
		return
	}
	active := req.FaultType != "none" && req.FaultType != ""
	dev.SetFault(req.FaultType, active)
	log.Info().Str("device", req.IEDName).Str("fault", req.FaultType).Bool("active", active).Msg("fault injected")
	c.JSON(200, gin.H{"ok": true, "device": req.IEDName, "fault": req.FaultType, "active": active})
}

// ─── Device Management API ────────────────────────────────────────────────────

type addDeviceRequest struct {
	IEDName        string   `json:"ied_name"        binding:"required"`
	LDName         string   `json:"ld_name"         binding:"required"`
	Description    string   `json:"description"`
	Location       string   `json:"location"`
	Type           string   `json:"type"            binding:"required,oneof=substation feeder factory solar_pv"`
	NominalVoltage float64  `json:"nominal_voltage" binding:"required"`
	NominalCurrent float64  `json:"nominal_current" binding:"required"`
	NominalFreq    float64  `json:"nominal_freq"`
	PowerFactor    float64  `json:"power_factor"`
	ProjectID      string   `json:"project_id"      binding:"required"`
	ContractID     *string  `json:"contract_id"`
	APIEndpoint    string   `json:"api_endpoint"`
	APIKey         string   `json:"api_key"`
	BearerToken    string   `json:"bearer_token"`
}

func (s *Server) apiAddDevice(c *gin.Context) {
	var req addDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	freq := req.NominalFreq
	if freq == 0 {
		freq = 50.0
	}
	pf := req.PowerFactor
	if pf == 0 {
		pf = 0.90
	}

	dev := &engine.PQMDevice{
		IEDName:        req.IEDName,
		LDName:         req.LDName,
		Description:    req.Description,
		Location:       req.Location,
		Type:           engine.DeviceType(req.Type),
		NominalVoltage: req.NominalVoltage,
		NominalCurrent: req.NominalCurrent,
		NominalFreq:    freq,
		PowerFactor:    pf,
		ProjectID:      req.ProjectID,
		ContractID:     req.ContractID,
		APIEndpoint:    req.APIEndpoint,
		APIKey:         req.APIKey,
		BearerToken:    req.BearerToken,
	}

	if err := s.state.AddDevice(dev); err != nil {
		c.JSON(409, gin.H{"error": err.Error()})
		return
	}
	log.Info().Str("device", req.IEDName).Str("type", req.Type).Msg("device added")
	c.JSON(201, gin.H{"ok": true, "ied_name": req.IEDName})
}

func (s *Server) apiRemoveDevice(c *gin.Context) {
	iedName := c.Param("ied_name")
	if !s.state.RemoveDevice(iedName) {
		c.JSON(404, gin.H{"error": "device not found"})
		return
	}
	log.Info().Str("device", iedName).Msg("device removed")
	c.JSON(200, gin.H{"ok": true, "ied_name": iedName})
}

// ─── Plant Config API ─────────────────────────────────────────────────────────

func (s *Server) apiGetPlantConfig(c *gin.Context) {
	s.state.Mu.RLock()
	devs := make([]*engine.PQMDevice, len(s.state.Devices))
	copy(devs, s.state.Devices)
	globalEndpoint := s.state.DefaultAPIEndpoint
	globalKey := s.state.DefaultAPIKey
	s.state.Mu.RUnlock()

	type deviceOut struct {
		IEDName     string  `json:"ied_name"`
		LDName      string  `json:"ld_name"`
		Description string  `json:"description"`
		Location    string  `json:"location"`
		Type        string  `json:"type"`
		NominalV    float64 `json:"nominal_voltage"`
		NominalA    float64 `json:"nominal_current"`
		ProjectID   string  `json:"project_id"`
		ContractID  *string `json:"contract_id"`
		APIEndpoint string  `json:"api_endpoint"`
		APIKey      string  `json:"api_key"`
		BearerToken string  `json:"bearer_token"`
		Effective   string  `json:"api_endpoint_effective"`
	}

	out := make([]deviceOut, len(devs))
	for i, d := range devs {
		cfg := d.GetConfig()
		effective := cfg.APIEndpoint
		if effective == "" {
			effective = globalEndpoint
		}
		maskedKey := cfg.APIKey
		if maskedKey != "" {
			maskedKey = maskSecret(maskedKey)
		}
		maskedToken := cfg.BearerToken
		if maskedToken != "" {
			maskedToken = maskSecret(maskedToken)
		}
		out[i] = deviceOut{
			IEDName:     d.IEDName,
			LDName:      d.LDName,
			Description: d.Description,
			Location:    d.Location,
			Type:        string(d.Type),
			NominalV:    d.NominalVoltage,
			NominalA:    d.NominalCurrent,
			ProjectID:   cfg.ProjectID,
			ContractID:  cfg.ContractID,
			APIEndpoint: cfg.APIEndpoint,
			APIKey:      maskedKey,
			BearerToken: maskedToken,
			Effective:   effective,
		}
	}

	c.JSON(200, gin.H{
		"global": gin.H{
			"api_endpoint": globalEndpoint,
			"api_key":      maskSecret(globalKey),
		},
		"devices": out,
	})
}

type plantConfigUpdate struct {
	ProjectID   string  `json:"project_id"   binding:"required"`
	ContractID  *string `json:"contract_id"`
	APIEndpoint string  `json:"api_endpoint"`
	APIKey      string  `json:"api_key"`
	BearerToken string  `json:"bearer_token"`
}

func (s *Server) apiUpdatePlantConfig(c *gin.Context) {
	iedName := c.Param("ied_name")
	var req plantConfigUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	dev := s.state.FindDevice(iedName)
	if dev == nil {
		c.JSON(404, gin.H{"error": "device not found"})
		return
	}

	// Preserve existing secrets if client sent masked values
	existing := dev.GetConfig()
	apiKey := req.APIKey
	if strings.Contains(apiKey, "***") {
		apiKey = existing.APIKey
	}
	bearerToken := req.BearerToken
	if strings.Contains(bearerToken, "***") {
		bearerToken = existing.BearerToken
	}

	dev.SetConfig(req.ProjectID, req.ContractID, req.APIEndpoint, apiKey, bearerToken)
	log.Info().Str("device", iedName).Str("project", req.ProjectID).Msg("plant config updated")
	c.JSON(200, gin.H{"ok": true, "ied_name": iedName})
}

// maskSecret shows only first 4 and last 4 characters of a secret
func maskSecret(s string) string {
	if len(s) <= 8 {
		return "***"
	}
	return s[:4] + "***" + s[len(s)-4:]
}
