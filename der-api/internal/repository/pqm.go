package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/der-api/internal/models"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type PQMRepository struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *PQMRepository {
	return &PQMRepository{db: db}
}

// ─── Device ───────────────────────────────────────────────────────────────────

func (r *PQMRepository) UpsertDevice(ctx context.Context, iedName, ldName, projectID string, contractID *string) (*models.PQMDevice, error) {
	deviceID := fmt.Sprintf("%s_%s", iedName, ldName)
	var dev models.PQMDevice

	err := r.db.GetContext(ctx, &dev, `
		INSERT INTO pqm_devices (id, device_id, ied_name, ld_name, project_id, contract_id, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		ON CONFLICT (device_id) DO UPDATE
		  SET ied_name    = EXCLUDED.ied_name,
		      ld_name     = EXCLUDED.ld_name,
		      project_id  = EXCLUDED.project_id,
		      contract_id = EXCLUDED.contract_id,
		      updated_at  = NOW()
		RETURNING *`,
		uuid.New().String(), deviceID, iedName, ldName, projectID, contractID,
	)
	return &dev, err
}

func (r *PQMRepository) ListDevices(ctx context.Context) ([]models.PQMDevice, error) {
	var devices []models.PQMDevice
	err := r.db.SelectContext(ctx, &devices, `SELECT * FROM pqm_devices ORDER BY created_at DESC`)
	return devices, err
}

func (r *PQMRepository) GetDevice(ctx context.Context, deviceID string) (*models.PQMDevice, error) {
	var dev models.PQMDevice
	err := r.db.GetContext(ctx, &dev, `SELECT * FROM pqm_devices WHERE device_id = $1`, deviceID)
	return &dev, err
}

// ─── MMXU ────────────────────────────────────────────────────────────────────

