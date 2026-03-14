.PHONY: all bootstrap build run run-root up up-root up-bg down unblock-hosts clean test web-install web-dev web-build dmg

APP_NAME=deepflow
DAEMON_NAME=deepflowd
BUILD_DIR=bin
WEB_DIR=web
RUN_DIR=.run

all: build

bootstrap: web-install build web-build

web-install:
	@if [ -d "$(WEB_DIR)/node_modules" ]; then \
		echo "Web dependencies already installed."; \
	else \
		echo "Installing web dependencies..."; \
		cd $(WEB_DIR) && npm install; \
	fi

build:
	@echo "Building..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(DAEMON_NAME) ./cmd/deepflowd
	go build -o $(BUILD_DIR)/$(APP_NAME) ./cmd/deepflow

run: up

run-root: up-root

up: bootstrap
	@echo "Starting DeepFlow (local mode, no sudo)..."
	@echo "Web UI: http://localhost:9876"
	./$(BUILD_DIR)/$(DAEMON_NAME)

up-root: bootstrap
	@echo "Starting DeepFlow (root mode)..."
	@echo "Web UI: http://localhost:9876"
	sudo ./$(BUILD_DIR)/$(DAEMON_NAME)

up-bg: bootstrap
	@mkdir -p $(RUN_DIR)
	@if [ -f "$(RUN_DIR)/deepflowd.pid" ] && kill -0 "$$(cat $(RUN_DIR)/deepflowd.pid)" 2>/dev/null; then \
		echo "DeepFlow is already running with PID $$(cat $(RUN_DIR)/deepflowd.pid)"; \
		exit 1; \
	fi
	@nohup ./$(BUILD_DIR)/$(DAEMON_NAME) > "$(RUN_DIR)/deepflowd.log" 2>&1 & echo $$! > "$(RUN_DIR)/deepflowd.pid"
	@echo "DeepFlow started in background. PID: $$(cat $(RUN_DIR)/deepflowd.pid)"
	@echo "Log: $(RUN_DIR)/deepflowd.log"

down:
	@if [ -f "$(RUN_DIR)/deepflowd.pid" ]; then \
		PID="$$(cat $(RUN_DIR)/deepflowd.pid)"; \
		if kill -0 "$$PID" 2>/dev/null; then \
			kill "$$PID" && echo "Stopped DeepFlow (PID $$PID)"; \
		else \
			echo "PID file exists but process is not running."; \
		fi; \
		rm -f "$(RUN_DIR)/deepflowd.pid"; \
	else \
		echo "No PID file. Trying to stop by process name..."; \
		pkill -f "./$(BUILD_DIR)/$(DAEMON_NAME)" 2>/dev/null || true; \
	fi

unblock-hosts:
	@echo "Removing DeepFlow entries from /etc/hosts..."
	sudo ./scripts/unblock-hosts.sh

web-dev:
	@echo "Starting Web UI..."
	cd $(WEB_DIR) && npm run dev

web-build:
	@echo "Building Web UI..."
	cd $(WEB_DIR) && npm run build

dmg:
	@echo "Building macOS DMG..."
	./scripts/build-dmg.sh

clean:
	@echo "Cleaning..."
	@rm -rf $(BUILD_DIR)
	@rm -rf web/dist

test:
	@echo "Testing..."
	go test ./...
