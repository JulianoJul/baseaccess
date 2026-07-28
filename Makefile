.PHONY: clean serve test test-python sample-excel sample-import build wails-install wails-build-linux wails-build-linux-prod wails-build-win wails-build wails-dev manual-install manual-serve manual-build manual-demo manual-node-install manual-browser-install manual-screenshots manual-screenshots-light manual-smoke manual-pdf manual-all

PYTHON ?= python3
MANUAL_VENV ?= .venv-manual
MANUAL_MKDOCS := $(MANUAL_VENV)/bin/mkdocs
MANUAL_REQUIREMENTS ?= docs/requirements.txt
MANUAL_CONFIG ?= mkdocs.yml
MANUAL_SITE_DIR ?= build/manual
MANUAL_INSTALL_STAMP := $(MANUAL_VENV)/.requirements-installed
MANUAL_SCRIPTS_DIR ?= scripts/manual
MANUAL_NPM ?= npm
MANUAL_PACKAGE_FILES := $(MANUAL_SCRIPTS_DIR)/package.json $(MANUAL_SCRIPTS_DIR)/package-lock.json
MANUAL_NODE_STAMP := $(MANUAL_SCRIPTS_DIR)/node_modules/.manual-installed
MANUAL_DEMO_DB ?= build/baseaccess-demo.db
MANUAL_PDF ?= build/baseaccess-manual.pdf
MANUAL_HOST ?= 127.0.0.1
MANUAL_PORT ?= 0
SAMPLE_EXCEL ?= data/sample_control_documentos.xlsx

clean:
	rm -f baseaccess test_build

test:
	go test ./...

test-python:
	$(PYTHON) -m unittest discover -s data -p "test_*.py" -v

sample-excel:
	$(PYTHON) data/generate_sample_excel.py --output "$(SAMPLE_EXCEL)"

sample-import: sample-excel
	$(PYTHON) data/importar_datos.py --excel "$(SAMPLE_EXCEL)" --data-only

build:
	go build .

serve:
	go run .

# --- User Manual ---
manual-install: $(MANUAL_INSTALL_STAMP)

$(MANUAL_INSTALL_STAMP): $(MANUAL_REQUIREMENTS)
	$(PYTHON) -m venv "$(MANUAL_VENV)"
	"$(MANUAL_VENV)/bin/python" -m pip install -r "$(MANUAL_REQUIREMENTS)"
	touch "$@"

manual-serve: manual-install
	"$(MANUAL_MKDOCS)" serve --config-file "$(MANUAL_CONFIG)"

manual-build: manual-install
	"$(MANUAL_MKDOCS)" build --strict --config-file "$(MANUAL_CONFIG)" --site-dir "$(MANUAL_SITE_DIR)"

manual-demo:
	$(PYTHON) "$(MANUAL_SCRIPTS_DIR)/generar_demo.py" --output "$(MANUAL_DEMO_DB)"

manual-node-install: $(MANUAL_NODE_STAMP)

$(MANUAL_NODE_STAMP): $(MANUAL_PACKAGE_FILES)
	PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=1 $(MANUAL_NPM) --prefix "$(MANUAL_SCRIPTS_DIR)" ci --no-audit --no-fund
	touch "$@"

manual-browser-install: manual-node-install
	$(MANUAL_NPM) --prefix "$(MANUAL_SCRIPTS_DIR)" run browser:install

manual-screenshots: manual-demo manual-node-install
	@echo "==> Capturas tema oscuro (docs/manual/img)"
	MANUAL_HOST="$(MANUAL_HOST)" MANUAL_PORT="$(MANUAL_PORT)" MANUAL_DEMO_DB="$(abspath $(MANUAL_DEMO_DB))" $(MANUAL_NPM) --prefix "$(MANUAL_SCRIPTS_DIR)" run screenshots
	@echo "==> Capturas tema claro (docs/manual/img/light)"
	MANUAL_TEMA=light MANUAL_HOST="$(MANUAL_HOST)" MANUAL_PORT="$(MANUAL_PORT)" MANUAL_DEMO_DB="$(abspath $(MANUAL_DEMO_DB))" $(MANUAL_NPM) --prefix "$(MANUAL_SCRIPTS_DIR)" run screenshots

manual-screenshots-light: manual-demo manual-node-install
	@echo "==> Capturas tema claro (docs/manual/img/light)"
	MANUAL_TEMA=light MANUAL_HOST="$(MANUAL_HOST)" MANUAL_PORT="$(MANUAL_PORT)" MANUAL_DEMO_DB="$(abspath $(MANUAL_DEMO_DB))" $(MANUAL_NPM) --prefix "$(MANUAL_SCRIPTS_DIR)" run screenshots

manual-smoke: manual-demo manual-node-install
	MANUAL_HOST="$(MANUAL_HOST)" MANUAL_PORT="$(MANUAL_PORT)" MANUAL_DEMO_DB="$(abspath $(MANUAL_DEMO_DB))" $(MANUAL_NPM) --prefix "$(MANUAL_SCRIPTS_DIR)" run smoke

manual-pdf: manual-build manual-node-install
	MANUAL_SITE_DIR="$(abspath $(MANUAL_SITE_DIR))" MANUAL_PDF="$(abspath $(MANUAL_PDF))" $(MANUAL_NPM) --prefix "$(MANUAL_SCRIPTS_DIR)" run pdf

manual-all: manual-browser-install manual-screenshots manual-pdf

# --- Wails ---
wails-install:
	go install github.com/wailsapp/wails/v2/cmd/wails@v2.13.0

wails-build-linux:
	wails build -platform linux/amd64 -tags "wails,webkit2_41" -debug

wails-build-linux-prod:
	wails build -platform linux/amd64 -tags "wails,webkit2_41"

wails-build-win:
	CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc wails build -platform windows/amd64 -tags wails -webview2 embed

wails-build: wails-build-linux

wails-dev:
	wails dev
