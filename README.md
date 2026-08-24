# BaseAccess

[![CI](https://github.com/JulianoJul/baseaccess/actions/workflows/ci.yml/badge.svg)](https://github.com/JulianoJul/baseaccess/actions/workflows/ci.yml)
![Go 1.25](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)
![Wails v2](https://img.shields.io/badge/Desktop-Wails%20v2-DF0000)
![SQLite](https://img.shields.io/badge/Database-SQLite%20(v20%20Schema)-003B57?logo=sqlite&logoColor=white)
![Python 3](https://img.shields.io/badge/ETL-Python%203-3776AB?logo=python&logoColor=white)

**BaseAccess** is a multi-module administrative document-tracking and record-management desktop application built with **Go**, **Wails v2**, **SQLite**, **HTMX**, **Alpine.js**, and a **Python** Excel ingestion pipeline.

It replaces fragile, repetitive multi-sheet spreadsheets with a unified, offline-first relational system covering **9 operational modules** plus an interactive **Process Route (`Ruta de Procesos`)** Gantt tracker—complete with automated change history, persistent multi-step Undo/Redo, recycle-bin recovery, Excel export, and online SQLite backups.

> [!NOTE]
> **100% Synthetic Data:** All seed catalogs, sample spreadsheets, generated demo databases, and UI screenshots in this repository use completely synthetic fixtures. No proprietary operational data, production databases, or personal records are included.

---

## Interface Preview

![BaseAccess Main Workspace](docs/manual/img/inicio-aplicacion-completa.png)

*Main table workspace with instant filtering, pending/signed status indicators, expandable record details, pinned/pending drawers, zoom controls, and dark/light themes.*

![Process Route Gantt View](docs/manual/img/ruta-leyendas-celdas.png)

*Interactive Process Route (`Ruta de Procesos`) Gantt schedule with multi-cell selection, configurable color legends, scoped board meetings, and PNG export.*

---

## Architecture Overview

```mermaid
flowchart LR
    Excel["Multi-Sheet Excel Workbooks (.xlsx)"]
    ETL["Python Ingestion Pipeline\n(data/importar_datos.py)"]
    SQL["Versioned SQLite Schema\n(3 Base Schemas + 20 Migrations)"]
    DB[("SQLite Database\n(WAL + Triggers + Audit Views)")]

    subgraph GoApp["Go Application Core"]
        App["Domain & Storage Layer\n(app.go, backup_online_cgo.go)"]
        HTTP["HTTP & Template Router\n(handler.go, handler_export.go)"]
        Manual["Embedded User Manual\n(manual.go + goldmark)"]
    end

    subgraph Runtime["Dual Execution Targets"]
        Wails["Native Desktop Shell\n(Wails v2: WebView2 / WebKit2GTK)"]
        Web["Local HTTP Server\n(main_http.go)"]
    end

    UI["Server-Rendered UI\n(HTML Templates + HTMX + Alpine.js)"]
    Exports["Formatted Excel & PNG Exports\n(excelize + html2canvas)"]

    Excel --> ETL
    SQL --> ETL
    ETL --> DB
    SQL --> App
    DB <--> App
    App <--> HTTP
    Manual --> HTTP
    HTTP --> Wails
    HTTP --> Web
    Wails --> UI
    Web --> UI
    HTTP --> Exports
```

### Core Technology Stack

| Layer | Technology | Role |
|---|---|---|
| Backend & Business Logic | Go 1.25 (`mattn/go-sqlite3`, `xuri/excelize/v2`, `yuin/goldmark`) | Transactional CRUD, catalog caching, Excel export, online SQLite backup, embedded manual rendering |
| Desktop Runtime | Wails v2 (`//go:build wails`) + HTTP fallback (`//go:build !wails`) | Native Linux/Windows desktop dialogs & window shell, or zero-dependency local web mode for development/CI |
| Persistence | SQLite 3 (schema v20, foreign keys, audit triggers, SQL views) | Single-file portable database with multi-year worksheet scoping (`bd_hojas`) |
| Frontend | Go `html/template`, HTMX, Alpine.js, Tailwind CSS, `html2canvas` | Fast server-rendered fragments, reactive forms, monetary formatting, Gantt grid & PNG export |
| Ingestion ETL | Python 3 + `openpyxl` + `sqlite3` | Atomic workbook parsing, localized currency/date normalization, union-find record consolidation, schema validation |
| Documentation & QA | MkDocs + Playwright (`scripts/manual/`) + Go `testing` | 21-chapter embedded user manual, dark/light screenshot automation, PDF build, unit/handler/benchmark tests |

---

## 9 Administrative Modules + Process Route

| # | Module Key | Domain Scope |
|---|---|---|
| 1 | `expedientes` | Procurement & executive document control (`SOLPED`, process/contract codes, multi-front awards, budgets) |
| 2 | `requisiciones` | Material requisitions, equipment serial numbers, pass codes, and delivery observations |
| 3 | `memorandums` | Internal memoranda and management decision tracking |
| 4 | `recobros` | Service cost recovery with independent manual costs and up to 10 aligned date periods per record |
| 5 | `valuaciones` | Contract progress valuations, billing periods, and proforma references |
| 6 | `aprobacion_jd` | Executive board approval packets, budgets, and execution timelines |
| 7 | `certificacion_bdu` | Budget certification tracking (base budget, awarded, contracted, executed, and paid totals) |
| 8 | `vacaciones` | Annual leave requests, day counts, and date intervals |
| 9 | `reposos_medicos` | Medical leave tracking and period durations |
| + | `ruta_procesos` | Cross-module weekly Gantt planner with board sessions, locked/custom legends, and PNG export |

---

## Key Engineering Features

- **Single Canonical Document Identity:** The Python ETL (`consolidate_expedientes`) links split spreadsheet rows via Union-Find across `nro_proceso`, `solped`, `nro_contrato_sicac`, `nro_contrato_sap`, and base budget fingerprints, merging them into one relational record while preserving every historical movement.
- **Trigger-Driven Audit Trail & Persistent Undo/Redo:** SQLite `AFTER INSERT`/`AFTER UPDATE` triggers automatically capture field-level snapshots into `hist_*` / `historial_movimientos`, while `app_undo_entries` and `ruta_procesos_historico` provide persistent multi-step Undo/Redo (up to 100 actions per engine).
- **Recycle Bin with Full Restoration:** Deleting individual rows, batch selections, or clearing a worksheet serializes full record + document + multi-front + history snapshots into `papelera` for one-click recovery.
- **Multi-Front Awards & Multi-Period Schedules:** Expedientes support multi-front contractor awards (`expediente_frentes_adicionales`), and Recobros store up to 10 slash-separated date ranges cleanly validated on both client and server.
- **Scoped Annual Worksheets (`Hojas / Años`):** Switch between annual sheets inside a single SQLite file while keeping catalog memberships (`cat_hojas`), pending queues, and records cleanly isolated.
- **Instant Search, Filtering, Pagination & Excel Export:** Debounced full-text filtering, column sorting, pending-first ordering, zoom scaling, pinned records, and styled `.xlsx` exports via `excelize`.
- **Online SQLite Backup & Recovery:** CGO builds use the native SQLite Online Backup API (`backup_online_cgo.go`) for consistent hot snapshots without locking active reads, with automatic pre-destructive backups and `VACUUM` optimization.
- **Embedded Documentation & Automated Testing:** 23 Go test suites (CRUD, undo/redo matrix, multi-front exports, route history, concurrency/benchmarks, online backup, embedded manual routing), Python ETL unit tests, and Playwright UI smoke tests.

---

## Getting Started

### Prerequisites

- **Go 1.25+** with a C compiler (`gcc` / `CGO_ENABLED=1`) for `github.com/mattn/go-sqlite3`
- **Python 3.10+** (install `openpyxl` for `.xlsx` generation/import)
- *(Optional)* **Wails CLI v2.13.0** (`make wails-install`) + `libgtk-3-dev` / `libwebkit2gtk-4.1-dev` on Linux for native desktop builds
- *(Optional)* **Node.js 22+** for Playwright smoke tests and manual screenshot/PDF generation

### 1. Generate Synthetic Sample Data & Import into SQLite

BaseAccess ships with two ways to bootstrap a 100% synthetic local database:

**Option A — End-to-end Excel ETL pipeline (9 synthetic sheets):**

```bash
pip install openpyxl
python3 data/generate_sample_excel.py --output data/sample_control_documentos.xlsx
python3 data/importar_datos.py --excel data/sample_control_documentos.xlsx --data-only
```

*(Need stdlib-only CSV fixtures without `openpyxl`? Run `python3 data/generate_sample_excel.py --csv-dir build/sample_csv`.)*

**Option B — Deterministic demo database (includes Process Route Gantt & Recycle Bin fixtures):**

```bash
python3 scripts/manual/generar_demo.py --output build/baseaccess-demo.db
```

### 2. Run the Application Locally

**Local HTTP mode (Linux / macOS / Windows):**

```bash
go run .
# Opens at http://127.0.0.1:8080 — load data/expedientes.db or build/baseaccess-demo.db from the sidebar
```

**Native Wails desktop build:**

```bash
# Linux (Ubuntu 24.04 with libgtk-3-dev and libwebkit2gtk-4.1-dev)
make wails-build-linux-prod

# Windows cross-compile (requires mingw-w64)
make wails-build-win
```

### 3. Run Automated Tests

```bash
# Go backend, HTTP handlers, SQLite migrations, online backup & manual tests
CGO_ENABLED=1 go test -v ./...

# Go benchmarks
CGO_ENABLED=1 go test -bench=. -run=^$ ./...

# Python Excel ingestion & migration unit tests
python3 -m unittest discover -s data -p "test_*.py" -v

# Playwright UI smoke checks (requires Node.js & Chromium)
make manual-smoke
```

---

## Project Structure

```text
baseaccess/
├── .github/workflows/ci.yml        # Go test/build, Wails compile check & Python ETL CI
├── app.go                          # Core SQLite storage, 9-module CRUD, Undo/Redo, sheets & catalogs
├── app_wails.go / main_wails.go    # Native Wails v2 desktop bindings & window entrypoint
├── main_http.go / mode_http.go     # Standalone HTTP server entrypoint
├── handler.go / handler_export.go  # HTTP/HTMX routes, Excel export & DB upload handlers
├── backup_online_*.go              # SQLite Online Backup API (CGO + fallback)
├── manual.go                       # Embedded Markdown manual renderer (goldmark)
├── *_test.go                       # 23 Go unit, handler, migration, backup & benchmark test suites
├── data/
│   ├── sql/                        # 3 base schemas + 20 contiguous SQLite migrations (001..020)
│   ├── importar_datos.py           # Atomic Excel-to-SQLite ingestion & validation pipeline
│   ├── generate_sample_excel.py    # 100% synthetic 9-sheet Excel/CSV sample generator
│   └── test_importar_datos.py      # Python unit tests for normalization, periods & atomic import
├── web/
│   ├── templates/                  # Server-rendered HTMX/Alpine views (index, table, form, route, manual)
│   └── static/                     # Vendored Alpine.js, HTMX, html2canvas, Tailwind & custom CSS/JS
├── docs/
│   ├── doc.md                      # Technical architecture & API contracts (Spanish)
│   ├── mapeo_excel_bd.md           # Excel-to-SQLite column mapping specification
│   └── manual/                     # 21-chapter user manual + dark/light synthetic screenshots
└── scripts/
    ├── listar_documentos.py        # CLI helper to inspect catalog documents by module
    └── manual/                     # Deterministic demo DB seeder & Playwright capture/smoke/PDF scripts
```
