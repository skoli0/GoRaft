PACKAGE_NAME := ysf/raftsample
IMAGE_NAME := ysf/raftsample
DASHBOARD_IMAGE := ysf/raftsample-dashboard

DASHBOARD_PID := .dashboard.pid
DASHBOARD_LOG := artifacts/dashboard.log
DASHBOARD_PORT ?= 3000
DASHBOARD_NODES ?= node1:http://localhost:2221,node2:http://localhost:2222,node3:http://localhost:2223,node4:http://localhost:2224,node5:http://localhost:2225
export DASHBOARD_PORT

.PHONY: help build install image dashboard-image images up provision down reset-cluster clean join-cluster info \
	dashboard dashboard-stop dashboard-status ensure-dashboard start-container-dashboard release-dashboard-port

.DEFAULT_GOAL := help

CONTAINER_RUNTIME ?= $(shell command -v podman >/dev/null 2>&1 && echo podman || echo docker)
COMPOSE := $(CONTAINER_RUNTIME)-compose

# Podman tags images under localhost/; tag both forms so compose can resolve them.
ifeq ($(CONTAINER_RUNTIME),podman)
IMAGE_TAGS := -t $(IMAGE_NAME) -t localhost/$(IMAGE_NAME)
DASHBOARD_TAGS := -t $(DASHBOARD_IMAGE) -t localhost/$(DASHBOARD_IMAGE)
else
IMAGE_TAGS := -t $(IMAGE_NAME)
DASHBOARD_TAGS := -t $(DASHBOARD_IMAGE)
endif

help:
	@echo "GoRaft — Raft consensus sample ($(CONTAINER_RUNTIME))"
	@echo ""
	@echo "Quick start:"
	@echo "  make dashboard      Start local dashboard (detached) — http://localhost:$(DASHBOARD_PORT)"
	@echo "  make provision      Build images, ensure dashboard, start raft nodes"
	@echo "  make join-cluster   Join node2–node5 to node1"
	@echo ""
	@echo "Dashboard:"
	@echo "  make dashboard                 Start local dashboard in background (idempotent)"
	@echo "  make dashboard-stop            Stop local dashboard"
	@echo "  make dashboard-status          Check if dashboard is running"
	@echo "  make start-container-dashboard Start container dashboard only"
	@echo "  make release-dashboard-port    Force-free port $(DASHBOARD_PORT)"
	@echo ""
	@echo "Cluster:"
	@echo "  make provision      Build images, ensure dashboard, start nodes (detached)"
	@echo "  make up             Same as provision but nodes run in foreground"
	@echo "  make join-cluster   Join followers to node1"
	@echo "  make down           Stop compose services"
	@echo "  make reset-cluster  Stop containers and wipe raft data"
	@echo "  make clean          Full cleanup (containers, data, artifacts, images)"
	@echo "  make info           List running raft containers"
	@echo ""
	@echo "Build:"
	@echo "  make build            Compile binaries into artifacts/"
	@echo "  make image            Build raft node container image"
	@echo "  make dashboard-image  Build dashboard container image"
	@echo "  make images           Build both container images"
	@echo "  make install          go mod tidy"
	@echo ""
	@echo "Options:"
	@echo "  CONTAINER_RUNTIME=docker|podman   (default: $(CONTAINER_RUNTIME))"
	@echo "  DASHBOARD_PORT=$(DASHBOARD_PORT)"
	@echo "  DASHBOARD_NODES=$(DASHBOARD_NODES)"

# compress golang binary size: https://blog.filippo.io/shrink-your-go-binaries-with-this-one-weird-trick/
build: install
	ls -al
	rm -rf artifacts
	GO111MODULE=on CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -mod=mod -a -installsuffix cgo -o artifacts/raftsample $(PACKAGE_NAME)/cmd/api
	GO111MODULE=on CGO_ENABLED=0 GOOS=darwin go build -ldflags="-s -w" -mod=mod -a -installsuffix cgo -o artifacts/raftsample.osx $(PACKAGE_NAME)/cmd/api
	GO111MODULE=on CGO_ENABLED=0 GOOS=windows go build -ldflags="-s -w" -mod=mod -a -installsuffix cgo -o artifacts/raftsample.exe $(PACKAGE_NAME)/cmd/api
	GO111MODULE=on CGO_ENABLED=0 go build -ldflags="-s -w" -mod=mod -o artifacts/dashboard $(PACKAGE_NAME)/cmd/dashboard

install:
	go mod tidy

image:
	@echo "Building container image ($(CONTAINER_RUNTIME))"
	$(CONTAINER_RUNTIME) build $(IMAGE_TAGS) .

dashboard-image:
	@echo "Building dashboard image ($(CONTAINER_RUNTIME))"
	$(CONTAINER_RUNTIME) build $(DASHBOARD_TAGS) -f Dockerfile.dashboard .

images: image dashboard-image

NODE_SERVICES := node_1 node_2 node_3 node_4 node_5

# Start container dashboard only when nothing is listening on port 3000.
ensure-dashboard:
	@if bash scripts/dashboard-running.sh; then \
		echo "Dashboard already running — http://localhost:$(DASHBOARD_PORT) (skipping)"; \
	else \
		$(MAKE) start-container-dashboard; \
	fi