func (r *PQMRepository) InsertMMXU(ctx context.Context, deviceID string, ts time.Time, p *models.MMXUPayload) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO mmxu_measurements (
			id, device_id, timestamp, quality,
			voltage_a_v, voltage_b_v, voltage_c_v,
			voltage_ab_v, voltage_bc_v, voltage_ca_v,
			current_a_a, current_b_a, current_c_a, current_n_a,
			power_a_w, power_b_w, power_c_w, power_total_w,
			reactive_power_a_var, reactive_power_b_var, reactive_power_c_var, reactive_power_total_var,
			apparent_power_a_va, apparent_power_b_va, apparent_power_c_va, apparent_power_total_va,
			power_factor_a, power_factor_b, power_factor_c, power_factor_total,
			frequency_hz
		) VALUES (
			$1,$2,$3,$4,
			$5,$6,$7,$8,$9,$10,
			$11,$12,$13,$14,
			$15,$16,$17,$18,
			$19,$20,$21,$22,
			$23,$24,$25,$26,
			$27,$28,$29,$30,
			$31
		)`,
		uuid.New().String(), deviceID, ts, p.Quality,
		p.VoltageA, p.VoltageB, p.VoltageC,
		p.VoltageAB, p.VoltageBC, p.VoltageCA,
		p.CurrentA, p.CurrentB, p.CurrentC, p.CurrentN,
		p.PowerA, p.PowerB, p.PowerC, p.PowerTotal,
		p.ReactivePowerA, p.ReactivePowerB, p.ReactivePowerC, p.ReactivePowerTotal,
		p.ApparentPowerA, p.ApparentPowerB, p.ApparentPowerC, p.ApparentPowerTotal,
		p.PowerFactorA, p.PowerFactorB, p.PowerFactorC, p.PowerFactorTotal,
		p.Frequency,
	)
	return err
}

func (r *PQMRepository) QueryMMXU(ctx context.Context, f models.TimeRangeFilter) ([]models.MMXUMeasurement, int, error) {
	var rows []models.MMXUMeasurement
	var total int

	query := `SELECT * FROM mmxu_measurements WHERE 1=1`
	countQuery := `SELECT COUNT(*) FROM mmxu_measurements WHERE 1=1`
	args := []interface{}{}
	i := 1

	if f.DeviceID != "" {
		query += fmt.Sprintf(" AND device_id = $%d", i)
		countQuery += fmt.Sprintf(" AND device_id = $%d", i)
		args = append(args, f.DeviceID)
		i++
	}
	if !f.StartTime.IsZero() {
		query += fmt.Sprintf(" AND timestamp >= $%d", i)
		countQuery += fmt.Sprintf(" AND timestamp >= $%d", i)
		args = append(args, f.StartTime)
		i++
	}
	if !f.EndTime.IsZero() {
		query += fmt.Sprintf(" AND timestamp <= $%d", i)
		countQuery += fmt.Sprintf(" AND timestamp <= $%d", i)
		args = append(args, f.EndTime)
		i++
	}

	_ = r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total)

	query += fmt.Sprintf(" ORDER BY timestamp DESC LIMIT $%d OFFSET $%d", i, i+1)
	args = append(args, f.Limit, f.Offset)

	err := r.db.SelectContext(ctx, &rows, query, args...)
	return rows, total, err
}

// ─── MSQI ────────────────────────────────────────────────────────────────────

func (r *PQMRepository) InsertMSQI(ctx context.Context, deviceID string, ts time.Time, p *models.MSQIPayload) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO msqi_measurements (
			id, device_id, timestamp, quality,
			voltage_positive_seq_v, voltage_negative_seq_v, voltage_zero_seq_v,
			current_positive_seq_a, current_negative_seq_a, current_zero_seq_a,
			voltage_unbalance_pct, current_unbalance_pct
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		uuid.New().String(), deviceID, ts, p.Quality,
		p.VoltagePositiveSeq, p.VoltageNegativeSeq, p.VoltageZeroSeq,
		p.CurrentPositiveSeq, p.CurrentNegativeSeq, p.CurrentZeroSeq,
		p.VoltageUnbalance, p.CurrentUnbalance,
	)
	return err
}

func (r *PQMRepository) QueryMSQI(ctx context.Context, f models.TimeRangeFilter) ([]models.MSQIMeasurement, int, error) {
	var rows []models.MSQIMeasurement
	var total int
	query, countQuery, args := buildQuery("msqi_measurements", f)
	_ = r.db.QueryRowContext(ctx, countQuery, args[:len(args)-2]...).Scan(&total)
	err := r.db.SelectContext(ctx, &rows, query, args...)
	return rows, total, err
}

// ─── MHAN ────────────────────────────────────────────────────────────────────

func (r *PQMRepository) InsertMHAN(ctx context.Context, deviceID string, ts time.Time, p *models.MHANPayload) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO mhan_measurements (
			id, device_id, timestamp, quality, phase,
			voltage_thd_pct, current_thd_pct,
			voltage_h2_pct, voltage_h3_pct, voltage_h5_pct, voltage_h7_pct, voltage_h11_pct, voltage_h13_pct,
			current_h2_pct, current_h3_pct, current_h5_pct, current_h7_pct, current_h11_pct, current_h13_pct
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)`,
		uuid.New().String(), deviceID, ts, p.Quality, p.Phase,
		p.VoltageTHD, p.CurrentTHD,
		p.VoltageH2, p.VoltageH3, p.VoltageH5, p.VoltageH7, p.VoltageH11, p.VoltageH13,
		p.CurrentH2, p.CurrentH3, p.CurrentH5, p.CurrentH7, p.CurrentH11, p.CurrentH13,
	)
	return err
}

func (r *PQMRepository) QueryMHAN(ctx context.Context, f models.TimeRangeFilter) ([]models.MHANMeasurement, int, error) {
	var rows []models.MHANMeasurement
	var total int
	query, countQuery, args := buildQuery("mhan_measurements", f)
	_ = r.db.QueryRowContext(ctx, countQuery, args[:len(args)-2]...).Scan(&total)
	err := r.db.SelectContext(ctx, &rows, query, args...)
	return rows, total, err
}

