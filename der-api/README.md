# DER API — IEC 61850 PQM Gateway

RESTful API เขียนด้วย **Go (Gin)** สำหรับรับข้อมูลจากระบบ **SCADA** ตามมาตรฐาน **IEC 61850**  
รองรับ Logical Node: **MMXU**, **MSQI**, **MHAN** และ **Energy**  
จัดเก็บข้อมูลใน **PostgreSQL** แยก container

```
┌─────────────┐    HTTP REST     ┌─────────────┐    SQL     ┌──────────────┐
│  SCADA /    │ ──────────────► │   der-api   │ ─────────► │ der-postgres │
│  PQM Device │                 │  (Go:8080)  │            │  (PG:5432)   │
└─────────────┘                 └─────────────┘            └──────────────┘
```

---

## IEC 61850 Data Classes ที่รองรับ

| Data Class | Logical Node | ข้อมูล |
|------------|-------------|--------|
| `MMXU`     | Measurement Unit | แรงดัน (Va,Vb,Vc,Vab,Vbc,Vca), กระแส (Ia,Ib,Ic,In), กำลังไฟฟ้า (W,VAR,VA), Power Factor, ความถี่ |
| `MSQI`     | Sequence & Imbalance | Positive/Negative/Zero Sequence, Voltage & Current Unbalance % |
| `MHAN`     | Harmonics Analyser | THD V/I, Harmonic H2–H13 แต่ละ phase |
| `ENERGY`   | Energy Meter | Active/Reactive/Apparent kWh, Import/Export |

---

## โครงสร้าง Project

```
der-api/
├── cmd/server/main.go          # Entry point
├── internal/
│   ├── config/config.go        # Environment config
│   ├── database/postgres.go    # DB connection + DDL migration
│   ├── models/pqm.go           # IEC 61850 data models & DTOs
│   ├── repository/pqm.go       # Database layer
│   ├── services/pqm.go         # Business logic
│   ├── handlers/pqm.go         # HTTP handlers (Gin)
│   └── middleware/auth.go      # API Key auth
├── Dockerfile                  # Multi-stage build (scratch final image)
├── docker-compose.yml          # der-api + der-postgres
├── .env.example                # Environment template
└── go.mod
```

---

## 🚀 Build & Run

### 1. เตรียม Environment

```bash
cp .env.example .env
# แก้ไข API_KEY และ DB_PASSWORD ใน .env
```

### 2. Build Docker Image

```bash
# Build image เดียว
docker build -t der-api:latest .

# Build พร้อม tag version
docker build -t der-api:1.0.0 -t der-api:latest .
```

### 3. Run ด้วย Docker Compose (แนะนำ)

```bash
# Start ทั้ง 2 containers (der-api + der-postgres)
docker compose up -d

# ดู logs
docker compose logs -f

# ดู logs เฉพาะ API
docker compose logs -f der-api

# หยุด
docker compose down

# หยุดพร้อมลบ volume (ล้าง database)
docker compose down -v
```

### 4. Run แบบแยก Container (Manual)

```bash
# Step 1: สร้าง network
docker network create der-net

# Step 2: Start PostgreSQL
docker run -d \
  --name der-postgres \
  --network der-net \
  -e POSTGRES_DB=der_db \
  -e POSTGRES_USER=der_user \
  -e POSTGRES_PASSWORD=der_password \
  -e TZ=Asia/Bangkok \
  -p 5432:5432 \
  -v der_pgdata:/var/lib/postgresql/data \
  postgres:16-alpine

# Step 3: Build API image
docker build -t der-api:latest .

# Step 4: Start API container
docker run -d \
  --name der-api \
  --network der-net \
  -e SERVER_PORT=8080 \
  -e GIN_MODE=release \
  -e DB_HOST=der-postgres \
  -e DB_PORT=5432 \
  -e DB_NAME=der_db \
  -e DB_USER=der_user \
  -e DB_PASSWORD=der_password \
  -e DB_SSL_MODE=disable \
  -e API_KEY=changeme-api-key \
  -e TZ=Asia/Bangkok \
  -p 8080:8080 \
  der-api:latest
```

### 5. ตรวจสอบ

```bash
# Health check
curl http://localhost:8080/health

# ดู containers ที่กำลัง run
docker ps

# ดู resource usage
docker stats der-api der-postgres
```

---

## API Endpoints

Base URL: `http://localhost:8080`  
Authentication: Header `X-API-Key: <your-api-key>`

### Health
```
GET /health
```

### SCADA Ingest (รับข้อมูลจาก SCADA)
```
POST /api/v1/scada/ingest
```

### Devices
```
GET /api/v1/devices
GET /api/v1/devices/:device_id
```

### Measurements
```
GET /api/v1/measurements/mmxu    # แรงดัน/กระแส/กำลัง/ความถี่
GET /api/v1/measurements/msqi    # Sequence & Imbalance
GET /api/v1/measurements/mhan    # Harmonics / THD
GET /api/v1/measurements/energy  # พลังงาน kWh
```

Query Parameters: `device_id`, `start_time` (RFC3339), `end_time`, `limit`, `offset`

---

## ตัวอย่าง API Calls

### ส่งข้อมูล MMXU จาก SCADA

