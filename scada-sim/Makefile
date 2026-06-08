# SCADA Simulator Makefile

API_URL ?= http://localhost:8080
API_KEY ?= changeme-api-key

.PHONY: help up down build logs health

help:
	@echo ""
	@echo "  SCADA-SIM — IEC 61850 PQM Test System"
	@echo "  ════════════════════════════════════════"
	@echo "  make up-all    Start full stack (postgres + der-api + scada-sim)"
	@echo "  make up        Start scada-sim only (der-api must be running)"
	@echo "  make down      Stop"
	@echo "  make build     Build image only"
	@echo "  make logs      Live logs"
	@echo "  make open      Open dashboard in browser"
	@echo ""

# ─── Full stack (all 3 containers) ───────────────────────────────────────────
up-all:
	docker compose up -d --build
	@echo "✅ Full stack started"
	@echo "   SCADA Dashboard → http://localhost:9090"
	@echo "   DER API         → http://localhost:8080"

down-all:
	docker compose down

# ─── Standalone (scada-sim only, connect to existing der-api) ─────────────────
up:
	docker compose -f docker-compose.standalone.yml up -d --build
	@echo "✅ SCADA-SIM started → http://localhost:9090"

down:
	docker compose -f docker-compose.standalone.yml down

build:
	docker build -t scada-sim:latest .

logs:
	docker compose logs -f scada-sim

logs-all:
	docker compose logs -f

open:
	@open http://localhost:9090 2>/dev/null || xdg-open http://localhost:9090

health:
	@curl -s $(API_URL)/health | python3 -m json.tool
