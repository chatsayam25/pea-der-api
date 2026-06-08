package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/der-api/internal/cache"
	"github.com/der-api/internal/models"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

const (
	consumerGroup = "der-workers"
	batchSize     = int64(500)
	pollInterval  = 250 * time.Millisecond
)

// Start launches one goroutine per stream. Each goroutine reads batches from
// Redis and bulk-inserts them into PostgreSQL. Runs until ctx is cancelled.
// Stream keys are derived from the client's prefix via AllStreamKeys().
func Start(ctx context.Context, rc *cache.Client, db *sqlx.DB) {
	type entry struct {
		flush func(ctx context.Context, db *sqlx.DB, msgs []redis.XMessage) (int, error)
	}

	// Order must match AllStreamKeys() / streamSuffix in cache package
	flushFns := []func(context.Context, *sqlx.DB, []redis.XMessage) (int, error){
		flushMMXU, flushMSQI, flushMHAN,
		flushEnergy, flushMMET,
		flushXCBR, flushDPST,
	}

	streams := rc.AllStreamKeys()
	for i, stream := range streams {
		stream := stream
		flush := flushFns[i]
		if err := rc.EnsureGroup(ctx, stream, consumerGroup); err != nil {
			log.Error().Err(err).Str("stream", stream).Msg("worker: failed to ensure consumer group")
		}
		go runWorker(ctx, rc, db, stream, flush)
		log.Info().Str("stream", stream).Msg("worker started")
	}
}

func runWorker(ctx context.Context, rc *cache.Client, db *sqlx.DB, stream string, flush func(context.Context, *sqlx.DB, []redis.XMessage) (int, error)) {
	consumer := "worker-1"
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		msgs, err := rc.Read(ctx, stream, consumerGroup, consumer, batchSize)
		if err != nil {
			log.Error().Err(err).Str("stream", stream).Msg("worker: read error")
			time.Sleep(pollInterval)
			continue
		}
		if len(msgs) == 0 {
			time.Sleep(pollInterval)
			continue
		}

		n, err := flush(ctx, db, msgs)
		if err != nil {
			log.Error().Err(err).Str("stream", stream).Int("count", len(msgs)).Msg("worker: flush error")
			time.Sleep(pollInterval)
			continue
		}

		ids := make([]string, len(msgs))
		for i, m := range msgs {
			ids[i] = m.ID
		}
		rc.Ack(ctx, stream, consumerGroup, ids...)

		log.Debug().Str("stream", stream).Int("inserted", n).Int("acked", len(ids)).Msg("worker: batch committed")
	}
}

// ─── flush functions ──────────────────────────────────────────────────────────