```bash
curl -X POST http://localhost:8080/api/v1/scada/ingest \
  -H "Content-Type: application/json" \
  -H "X-API-Key: changeme-api-key" \
  -d '{
    "ied_name": "PQM_SUBST_01",
    "ld_name": "MEAS",
    "timestamp": "2025-04-24T10:00:00+07:00",
    "data_class": "MMXU",
    "mmxu": {
      "quality": "good",
      "voltage_a_v": 220.5,
      "voltage_b_v": 219.8,
      "voltage_c_v": 221.2,
      "voltage_ab_v": 381.2,
      "voltage_bc_v": 380.9,
      "voltage_ca_v": 382.1,
      "current_a_a": 45.2,
      "current_b_a": 44.8,
      "current_c_a": 45.6,
      "current_n_a": 0.8,
      "power_a_w": 9954.1,
      "power_b_w": 9862.0,
      "power_c_w": 10087.5,
      "power_total_w": 29903.6,
      "reactive_power_total_var": 4500.0,
      "apparent_power_total_va": 30239.8,
      "power_factor_total": 0.989,
      "frequency_hz": 50.02
    }
  }'
```

### ส่งข้อมูล Harmonics (MHAN)

```bash
curl -X POST http://localhost:8080/api/v1/scada/ingest \
  -H "Content-Type: application/json" \
  -H "X-API-Key: changeme-api-key" \
  -d '{
    "ied_name": "PQM_SUBST_01",
    "ld_name": "MEAS",
    "timestamp": "2025-04-24T10:00:00+07:00",
    "data_class": "MHAN",
    "mhan": {
      "quality": "good",
      "phase": "A",
      "voltage_thd_pct": 2.1,
      "current_thd_pct": 5.8,
      "voltage_h3_pct": 1.2,
      "voltage_h5_pct": 0.9,
      "current_h3_pct": 3.1,
      "current_h5_pct": 2.4
    }
  }'
```

### Query ข้อมูล MMXU

```bash
curl "http://localhost:8080/api/v1/measurements/mmxu?\
device_id=PQM_SUBST_01_MEAS&\
start_time=2025-04-24T00:00:00%2B07:00&\
end_time=2025-04-24T23:59:59%2B07:00&\
limit=50" \
  -H "X-API-Key: changeme-api-key"
```

### Query พลังงาน

```bash
curl "http://localhost:8080/api/v1/measurements/energy?device_id=PQM_SUBST_01_MEAS&limit=96" \
  -H "X-API-Key: changeme-api-key"
```

---

## Authentication

endpoint ทุกตัวใต้ `/api/v1/*` ต้องส่ง **2 header พร้อมกัน**:

```
Authorization: Bearer <token>
X-API-Key: <api-key>
```

| Header | ตรวจสอบปัจจุบัน | หมายเหตุ |
|--------|----------------|----------|
| `Authorization: Bearer <token>` | มีอยู่และไม่ว่าง (ไม่ verify signature) | middleware: `BearerTokenPresent()` |
| `X-API-Key` | ต้องตรงกับ env `API_KEY` | middleware: `APIKeyAuth()` |

### Keycloak Migration Guide

เมื่อต้องการ verify JWT กับ Keycloak แทน static API key ให้แก้ใน `internal/middleware/auth.go`:

**1. เพิ่ม ENV ใหม่** (ใน `.env` / ConfigMap / Vault):

```env
KEYCLOAK_URL=https://keycloak.example.com   # [VAULT] หรือ [CONFIGMAP]
KEYCLOAK_REALM=der                          # [CONFIGMAP]
KEYCLOAK_CLIENT_ID=der-api                  # [CONFIGMAP]
KEYCLOAK_CLIENT_SECRET=<secret>             # [VAULT]
```

**2. แทน `BearerTokenPresent()` ด้วย `BearerTokenKeycloak()`** ใน `cmd/server/main.go`:

```go
// เดิม
v1 := r.Group("/api/v1", middleware.BearerTokenPresent(), middleware.APIKeyAuth(cfg.Auth.APIKey))

// ใหม่ (Keycloak)
jwksURL := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/certs", cfg.Auth.KeycloakURL, cfg.Auth.KeycloakRealm)
v1 := r.Group("/api/v1", middleware.BearerTokenKeycloak(jwksURL))
// APIKeyAuth ตัดออกได้ถ้าใช้ Keycloak Client Scope แทน
```

**3. implement `BearerTokenKeycloak()`** — skeleton มีอยู่แล้วใน comment ของ `auth.go`:
- fetch JWKS จาก `{KEYCLOAK_URL}/realms/{REALM}/protocol/openid-connect/certs`
- verify signature + `exp` + `iss` ด้วย [`github.com/lestrrat-go/jwx/v2`](https://github.com/lestrrat-go/jwx)
- set claims ลง context: `c.Set("claims", token)` เพื่อให้ handler อ่านได้ downstream

> **หมายเหตุ:** library `jwx/v2` จัดการ JWKS cache และ key rotation ให้อัตโนมัติ ไม่ต้องเขียน cache เอง

---

## Database Access

```bash
# เข้า psql โดยตรง
docker exec -it der-postgres psql -U der_user -d der_db

# ตัวอย่าง query
\dt                                          -- ดูตาราง
SELECT COUNT(*) FROM mmxu_measurements;     -- นับแถว
SELECT * FROM pqm_devices;                  -- ดู devices
```

---

## Development (ไม่ใช้ Docker)

```bash
# ต้องมี PostgreSQL รันอยู่ก่อน
export DB_HOST=localhost DB_USER=der_user DB_PASSWORD=der_password DB_NAME=der_db
export API_KEY=dev-key GIN_MODE=debug

go mod tidy
go run ./cmd/server
```
