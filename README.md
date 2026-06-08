# DER API Gateway — IEC 61850

ระบบรับข้อมูลจากโรงไฟฟ้า DER (Distributed Energy Resources) ของผู้ประกอบกิจการไฟฟ้า  
พัฒนาตาม **TOR ข้อ 1.2.5** ของการไฟฟ้าส่วนภูมิภาค (กฟภ.) ตามมาตรฐาน **IEC 61850**

---

## ภาพรวมระบบ

```
┌──────────────────────┐  HTTP REST   ┌──────────────────┐  XADD   ┌─────────────┐
│  SCADA / PQM Device  │ ────────────►│    der-api       │ ───────► │  der-redis  │
│  (โรงไฟฟ้า DER)      │  202 Accepted│   (Go : 8080)    │         │  (Redis 7)  │
└──────────────────────┘              └──────────────────┘         └──────┬──────┘
                                                                           │ XREADGROUP
                                      ┌──────────────────┐                │ batch INSERT
                                      │   der-postgres   │ ◄──────────────┘
                                      │   (PG : 5432)    │
                                      └──────────────────┘

┌──────────────────────┐  simulate
│     scada-sim        │ ────────────► der-api  (ใช้ทดสอบแทน SCADA จริง)
│  (Go : 9090)         │
└──────────────────────┘
```

**Write path (async):** SCADA ส่งข้อมูล → der-api ตรวจ device cache → XADD Redis stream → ตอบ 202 ทันที  
**Worker:** อ่าน batch จาก stream → multi-row INSERT → XACK (ทำงานใน background goroutine)

---

## โครงสร้าง Repository

```
der/
├── der-api/      # REST API หลัก
├── scada-sim/    # SCADA Simulator สำหรับทดสอบ
└── CLAUDE.md     # บันทึกสถาปัตยกรรมสำหรับ AI assistant
```

---

## der-api

### Tech Stack

| ส่วน | เทคโนโลยี |
|------|-----------|
| Language | Go 1.24 |
| HTTP Framework | Gin |
| Database | PostgreSQL 16 |
| Write Buffer | Redis 7 (Streams) |
| ORM/Query | sqlx |
| Logging | zerolog |
| Container | Docker (multi-stage, scratch final image) |

### IEC 61850 Logical Nodes ที่รองรับ

#### Measurements — `POST /api/v1/scada/ingest`

| LN | ชื่อ | ข้อมูลที่รับ |
|----|------|-------------|
| `MMXU` | Measurement Unit | แรงดัน V (3Ph + LL), กระแส A (3Ph + N), P/Q/S (3Ph + total), PF, Hz |
| `MSQI` | Sequence & Imbalance | Positive/Negative/Zero Sequence V&I, Unbalance % |
| `MHAN` | Harmonics Analyser | THD V/I, Harmonic H2–H13 (3 phase) |
| `ENERGY` | Energy Meter | kWh/kVARh/kVAh import/export, interval 15/60 min |
| `MMET` | Meteorological | อุณหภูมิอากาศ, Irradiance W/m², ความเร็วลม, ความชื้น, อุณหภูมิโมดูล |

#### Events — `POST /api/v1/scada/events`

| LN | ชื่อ | ข้อมูลที่รับ |
|----|------|-------------|
| `XCBR` | Circuit Breaker | ตำแหน่ง CB (open/closed), trip time ms, op count |
| `DPST` | DER Plant Status | สถานะ plant, grid connection, AvlMW/ActMW/CrtlMW |

#### Protection Config — `PUT /api/v1/devices/:id/protection`

| LN | ชื่อ | ข้อมูลที่รับ |
|----|------|-------------|
| `PTOC` | Overcurrent Protection | Pickup current, TMS, curve type, directional mode |

### API Endpoints

