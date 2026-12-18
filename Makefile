# QEMU Manager — centralized build/run/clean tasks.
# Requires GNU make on PATH (mingw32-make works on Windows).

GO ?= go
APP := qemu-manager
BUILD_DIR := build/bin
EXE := $(BUILD_DIR)/$(APP).exe
MANIFEST_SRC := build/windows/qemu-manager.manifest
MANIFEST_DST := $(BUILD_DIR)/$(APP).exe.manifest

ifeq ($(OS),Windows_NT)
	RM_CMD = rmdir /s /q build\bin
	MKDIR_CMD = if not exist build\bin mkdir build\bin
	CP_CMD = copy /Y build\windows\qemu-manager.manifest build\bin\qemu-manager.exe.manifest
else
	RM_CMD = rm -rf $(BUILD_DIR)
	MKDIR_CMD = mkdir -p $(BUILD_DIR)
	CP_CMD = cp -f $(MANIFEST_SRC) $(MANIFEST_DST)
endif

.PHONY: all help build run clean test vet fmt check ui-check FORCE

.DEFAULT_GOAL := help

help:
	@echo QEMU Manager targets:
	@echo   make         Show this help
	@echo   make build   Build build/bin/qemu-manager.exe and copy the manifest
	@echo   make run     Build and launch the app
	@echo   make test    Run go test ./...
	@echo   make vet     Run go vet ./...
	@echo   make fmt     Run go fmt ./...
	@echo   make check   fmt, vet, test, then build
	@echo   make ui-check  Live UI smoke check (Windows, needs a desktop session)
	@echo   make clean   Remove build/bin and the Go build cache

all: build

build: $(EXE)

$(EXE): FORCE | $(BUILD_DIR)
	$(GO) build -trimpath -o $(EXE) .
	$(CP_CMD)

FORCE:

$(BUILD_DIR):
	$(MKDIR_CMD)

run: build
	./$(EXE)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

check: fmt vet test build

ui-check: build
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/ui-smoke.ps1

clean:
	-$(RM_CMD)
	$(GO) clean
