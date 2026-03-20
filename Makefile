GO ?= go
PYTHON ?= python3

.PHONY: run-go run-python build-vector run-scorer quickstart quickstart-down local-quickstart local-stop

run-go:
	$(GO) run ./cmd

run-python:
	cd planner && $(PYTHON) task_decomposer.py

build-vector:
	cd vector && cmake -S . -B build && cmake --build build -j

run-scorer:
	cd examples/http_model_scorer && $(PYTHON) app.py

quickstart:
	docker compose -f docker-compose.quickstart.yml up --build

quickstart-down:
	docker compose -f docker-compose.quickstart.yml down -v

local-quickstart:
	./scripts/deploy_and_demo_local.sh

local-stop:
	./scripts/stop_local.sh