```
# System
GET  /health

# SCADA Ingest — Measurements (MMXU/MSQI/MHAN/ENERGY/MMET)
POST /api/v1/scada/ingest                   → 202 Accepted (queued)
POST /api/v1/scada/ingest/batch             → 202 Accepted (สูงสุด 500 records)

# SCADA Ingest — Events (XCBR/DPST)
POST /api/v1/scada/events                   → 202 Accepted (queued)
POST /api/v1/scada/events/batch             → 202 Accepted

# Device Registry
GET  /api/v1/devices
GET  /api/v1/devices/:device_id
GET  /api/v1/devices/:device_id/latest/mmxu
GET  /api/v1/devices/:device_id/latest/msqi
GET  /api/v1/devices/:device_id/latest/mhan
GET  /api/v1/devices/:device_id/latest/energy
GET  /api/v1/devices/:device_id/latest/mmet
GET  /api/v1/devices/:device_id/latest/dpst

# Protection Settings
GET  /api/v1/devices/:device_id/protection
PUT  /api/v1/devices/:device_id/protection

# Measurement Queries (รองรับ ?device_id=&start_time=&end_time=&limit=&offset=)
GET  /api/v1/measurements/mmxu
GET  /api/v1/measurements/msqi
GET  /api/v1/measurements/mhan
GET  /api/v1/measurements/energy
GET  /api/v1/measurements/mmet

# Event Queries
GET  /api/v1/events/xcbr
GET  /api/v1/events/dpst
```

> **หมายเหตุ:** เมื่อ Redis พร้อมใช้งาน ingest endpoints ตอบ **202 Accepted** (queued)  
> หาก Redis ไม่ได้ตั้งค่าหรือ unavailable จะตอบ **201 Created** (synchronous fallback)

**Authentication:** ทุก request ต้องส่ง 2 headers พร้อมกัน

| Header | ตัวอย่าง | หมายเหตุ |
|--------|---------|----------|
| `Authorization` | `Bearer <token>` | ตรวจสอบว่ามี token |
| `X-API-Key` | `changeme-api-key` | ตรวจสอบ API key ให้ตรงกับที่ตั้งค่าไว้ |

### การระบุโรงไฟฟ้า

ทุก ingest request ต้องระบุ:

| Field | Type | คำอธิบาย |
|-------|------|----------|
| `project_id` | string (required) | รหัสโครงการ DER เช่น `PEA-DER-2024-001` |
| `contract_id` | string (optional) | เลขสัญญา VSPP เช่น `VSPP-2024-001` |

ระบบ upsert ข้อมูลนี้ลง `pqm_devices` เฉพาะครั้งแรกที่พบ device (cache TTL 24h)  
หลังจากนั้นใช้ Redis cache ตรวจสอบแทน ไม่มี DB round-trip บน hot path

### ตัวอย่าง Request