// ─── Energy ──────────────────────────────────────────────────────────────────

func (r *PQMRepository) InsertEnergy(ctx context.Context, deviceID string, ts time.Time, p *models.EnergyPayload) error {
	interval := p.Interval
	if interval == 0 {
		interval = 15
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO energy_measurements (
			id, device_id, timestamp, quality,
			active_energy_import_kwh, active_energy_export_kwh,
			reactive_energy_import_kvarh, reactive_energy_export_kvarh,
			apparent_energy_kvah, interval_min
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT (device_id, timestamp, interval_min) DO UPDATE
		  SET active_energy_import_kwh    = EXCLUDED.active_energy_import_kwh,
		      active_energy_export_kwh    = EXCLUDED.active_energy_export_kwh,
		      reactive_energy_import_kvarh = EXCLUDED.reactive_energy_import_kvarh,
		      reactive_energy_export_kvarh = EXCLUDED.reactive_energy_export_kvarh,
		      apparent_energy_kvah        = EXCLUDED.apparent_energy_kvah`,
		uuid.New().String(), deviceID, ts, p.Quality,
		p.ActiveEnergyImport, p.ActiveEnergyExport,
		p.ReactiveEnergyImport, p.ReactiveEnergyExport,
		p.ApparentEnergy, interval,
	)
	return err
}

func (r *PQMRepository) QueryEnergy(ctx context.Context, f models.TimeRangeFilter) ([]models.EnergyMeasurement, int, error) {
	var rows []models.EnergyMeasurement
	var total int
	query, countQuery, args := buildQuery("energy_measurements", f)
	_ = r.db.QueryRowContext(ctx, countQuery, args[:len(args)-2]...).Scan(&total)
	err := r.db.SelectContext(ctx, &rows, query, args...)
	return rows, total, err
}

// ─── MMET ────────────────────────────────────────────────────────────────────

func (r *PQMRepository) InsertMMET(ctx context.Context, deviceID string, ts time.Time, p *models.MMETPayload) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO mmet_measurements (
			id, device_id, timestamp, quality,
			tmp_air_degc, ins_nrg_wm2, wnd_spd_ms, wnd_dir_deg, hum_rel_pct, tmp_mod_degc
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		uuid.New().String(), deviceID, ts, p.Quality,
		p.TmpAirDegC, p.InsNrgWm2, p.WndSpdMs, p.WndDirDeg, p.HumRelPct, p.TmpModDegC,
	)
	return err
}

func (r *PQMRepository) QueryMMET(ctx context.Context, f models.TimeRangeFilter) ([]models.MMETMeasurement, int, error) {
	var rows []models.MMETMeasurement
	var total int
	query, countQuery, args := buildQuery("mmet_measurements", f)
	_ = r.db.QueryRowContext(ctx, countQuery, args[:len(args)-2]...).Scan(&total)
	err := r.db.SelectContext(ctx, &rows, query, args...)
	return rows, total, err
}

// ─── XCBR ────────────────────────────────────────────────────────────────────

func (r *PQMRepository) InsertXCBR(ctx context.Context, deviceID string, ts time.Time, p *models.XCBRPayload) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO xcbr_events (
			id, device_id, timestamp, quality,
			cb_id, pos, blk_opn, blk_cls, cb_op_cap, op_cnt, sum_sw_a, tm_exc_ms, loc_rem
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		uuid.New().String(), deviceID, ts, p.Quality,
		p.CBID, p.Pos, p.BlkOpn, p.BlkCls, p.CBOpCap, p.OpCnt, p.SumSwA, p.TmExcMs, p.LocRem,
	)
	return err
}

func (r *PQMRepository) QueryXCBR(ctx context.Context, f models.TimeRangeFilter) ([]models.XCBREvent, int, error) {
	var rows []models.XCBREvent
	var total int
	query, countQuery, args := buildQuery("xcbr_events", f)
	_ = r.db.QueryRowContext(ctx, countQuery, args[:len(args)-2]...).Scan(&total)
	err := r.db.SelectContext(ctx, &rows, query, args...)
	return rows, total, err
}

// ─── DPST ────────────────────────────────────────────────────────────────────

func (r *PQMRepository) InsertDPST(ctx context.Context, deviceID string, ts time.Time, p *models.DPSTPayload) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO dpst_events (
			id, device_id, timestamp, quality,
			plnt_mod, grid_conn, avl_mw, act_mw, crtl_mw, inv_st, alm_st
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		uuid.New().String(), deviceID, ts, p.Quality,
		p.PlntMod, p.GridConn, p.AvlMW, p.ActMW, p.CrtlMW, p.InvSt, p.AlmSt,
	)
	return err
}

func (r *PQMRepository) QueryDPST(ctx context.Context, f models.TimeRangeFilter) ([]models.DPSTEvent, int, error) {
	var rows []models.DPSTEvent
	var total int
	query, countQuery, args := buildQuery("dpst_events", f)
	_ = r.db.QueryRowContext(ctx, countQuery, args[:len(args)-2]...).Scan(&total)
	err := r.db.SelectContext(ctx, &rows, query, args...)
	return rows, total, err
}

// ─── Protection Settings (PTOC) ───────────────────────────────────────────────

func (r *PQMRepository) UpsertProtection(ctx context.Context, deviceID string, p *models.PTOCPayload) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO protection_settings (id, device_id, relay_id, str_val_a, tm_mult, crv_typ_set, dir_mod)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (device_id, relay_id) DO UPDATE
		  SET str_val_a   = EXCLUDED.str_val_a,
		      tm_mult     = EXCLUDED.tm_mult,
		      crv_typ_set = EXCLUDED.crv_typ_set,
		      dir_mod     = EXCLUDED.dir_mod,
		      updated_at  = NOW()`,
		uuid.New().String(), deviceID, p.RelayID, p.StrValA, p.TmMult, p.CrvTypSet, p.DirMod,
	)
	return err
}

func (r *PQMRepository) GetProtection(ctx context.Context, deviceID string) ([]models.PTOCSettings, error) {
	var rows []models.PTOCSettings
	err := r.db.SelectContext(ctx, &rows,
		`SELECT * FROM protection_settings WHERE device_id = $1 ORDER BY relay_id`, deviceID)
	return rows, err
}

// ─── helper ──────────────────────────────────────────────────────────────────

func buildQuery(table string, f models.TimeRangeFilter) (query, countQuery string, args []interface{}) {
	query = fmt.Sprintf(`SELECT * FROM %s WHERE 1=1`, table)
	countQuery = fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE 1=1`, table)
	i := 1

	if f.DeviceID != "" {
		clause := fmt.Sprintf(` AND device_id = $%d`, i)
		query += clause; countQuery += clause
		args = append(args, f.DeviceID); i++
	}
	if !f.StartTime.IsZero() {
		clause := fmt.Sprintf(` AND timestamp >= $%d`, i)
		query += clause; countQuery += clause
		args = append(args, f.StartTime); i++
	}
	if !f.EndTime.IsZero() {
		clause := fmt.Sprintf(` AND timestamp <= $%d`, i)
		query += clause; countQuery += clause
		args = append(args, f.EndTime); i++
	}

	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)

	limit := f.Limit
	if limit <= 0 || limit > 1000 { limit = 100 }
	query += fmt.Sprintf(` ORDER BY timestamp DESC LIMIT $%d OFFSET $%d`, i, i+1)
	args = append(args, limit, f.Offset)

	return query, countQuery, args
}