func flushMMXU(ctx context.Context, db *sqlx.DB, msgs []redis.XMessage) (int, error) {
	type row struct {
		id, deviceID, quality                                                  string
		ts                                                                     time.Time
		va, vb, vc, vab, vbc, vca                                              *float64
		ia, ib, ic, in_                                                        *float64
		pa, pb, pc, pt                                                         *float64
		qa, qb, qc, qt                                                         *float64
		sa, sb, sc, st                                                         *float64
		pfa, pfb, pfc, pft                                                     *float64
		freq                                                                    *float64
	}

	rows := make([]row, 0, len(msgs))
	for _, m := range msgs {
		var req models.SCADAIngestRequest
		if err := unmarshal(m, &req); err != nil {
			log.Warn().Err(err).Str("id", m.ID).Msg("worker: skip bad MMXU message")
			continue
		}
		if req.MMXU == nil {
			continue
		}
		p := req.MMXU
		rows = append(rows, row{
			id: uuid.New().String(), deviceID: deviceID(req), quality: p.Quality, ts: req.Timestamp,
			va: p.VoltageA, vb: p.VoltageB, vc: p.VoltageC,
			vab: p.VoltageAB, vbc: p.VoltageBC, vca: p.VoltageCA,
			ia: p.CurrentA, ib: p.CurrentB, ic: p.CurrentC, in_: p.CurrentN,
			pa: p.PowerA, pb: p.PowerB, pc: p.PowerC, pt: p.PowerTotal,
			qa: p.ReactivePowerA, qb: p.ReactivePowerB, qc: p.ReactivePowerC, qt: p.ReactivePowerTotal,
			sa: p.ApparentPowerA, sb: p.ApparentPowerB, sc: p.ApparentPowerC, st: p.ApparentPowerTotal,
			pfa: p.PowerFactorA, pfb: p.PowerFactorB, pfc: p.PowerFactorC, pft: p.PowerFactorTotal,
			freq: p.Frequency,
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}

	const cols = 31
	placeholders := buildPlaceholders(len(rows), cols)
	q := `INSERT INTO mmxu_measurements (
		id,device_id,timestamp,quality,
		voltage_a_v,voltage_b_v,voltage_c_v,voltage_ab_v,voltage_bc_v,voltage_ca_v,
		current_a_a,current_b_a,current_c_a,current_n_a,
		power_a_w,power_b_w,power_c_w,power_total_w,
		reactive_power_a_var,reactive_power_b_var,reactive_power_c_var,reactive_power_total_var,
		apparent_power_a_va,apparent_power_b_va,apparent_power_c_va,apparent_power_total_va,
		power_factor_a,power_factor_b,power_factor_c,power_factor_total,
		frequency_hz
	) VALUES ` + placeholders

	args := make([]any, 0, len(rows)*cols)
	for _, r := range rows {
		args = append(args,
			r.id, r.deviceID, r.ts, r.quality,
			r.va, r.vb, r.vc, r.vab, r.vbc, r.vca,
			r.ia, r.ib, r.ic, r.in_,
			r.pa, r.pb, r.pc, r.pt,
			r.qa, r.qb, r.qc, r.qt,
			r.sa, r.sb, r.sc, r.st,
			r.pfa, r.pfb, r.pfc, r.pft,
			r.freq,
		)
	}
	_, err := db.ExecContext(ctx, q, args...)
	return len(rows), err
}

func flushMSQI(ctx context.Context, db *sqlx.DB, msgs []redis.XMessage) (int, error) {
	type row struct {
		id, deviceID, quality          string
		ts                             time.Time
		vps, vns, vzs, ips, ins, izs   *float64
		vunb, iunb                     *float64
	}
	rows := make([]row, 0, len(msgs))
	for _, m := range msgs {
		var req models.SCADAIngestRequest
		if err := unmarshal(m, &req); err != nil || req.MSQI == nil {
			continue
		}
		p := req.MSQI
		rows = append(rows, row{
			id: uuid.New().String(), deviceID: deviceID(req), quality: p.Quality, ts: req.Timestamp,
			vps: p.VoltagePositiveSeq, vns: p.VoltageNegativeSeq, vzs: p.VoltageZeroSeq,
			ips: p.CurrentPositiveSeq, ins: p.CurrentNegativeSeq, izs: p.CurrentZeroSeq,
			vunb: p.VoltageUnbalance, iunb: p.CurrentUnbalance,
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}
	const cols = 12
	q := `INSERT INTO msqi_measurements (
		id,device_id,timestamp,quality,
		voltage_positive_seq_v,voltage_negative_seq_v,voltage_zero_seq_v,
		current_positive_seq_a,current_negative_seq_a,current_zero_seq_a,
		voltage_unbalance_pct,current_unbalance_pct
	) VALUES ` + buildPlaceholders(len(rows), cols)
	args := make([]any, 0, len(rows)*cols)
	for _, r := range rows {
		args = append(args, r.id, r.deviceID, r.ts, r.quality, r.vps, r.vns, r.vzs, r.ips, r.ins, r.izs, r.vunb, r.iunb)
	}
	_, err := db.ExecContext(ctx, q, args...)
	return len(rows), err
}

func flushMHAN(ctx context.Context, db *sqlx.DB, msgs []redis.XMessage) (int, error) {
	type row struct {
		id, deviceID, quality, phase string
		ts                           time.Time
		vthd, ithd                   *float64
		vh2, vh3, vh5, vh7, vh11, vh13 *float64
		ih2, ih3, ih5, ih7, ih11, ih13 *float64
	}
	rows := make([]row, 0, len(msgs)*3)
	for _, m := range msgs {
		var req models.SCADAIngestRequest
		if err := unmarshal(m, &req); err != nil || req.MHAN == nil {
			continue
		}
		p := req.MHAN
		rows = append(rows, row{
			id: uuid.New().String(), deviceID: deviceID(req), quality: p.Quality, phase: p.Phase, ts: req.Timestamp,
			vthd: p.VoltageTHD, ithd: p.CurrentTHD,
			vh2: p.VoltageH2, vh3: p.VoltageH3, vh5: p.VoltageH5, vh7: p.VoltageH7, vh11: p.VoltageH11, vh13: p.VoltageH13,
			ih2: p.CurrentH2, ih3: p.CurrentH3, ih5: p.CurrentH5, ih7: p.CurrentH7, ih11: p.CurrentH11, ih13: p.CurrentH13,
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}
	const cols = 19
	q := `INSERT INTO mhan_measurements (
		id,device_id,timestamp,quality,phase,
		voltage_thd_pct,current_thd_pct,
		voltage_h2_pct,voltage_h3_pct,voltage_h5_pct,voltage_h7_pct,voltage_h11_pct,voltage_h13_pct,
		current_h2_pct,current_h3_pct,current_h5_pct,current_h7_pct,current_h11_pct,current_h13_pct
	) VALUES ` + buildPlaceholders(len(rows), cols)
	args := make([]any, 0, len(rows)*cols)
	for _, r := range rows {
		args = append(args, r.id, r.deviceID, r.ts, r.quality, r.phase, r.vthd, r.ithd, r.vh2, r.vh3, r.vh5, r.vh7, r.vh11, r.vh13, r.ih2, r.ih3, r.ih5, r.ih7, r.ih11, r.ih13)
	}
	_, err := db.ExecContext(ctx, q, args...)
	return len(rows), err
}

func flushEnergy(ctx context.Context, db *sqlx.DB, msgs []redis.XMessage) (int, error) {
	type row struct {
		id, deviceID, quality string
		ts                    time.Time
		aei, aee, rei, ree, ae *float64
		interval              int
	}
	rows := make([]row, 0, len(msgs))
	for _, m := range msgs {
		var req models.SCADAIngestRequest
		if err := unmarshal(m, &req); err != nil || req.Energy == nil {
			continue
		}
		p := req.Energy
		interval := p.Interval
		if interval == 0 {
			interval = 15
		}
		rows = append(rows, row{
			id: uuid.New().String(), deviceID: deviceID(req), quality: p.Quality, ts: req.Timestamp,
			aei: p.ActiveEnergyImport, aee: p.ActiveEnergyExport,
			rei: p.ReactiveEnergyImport, ree: p.ReactiveEnergyExport,
			ae: p.ApparentEnergy, interval: interval,
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}
	const cols = 10
	q := `INSERT INTO energy_measurements (
		id,device_id,timestamp,quality,
		active_energy_import_kwh,active_energy_export_kwh,
		reactive_energy_import_kvarh,reactive_energy_export_kvarh,
		apparent_energy_kvah,interval_min
	) VALUES ` + buildPlaceholders(len(rows), cols) + `
	ON CONFLICT (device_id,timestamp,interval_min) DO UPDATE
	  SET active_energy_import_kwh    = EXCLUDED.active_energy_import_kwh,
	      active_energy_export_kwh    = EXCLUDED.active_energy_export_kwh,
	      reactive_energy_import_kvarh= EXCLUDED.reactive_energy_import_kvarh,
	      reactive_energy_export_kvarh= EXCLUDED.reactive_energy_export_kvarh,
	      apparent_energy_kvah        = EXCLUDED.apparent_energy_kvah`
	args := make([]any, 0, len(rows)*cols)
	for _, r := range rows {
		args = append(args, r.id, r.deviceID, r.ts, r.quality, r.aei, r.aee, r.rei, r.ree, r.ae, r.interval)
	}
	_, err := db.ExecContext(ctx, q, args...)
	return len(rows), err
}

func flushMMET(ctx context.Context, db *sqlx.DB, msgs []redis.XMessage) (int, error) {
	type row struct {
		id, deviceID, quality          string
		ts                             time.Time
		tmp, ins, wspd, wdir, hum, tmod *float64
	}
	rows := make([]row, 0, len(msgs))
	for _, m := range msgs {
		var req models.SCADAIngestRequest
		if err := unmarshal(m, &req); err != nil || req.MMET == nil {
			continue
		}
		p := req.MMET
		rows = append(rows, row{
			id: uuid.New().String(), deviceID: deviceID(req), quality: p.Quality, ts: req.Timestamp,
			tmp: p.TmpAirDegC, ins: p.InsNrgWm2, wspd: p.WndSpdMs, wdir: p.WndDirDeg, hum: p.HumRelPct, tmod: p.TmpModDegC,
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}
	const cols = 10
	q := `INSERT INTO mmet_measurements (
		id,device_id,timestamp,quality,
		tmp_air_degc,ins_nrg_wm2,wnd_spd_ms,wnd_dir_deg,hum_rel_pct,tmp_mod_degc
	) VALUES ` + buildPlaceholders(len(rows), cols)
	args := make([]any, 0, len(rows)*cols)
	for _, r := range rows {
		args = append(args, r.id, r.deviceID, r.ts, r.quality, r.tmp, r.ins, r.wspd, r.wdir, r.hum, r.tmod)
	}
	_, err := db.ExecContext(ctx, q, args...)
	return len(rows), err
}

func flushXCBR(ctx context.Context, db *sqlx.DB, msgs []redis.XMessage) (int, error) {
	type row struct {
		id, deviceID, quality string
		ts                    time.Time
		cbID, pos, locRem     string
		blkOpn, blkCls, cap   bool
		opCnt                 *int
		sumSwA, tmExcMs       *float64
	}
	rows := make([]row, 0, len(msgs))
	for _, m := range msgs {
		var req models.SCADAEventRequest
		if err := unmarshal(m, &req); err != nil || req.XCBR == nil {
			continue
		}
		p := req.XCBR
		rows = append(rows, row{
			id: uuid.New().String(), deviceID: eventDeviceID(req), quality: p.Quality, ts: req.Timestamp,
			cbID: p.CBID, pos: p.Pos, locRem: p.LocRem,
			blkOpn: p.BlkOpn, blkCls: p.BlkCls, cap: p.CBOpCap,
			opCnt: p.OpCnt, sumSwA: p.SumSwA, tmExcMs: p.TmExcMs,
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}
	const cols = 13
	q := `INSERT INTO xcbr_events (
		id,device_id,timestamp,quality,
		cb_id,pos,blk_opn,blk_cls,cb_op_cap,op_cnt,sum_sw_a,tm_exc_ms,loc_rem
	) VALUES ` + buildPlaceholders(len(rows), cols)
	args := make([]any, 0, len(rows)*cols)
	for _, r := range rows {
		args = append(args, r.id, r.deviceID, r.ts, r.quality, r.cbID, r.pos, r.blkOpn, r.blkCls, r.cap, r.opCnt, r.sumSwA, r.tmExcMs, r.locRem)
	}
	_, err := db.ExecContext(ctx, q, args...)
	return len(rows), err
}

func flushDPST(ctx context.Context, db *sqlx.DB, msgs []redis.XMessage) (int, error) {
	type row struct {
		id, deviceID, quality           string
		ts                              time.Time
		plntMod, gridConn, invSt        string
		avlMW, actMW, crtlMW            *float64
		almSt                           bool
	}
	rows := make([]row, 0, len(msgs))
	for _, m := range msgs {
		var req models.SCADAEventRequest
		if err := unmarshal(m, &req); err != nil || req.DPST == nil {
			continue
		}
		p := req.DPST
		rows = append(rows, row{
			id: uuid.New().String(), deviceID: eventDeviceID(req), quality: p.Quality, ts: req.Timestamp,
			plntMod: p.PlntMod, gridConn: p.GridConn, invSt: p.InvSt,
			avlMW: p.AvlMW, actMW: p.ActMW, crtlMW: p.CrtlMW, almSt: p.AlmSt,
		})
	}
	if len(rows) == 0 {
		return 0, nil
	}
	const cols = 11
	q := `INSERT INTO dpst_events (
		id,device_id,timestamp,quality,
		plnt_mod,grid_conn,avl_mw,act_mw,crtl_mw,inv_st,alm_st
	) VALUES ` + buildPlaceholders(len(rows), cols)
	args := make([]any, 0, len(rows)*cols)
	for _, r := range rows {
		args = append(args, r.id, r.deviceID, r.ts, r.quality, r.plntMod, r.gridConn, r.avlMW, r.actMW, r.crtlMW, r.invSt, r.almSt)
	}
	_, err := db.ExecContext(ctx, q, args...)
	return len(rows), err
}

// ─── helpers ──────────────────────────────────────────────────────────────────

func unmarshal(m redis.XMessage, dst any) error {
	raw, ok := m.Values["d"]
	if !ok {
		return fmt.Errorf("missing field d")
	}
	s, ok := raw.(string)
	if !ok {
		return fmt.Errorf("field d is not a string")
	}
	return json.Unmarshal([]byte(s), dst)
}

func deviceID(req models.SCADAIngestRequest) string {
	return fmt.Sprintf("%s_%s", req.IEDName, req.LDName)
}

func eventDeviceID(req models.SCADAEventRequest) string {
	return fmt.Sprintf("%s_%s", req.IEDName, req.LDName)
}

// buildPlaceholders generates multi-row $1,$2,... placeholders for n rows × cols columns.
func buildPlaceholders(n, cols int) string {
	var sb strings.Builder
	idx := 1
	for row := 0; row < n; row++ {
		if row > 0 {
			sb.WriteString(",")
		}
		sb.WriteString("(")
		for col := 0; col < cols; col++ {
			if col > 0 {
				sb.WriteString(",")
			}
			sb.WriteString(fmt.Sprintf("$%d", idx))
			idx++
		}
		sb.WriteString(")")
	}
	return sb.String()
}
