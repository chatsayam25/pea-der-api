# ─────────────────────────────────────────────────────────────────────────────
#  DER API Makefile  —  IEC 61850 PQM Gateway
# ─────────────────────────────────────────────────────────────────────────────

IMAGE_NAME  = der-api
IMAGE_TAG   = latest
CONTAINER   = der-api
API_URL     = http://localhost:8080
API_KEY     = changeme-api-key
GO_SRC      = ./cmd/server

.PHONY: help build build-no-cache up down logs ps \
        run-api run-db stop clean \
        simulate health test-ingest \
        db-shell db-tables tidy lint

# ─── Default ──────────────────────────────────────────────────────────────────
help:
	@echo ""
	@echo "  DER API — IEC 61850 PQM Gateway"
	@echo "  ═══════════════════════════════════════"
	@echo ""
	@echo "  Docker Compose (แนะนำ)"
	@echo "  ──────────────────────"
	@echo "  make up            Start ทั้ง 2 containers (der-api + der-postgres)"
	@echo "  make down          Stop และลบ containers"
	@echo "  make logs          ดู logs realtime"
	@echo "  make ps            ดู status containers"
	@echo ""
	@echo "  Docker Image"
	@echo "  ────────────"
	@echo "  make build         Build Docker image"
	@echo "  make build-no-cache  Build ใหม่ทั้งหมด (ไม่ใช้ cache)"
	@echo ""
	@echo "  Development"
	@echo "  ───────────"
	@echo "  make tidy          go mod tidy"
	@echo "  make run-local     Run API บน host (ต้องมี DB แล้ว)"
	@echo ""
	@echo "  Testing"
	@echo "  ───────"
	@echo "  make health        ตรวจสอบ health endpoint"
	@echo "  make test-ingest   ส่ง MMXU test record"
	@echo "  make simulate      Run SCADA simulator (Python)"
	@echo ""
	@echo "  Database"
	@echo "  ────────"
	@echo "  make db-shell      เข้า psql shell"
	@echo "  make db-tables     แสดงตารางทั้งหมด"
	@echo "  make clean         ลบ volume + image"
	@echo ""

# ─── Docker Compose ───────────────────────────────────────────────────────────
up:
	@cp -n .env.example .env 2>/dev/null || true
	docker compose up -d --build
	@echo "✅ DER API started → $(API_URL)"

down:
	docker compose down

down-v:
	docker compose down -v
	@echo "🗑  Volumes removed"

logs:
	docker compose logs -f

logs-api:
	docker compose logs -f der-api

logs-db:
	docker compose logs -f der-postgres

ps:
	docker compose ps

restart:
	docker compose restart der-api

# ─── Build ────────────────────────────────────────────────────────────────────
build:
	docker build -t $(IMAGE_NAME):$(IMAGE_TAG) .
	@echo "✅ Image built: $(IMAGE_NAME):$(IMAGE_TAG)"

build-no-cache:
	docker build --no-cache -t $(IMAGE_NAME):$(IMAGE_TAG) .

# ─── Manual Docker Run (แยก container) ───────────────────────────────────────
network:
	docker network create der-net 2>/dev/null || true

run-db: network
	docker run -d \
	  --name der-postgres \
	  --network der-net \
	  -e POSTGRES_DB=der_db \
	  -e POSTGRES_USER=der_user \
	  -e POSTGRES_PASSWORD=der_password \
	  -e TZ=Asia/Bangkok \
	  -p 5432:5432 \
	  -v der_pgdata:/var/lib/postgresql/data \
	  --health-cmd="pg_isready -U der_user -d der_db" \
	  --health-interval=10s \
	  postgres:16-alpine
	@echo "✅ PostgreSQL started on port 5432"

