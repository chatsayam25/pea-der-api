package engine

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

// DeviceType defines how a PQM behaves
type DeviceType string

const (
	TypeSubstation DeviceType = "substation"
	TypeFeeder     DeviceType = "feeder"
	TypeFactory    DeviceType = "factory"
	TypeSolar      DeviceType = "solar_pv"
)

// PQMDevice simulates a Power Quality Meter per IEC 61850
type PQMDevice struct {
	mu sync.RWMutex

	// Identity
	IEDName     string
	LDName      string
	Description string
	Location    string
	Type        DeviceType
	ProjectID   string  // DER project identifier sent to der-api
	ContractID  *string // PPA/contract number (optional)

	// Electrical parameters (nominal)
	NominalVoltage float64 // V (line-to-neutral)
	NominalCurrent float64 // A
	NominalFreq    float64 // Hz
	PowerFactor    float64

	// Per-device API connection overrides (empty = use global publisher defaults)
	APIEndpoint string // e.g. "http://192.168.1.10:8080"
	APIKey      string // X-API-Key override
	BearerToken string // Authorization: Bearer <token>

	// Runtime state
	tick         int64
	lastSnapshot *Snapshot
	cbOpCnt      int // lifetime CB operation counter

	// Fault injection
	faultActive bool
	faultType   string
	prevCBPos   string // track CB position across ticks for change-of-state
}

// APIConfig holds per-device API connection settings.
type APIConfig struct {
	Endpoint    string
	APIKey      string
	BearerToken string
}

// DeviceConfig holds editable metadata for a device.
type DeviceConfig struct {
	ProjectID   string
	ContractID  *string
	APIEndpoint string
	APIKey      string
	BearerToken string
}

func (d *PQMDevice) GetAPIConfig() APIConfig {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return APIConfig{Endpoint: d.APIEndpoint, APIKey: d.APIKey, BearerToken: d.BearerToken}
}

func (d *PQMDevice) GetConfig() DeviceConfig {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return DeviceConfig{
		ProjectID:   d.ProjectID,
		ContractID:  d.ContractID,
		APIEndpoint: d.APIEndpoint,
		APIKey:      d.APIKey,
		BearerToken: d.BearerToken,
	}
}

func (d *PQMDevice) SetConfig(projectID string, contractID *string, apiEndpoint, apiKey, bearerToken string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ProjectID = projectID
	d.ContractID = contractID
	d.APIEndpoint = apiEndpoint
	d.APIKey = apiKey
	d.BearerToken = bearerToken
}

// Snapshot holds a complete set of measurements at a point in time
type Snapshot struct {
	Timestamp time.Time

	// MMXU
	VoltageA, VoltageB, VoltageC                                       float64
	VoltageAB, VoltageBC, VoltageCA                                    float64
	CurrentA, CurrentB, CurrentC, CurrentN                             float64
	PowerA, PowerB, PowerC, PowerTotal                                 float64
	ReactivePowerA, ReactivePowerB, ReactivePowerC, ReactivePowerTotal float64
	ApparentPowerA, ApparentPowerB, ApparentPowerC, ApparentPowerTotal float64
	PowerFactorA, PowerFactorB, PowerFactorC, PowerFactorTotal         float64
	Frequency                                                          float64
	Quality                                                            string

	// MSQI
	VoltagePosSeq, VoltageNegSeq, VoltageZeroSeq float64
	CurrentPosSeq, CurrentNegSeq, CurrentZeroSeq float64
	VoltageUnbalance, CurrentUnbalance            float64

	// MHAN per phase
	HarmonicsA, HarmonicsB, HarmonicsC HarmonicData

	// Energy (cumulative)
	ActiveEnergyImport, ActiveEnergyExport    float64
	ReactiveEnergyImport, ReactiveEnergyExport float64
	ApparentEnergy                            float64

	// MMET — meteorological (TypeSolar only, zero for others)
	TmpAirDegC float64
	InsNrgWm2  float64
	WndSpdMs   float64
	WndDirDeg  float64
	HumRelPct  float64
	TmpModDegC float64

	// XCBR — circuit breaker state
	CBPos          string // open | closed
	CBOpCnt        int
	CBTripOccurred bool    // true only on the tick when trip happened
	CBTmExcMs      float64 // trip time ms (valid only when CBTripOccurred)

	// DPST — DER plant status
	PlntMod  string // off | starting | running | stopping | fault
	GridConn string // connected | islanded | disconnected
	AvlMW    float64
	ActMW    float64
	CrtlMW   float64
	InvSt    string // normal | fault
	AlmSt    bool
}