```bash
# ส่งข้อมูลคุณภาพไฟฟ้า (MMXU)
curl -X POST http://localhost:8080/api/v1/scada/ingest \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -H "X-API-Key: changeme-api-key" \
  -d '{
    "ied_name": "PQM_SOLAR_01",
    "ld_name": "PVMS",
    "project_id": "PEA-DER-2024-003",
    "contract_id": "VSPP-2024-003",
    "timestamp": "2026-05-27T13:00:00+07:00",
    "data_class": "MMXU",
    "mmxu": {
      "quality": "good",
      "voltage_a_v": 220.5,
      "current_a_a": 45.2,
      "power_total_w": 29903.6,
      "power_factor_total": 0.989,
      "frequency_hz": 50.02
    }
  }'

# ส่งสภาพอากาศ (MMET) สำหรับ Solar
curl -X POST http://localhost:8080/api/v1/scada/ingest \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -H "X-API-Key: changeme-api-key" \
  -d '{
    "ied_name": "PQM_SOLAR_01",
    "ld_name": "PVMS",
    "project_id": "PEA-DER-2024-003",
    "timestamp": "2026-05-27T13:00:00+07:00",
    "data_class": "MMET",
    "mmet": {
      "quality": "good",
      "tmp_air_degc": 34.2,
      "ins_nrg_wm2": 921.5,
      "wnd_spd_ms": 2.3,
      "hum_rel_pct": 62.0,
      "tmp_mod_degc": 51.8
    }
  }'

# ส่งสถานะ Circuit Breaker trip (XCBR)
curl -X POST http://localhost:8080/api/v1/scada/events \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -H "X-API-Key: changeme-api-key" \
  -d '{
    "ied_name": "PQM_SOLAR_01",
    "ld_name": "PROT",
    "project_id": "PEA-DER-2024-003",
    "timestamp": "2026-05-27T14:32:17+07:00",
    "data_class": "XCBR",
    "xcbr": {
      "quality": "good",
      "cb_id": "CB_SOLAR01_MAIN",
      "pos": "open",
      "op_cnt": 143,
      "tm_exc_ms": 85,
      "loc_rem": "remote"
    }
  }'

# ตั้งค่า Protection (PTOC)
curl -X PUT http://localhost:8080/api/v1/devices/PQM_SOLAR_01_PVMS/protection \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -H "X-API-Key: changeme-api-key" \
  -d '{
    "ptoc": {
      "relay_id": "PTOC_SOLAR01_OC1",
      "str_val_a": 120.0,
      "tm_mult": 0.3,
      "crv_typ_set": "IEC_NI",
      "dir_mod": "non-directional"
    }
  }'
```

### รัน der-api

```bash
cd der-api
cp .env.example .env
# แก้ไข API_KEY, DB_PASSWORD และ REDIS_HOST ใน .env

docker compose up -d

# ตรวจสอบ
curl http://localhost:8080/health
```

---

## Redis Write Buffer

der-api ใช้ Redis Streams เป็น write buffer เพื่อรองรับ 4,000+ โรงไฟฟ้าพร้อมกัน

### สถาปัตยกรรม

```
HTTP Request
    │
    ▼
EnsureDevice()
    ├─ Redis HGET der:{prefix}:device:{id}  ← cache hit → skip DB (99% of requests)
    └─ cache miss → UpsertDevice to DB → cache SET TTL 24h
    │
    ▼
Redis XADD der:{prefix}:stream:{data_class}   (MAXLEN ~ 200,000)
    │
    ▼
Return 202 Accepted  ← ~1ms total latency
    │
    ▼  (background)
Worker goroutine (1 per stream × 7 streams)
    ├─ XREADGROUP batch 500 msgs
    ├─ multi-row INSERT to PostgreSQL
    └─ XACK
```

### Redis Streams ที่ใช้

| Stream | Data Class | ประเภท |
|--------|-----------|--------|
| `{prefix}:stream:mmxu` | MMXU | Measurements |
| `{prefix}:stream:msqi` | MSQI | Measurements |
| `{prefix}:stream:mhan` | MHAN | Measurements |
| `{prefix}:stream:energy` | ENERGY | Measurements |
| `{prefix}:stream:mmet` | MMET | Measurements |
| `{prefix}:stream:xcbr` | XCBR | Events |
| `{prefix}:stream:dpst` | DPST | Events |

### ประสิทธิภาพที่ได้

| Metric | ก่อน (sync) | หลัง (Redis) |
|--------|------------|--------------|
| Latency (hot path) | ~30ms | **<1ms** |
| DB writes/sec (4,000 plants) | ~7,200 (รวม UpsertDevice) | ~3,600 batch rows |
| UpsertDevice | ทุก request | เฉพาะ device ใหม่ (1 ครั้ง/24h) |
| PostgreSQL connections | 25 | 100 |

### Fallback

หาก `REDIS_HOST` ไม่ได้ตั้งค่า หรือ Redis เชื่อมต่อไม่ได้ขณะ startup  
ระบบจะทำงานแบบ **synchronous** (เหมือนเดิม) และตอบ 201 Created