run-api: build network
	docker run -d \
	  --name $(CONTAINER) \
	  --network der-net \
	  -e SERVER_PORT=8080 \
	  -e GIN_MODE=release \
	  -e DB_HOST=der-postgres \
	  -e DB_PORT=5432 \
	  -e DB_NAME=der_db \
	  -e DB_USER=der_user \
	  -e DB_PASSWORD=der_password \
	  -e DB_SSL_MODE=disable \
	  -e API_KEY=$(API_KEY) \
	  -e TZ=Asia/Bangkok \
	  -p 8080:8080 \
	  $(IMAGE_NAME):$(IMAGE_TAG)
	@echo "✅ DER API started → $(API_URL)"

stop:
	-docker stop $(CONTAINER) der-postgres
	-docker rm   $(CONTAINER) der-postgres

# ─── Development ─────────────────────────────────────────────────────────────
tidy:
	go mod tidy

run-local:
	GIN_MODE=debug \
	DB_HOST=localhost DB_USER=der_user DB_PASSWORD=der_password DB_NAME=der_db \
	API_KEY=$(API_KEY) \
	go run $(GO_SRC)

lint:
	@which golangci-lint > /dev/null || go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	golangci-lint run ./...

# ─── Testing ─────────────────────────────────────────────────────────────────
health:
	@curl -s $(API_URL)/health | python3 -m json.tool

test-ingest:
	@curl -s -X POST $(API_URL)/api/v1/scada/ingest \
	  -H "Content-Type: application/json" \
	  -H "X-API-Key: $(API_KEY)" \
	  -d '{ \
	    "ied_name": "PQM_TEST_01", \
	    "ld_name": "MEAS", \
	    "timestamp": "$(shell date -u +%Y-%m-%dT%H:%M:%SZ)", \
	    "data_class": "MMXU", \
	    "mmxu": { \
	      "quality": "good", \
	      "voltage_a_v": 220.5, "voltage_b_v": 219.8, "voltage_c_v": 221.2, \
	      "voltage_ab_v": 381.2, "voltage_bc_v": 380.9, "voltage_ca_v": 382.1, \
	      "current_a_a": 45.2, "current_b_a": 44.8, "current_c_a": 45.6, \
	      "current_n_a": 0.8, \
	      "power_total_w": 29903.6, "reactive_power_total_var": 4500.0, \
	      "apparent_power_total_va": 30239.8, "power_factor_total": 0.989, \
	      "frequency_hz": 50.02 \
	    } \
	  }' | python3 -m json.tool

test-devices:
	@curl -s $(API_URL)/api/v1/devices \
	  -H "X-API-Key: $(API_KEY)" | python3 -m json.tool

test-mmxu:
	@curl -s "$(API_URL)/api/v1/measurements/mmxu?limit=5" \
	  -H "X-API-Key: $(API_KEY)" | python3 -m json.tool

simulate:
	@python3 scripts/scada_simulator.py --host $(API_URL) --key $(API_KEY) --interval 3

# ─── Database ────────────────────────────────────────────────────────────────
db-shell:
	docker exec -it der-postgres psql -U der_user -d der_db

db-tables:
	docker exec -it der-postgres psql -U der_user -d der_db -c "\dt"

db-count:
	docker exec -it der-postgres psql -U der_user -d der_db -c "\
	  SELECT 'mmxu_measurements' AS table_name, COUNT(*) FROM mmxu_measurements \
	  UNION ALL \
	  SELECT 'msqi_measurements', COUNT(*) FROM msqi_measurements \
	  UNION ALL \
	  SELECT 'mhan_measurements', COUNT(*) FROM mhan_measurements \
	  UNION ALL \
	  SELECT 'energy_measurements', COUNT(*) FROM energy_measurements \
	  UNION ALL \
	  SELECT 'pqm_devices', COUNT(*) FROM pqm_devices;"

# ─── Cleanup ─────────────────────────────────────────────────────────────────
clean: down-v
	-docker rmi $(IMAGE_NAME):$(IMAGE_TAG)
	-docker volume rm der_pgdata 2>/dev/null || true
	@echo "🧹 Cleaned up"