type HarmonicData struct {
	VoltageTHD, CurrentTHD     float64
	VH2, VH3, VH5, VH7, VH11, VH13 float64
	IH2, IH3, IH5, IH7, IH11, IH13 float64
}

// ─── Device registry ──────────────────────────────────────────────────────────

func strPtr(s string) *string { return &s }

var DefaultDevices = []*PQMDevice{
	{
		IEDName: "PQM_SUBST_01", LDName: "MEAS",
		Description: "Main Substation Incomer", Location: "Building A - MDB",
		Type: TypeSubstation, NominalVoltage: 220.0, NominalCurrent: 400.0,
		NominalFreq: 50.0, PowerFactor: 0.92,
		ProjectID: "PEA-DER-2024-001", ContractID: strPtr("VSPP-2024-001"),
	},
	{
		IEDName: "PQM_SUBST_02", LDName: "MEAS",
		Description: "Secondary Substation", Location: "Building B - MDB",
		Type: TypeSubstation, NominalVoltage: 220.0, NominalCurrent: 250.0,
		NominalFreq: 50.0, PowerFactor: 0.89,
		ProjectID: "PEA-DER-2024-001", ContractID: strPtr("VSPP-2024-001"),
	},
	{
		IEDName: "PQM_FEEDER_01", LDName: "ELMO",
		Description: "Production Line Feeder 1", Location: "Factory Floor - Panel F1",
		Type: TypeFactory, NominalVoltage: 220.0, NominalCurrent: 180.0,
		NominalFreq: 50.0, PowerFactor: 0.85,
		ProjectID: "PEA-DER-2024-002",
	},
	{
		IEDName: "PQM_FEEDER_02", LDName: "ELMO",
		Description: "HVAC & Utilities Feeder", Location: "Roof - AHU Panel",
		Type: TypeFeeder, NominalVoltage: 220.0, NominalCurrent: 120.0,
		NominalFreq: 50.0, PowerFactor: 0.88,
		ProjectID: "PEA-DER-2024-002",
	},
	{
		IEDName: "PQM_SOLAR_01", LDName: "PVMS",
		Description: "Rooftop Solar PV 100kWp", Location: "Roof - Inverter Room",
		Type: TypeSolar, NominalVoltage: 220.0, NominalCurrent: 80.0,
		NominalFreq: 50.0, PowerFactor: 0.99,
		ProjectID: "PEA-DER-2024-003", ContractID: strPtr("VSPP-2024-003"),
	},
}

// ─── Simulation ───────────────────────────────────────────────────────────────

