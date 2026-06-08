#!/usr/bin/env python3
"""
SCADA PQM Simulator
จำลองการส่งข้อมูลจาก Power Quality Meter ไปยัง DER API
ตามมาตรฐาน IEC 61850

Usage:
    python3 scada_simulator.py
    python3 scada_simulator.py --host http://localhost:8080 --key changeme-api-key --interval 5
"""

import argparse
import json
import math
import random
import time
from datetime import datetime, timezone, timedelta

try:
    import urllib.request
    import urllib.error
except ImportError:
    pass

# ─── Config ──────────────────────────────────────────────────────────────────

TZ_BANGKOK = timezone(timedelta(hours=7))

DEVICES = [
    {"ied_name": "PQM_SUBST_01", "ld_name": "MEAS", "nominal_v": 220.0, "nominal_i": 100.0},
    {"ied_name": "PQM_SUBST_02", "ld_name": "MEAS", "nominal_v": 380.0, "nominal_i": 50.0},
    {"ied_name": "PQM_FEEDER_01", "ld_name": "ELMO", "nominal_v": 220.0, "nominal_i": 200.0},
]

# ─── Data Generators ─────────────────────────────────────────────────────────

def jitter(base: float, pct: float = 0.02) -> float:
    """Add ±pct% random variation"""
    return base * (1 + random.uniform(-pct, pct))

def make_mmxu(device: dict, ts: datetime) -> dict:
    v = device["nominal_v"]
    i = device["nominal_i"]
    va = jitter(v); vb = jitter(v); vc = jitter(v)
    ia = jitter(i); ib = jitter(i); ic = jitter(i)
    pf = jitter(0.92, 0.05)
    pa = va * ia * pf
    pb = vb * ib * pf
    pc = vc * ic * pf
    freq = jitter(50.0, 0.005)

    return {
        "ied_name": device["ied_name"],
        "ld_name":  device["ld_name"],
        "timestamp": ts.isoformat(),
        "data_class": "MMXU",
        "mmxu": {
            "quality": "good",
            "voltage_a_v": round(va, 3),
            "voltage_b_v": round(vb, 3),
            "voltage_c_v": round(vc, 3),
            "voltage_ab_v": round(va * math.sqrt(3), 3),
            "voltage_bc_v": round(vb * math.sqrt(3), 3),
            "voltage_ca_v": round(vc * math.sqrt(3), 3),
            "current_a_a": round(ia, 3),
            "current_b_a": round(ib, 3),
            "current_c_a": round(ic, 3),
            "current_n_a": round(jitter(0.5, 0.5), 3),
            "power_a_w": round(pa, 2),
            "power_b_w": round(pb, 2),
            "power_c_w": round(pc, 2),
            "power_total_w": round(pa + pb + pc, 2),
            "reactive_power_a_var":     round(pa * 0.3, 2),
            "reactive_power_b_var":     round(pb * 0.3, 2),
            "reactive_power_c_var":     round(pc * 0.3, 2),
            "reactive_power_total_var": round((pa + pb + pc) * 0.3, 2),
            "apparent_power_a_va":      round(va * ia, 2),
            "apparent_power_b_va":      round(vb * ib, 2),
            "apparent_power_c_va":      round(vc * ic, 2),
            "apparent_power_total_va":  round((va*ia + vb*ib + vc*ic), 2),
            "power_factor_a": round(pf, 4),
            "power_factor_b": round(jitter(pf, 0.02), 4),
            "power_factor_c": round(jitter(pf, 0.02), 4),
            "power_factor_total": round(pf, 4),
            "frequency_hz": round(freq, 4),
        }
    }

def make_msqi(device: dict, ts: datetime) -> dict:
    v = device["nominal_v"]
    i = device["nominal_i"]
    return {
        "ied_name": device["ied_name"],
        "ld_name":  device["ld_name"],
        "timestamp": ts.isoformat(),
        "data_class": "MSQI",
        "msqi": {
            "quality": "good",
            "voltage_positive_seq_v": round(jitter(v, 0.01), 3),
            "voltage_negative_seq_v": round(jitter(v * 0.005, 0.5), 3),
            "voltage_zero_seq_v":     round(jitter(v * 0.003, 0.5), 3),
            "current_positive_seq_a": round(jitter(i, 0.01), 3),
            "current_negative_seq_a": round(jitter(i * 0.01, 0.5), 3),
            "current_zero_seq_a":     round(jitter(i * 0.005, 0.5), 3),
            "voltage_unbalance_pct":  round(random.uniform(0.1, 1.5), 3),
            "current_unbalance_pct":  round(random.uniform(0.5, 3.0), 3),
        }
    }

