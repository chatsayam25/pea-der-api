package database

import (
	"context"
	"fmt"
	"time"

	"github.com/der-api/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func New(cfg config.DatabaseConfig) (*sqlx.DB, error) {
	db, err := sqlx.Open("pgx", cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(100)
	db.SetMaxIdleConns(20)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return db, nil
}

// Migrate runs DDL migrations inline (no external tool needed for simple deploy)
func Migrate(db *sqlx.DB) error {
	migrations := []string{
		schemaPQMDevices,
		schemaDeviceColumns,
		schemaMMXU,
		schemaMSQI,
		schemaMHAN,
		schemaEnergy,
		schemaMET,
		schemaXCBR,
		schemaDPST,
		schemaPTOC,
		schemaIndexes,
	}
	for _, ddl := range migrations {
		if _, err := db.Exec(ddl); err != nil {
			return fmt.Errorf("migration failed: %w\nDDL:\n%s", err, ddl)
		}
	}
	return nil
}

const schemaPQMDevices = `
CREATE TABLE IF NOT EXISTS pqm_devices (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id   VARCHAR(64)  NOT NULL UNIQUE,
    description TEXT,
    location    VARCHAR(255),
    ied_name    VARCHAR(64)  NOT NULL,
    ld_name     VARCHAR(64)  NOT NULL,
    project_id  VARCHAR(64)  NOT NULL DEFAULT '',
    contract_id VARCHAR(64),
    ip_address  VARCHAR(45),
    port        INT          NOT NULL DEFAULT 102,
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);`

// schemaDeviceColumns adds project_id/contract_id to existing tables created before this migration
const schemaDeviceColumns = `
ALTER TABLE pqm_devices ADD COLUMN IF NOT EXISTS project_id  VARCHAR(64) NOT NULL DEFAULT '';
ALTER TABLE pqm_devices ADD COLUMN IF NOT EXISTS contract_id VARCHAR(64);
`

// MMXU – Measurement (voltage, current, power, frequency)
const schemaMMXU = `
CREATE TABLE IF NOT EXISTS mmxu_measurements (
    id                      UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id               VARCHAR(64) NOT NULL REFERENCES pqm_devices(device_id) ON DELETE CASCADE,
    timestamp               TIMESTAMPTZ NOT NULL,
    quality                 VARCHAR(16) NOT NULL DEFAULT 'good',

    voltage_a_v             DOUBLE PRECISION,
    voltage_b_v             DOUBLE PRECISION,
    voltage_c_v             DOUBLE PRECISION,
    voltage_ab_v            DOUBLE PRECISION,
    voltage_bc_v            DOUBLE PRECISION,
    voltage_ca_v            DOUBLE PRECISION,

    current_a_a             DOUBLE PRECISION,
    current_b_a             DOUBLE PRECISION,
    current_c_a             DOUBLE PRECISION,
    current_n_a             DOUBLE PRECISION,

    power_a_w               DOUBLE PRECISION,
    power_b_w               DOUBLE PRECISION,
    power_c_w               DOUBLE PRECISION,
    power_total_w           DOUBLE PRECISION,

    reactive_power_a_var    DOUBLE PRECISION,
    reactive_power_b_var    DOUBLE PRECISION,
    reactive_power_c_var    DOUBLE PRECISION,
    reactive_power_total_var DOUBLE PRECISION,

    apparent_power_a_va     DOUBLE PRECISION,
    apparent_power_b_va     DOUBLE PRECISION,
    apparent_power_c_va     DOUBLE PRECISION,
    apparent_power_total_va DOUBLE PRECISION,

    power_factor_a          DOUBLE PRECISION,
    power_factor_b          DOUBLE PRECISION,
    power_factor_c          DOUBLE PRECISION,
    power_factor_total      DOUBLE PRECISION,

    frequency_hz            DOUBLE PRECISION,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

// MSQI – Sequence & Imbalance
const schemaMSQI = `
CREATE TABLE IF NOT EXISTS msqi_measurements (
    id                    UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id             VARCHAR(64) NOT NULL REFERENCES pqm_devices(device_id) ON DELETE CASCADE,
    timestamp             TIMESTAMPTZ NOT NULL,
    quality               VARCHAR(16) NOT NULL DEFAULT 'good',

    voltage_positive_seq_v DOUBLE PRECISION,
    voltage_negative_seq_v DOUBLE PRECISION,
    voltage_zero_seq_v     DOUBLE PRECISION,
    current_positive_seq_a DOUBLE PRECISION,
    current_negative_seq_a DOUBLE PRECISION,
    current_zero_seq_a     DOUBLE PRECISION,
    voltage_unbalance_pct  DOUBLE PRECISION,
    current_unbalance_pct  DOUBLE PRECISION,

    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

// MHAN – Harmonics
const schemaMHAN = `
CREATE TABLE IF NOT EXISTS mhan_measurements (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id     VARCHAR(64) NOT NULL REFERENCES pqm_devices(device_id) ON DELETE CASCADE,
    timestamp     TIMESTAMPTZ NOT NULL,
    quality       VARCHAR(16) NOT NULL DEFAULT 'good',
    phase         CHAR(1)     NOT NULL,

    voltage_thd_pct  DOUBLE PRECISION,
    current_thd_pct  DOUBLE PRECISION,

    voltage_h2_pct   DOUBLE PRECISION,
    voltage_h3_pct   DOUBLE PRECISION,
    voltage_h5_pct   DOUBLE PRECISION,
    voltage_h7_pct   DOUBLE PRECISION,
    voltage_h11_pct  DOUBLE PRECISION,
    voltage_h13_pct  DOUBLE PRECISION,
    current_h2_pct   DOUBLE PRECISION,
    current_h3_pct   DOUBLE PRECISION,
    current_h5_pct   DOUBLE PRECISION,
    current_h7_pct   DOUBLE PRECISION,
    current_h11_pct  DOUBLE PRECISION,
    current_h13_pct  DOUBLE PRECISION,

    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

// Energy
const schemaEnergy = `
CREATE TABLE IF NOT EXISTS energy_measurements (
    id                          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id                   VARCHAR(64) NOT NULL REFERENCES pqm_devices(device_id) ON DELETE CASCADE,
    timestamp                   TIMESTAMPTZ NOT NULL,
    quality                     VARCHAR(16) NOT NULL DEFAULT 'good',

    active_energy_import_kwh    DOUBLE PRECISION,
    active_energy_export_kwh    DOUBLE PRECISION,
    reactive_energy_import_kvarh DOUBLE PRECISION,
    reactive_energy_export_kvarh DOUBLE PRECISION,
    apparent_energy_kvah        DOUBLE PRECISION,
    interval_min                INT NOT NULL DEFAULT 15,

    created_at                  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (device_id, timestamp, interval_min)
);`

const schemaMET = `
CREATE TABLE IF NOT EXISTS mmet_measurements (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id    VARCHAR(64) NOT NULL REFERENCES pqm_devices(device_id) ON DELETE CASCADE,
    timestamp    TIMESTAMPTZ NOT NULL,
    quality      VARCHAR(16) NOT NULL DEFAULT 'good',
    tmp_air_degc DOUBLE PRECISION,
    ins_nrg_wm2  DOUBLE PRECISION,
    wnd_spd_ms   DOUBLE PRECISION,
    wnd_dir_deg  DOUBLE PRECISION,
    hum_rel_pct  DOUBLE PRECISION,
    tmp_mod_degc DOUBLE PRECISION,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

const schemaXCBR = `
CREATE TABLE IF NOT EXISTS xcbr_events (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id  VARCHAR(64) NOT NULL REFERENCES pqm_devices(device_id) ON DELETE CASCADE,
    timestamp  TIMESTAMPTZ NOT NULL,
    quality    VARCHAR(16) NOT NULL DEFAULT 'good',
    cb_id      VARCHAR(64) NOT NULL,
    pos        VARCHAR(16) NOT NULL,
    blk_opn    BOOLEAN     NOT NULL DEFAULT FALSE,
    blk_cls    BOOLEAN     NOT NULL DEFAULT FALSE,
    cb_op_cap  BOOLEAN     NOT NULL DEFAULT TRUE,
    op_cnt     INT,
    sum_sw_a   DOUBLE PRECISION,
    tm_exc_ms  DOUBLE PRECISION,
    loc_rem    VARCHAR(16),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

const schemaDPST = `
CREATE TABLE IF NOT EXISTS dpst_events (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id  VARCHAR(64) NOT NULL REFERENCES pqm_devices(device_id) ON DELETE CASCADE,
    timestamp  TIMESTAMPTZ NOT NULL,
    quality    VARCHAR(16) NOT NULL DEFAULT 'good',
    plnt_mod   VARCHAR(16) NOT NULL,
    grid_conn  VARCHAR(16) NOT NULL,
    avl_mw     DOUBLE PRECISION,
    act_mw     DOUBLE PRECISION,
    crtl_mw    DOUBLE PRECISION,
    inv_st     VARCHAR(32),
    alm_st     BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

const schemaPTOC = `
CREATE TABLE IF NOT EXISTS protection_settings (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id   VARCHAR(64) NOT NULL REFERENCES pqm_devices(device_id) ON DELETE CASCADE,
    relay_id    VARCHAR(64) NOT NULL,
    str_val_a   DOUBLE PRECISION,
    tm_mult     DOUBLE PRECISION,
    crv_typ_set VARCHAR(32),
    dir_mod     VARCHAR(32),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (device_id, relay_id)
);`

const schemaIndexes = `
CREATE INDEX IF NOT EXISTS idx_mmxu_device_ts   ON mmxu_measurements (device_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_msqi_device_ts   ON msqi_measurements  (device_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_mhan_device_ts   ON mhan_measurements  (device_id, timestamp DESC, phase);
CREATE INDEX IF NOT EXISTS idx_energy_device_ts ON energy_measurements(device_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_mmet_device_ts   ON mmet_measurements  (device_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_xcbr_device_ts   ON xcbr_events        (device_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_dpst_device_ts   ON dpst_events        (device_id, timestamp DESC);
`