func (d *PQMDevice) Tick(now time.Time) *Snapshot {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tick++

	t := float64(d.tick)

	// Load profile: day/night cycle + random transients
	hour := float64(now.Hour()) + float64(now.Minute())/60.0
	loadCurve := loadProfile(hour, d.Type)

	// Base voltage with slow drift + flicker
	vBase := d.NominalVoltage * (1 + 0.005*math.Sin(t/30.0))
	if d.faultActive && d.faultType == "sag" {
		vBase *= 0.85
	}

	va := jitter(vBase, 0.008)
	vb := jitter(vBase, 0.008)
	vc := jitter(vBase, 0.008)

	// Deliberate imbalance for factory loads
	imbalFactor := 1.0
	if d.Type == TypeFactory {
		imbalFactor = 1.02
		vc *= 0.97
	}

	iBase := d.NominalCurrent * loadCurve * imbalFactor
	ia := jitter(iBase, 0.03)
	ib := jitter(iBase*0.99, 0.03)
	ic := jitter(iBase*0.98, 0.03)
	iN := math.Abs(ia-ib)*0.1 + jitter(0.5, 0.3)

	pf := d.PowerFactor + 0.02*math.Sin(t/100.0)
	if pf > 0.9999 {
		pf = 0.9999
	}
	if d.faultActive && d.faultType == "pf_drop" {
		pf = 0.70
	}
	pfa := math.Min(jitter(pf, 0.01), 0.9999)
	pfb := math.Min(jitter(pf, 0.01), 0.9999)
	pfc := math.Min(jitter(pf, 0.01), 0.9999)

	pa := va * ia * pfa
	pb := vb * ib * pfb
	pc := vc * ic * pfc
	ptot := pa + pb + pc

	qa := pa * math.Tan(math.Acos(pfa))
	qb := pb * math.Tan(math.Acos(pfb))
	qc := pc * math.Tan(math.Acos(pfc))
	qtot := qa + qb + qc

	saa := va * ia
	sab := vb * ib
	sac := vc * ic
	stot := saa + sab + sac

	freq := d.NominalFreq + 0.02*math.Sin(t/50.0) + jitter(0, 0.001)

	quality := "good"
	if d.faultActive {
		quality = "questionable"
	}

	// Sequence components
	vPos := (va + vb + vc) / 3.0
	vNeg := vPos * 0.008 * imbalFactor
	vZero := vPos * 0.003
	iPos := (ia + ib + ic) / 3.0
	iNeg := iPos * 0.015 * imbalFactor
	iZero := iPos * 0.005
	vUnbal := (vNeg / vPos) * 100.0
	iUnbal := (iNeg / iPos) * 100.0

	// Harmonics (factory loads have more distortion)
	harmonicScale := 1.0
	if d.Type == TypeFactory {
		harmonicScale = 2.5
	} else if d.Type == TypeSolar {
		harmonicScale = 1.5
	}
	harmA := makeHarmonics(harmonicScale, t)
	harmB := makeHarmonics(harmonicScale, t+10)
	harmC := makeHarmonics(harmonicScale, t+20)

	// Cumulative energy (integrate power over time)
	energyInc := ptot * (3.0 / 3600000.0) // kWh per tick (~3s)
	prevEnergy := 0.0
	if d.lastSnapshot != nil {
		prevEnergy = d.lastSnapshot.ActiveEnergyImport
	}

	exportEnergy := 0.0
	if d.Type == TypeSolar && loadCurve > 0.3 {
		exportEnergy = prevEnergy*0.0001 + energyInc*0.4
	}

	// MMET — only for Solar PV
	var tmpAir, insNrg, wndSpd, wndDir, humRel, tmpMod float64
	if d.Type == TypeSolar {
		insNrg = round2(math.Max(0, loadCurve*1000*jitter(1.0, 0.05)))
		tmpAir = round2(28.0 + 6.0*math.Sin(math.Pi*(hour-6)/18.0) + jitter(0, 0.02))
		tmpMod = round2(tmpAir + 15.0 + insNrg*0.01 + jitter(0, 0.01))
		wndSpd = round2(math.Max(0, 2.5+1.5*math.Sin(t/200.0)+jitter(0, 0.2)))
		wndDir = round2(math.Mod(180.0+20.0*math.Sin(t/500.0), 360.0))
		humRel = round2(65.0 - 10.0*math.Sin(math.Pi*(hour-6)/18.0) + jitter(0, 0.02))
	}

	// DPST — derive from load and fault state
	nominalMW := d.NominalCurrent * d.NominalVoltage * 3 / 1e6
	avlMW := round4(nominalMW * loadCurve)
	actMW := round4(ptot / 1e6)
	crtlMW := 0.0
	plntMod := "running"
	gridConn := "connected"
	invSt := "normal"
	almSt := false
	if d.faultActive {
		plntMod = "fault"
		gridConn = "disconnected"
		invSt = "fault"
		almSt = true
		avlMW = 0
		actMW = 0
	} else if loadCurve < 0.05 && d.Type == TypeSolar {
		plntMod = "off"
	}

	// XCBR — CB trips when fault is active
	cbPos := "closed"
	if d.faultActive {
		cbPos = "open"
	}
	cbTripOccurred := false
	cbTmExcMs := 0.0
	if cbPos == "open" && d.prevCBPos == "closed" {
		// state just changed to open — record trip
		d.cbOpCnt++
		cbTripOccurred = true
		cbTmExcMs = round2(75.0 + jitter(10.0, 0.2)) // realistic trip time 65–85ms
	} else if cbPos == "closed" && d.prevCBPos == "open" {
		// reclosed
		d.cbOpCnt++
	}
	d.prevCBPos = cbPos

	snap := &Snapshot{
		Timestamp: now,
		Quality:   quality,

		VoltageA: round2(va), VoltageB: round2(vb), VoltageC: round2(vc),
		VoltageAB: round2(va * math.Sqrt(3)),
		VoltageBC: round2(vb * math.Sqrt(3)),
		VoltageCA: round2(vc * math.Sqrt(3)),

		CurrentA: round2(ia), CurrentB: round2(ib), CurrentC: round2(ic), CurrentN: round2(iN),

		PowerA: round2(pa), PowerB: round2(pb), PowerC: round2(pc), PowerTotal: round2(ptot),
		ReactivePowerA: round2(qa), ReactivePowerB: round2(qb), ReactivePowerC: round2(qc), ReactivePowerTotal: round2(qtot),
		ApparentPowerA: round2(saa), ApparentPowerB: round2(sab), ApparentPowerC: round2(sac), ApparentPowerTotal: round2(stot),
		PowerFactorA: round4(pfa), PowerFactorB: round4(pfb), PowerFactorC: round4(pfc), PowerFactorTotal: round4(pf),

		Frequency: round4(freq),

		VoltagePosSeq: round2(vPos), VoltageNegSeq: round4(vNeg), VoltageZeroSeq: round4(vZero),
		CurrentPosSeq: round2(iPos), CurrentNegSeq: round4(iNeg), CurrentZeroSeq: round4(iZero),
		VoltageUnbalance: round3(vUnbal), CurrentUnbalance: round3(iUnbal),

		HarmonicsA: harmA, HarmonicsB: harmB, HarmonicsC: harmC,

		ActiveEnergyImport:   round3(prevEnergy + energyInc),
		ActiveEnergyExport:   round3(exportEnergy),
		ReactiveEnergyImport: round3((prevEnergy + energyInc) * 0.3),
		ReactiveEnergyExport: 0,
		ApparentEnergy:       round3((prevEnergy + energyInc) * 1.05),

		TmpAirDegC: tmpAir, InsNrgWm2: insNrg, WndSpdMs: wndSpd,
		WndDirDeg: wndDir, HumRelPct: humRel, TmpModDegC: tmpMod,

		CBPos: cbPos, CBOpCnt: d.cbOpCnt,
		CBTripOccurred: cbTripOccurred, CBTmExcMs: cbTmExcMs,

		PlntMod: plntMod, GridConn: gridConn,
		AvlMW: avlMW, ActMW: actMW, CrtlMW: crtlMW,
		InvSt: invSt, AlmSt: almSt,
	}

	d.lastSnapshot = snap
	return snap
}