def make_mhan(device: dict, ts: datetime, phase: str) -> dict:
    return {
        "ied_name": device["ied_name"],
        "ld_name":  device["ld_name"],
        "timestamp": ts.isoformat(),
        "data_class": "MHAN",
        "mhan": {
            "quality": "good",
            "phase": phase,
            "voltage_thd_pct": round(random.uniform(1.0, 4.0), 2),
            "current_thd_pct": round(random.uniform(3.0, 12.0), 2),
            "voltage_h2_pct":  round(random.uniform(0.1, 0.5), 3),
            "voltage_h3_pct":  round(random.uniform(0.5, 2.0), 3),
            "voltage_h5_pct":  round(random.uniform(0.3, 1.5), 3),
            "voltage_h7_pct":  round(random.uniform(0.2, 1.0), 3),
            "voltage_h11_pct": round(random.uniform(0.1, 0.5), 3),
            "voltage_h13_pct": round(random.uniform(0.1, 0.4), 3),
            "current_h2_pct":  round(random.uniform(0.5, 2.0), 3),
            "current_h3_pct":  round(random.uniform(2.0, 6.0), 3),
            "current_h5_pct":  round(random.uniform(1.5, 5.0), 3),
            "current_h7_pct":  round(random.uniform(0.8, 3.0), 3),
            "current_h11_pct": round(random.uniform(0.3, 1.5), 3),
            "current_h13_pct": round(random.uniform(0.2, 1.0), 3),
        }
    }

def make_energy(device: dict, ts: datetime) -> dict:
    return {
        "ied_name": device["ied_name"],
        "ld_name":  device["ld_name"],
        "timestamp": ts.isoformat(),
        "data_class": "ENERGY",
        "energy": {
            "quality": "good",
            "active_energy_import_kwh":    round(random.uniform(1000, 5000), 3),
            "active_energy_export_kwh":    round(random.uniform(0, 200), 3),
            "reactive_energy_import_kvarh": round(random.uniform(300, 1500), 3),
            "reactive_energy_export_kvarh": round(random.uniform(0, 50), 3),
            "apparent_energy_kvah":        round(random.uniform(1100, 5500), 3),
            "interval_min": 15,
        }
    }

# ─── HTTP sender ─────────────────────────────────────────────────────────────

def post(host: str, api_key: str, path: str, payload: dict) -> dict:
    url  = f"{host}{path}"
    data = json.dumps(payload).encode("utf-8")
    req  = urllib.request.Request(
        url, data=data,
        headers={"Content-Type": "application/json", "X-API-Key": api_key},
        method="POST"
    )
    try:
        with urllib.request.urlopen(req, timeout=10) as resp:
            return {"status": resp.status, "body": json.loads(resp.read())}
    except urllib.error.HTTPError as e:
        return {"status": e.code, "error": e.read().decode()}
    except Exception as ex:
        return {"status": 0, "error": str(ex)}

# ─── Main loop ───────────────────────────────────────────────────────────────

def run(host: str, api_key: str, interval: int):
    print(f"🔌 DER SCADA Simulator started")
    print(f"   Target  : {host}")
    print(f"   Devices : {len(DEVICES)}")
    print(f"   Interval: {interval}s")
    print("─" * 60)

    tick = 0
    while True:
        ts = datetime.now(tz=TZ_BANGKOK)
        ts_str = ts.strftime("%H:%M:%S")

        for dev in DEVICES:
            name = f"{dev['ied_name']}/{dev['ld_name']}"

            # ── MMXU every tick ────────────────────────────────────────────
            r = post(host, api_key, "/api/v1/scada/ingest", make_mmxu(dev, ts))
            icon = "✅" if r["status"] in (200, 201) else "❌"
            print(f"[{ts_str}] {icon} MMXU  {name:<30} HTTP {r['status']}")

            # ── MSQI every 4 ticks ─────────────────────────────────────────
            if tick % 4 == 0:
                r = post(host, api_key, "/api/v1/scada/ingest", make_msqi(dev, ts))
                icon = "✅" if r["status"] in (200, 201) else "❌"
                print(f"[{ts_str}] {icon} MSQI  {name:<30} HTTP {r['status']}")

            # ── MHAN every 12 ticks (3 phases) ────────────────────────────
            if tick % 12 == 0:
                batch_records = [make_mhan(dev, ts, ph) for ph in ["A", "B", "C"]]
                r = post(host, api_key, "/api/v1/scada/ingest/batch", {"records": batch_records})
                icon = "✅" if r["status"] in (200, 201, 207) else "❌"
                print(f"[{ts_str}] {icon} MHAN  {name:<30} HTTP {r['status']} (3-phase batch)")

            # ── Energy every 60 ticks (15-min interval) ───────────────────
            if tick % 60 == 0:
                r = post(host, api_key, "/api/v1/scada/ingest", make_energy(dev, ts))
                icon = "✅" if r["status"] in (200, 201) else "❌"
                print(f"[{ts_str}] {icon} ENERGY {name:<30} HTTP {r['status']}")

        tick += 1
        print()
        time.sleep(interval)

# ─────────────────────────────────────────────────────────────────────────────

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="SCADA PQM Simulator for DER API")
    parser.add_argument("--host",     default="http://localhost:8080", help="DER API base URL")
    parser.add_argument("--key",      default="changeme-api-key",      help="X-API-Key")
    parser.add_argument("--interval", type=int, default=5,             help="Seconds between ticks")
    args = parser.parse_args()

    try:
        run(args.host, args.key, args.interval)
    except KeyboardInterrupt:
        print("\n🛑 Simulator stopped")