---

## scada-sim

SCADA Simulator จำลองโรงไฟฟ้า DER ส่งข้อมูล IEC 61850 ไปยัง der-api แบบ real-time  
มี Web Dashboard แสดงสถานะ live พร้อม fault injection และหน้าจัดการโรงไฟฟ้า

### Web UI

| URL | หน้า |
|-----|------|
| `http://localhost:9090` | Dashboard — real-time measurements + event log |
| `http://localhost:9090/manage` | จัดการโรงไฟฟ้า — เพิ่ม/แก้ไข/ลบ device |

### Virtual Devices (default)

| IED Name | ประเภท | Project | Contract |
|----------|--------|---------|----------|
| PQM_SUBST_01 | Substation | PEA-DER-2024-001 | VSPP-2024-001 |
| PQM_SUBST_02 | Substation | PEA-DER-2024-001 | VSPP-2024-001 |
| PQM_FEEDER_01 | Factory Feeder | PEA-DER-2024-002 | — |
| PQM_FEEDER_02 | HVAC Feeder | PEA-DER-2024-002 | — |
| PQM_SOLAR_01 | Solar PV 100kWp | PEA-DER-2024-003 | VSPP-2024-003 |

สามารถเพิ่มอุปกรณ์เพิ่มเติมได้ที่หน้า `/manage` โดยไม่ต้อง restart

### Publish Rate (default)

| LN | ทุก | Interval | หมายเหตุ |
|----|-----|----------|----------|
| MMXU | 1 tick | 3 วินาที | ทุก device |
| MSQI | 5 ticks | 15 วินาที | ทุก device |
| MHAN | 10 ticks | 30 วินาที | batch 3 phases |
| ENERGY | 60 ticks | 3 นาที | ทุก device |
| MMET | 1 tick | 3 วินาที | Solar PV เท่านั้น |
| DPST | 1 tick | 3 วินาที | ทุก device |
| XCBR | change-of-state | — | เมื่อ CB เปิด/ปิด |

### รัน Full Stack (แนะนำ)

```bash
cd scada-sim
docker compose up -d

# ตรวจสอบ
curl http://localhost:8080/health
# เปิด http://localhost:9090 ดู dashboard
```

compose นี้รวม: **der-redis + der-postgres + der-api + scada-sim** ใน stack เดียว

### หน้าจัดการโรงไฟฟ้า (`/manage`)

เข้าถึงได้ที่ **http://localhost:9090/manage** หรือกดปุ่ม "⚙ จัดการโรงไฟฟ้า" ใน Dashboard

**ฟีเจอร์:**
- ดูรายการ device ทั้งหมดพร้อม config ปัจจุบัน
- แก้ไข `project_id`, `contract_id`, Bearer token และ API endpoint ต่อ device แบบ inline
- เพิ่ม device ใหม่ (กำหนด type, พารามิเตอร์ไฟฟ้า, และ API connection ต่างหากต่อ device)
- ลบ device ออกจาก simulation ทันที

**Per-device API Connection:**  
แต่ละ device สามารถส่งข้อมูลไปยัง DER API คนละ URL ได้ (ค่าว่าง = ใช้ global default จาก `.env`)

| Field | คำอธิบาย |
|-------|----------|
| `api_endpoint` | URL ของ DER API เช่น `http://192.168.1.10:8080` |
| `api_key` | X-API-Key |
| `bearer_token` | Bearer token สำหรับ Authorization header |

**REST API สำหรับ automation:**

