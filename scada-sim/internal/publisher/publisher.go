package publisher

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/scada-sim/internal/engine"
)

type Publisher struct {
	baseURL     string
	apiKey      string
	bearerToken string // global fallback Bearer token
	client      *http.Client
}

func New(baseURL, apiKey, bearerToken string) *Publisher {
	return &Publisher{
		baseURL:     baseURL,
		apiKey:      apiKey,
		bearerToken: bearerToken,
		client:      &http.Client{Timeout: 10 * time.Second},
	}
}

// Result tracks publish outcome
type Result struct {
	DeviceID  string
	DataClass string
	Success   bool
	Status    int
	Error     string
	Latency   time.Duration
}

// basePayload builds the common envelope for all ingest requests
func basePayload(dev *engine.PQMDevice, snap *engine.Snapshot, dataClass string) map[string]interface{} {
	p := map[string]interface{}{
		"ied_name":   dev.IEDName,
		"ld_name":    dev.LDName,
		"project_id": dev.ProjectID,
		"timestamp":  snap.Timestamp.Format(time.RFC3339),
		"data_class": dataClass,
	}
	if dev.ContractID != nil {
		p["contract_id"] = *dev.ContractID
	}
	return p
}

// PublishMMXU sends MMXU measurement
func (p *Publisher) PublishMMXU(dev *engine.PQMDevice, snap *engine.Snapshot) Result {
	payload := basePayload(dev, snap, "MMXU")
	payload["mmxu"] = map[string]interface{}{
		"quality":                  snap.Quality,
		"voltage_a_v":              snap.VoltageA,
		"voltage_b_v":              snap.VoltageB,
		"voltage_c_v":              snap.VoltageC,
		"voltage_ab_v":             snap.VoltageAB,
		"voltage_bc_v":             snap.VoltageBC,
		"voltage_ca_v":             snap.VoltageCA,
		"current_a_a":              snap.CurrentA,
		"current_b_a":              snap.CurrentB,
		"current_c_a":              snap.CurrentC,
		"current_n_a":              snap.CurrentN,
		"power_a_w":                snap.PowerA,
		"power_b_w":                snap.PowerB,
		"power_c_w":                snap.PowerC,
		"power_total_w":            snap.PowerTotal,
		"reactive_power_a_var":     snap.ReactivePowerA,
		"reactive_power_b_var":     snap.ReactivePowerB,
		"reactive_power_c_var":     snap.ReactivePowerC,
		"reactive_power_total_var": snap.ReactivePowerTotal,
		"apparent_power_a_va":      snap.ApparentPowerA,
		"apparent_power_b_va":      snap.ApparentPowerB,
		"apparent_power_c_va":      snap.ApparentPowerC,
		"apparent_power_total_va":  snap.ApparentPowerTotal,
		"power_factor_a":           snap.PowerFactorA,
		"power_factor_b":           snap.PowerFactorB,
		"power_factor_c":           snap.PowerFactorC,
		"power_factor_total":       snap.PowerFactorTotal,
		"frequency_hz":             snap.Frequency,
	}
	return p.post("/api/v1/scada/ingest", payload, dev, "MMXU")
}

// PublishMSQI sends MSQI measurement
func (p *Publisher) PublishMSQI(dev *engine.PQMDevice, snap *engine.Snapshot) Result {
	payload := basePayload(dev, snap, "MSQI")
	payload["msqi"] = map[string]interface{}{
		"quality":                snap.Quality,
		"voltage_positive_seq_v": snap.VoltagePosSeq,
		"voltage_negative_seq_v": snap.VoltageNegSeq,
		"voltage_zero_seq_v":     snap.VoltageZeroSeq,
		"current_positive_seq_a": snap.CurrentPosSeq,
		"current_negative_seq_a": snap.CurrentNegSeq,
		"current_zero_seq_a":     snap.CurrentZeroSeq,
		"voltage_unbalance_pct":  snap.VoltageUnbalance,
		"current_unbalance_pct":  snap.CurrentUnbalance,
	}
	return p.post("/api/v1/scada/ingest", payload, dev, "MSQI")
}

// PublishMHAN sends harmonics for all 3 phases via batch
func (p *Publisher) PublishMHAN(dev *engine.PQMDevice, snap *engine.Snapshot) Result {
	phases := []struct {
		phase string
		harm  engine.HarmonicData
	}{
		{"A", snap.HarmonicsA},
		{"B", snap.HarmonicsB},
		{"C", snap.HarmonicsC},
	}

	records := make([]map[string]interface{}, 3)
	for i, ph := range phases {
		rec := basePayload(dev, snap, "MHAN")
		rec["mhan"] = map[string]interface{}{
			"quality":         snap.Quality,
			"phase":           ph.phase,
			"voltage_thd_pct": ph.harm.VoltageTHD,
			"current_thd_pct": ph.harm.CurrentTHD,
			"voltage_h2_pct":  ph.harm.VH2,
			"voltage_h3_pct":  ph.harm.VH3,
			"voltage_h5_pct":  ph.harm.VH5,
			"voltage_h7_pct":  ph.harm.VH7,
			"voltage_h11_pct": ph.harm.VH11,
			"voltage_h13_pct": ph.harm.VH13,
			"current_h2_pct":  ph.harm.IH2,
			"current_h3_pct":  ph.harm.IH3,
			"current_h5_pct":  ph.harm.IH5,
			"current_h7_pct":  ph.harm.IH7,
			"current_h11_pct": ph.harm.IH11,
			"current_h13_pct": ph.harm.IH13,
		}
		records[i] = rec
	}
	batch := map[string]interface{}{"records": records}
	return p.postBatch("/api/v1/scada/ingest/batch", batch, dev, "MHAN")
}