func (d *PQMDevice) SetFault(faultType string, active bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.faultActive = active
	d.faultType = faultType
}

func (d *PQMDevice) GetSnapshot() *Snapshot {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.lastSnapshot
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func loadProfile(hour float64, dt DeviceType) float64 {
	switch dt {
	case TypeSolar:
		// Bell curve peaking at noon
		if hour < 6 || hour > 18 {
			return 0.02
		}
		return 0.9 * math.Exp(-math.Pow(hour-12, 2)/8.0)
	case TypeFactory:
		// Step function: shift hours
		if hour >= 7 && hour <= 17 {
			return 0.75 + 0.15*math.Sin(hour)
		}
		return 0.2
	default:
		// Typical office/commercial
		base := 0.3 + 0.4*math.Sin(math.Pi*(hour-6)/18.0)
		if base < 0.25 {
			base = 0.25
		}
		return base
	}
}

func makeHarmonics(scale, t float64) HarmonicData {
	return HarmonicData{
		VoltageTHD: round2(jitter(2.1*scale, 0.1)),
		CurrentTHD: round2(jitter(6.5*scale, 0.15)),
		VH2: round3(jitter(0.2*scale, 0.2)), VH3: round3(jitter(1.2*scale, 0.1)),
		VH5: round3(jitter(0.9*scale, 0.1)), VH7: round3(jitter(0.5*scale, 0.15)),
		VH11: round3(jitter(0.2*scale, 0.2)), VH13: round3(jitter(0.15*scale, 0.2)),
		IH2: round3(jitter(0.8*scale, 0.2)), IH3: round3(jitter(3.8*scale, 0.1)),
		IH5: round3(jitter(3.1*scale, 0.1)), IH7: round3(jitter(1.8*scale, 0.15)),
		IH11: round3(jitter(0.7*scale, 0.2)), IH13: round3(jitter(0.5*scale, 0.2)),
	}
}

func jitter(base, pct float64) float64 {
	return base * (1 + (rand.Float64()*2-1)*pct)
}
func round2(v float64) float64  { return math.Round(v*100) / 100 }
func round3(v float64) float64  { return math.Round(v*1000) / 1000 }
func round4(v float64) float64  { return math.Round(v*10000) / 10000 }