```bash
# ดู config ทุก device
GET http://localhost:9090/api/plant-config

# เพิ่ม device ใหม่
curl -X POST http://localhost:9090/api/devices \
  -H "Content-Type: application/json" \
  -d '{
    "ied_name": "PQM_SOLAR_02",
    "ld_name": "PVMS",
    "description": "Solar PV Farm 200kWp",
    "location": "Field B",
    "type": "solar_pv",
    "nominal_voltage": 220.0,
    "nominal_current": 160.0,
    "project_id": "PEA-DER-2024-004",
    "contract_id": "VSPP-2024-004",
    "bearer_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }'

# แก้ไข project_id / token
curl -X PUT http://localhost:9090/api/plant-config/PQM_SOLAR_02 \
  -H "Content-Type: application/json" \
  -d '{"project_id": "PEA-DER-2024-004", "contract_id": "VSPP-2024-004", "bearer_token": "eyJ..."}'

# ลบ device
curl -X DELETE http://localhost:9090/api/devices/PQM_SOLAR_02
```

### Fault Injection

```bash
# inject voltage sag
curl -X POST http://localhost:9090/api/fault \
  -H "Content-Type: application/json" \
  -d '{"ied_name": "PQM_SOLAR_01", "fault_type": "sag"}'

# inject PF drop
curl -X POST http://localhost:9090/api/fault \
  -d '{"ied_name": "PQM_SOLAR_01", "fault_type": "pf_drop"}'

# ยกเลิก fault
curl -X POST http://localhost:9090/api/fault \
  -d '{"ied_name": "PQM_SOLAR_01", "fault_type": "none"}'
```

เมื่อ inject fault ระบบจะส่ง XCBR `pos: "open"`, DPST `plnt_mod: "fault"` และ MMXU `quality: "questionable"` อัตโนมัติ

---

## Database

```bash
# เข้า psql
docker exec -it der-postgres psql -U der_user -d der_db

# ดูตาราง
\dt

# ดู devices ที่ส่งข้อมูลมา
SELECT device_id, project_id, contract_id, updated_at FROM pqm_devices;

# ตรวจสอบจำนวน record ในแต่ละตาราง
SELECT
  (SELECT COUNT(*) FROM mmxu_measurements) AS mmxu,
  (SELECT COUNT(*) FROM dpst_events)        AS dpst,
  (SELECT COUNT(*) FROM mmet_measurements)  AS mmet,
  (SELECT COUNT(*) FROM xcbr_events)        AS xcbr;
```

---

## Environment Variables

### der-api

| Variable | Default | คำอธิบาย |
|----------|---------|----------|
| `SERVER_PORT` | `8080` | API port |
| `GIN_MODE` | `release` | `debug` หรือ `release` |
| `DB_HOST` | `der-postgres` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_NAME` | `der_db` | Database name |
| `DB_USER` | `der_user` | Database user |
| `DB_PASSWORD` | — | **ต้องตั้งค่า** |
| `API_KEY` | — | **ต้องตั้งค่า** |
| `REDIS_HOST` | `""` | Redis host (ว่าง = ปิด Redis, ใช้ sync mode) |
| `REDIS_PORT` | `6379` | Redis port |
| `REDIS_USER` | `""` | Redis username (ACL) |
| `REDIS_PASSWORD` | `""` | Redis password |
| `REDIS_DB` | `0` | Redis logical DB (0–15) |
| `REDIS_PREFIX` | `der` | Namespace prefix สำหรับ key/stream ทุกตัว |

### scada-sim

| Variable | Default | คำอธิบาย |
|----------|---------|----------|
| `DER_API_URL` | `http://der-api:8080` | URL ของ der-api |
| `DER_API_KEY` | `changeme-api-key` | ต้องตรงกับ der-api `API_KEY` |
| `DER_API_TOKEN` | `sim-token` | Bearer token สำหรับ Authorization header |
| `TICK_MS` | `3000` | interval ต่อ tick (ms) |
| `MSQI_EVERY` | `5` | ส่ง MSQI ทุก N ticks |
| `MHAN_EVERY` | `10` | ส่ง MHAN ทุก N ticks |
| `ENERGY_EVERY` | `60` | ส่ง ENERGY ทุก N ticks |
| `SERVER_PORT` | `9090` | Dashboard port |
