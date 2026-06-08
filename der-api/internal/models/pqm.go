package models

import (
	"time"
)

// ─── IEC 61850 Logical Node Prefixes ─────────────────────────────────────────
// MMXU – Measurement Unit (voltage, current, power, frequency)
// MSQI – Sequence and Imbalance
// MHAN – Harmonics Analyzer
// MSTA – Statistics

// PQMDevice represents a Power Quality Meter device (IEC 61850)
type PQMDevice struct {
	ID          string    `json:"id" db:"id"`
	DeviceID    string    `json:"device_id" db:"device_id"`   // IED Name per IEC 61850
	PlantID     *string   `json:"plant_id,omitempty" db:"plant_id"`
	Description string    `json:"description" db:"description"`
	Location    string    `json:"location" db:"location"`
	IEDName     string    `json:"ied_name" db:"ied_name"`     // Intelligent Electronic Device name
	LDName      string    `json:"ld_name" db:"ld_name"`       // Logical Device name
	ProjectID   string    `json:"project_id" db:"project_id"` // DER project identifier
	ContractID  *string   `json:"contract_id" db:"contract_id"` // PPA/contract number (optional)
	IPAddress   string    `json:"ip_address" db:"ip_address"`
	Port        int       `json:"port" db:"port"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// MMXU_Measurement – IEC 61850 Logical Node MMXU (Measurement Unit)
// Covers Phase Voltage, Current, Power, Frequency
type MMXUMeasurement struct {
	ID        string    `json:"id" db:"id"`
	DeviceID  string    `json:"device_id" db:"device_id"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	Quality   string    `json:"quality" db:"quality"` // good, invalid, questionable, test

	// Voltage (V) – PhV
	VoltageA    *float64 `json:"voltage_a_v" db:"voltage_a_v"`     // PhV.phsA.mag.f
	VoltageB    *float64 `json:"voltage_b_v" db:"voltage_b_v"`     // PhV.phsB.mag.f
	VoltageC    *float64 `json:"voltage_c_v" db:"voltage_c_v"`     // PhV.phsC.mag.f
	VoltageAB   *float64 `json:"voltage_ab_v" db:"voltage_ab_v"`   // PPV.phsAB.mag.f
	VoltageBC   *float64 `json:"voltage_bc_v" db:"voltage_bc_v"`   // PPV.phsBC.mag.f
	VoltageCA   *float64 `json:"voltage_ca_v" db:"voltage_ca_v"`   // PPV.phsCA.mag.f

	// Current (A) – A
	CurrentA    *float64 `json:"current_a_a" db:"current_a_a"`     // A.phsA.mag.f
	CurrentB    *float64 `json:"current_b_a" db:"current_b_a"`     // A.phsB.mag.f
	CurrentC    *float64 `json:"current_c_a" db:"current_c_a"`     // A.phsC.mag.f
	CurrentN    *float64 `json:"current_n_a" db:"current_n_a"`     // A.neut.mag.f

	// Active Power (W) – W
	PowerA      *float64 `json:"power_a_w" db:"power_a_w"`         // W.phsA.mag.f
	PowerB      *float64 `json:"power_b_w" db:"power_b_w"`         // W.phsB.mag.f
	PowerC      *float64 `json:"power_c_w" db:"power_c_w"`         // W.phsC.mag.f
	PowerTotal  *float64 `json:"power_total_w" db:"power_total_w"` // W.net.mag.f

	// Reactive Power (VAR) – VAr
	ReactivePowerA     *float64 `json:"reactive_power_a_var" db:"reactive_power_a_var"`
	ReactivePowerB     *float64 `json:"reactive_power_b_var" db:"reactive_power_b_var"`
	ReactivePowerC     *float64 `json:"reactive_power_c_var" db:"reactive_power_c_var"`
	ReactivePowerTotal *float64 `json:"reactive_power_total_var" db:"reactive_power_total_var"`

	// Apparent Power (VA) – VA
	ApparentPowerA     *float64 `json:"apparent_power_a_va" db:"apparent_power_a_va"`
	ApparentPowerB     *float64 `json:"apparent_power_b_va" db:"apparent_power_b_va"`
	ApparentPowerC     *float64 `json:"apparent_power_c_va" db:"apparent_power_c_va"`
	ApparentPowerTotal *float64 `json:"apparent_power_total_va" db:"apparent_power_total_va"`

	// Power Factor – PF
	PowerFactorA     *float64 `json:"power_factor_a" db:"power_factor_a"` // PF.phsA.mag.f
	PowerFactorB     *float64 `json:"power_factor_b" db:"power_factor_b"`
	PowerFactorC     *float64 `json:"power_factor_c" db:"power_factor_c"`
	PowerFactorTotal *float64 `json:"power_factor_total" db:"power_factor_total"`

	// Frequency (Hz) – Hz
	Frequency *float64 `json:"frequency_hz" db:"frequency_hz"` // Hz.mag.f

	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// MSQI_Measurement – IEC 61850 Logical Node MSQI (Sequence & Imbalance)
type MSQIMeasurement struct {
	ID        string    `json:"id" db:"id"`
	DeviceID  string    `json:"device_id" db:"device_id"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	Quality   string    `json:"quality" db:"quality"`

	// Sequence Components
	VoltagePositiveSeq *float64 `json:"voltage_positive_seq_v" db:"voltage_positive_seq_v"` // SeqV.c1.mag.f
	VoltageNegativeSeq *float64 `json:"voltage_negative_seq_v" db:"voltage_negative_seq_v"` // SeqV.c2.mag.f
	VoltageZeroSeq     *float64 `json:"voltage_zero_seq_v" db:"voltage_zero_seq_v"`         // SeqV.c3.mag.f
	CurrentPositiveSeq *float64 `json:"current_positive_seq_a" db:"current_positive_seq_a"` // SeqA.c1.mag.f
	CurrentNegativeSeq *float64 `json:"current_negative_seq_a" db:"current_negative_seq_a"`
	CurrentZeroSeq     *float64 `json:"current_zero_seq_a" db:"current_zero_seq_a"`

	// Imbalance (%)
	VoltageUnbalance *float64 `json:"voltage_unbalance_pct" db:"voltage_unbalance_pct"` // VolImb.mag.f
	CurrentUnbalance *float64 `json:"current_unbalance_pct" db:"current_unbalance_pct"` // CurImb.mag.f

	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// MHAN_Measurement – IEC 61850 Logical Node MHAN (Harmonics)
type MHANMeasurement struct {
	ID        string    `json:"id" db:"id"`
	DeviceID  string    `json:"device_id" db:"device_id"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	Quality   string    `json:"quality" db:"quality"`
	Phase     string    `json:"phase" db:"phase"` // A, B, C

	// THD (%)
	VoltageTHD *float64 `json:"voltage_thd_pct" db:"voltage_thd_pct"` // ThdV.mag.f
	CurrentTHD *float64 `json:"current_thd_pct" db:"current_thd_pct"` // ThdA.mag.f

	// Individual Harmonics H2..H50 (%)
	VoltageH2  *float64 `json:"voltage_h2_pct" db:"voltage_h2_pct"`
	VoltageH3  *float64 `json:"voltage_h3_pct" db:"voltage_h3_pct"`
	VoltageH5  *float64 `json:"voltage_h5_pct" db:"voltage_h5_pct"`
	VoltageH7  *float64 `json:"voltage_h7_pct" db:"voltage_h7_pct"`
	VoltageH11 *float64 `json:"voltage_h11_pct" db:"voltage_h11_pct"`
	VoltageH13 *float64 `json:"voltage_h13_pct" db:"voltage_h13_pct"`
	CurrentH2  *float64 `json:"current_h2_pct" db:"current_h2_pct"`
	CurrentH3  *float64 `json:"current_h3_pct" db:"current_h3_pct"`
	CurrentH5  *float64 `json:"current_h5_pct" db:"current_h5_pct"`
	CurrentH7  *float64 `json:"current_h7_pct" db:"current_h7_pct"`
	CurrentH11 *float64 `json:"current_h11_pct" db:"current_h11_pct"`
	CurrentH13 *float64 `json:"current_h13_pct" db:"current_h13_pct"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// EnergyMeasurement – kWh / kVARh / kVAh
type EnergyMeasurement struct {
	ID        string    `json:"id" db:"id"`
	DeviceID  string    `json:"device_id" db:"device_id"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	Quality   string    `json:"quality" db:"quality"`

	// Import / Export (kWh)
	ActiveEnergyImport  *float64 `json:"active_energy_import_kwh" db:"active_energy_import_kwh"`   // EEtotWh.mag.f
	ActiveEnergyExport  *float64 `json:"active_energy_export_kwh" db:"active_energy_export_kwh"`
	ReactiveEnergyImport *float64 `json:"reactive_energy_import_kvarh" db:"reactive_energy_import_kvarh"`
	ReactiveEnergyExport *float64 `json:"reactive_energy_export_kvarh" db:"reactive_energy_export_kvarh"`
	ApparentEnergy      *float64 `json:"apparent_energy_kvah" db:"apparent_energy_kvah"`

	Interval  int    `json:"interval_min" db:"interval_min"` // 15 or 60 min
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// MMET_Measurement – IEC 61850 Logical Node MMET (Meteorological Information)
type MMETMeasurement struct {
	ID         string    `json:"id" db:"id"`
	DeviceID   string    `json:"device_id" db:"device_id"`
	Timestamp  time.Time `json:"timestamp" db:"timestamp"`
	Quality    string    `json:"quality" db:"quality"`
	TmpAirDegC *float64  `json:"tmp_air_degc" db:"tmp_air_degc"` // TmpAir – air temperature °C
	InsNrgWm2  *float64  `json:"ins_nrg_wm2" db:"ins_nrg_wm2"`   // InsNrg – irradiance W/m²
	WndSpdMs   *float64  `json:"wnd_spd_ms" db:"wnd_spd_ms"`     // WndSpd – wind speed m/s
	WndDirDeg  *float64  `json:"wnd_dir_deg" db:"wnd_dir_deg"`   // WndDir – wind direction °
	HumRelPct  *float64  `json:"hum_rel_pct" db:"hum_rel_pct"`   // HumRel – relative humidity %
	TmpModDegC *float64  `json:"tmp_mod_degc" db:"tmp_mod_degc"` // TmpMod – module temperature °C
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// XCBREvent – IEC 61850 Logical Node XCBR (Circuit Breaker) event record
type XCBREvent struct {
	ID       string    `json:"id" db:"id"`
	DeviceID string    `json:"device_id" db:"device_id"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	Quality  string    `json:"quality" db:"quality"`
	CBID     string    `json:"cb_id" db:"cb_id"`   // Circuit Breaker identifier
	Pos      string    `json:"pos" db:"pos"`       // open | closed | intermediate
	BlkOpn   bool      `json:"blk_opn" db:"blk_opn"`
	BlkCls   bool      `json:"blk_cls" db:"blk_cls"`
	CBOpCap  bool      `json:"cb_op_cap" db:"cb_op_cap"`
	OpCnt    *int      `json:"op_cnt" db:"op_cnt"`       // total operation count
	SumSwA   *float64  `json:"sum_sw_a" db:"sum_sw_a"`   // summed switched amperes
	TmExcMs  *float64  `json:"tm_exc_ms" db:"tm_exc_ms"` // trip time ms (nil if not tripped)
	LocRem   string    `json:"loc_rem" db:"loc_rem"`     // local | remote
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// DPSTEvent – IEC 61850 Logical Node DPST (DER Plant Status) event record
type DPSTEvent struct {
	ID       string    `json:"id" db:"id"`
	DeviceID string    `json:"device_id" db:"device_id"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	Quality  string    `json:"quality" db:"quality"`
	PlntMod  string    `json:"plnt_mod" db:"plnt_mod"`   // off | starting | running | stopping | fault
	GridConn string    `json:"grid_conn" db:"grid_conn"` // connected | islanded | disconnected
	AvlMW    *float64  `json:"avl_mw" db:"avl_mw"`       // available capacity MW
	ActMW    *float64  `json:"act_mw" db:"act_mw"`       // actual output MW
	CrtlMW   *float64  `json:"crtl_mw" db:"crtl_mw"`     // curtailed MW
	InvSt    string    `json:"inv_st" db:"inv_st"`       // inverter status
	AlmSt    bool      `json:"alm_st" db:"alm_st"`       // alarm active
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// PTOCSettings – IEC 61850 Logical Node PTOC (Overcurrent Protection) configuration
type PTOCSettings struct {
	ID        string    `json:"id" db:"id"`
	DeviceID  string    `json:"device_id" db:"device_id"`
	RelayID   string    `json:"relay_id" db:"relay_id"`
	StrValA   *float64  `json:"str_val_a" db:"str_val_a"`     // pickup current A
	TmMult    *float64  `json:"tm_mult" db:"tm_mult"`         // time multiplier setting
	CrvTypSet string    `json:"crv_typ_set" db:"crv_typ_set"` // IEC_NI | IEC_VI | IEEE_MI etc.
	DirMod    string    `json:"dir_mod" db:"dir_mod"`         // non-directional | forward | reverse
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// ─── API Request / Response DTOs ─────────────────────────────────────────────

// SCADAIngestRequest – payload sent from SCADA to DER API (measurements)
type SCADAIngestRequest struct {
	IEDName    string  `json:"ied_name" binding:"required"`
	LDName     string  `json:"ld_name" binding:"required"`
	ProjectID  string  `json:"project_id" binding:"required"`
	ContractID *string `json:"contract_id"`

	Timestamp time.Time `json:"timestamp" binding:"required"`
	DataClass string    `json:"data_class" binding:"required,oneof=MMXU MSQI MHAN ENERGY MMET"`

	MMXU   *MMXUPayload   `json:"mmxu,omitempty"`
	MSQI   *MSQIPayload   `json:"msqi,omitempty"`
	MHAN   *MHANPayload   `json:"mhan,omitempty"`
	Energy *EnergyPayload `json:"energy,omitempty"`
	MMET   *MMETPayload   `json:"mmet,omitempty"`
}

// SCADAEventRequest – payload for state-change events (XCBR, DPST)
type SCADAEventRequest struct {
	IEDName    string  `json:"ied_name" binding:"required"`
	LDName     string  `json:"ld_name" binding:"required"`
	ProjectID  string  `json:"project_id" binding:"required"`
	ContractID *string `json:"contract_id"`

	Timestamp time.Time    `json:"timestamp" binding:"required"`
	DataClass string       `json:"data_class" binding:"required,oneof=XCBR DPST"`
	XCBR      *XCBRPayload `json:"xcbr,omitempty"`
	DPST      *DPSTPayload `json:"dpst,omitempty"`
}

type MMXUPayload struct {
	Quality    string   `json:"quality"`
	VoltageA   *float64 `json:"voltage_a_v"`
	VoltageB   *float64 `json:"voltage_b_v"`
	VoltageC   *float64 `json:"voltage_c_v"`
	VoltageAB  *float64 `json:"voltage_ab_v"`
	VoltageBC  *float64 `json:"voltage_bc_v"`
	VoltageCA  *float64 `json:"voltage_ca_v"`
	CurrentA   *float64 `json:"current_a_a"`
	CurrentB   *float64 `json:"current_b_a"`
	CurrentC   *float64 `json:"current_c_a"`
	CurrentN   *float64 `json:"current_n_a"`
	PowerA     *float64 `json:"power_a_w"`
	PowerB     *float64 `json:"power_b_w"`
	PowerC     *float64 `json:"power_c_w"`
	PowerTotal *float64 `json:"power_total_w"`
	ReactivePowerA     *float64 `json:"reactive_power_a_var"`
	ReactivePowerB     *float64 `json:"reactive_power_b_var"`
	ReactivePowerC     *float64 `json:"reactive_power_c_var"`
	ReactivePowerTotal *float64 `json:"reactive_power_total_var"`
	ApparentPowerA     *float64 `json:"apparent_power_a_va"`
	ApparentPowerB     *float64 `json:"apparent_power_b_va"`
	ApparentPowerC     *float64 `json:"apparent_power_c_va"`
	ApparentPowerTotal *float64 `json:"apparent_power_total_va"`
	PowerFactorA     *float64 `json:"power_factor_a"`
	PowerFactorB     *float64 `json:"power_factor_b"`
	PowerFactorC     *float64 `json:"power_factor_c"`
	PowerFactorTotal *float64 `json:"power_factor_total"`
	Frequency  *float64 `json:"frequency_hz"`
}

type MSQIPayload struct {
	Quality            string   `json:"quality"`
	VoltagePositiveSeq *float64 `json:"voltage_positive_seq_v"`
	VoltageNegativeSeq *float64 `json:"voltage_negative_seq_v"`
	VoltageZeroSeq     *float64 `json:"voltage_zero_seq_v"`
	CurrentPositiveSeq *float64 `json:"current_positive_seq_a"`
	CurrentNegativeSeq *float64 `json:"current_negative_seq_a"`
	CurrentZeroSeq     *float64 `json:"current_zero_seq_a"`
	VoltageUnbalance   *float64 `json:"voltage_unbalance_pct"`
	CurrentUnbalance   *float64 `json:"current_unbalance_pct"`
}

type MHANPayload struct {
	Quality    string   `json:"quality"`
	Phase      string   `json:"phase" binding:"required,oneof=A B C"`
	VoltageTHD *float64 `json:"voltage_thd_pct"`
	CurrentTHD *float64 `json:"current_thd_pct"`
	VoltageH2  *float64 `json:"voltage_h2_pct"`
	VoltageH3  *float64 `json:"voltage_h3_pct"`
	VoltageH5  *float64 `json:"voltage_h5_pct"`
	VoltageH7  *float64 `json:"voltage_h7_pct"`
	VoltageH11 *float64 `json:"voltage_h11_pct"`
	VoltageH13 *float64 `json:"voltage_h13_pct"`
	CurrentH2  *float64 `json:"current_h2_pct"`
	CurrentH3  *float64 `json:"current_h3_pct"`
	CurrentH5  *float64 `json:"current_h5_pct"`
	CurrentH7  *float64 `json:"current_h7_pct"`
	CurrentH11 *float64 `json:"current_h11_pct"`
	CurrentH13 *float64 `json:"current_h13_pct"`
}

type EnergyPayload struct {
	Quality              string   `json:"quality"`
	ActiveEnergyImport   *float64 `json:"active_energy_import_kwh"`
	ActiveEnergyExport   *float64 `json:"active_energy_export_kwh"`
	ReactiveEnergyImport *float64 `json:"reactive_energy_import_kvarh"`
	ReactiveEnergyExport *float64 `json:"reactive_energy_export_kvarh"`
	ApparentEnergy       *float64 `json:"apparent_energy_kvah"`
	Interval             int      `json:"interval_min"`
}

type MMETPayload struct {
	Quality    string   `json:"quality"`
	TmpAirDegC *float64 `json:"tmp_air_degc"`
	InsNrgWm2  *float64 `json:"ins_nrg_wm2"`
	WndSpdMs   *float64 `json:"wnd_spd_ms"`
	WndDirDeg  *float64 `json:"wnd_dir_deg"`
	HumRelPct  *float64 `json:"hum_rel_pct"`
	TmpModDegC *float64 `json:"tmp_mod_degc"`
}

type XCBRPayload struct {
	Quality string   `json:"quality"`
	CBID    string   `json:"cb_id" binding:"required"`
	Pos     string   `json:"pos" binding:"required,oneof=open closed intermediate"`
	BlkOpn  bool     `json:"blk_opn"`
	BlkCls  bool     `json:"blk_cls"`
	CBOpCap bool     `json:"cb_op_cap"`
	OpCnt   *int     `json:"op_cnt"`
	SumSwA  *float64 `json:"sum_sw_a"`
	TmExcMs *float64 `json:"tm_exc_ms"`
	LocRem  string   `json:"loc_rem"`
}

type DPSTPayload struct {
	Quality  string   `json:"quality"`
	PlntMod  string   `json:"plnt_mod" binding:"required,oneof=off starting running stopping fault"`
	GridConn string   `json:"grid_conn" binding:"required,oneof=connected islanded disconnected"`
	AvlMW    *float64 `json:"avl_mw"`
	ActMW    *float64 `json:"act_mw"`
	CrtlMW   *float64 `json:"crtl_mw"`
	InvSt    string   `json:"inv_st"`
	AlmSt    bool     `json:"alm_st"`
}

type ProtectionSettingsRequest struct {
	PTOC *PTOCPayload `json:"ptoc,omitempty"`
}

type PTOCPayload struct {
	RelayID   string   `json:"relay_id" binding:"required"`
	StrValA   *float64 `json:"str_val_a"`
	TmMult    *float64 `json:"tm_mult"`
	CrvTypSet string   `json:"crv_typ_set"`
	DirMod    string   `json:"dir_mod"`
}

// ─── Query Filters ────────────────────────────────────────────────────────────

type TimeRangeFilter struct {
	DeviceID  string    `form:"device_id"`
	StartTime time.Time `form:"start_time" time_format:"2006-01-02T15:04:05Z07:00"`
	EndTime   time.Time `form:"end_time"   time_format:"2006-01-02T15:04:05Z07:00"`
	Limit     int       `form:"limit,default=100"`
	Offset    int       `form:"offset,default=0"`
}

// ─── Response wrappers ────────────────────────────────────────────────────────

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Total   *int        `json:"total,omitempty"`
}

type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
}