// PublishEnergy sends energy measurement
func (p *Publisher) PublishEnergy(dev *engine.PQMDevice, snap *engine.Snapshot) Result {
	payload := basePayload(dev, snap, "ENERGY")
	payload["energy"] = map[string]interface{}{
		"quality":                      snap.Quality,
		"active_energy_import_kwh":     snap.ActiveEnergyImport,
		"active_energy_export_kwh":     snap.ActiveEnergyExport,
		"reactive_energy_import_kvarh": snap.ReactiveEnergyImport,
		"reactive_energy_export_kvarh": snap.ReactiveEnergyExport,
		"apparent_energy_kvah":         snap.ApparentEnergy,
		"interval_min":                 15,
	}
	return p.post("/api/v1/scada/ingest", payload, dev, "ENERGY")
}

// PublishMMET sends MMET meteorological measurement (Solar devices only)
func (p *Publisher) PublishMMET(dev *engine.PQMDevice, snap *engine.Snapshot) Result {
	payload := basePayload(dev, snap, "MMET")
	payload["mmet"] = map[string]interface{}{
		"quality":      snap.Quality,
		"tmp_air_degc": snap.TmpAirDegC,
		"ins_nrg_wm2":  snap.InsNrgWm2,
		"wnd_spd_ms":   snap.WndSpdMs,
		"wnd_dir_deg":  snap.WndDirDeg,
		"hum_rel_pct":  snap.HumRelPct,
		"tmp_mod_degc": snap.TmpModDegC,
	}
	return p.post("/api/v1/scada/ingest", payload, dev, "MMET")
}

// PublishDPST sends DPST DER plant status event
func (p *Publisher) PublishDPST(dev *engine.PQMDevice, snap *engine.Snapshot) Result {
	payload := basePayload(dev, snap, "DPST")
	payload["dpst"] = map[string]interface{}{
		"quality":   snap.Quality,
		"plnt_mod":  snap.PlntMod,
		"grid_conn": snap.GridConn,
		"avl_mw":    snap.AvlMW,
		"act_mw":    snap.ActMW,
		"crtl_mw":   snap.CrtlMW,
		"inv_st":    snap.InvSt,
		"alm_st":    snap.AlmSt,
	}
	return p.post("/api/v1/scada/events", payload, dev, "DPST")
}

// PublishXCBR sends XCBR circuit breaker event (only on state change)
func (p *Publisher) PublishXCBR(dev *engine.PQMDevice, snap *engine.Snapshot) Result {
	var tmExcMs interface{}
	if snap.CBTripOccurred {
		tmExcMs = snap.CBTmExcMs
	}
	payload := basePayload(dev, snap, "XCBR")
	payload["xcbr"] = map[string]interface{}{
		"quality":   snap.Quality,
		"cb_id":     dev.IEDName + "_CB_MAIN",
		"pos":       snap.CBPos,
		"blk_opn":   false,
		"blk_cls":   false,
		"cb_op_cap": true,
		"op_cnt":    snap.CBOpCnt,
		"sum_sw_a":  nil,
		"tm_exc_ms": tmExcMs,
		"loc_rem":   "remote",
	}
	return p.post("/api/v1/scada/events", payload, dev, "XCBR")
}

// ─── HTTP internals ───────────────────────────────────────────────────────────

// resolveConnection returns the effective endpoint and apiKey for a device,
// falling back to global publisher defaults when per-device overrides are empty.
func (p *Publisher) resolveConnection(dev *engine.PQMDevice) (endpoint, apiKey, bearerToken string) {
	cfg := dev.GetAPIConfig()
	endpoint = cfg.Endpoint
	if endpoint == "" {
		endpoint = p.baseURL
	}
	apiKey = cfg.APIKey
	if apiKey == "" {
		apiKey = p.apiKey
	}
	bearerToken = cfg.BearerToken
	if bearerToken == "" {
		bearerToken = p.bearerToken // fall back to global token
	}
	return
}

func (p *Publisher) post(path string, payload interface{}, dev *engine.PQMDevice, dataClass string) Result {
	endpoint, apiKey, bearerToken := p.resolveConnection(dev)

	body, _ := json.Marshal(payload)
	start := time.Now()

	req, _ := http.NewRequest("POST", endpoint+path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", apiKey)
	if bearerToken != "" {
		req.Header.Set("Authorization", "Bearer "+bearerToken)
	}

	resp, err := p.client.Do(req)
	latency := time.Since(start)

	if err != nil {
		log.Warn().Err(err).Str("device", dev.IEDName).Str("class", dataClass).Msg("publish failed")
		return Result{DeviceID: dev.IEDName, DataClass: dataClass, Success: false, Error: err.Error(), Latency: latency}
	}
	defer resp.Body.Close()

	ok := resp.StatusCode >= 200 && resp.StatusCode < 300
	if !ok {
		return Result{DeviceID: dev.IEDName, DataClass: dataClass, Success: false,
			Status: resp.StatusCode, Error: fmt.Sprintf("HTTP %d", resp.StatusCode), Latency: latency}
	}

	log.Debug().Str("device", dev.IEDName).Str("class", dataClass).
		Int("status", resp.StatusCode).Dur("latency", latency).Msg("published")
	return Result{DeviceID: dev.IEDName, DataClass: dataClass, Success: true, Status: resp.StatusCode, Latency: latency}
}

func (p *Publisher) postBatch(path string, payload interface{}, dev *engine.PQMDevice, dataClass string) Result {
	return p.post(path, payload, dev, dataClass)
}

// CheckHealth pings the DER API health endpoint
func (p *Publisher) CheckHealth() bool {
	resp, err := p.client.Get(p.baseURL + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == 200
}
