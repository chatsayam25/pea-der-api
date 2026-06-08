-- ─────────────────────────────────────────────────────────────────────────────
--  DER API — Useful SQL Queries & Views
--  ใช้ใน: docker exec -it der-postgres psql -U der_user -d der_db -f /path/to/queries.sql
-- ─────────────────────────────────────────────────────────────────────────────

-- ─── View: Real-time dashboard (ค่าล่าสุดของทุก device) ──────────────────────
CREATE OR REPLACE VIEW v_latest_mmxu AS
SELECT DISTINCT ON (device_id)
    d.ied_name,
    d.ld_name,
    d.location,
    m.timestamp,
    m.quality,
    m.voltage_a_v, m.voltage_b_v, m.voltage_c_v,
    m.current_a_a, m.current_b_a, m.current_c_a,
    m.power_total_w,
    m.reactive_power_total_var,
    m.power_factor_total,
    m.frequency_hz
FROM mmxu_measurements m
JOIN pqm_devices d ON d.device_id = m.device_id
ORDER BY m.device_id, m.timestamp DESC;

-- ─── View: Hourly average power per device ────────────────────────────────────
CREATE OR REPLACE VIEW v_hourly_power AS
SELECT
    device_id,
    date_trunc('hour', timestamp) AS hour,
    AVG(power_total_w)           AS avg_power_w,
    MAX(power_total_w)           AS max_power_w,
    MIN(power_total_w)           AS min_power_w,
    AVG(power_factor_total)      AS avg_pf,
    AVG(frequency_hz)            AS avg_freq_hz,
    COUNT(*)                     AS sample_count
FROM mmxu_measurements
GROUP BY device_id, date_trunc('hour', timestamp)
ORDER BY hour DESC;

-- ─── View: Voltage unbalance summary ─────────────────────────────────────────
CREATE OR REPLACE VIEW v_voltage_unbalance AS
SELECT DISTINCT ON (device_id)
    d.ied_name,
    m.timestamp,
    m.voltage_unbalance_pct,
    m.current_unbalance_pct,
    CASE
        WHEN m.voltage_unbalance_pct > 2.0 THEN 'WARNING'
        WHEN m.voltage_unbalance_pct > 1.0 THEN 'CAUTION'
        ELSE 'NORMAL'
    END AS status
FROM msqi_measurements m
JOIN pqm_devices d ON d.device_id = m.device_id
ORDER BY m.device_id, m.timestamp DESC;

-- ─── View: THD violations (เกิน 5% ตาม IEEE 519) ──────────────────────────────
CREATE OR REPLACE VIEW v_thd_violations AS
SELECT
    d.ied_name,
    m.timestamp,
    m.phase,
    m.voltage_thd_pct,
    m.current_thd_pct,
    CASE WHEN m.voltage_thd_pct > 5.0 THEN TRUE ELSE FALSE END AS voltage_thd_exceed,
    CASE WHEN m.current_thd_pct  > 5.0 THEN TRUE ELSE FALSE END AS current_thd_exceed
FROM mhan_measurements m
JOIN pqm_devices d ON d.device_id = m.device_id
WHERE m.voltage_thd_pct > 5.0 OR m.current_thd_pct > 5.0
ORDER BY m.timestamp DESC;

-- ─── Useful Queries ──────────────────────────────────────────────────────────

-- จำนวนข้อมูลในแต่ละตาราง
-- SELECT 'mmxu' AS t, COUNT(*) FROM mmxu_measurements
-- UNION ALL SELECT 'msqi', COUNT(*) FROM msqi_measurements
-- UNION ALL SELECT 'mhan', COUNT(*) FROM mhan_measurements
-- UNION ALL SELECT 'energy', COUNT(*) FROM energy_measurements;

-- ค่า THD เฉลี่ยรายวัน
-- SELECT device_id, DATE(timestamp) AS day, phase,
--        AVG(voltage_thd_pct) AS avg_vthd, AVG(current_thd_pct) AS avg_ithd
-- FROM mhan_measurements
-- GROUP BY device_id, day, phase ORDER BY day DESC;

-- พลังงานสะสม 24 ชั่วโมงล่าสุด
-- SELECT device_id,
--        MAX(active_energy_import_kwh) - MIN(active_energy_import_kwh) AS kwh_consumed
-- FROM energy_measurements
-- WHERE timestamp >= NOW() - INTERVAL '24 hours'
-- GROUP BY device_id;