start-container-dashboard:
	@echo "Starting container dashboard — http://localhost:$(DASHBOARD_PORT)"
	@$(COMPOSE) up -d --no-build dashboard

# Stop anything on port 3000 (local or container). Use before a forced restart.
release-dashboard-port: dashboard-stop
	@echo "Ensuring port $(DASHBOARD_PORT) is free"
	-@$(COMPOSE) stop dashboard 2>/dev/null
	-@$(COMPOSE) rm -f dashboard 2>/dev/null
	@if command -v lsof >/dev/null 2>&1; then \
		pids=$$(lsof -tiTCP:$(DASHBOARD_PORT) -sTCP:LISTEN 2>/dev/null); \
		if [ -n "$$pids" ]; then \
			for pid in $$pids; do \
				cmd=$$(ps -p $$pid -o command= 2>/dev/null || echo "unknown"); \
				echo "Stopping process on port $(DASHBOARD_PORT) (pid $$pid): $$cmd"; \
				kill $$pid 2>/dev/null || true; \
			done; \
			sleep 1; \
		fi; \
	fi

up: images ensure-dashboard
	@echo "Starting raft nodes in foreground"
	$(COMPOSE) up --no-build $(NODE_SERVICES)

provision: images ensure-dashboard
	@echo "Starting raft nodes"
	$(COMPOSE) up -d --no-build $(NODE_SERVICES)
	@echo "Dashboard: http://localhost:$(DASHBOARD_PORT)"
	@echo "Next: make join-cluster   (watch roles change on the dashboard)"

down:
	@echo "Stopping cluster ($(CONTAINER_RUNTIME) compose)"
	$(COMPOSE) down

reset-cluster: down
	@echo "Removing persisted raft data"
	rm -rf node_1_data node_2_data node_3_data node_4_data node_5_data

clean: down dashboard-stop
	@echo "Cleaning build artifacts, raft data, and container images"
	rm -rf artifacts node_1_data node_2_data node_3_data node_4_data node_5_data
	rm -f $(DASHBOARD_PID)
	-$(CONTAINER_RUNTIME) rmi $(IMAGE_NAME) localhost/$(IMAGE_NAME) $(DASHBOARD_IMAGE) localhost/$(DASHBOARD_IMAGE) 2>/dev/null

join-cluster:
	bash scripts/join-cluster.sh

info:
	@echo "Container runtime: $(CONTAINER_RUNTIME)"
	$(CONTAINER_RUNTIME) ps --filter ancestor=$(IMAGE_NAME)
	@echo "Bridge gateway IP (use for raft_address when joining nodes):"
	@$(CONTAINER_RUNTIME) network inspect bridge --format '{{(index .IPAM.Config 0).Gateway}}' 2>/dev/null || \
		$(CONTAINER_RUNTIME) network inspect bridge | grep -m1 '"Gateway"' | awk -F'"' '{print $$4}'

# Run the dashboard locally (detached) — use before make provision to monitor cluster formation.
dashboard:
	@set -e; \
	if bash scripts/dashboard-running.sh; then \
		echo "Dashboard already running — http://localhost:$(DASHBOARD_PORT)"; \
	else \
		mkdir -p artifacts; \
		GO111MODULE=on go build -mod=mod -o artifacts/dashboard $(PACKAGE_NAME)/cmd/dashboard; \
		DASHBOARD_NODES="$(DASHBOARD_NODES)" nohup ./artifacts/dashboard > $(DASHBOARD_LOG) 2>&1 & \
		echo $$! > $(DASHBOARD_PID); \
		for i in 1 2 3 4 5; do \
			if bash scripts/dashboard-running.sh; then \
				echo "Dashboard started in background (pid $$(cat $(DASHBOARD_PID)))"; \
				echo "  URL:  http://localhost:$(DASHBOARD_PORT)"; \
				echo "  Log:  $(DASHBOARD_LOG)"; \
				echo "  Stop: make dashboard-stop"; \
				exit 0; \
			fi; \
			sleep 1; \
		done; \
		echo "Error: dashboard failed to start (see $(DASHBOARD_LOG))"; \
		rm -f $(DASHBOARD_PID); \
		exit 1; \
	fi

dashboard-stop:
	@if [ -f $(DASHBOARD_PID) ]; then \
		if kill $$(cat $(DASHBOARD_PID)) 2>/dev/null; then \
			echo "Local dashboard stopped (pid $$(cat $(DASHBOARD_PID)))"; \
		else \
			echo "Local dashboard not running"; \
		fi; \
		rm -f $(DASHBOARD_PID); \
	else \
		echo "Local dashboard not running"; \
	fi

dashboard-status:
	@if bash scripts/dashboard-running.sh; then \
		echo "Dashboard: running at http://localhost:$(DASHBOARD_PORT)"; \
		if [ -f $(DASHBOARD_PID) ] && kill -0 $$(cat $(DASHBOARD_PID)) 2>/dev/null; then \
			echo "  Mode: local (pid $$(cat $(DASHBOARD_PID)))"; \
		else \
			echo "  Mode: container (or external)"; \
		fi; \
	else \
		echo "Dashboard: not running"; \
		exit 1; \
	fi
