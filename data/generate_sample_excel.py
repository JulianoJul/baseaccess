#!/usr/bin/env python3
"""Generate 100% synthetic sample spreadsheets for BaseAccess.

Produces a 9-sheet Excel workbook (.xlsx) compatible with ``data/importar_datos.py``
(or optional pure-stdlib CSV files via ``--csv-dir``) so contributors can test
the complete ingestion, consolidation, audit-trail, and desktop UI pipeline
locally without any proprietary operational data.

Usage:
    python3 data/generate_sample_excel.py --output data/sample_control_documentos.xlsx
    python3 data/generate_sample_excel.py --csv-dir build/sample_csv
"""

import argparse
import csv
import os
from pathlib import Path


HERE = Path(__file__).resolve().parent
DEFAULT_OUTPUT = HERE / "sample_control_documentos.xlsx"


def build_synthetic_sheets():
    """Return an ordered dict of ``sheet_title -> list[list[cell]]``.

    Every record, entity, identifier, and person name is strictly fictional.
    """
    return {
        "CONTROL DE DOCS PRES 2026": [
            [
                "N",
                "GERENCIA",
                "SUPERINTENDENCIA",
                "EMISOR",
                "DOCUMENTO",
                "SOLPED",
                "FECHA PRESUPUESTO BASE",
                "PRESUPUESTO BASE",
                "PRESUPUESTO BASE BS",
                "TIPO DE CAMBIO",
                "PLAN DE CONTRATACIONES",
                "DESCRIPCION DEL PROCESO",
                "MODALIDAD DE CONTRATACION",
                "ART",
                "TIPO DE CONTRATO",
                "N DE ACTA APERTURA",
                "CANTIDAD DE FRENTES",
                "N RESOLUCION DE JUNTA DIRECTIVA",
                "ESTATUS DETALLE",
                "FECHA RECIBIDO",
                "FECHA DEVUELTO",
                "RECEPTOR",
                "NUMERO DE PROCESO",
                "RESULTADOS DEL PROCESO",
                "NUMERO CONTRATO SICAC",
                "NUMERO CONTRATO SAP",
                "EMPRESA ADJUDICADA",
                "TIEMPO DE EJECUCION",
                "MONTO ADJUDICADO BS",
                "MONTO ADJUDICADO USD",
                "FECHA FIRMA DEL CONTRATO",
                "OBSERVACIONES",
            ],
            [
                1,
                "TÉCNICA",
                "PERFORACIÓN",
                "ANA DEMO",
                "ESPECIFICACIONES TÉCNICAS / PRESUPUESTO BASE",
                "DEMO-2026-1001",
                "04/05/2026",
                "125.000,00",
                "5.312.500,00",
                "42,50",
                "PLAN 2026",
                "Mantenimiento preventivo de bombas centrífugas (muestra sintética)",
                "CONCURSO ABIERTO",
                "77 N - 01",
                "PU",
                "ACT-DEMO-001",
                1,
                "RES-JD-DEMO-01",
                "SE RECIBE PARA LA FIRMA",
                "05/05/2026",
                None,
                "CARLOS DEMO",
                "PROC-DEMO-2026-001",
                "ADJUDICADO",
                None,
                None,
                None,
                "90 DIAS",
                None,
                None,
                None,
                "Ingreso inicial del expediente sintético.",
            ],
            # Second movement of DEMO-2026-1001 to exercise union-find consolidation
            [
                2,
                "TÉCNICA",
                "PERFORACIÓN",
                "ANA DEMO",
                "CONTRATO DE SERVICIOS / NOTIFICACIÓN DE ADJUDICACIÓN",
                "DEMO-2026-1001",
                "04/05/2026",
                "125.000,00",
                "5.312.500,00",
                "42,50",
                "PLAN 2026",
                "Mantenimiento preventivo de bombas centrífugas (muestra sintética)",
                "CONCURSO ABIERTO",
                "77 N - 01",
                "PU",
                "ACT-DEMO-001",
                1,
                "RES-JD-DEMO-01",
                "SE ENTREGA CON LA FIRMA",
                "18/05/2026",
                "20/05/2026",
                "CARLOS DEMO",
                "PROC-DEMO-2026-001",
                "ADJUDICADO",
                "SICAC-DEMO-001",
                "SAP-DEMO-001",
                "CORPORACIÓN ALFA INDUSTRIAL, C.A.",
                "90 DIAS",
                "4.930.000,00",
                "116.000,00",
                "02/06/2026",
                "Consolidado con firma de contrato (datos ficticios).",
            ],
            [
                3,
                "OPERACIONES",
                "MANTENIMIENTO",
                "ELENA DEMO",
                "JUSTIFICACIÓN / ANÁLISIS ECONÓMICO / OFICIO DEMO-2026-014",
                "DEMO-2026-1002",
                "10/05/2026",
                "82.000,00",
                "3.485.000,00",
                "42,50",
                "PLAN 2026",
                "Suministro de válvulas y repuestos industriales de demostración",
                "CONCURSO CERRADO",
                "77 N - 02",
                "SG",
                "ACT-DEMO-002",
                2,
                None,
                "DEVUELTO PARA CORRECCIÓN",
                "12/05/2026",
                "14/05/2026",
                "LUIS DEMO",
                "PROC-DEMO-2026-002",
                "ADJUDICADO",
                "SICAC-DEMO-002",
                "SAP-DEMO-002",
                "TRANSPORTE Y LOGÍSTICA BETA, C.A.",
                "60 DIAS",
                "3.315.000,00",
                "78.000,00",
                None,
                "Registro pendiente de subsanación técnica.",
            ],
            [
                4,
                "FINANZAS",
                "FINANZAS",
                "CARLOS DEMO",
                "DECISIÓN DE GERENCIA",
                "DEMO-2026-1003",
                "18/05/2026",
                "45.600,00",
                "1.938.000,00",
                "42,50",
                "ADICIONAL (DIRECTOS) 2026",
                "Auditoría de procesos administrativos internos (muestra sintética)",
                "CONSULTA DE PRECIOS",
                "101 N - 01",
                "MIXTO",
                "ACT-DEMO-003",
                1,
                "RES-JD-DEMO-03",
                "FIRMADO",
                "19/05/2026",
                "22/05/2026",
                "ANA DEMO",
                "PROC-DEMO-2026-003",
                "ADJUDICADO",
                "SICAC-DEMO-003",
                "SAP-DEMO-003",
                "SERVICIOS TÉCNICOS GAMMA, C.A.",
                "45 DIAS",
                "1.870.000,00",
                "44.000,00",
                "05/06/2026",
                "Expediente cerrado sin novedades.",
            ],
        ],
        "REQUISICION DE MATERIALES": [
            [
                "N",
                "GERENCIA",
                "SUPERINTENDENCIA",
                "EMISOR",
                "DOCUMENTO",
                "DESCRIPCION DE MATERIALES",
                "SERIAL DEL EQUIPO",
                "PASE SICESMA",
                "ESTATUS DETALLE",
                "OBSERVACIONES DE LA ENTREGA",
                "FECHA RECIBIDO",
                "FECHA DEVUELTO",
                "RECEPTOR",
                "OBSERVACIONES",
            ],
            [
                1,
                "OPERACIONES",
                "MANTENIMIENTO",
                "ELENA DEMO",
                "SOLICITUD DE MATERIALES / GUIA DEMO-015",
                "Kit de sellos mecánicos y rodamientos para bomba centrífuga",
                "SERIE-BOMBA-077",
                "PASE-DEMO-2026-088",
                "SE RECIBE PARA LA FIRMA",
                "Entrega programada en almacén central de pruebas.",
                "10/06/2026",
                None,
                "LUIS DEMO",
                "Requisición sintética de prueba.",
            ],
            [
                2,
                "TÉCNICA",
                "INFRAESTRUCTURA",
                "ANA DEMO",
                "MATERIALES REQUERIDOS",
                "Tubería de acero al carbono calibre estándar (lote demo)",
                "SERIE-INF-204",
                "PASE-DEMO-2026-091",
                "SE ENTREGA CON LA FIRMA",
                "Despachado con conformidad en almacén.",
                "03/06/2026",
                "05/06/2026",
                "CARLOS DEMO",
                "Completado.",
            ],
        ],
        "MEMORANDUM DECISION DE GERENCIA": [
            [
                "N",
                "GERENCIA",
                "SUPERINTENDENCIA",
                "EMISOR",
                "DOCUMENTO",
                "ASUNTO MEMORANDUM",
                "ESTATUS DETALLE",
                "FECHA RECIBIDO",
                "FECHA DEVUELTO",
                "RECEPTOR",
                "OBSERVACIONES",
            ],
            [
                1,
                "FINANZAS",
                "FINANZAS",
                "CARLOS DEMO",
                "MEMORÁNDUM / REF DEMO-2026-031",
                "Actualización de lineamientos presupuestarios Q3 (muestra sintética)",
                "SE ENTREGA CON LA FIRMA",
                "08/06/2026",
                "11/06/2026",
                "ANA DEMO",
                "Aprobado por gerencia.",
            ],
            [
                2,
                "RRHH",
                "RRHH",
                "LUIS DEMO",
                "BONO OPERACIONAL / CERTIFICACIÓN",
                "Asignación de beneficios trimestrales del personal de planta demo",
                "PENDIENTE",
                "12/06/2026",
                None,
                "ELENA DEMO",
                "En revisión documental.",
            ],
        ],
        "RECOBROS": [
            [
                "N",
                "GERENCIA",
                "SUPERINTENDENCIA",
                "EMISOR",
                "DOCUMENTO",
                "ASUNTO MEMORANDUM",
                "FECHA DE INICIO",
                "FECHA FINAL",
                "SERVICIOS",
                "BENEFICIOS",
                "(-) NOTA DE DEBITO (REVERSO)",
                "COSTO DEL SERVICIO $",
                "ESTATUS DETALLE",
                "FECHA RECIBIDO",
                "FECHA DEVUELTO",
                "RECEPTOR",
                "OBSERVACIONES",
            ],
            [
                1,
                "OPERACIONES",
                "OPERACIÓN DE PRODUCCIÓN",
                "ELENA DEMO",
                "RECOBRO / REPORTE DE ACTIVIDADES",
                "Recobro de servicios logísticos compartidos (dos períodos demo)",
                "01/05/2026 / 01/06/2026",
                "31/05/2026 / 15/06/2026",
                "15.000,00",
                "2.500,00",
                "500,00",
                "17.000,00",
                "SE RECIBE PARA LA FIRMA",
                "16/06/2026",
                None,
                "CARLOS DEMO",
                "Incluye dos períodos separados por slash.",
            ],
            [
                2,
                "TÉCNICA",
                "OPTIMIZACIÓN",
                "ANA DEMO",
                "CUADRO RESUMEN / TESTIGOS DE OBRA",
                "Recobro por calibración de instrumentación industrial demo",
                "01/06/2026",
                "10/06/2026",
                "6.200,50",
                "800,00",
                "0,00",
                "7.000,50",
                "FIRMADO",
                "11/06/2026",
                "14/06/2026",
                "LUIS DEMO",
                "Verificado sin observaciones.",
            ],
        ],
        "VALUACIONES": [
            [
                "N",
                "GERENCIA",
                "SUPERINTENDENCIA",
                "EMISOR",
                "DOCUMENTO",
                "SOLPED",
                "PRESUPUESTO BASE BS",
                "PRESUPUESTO BASE",
                "TIPO DE CAMBIO",
                "DESCRIPCION DEL PROCESO",
                "ESTATUS DETALLE",
                "FECHA RECIBIDO",
                "FECHA DEVUELTO",
                "RECEPTOR",
                "NUMERO DE PROCESO",
                "NUMERO CONTRATO SICAC",
                "NUMERO CONTRATO SAP",
                "EMPRESA ADJUDICADA",
                "TIEMPO DE EJECUCION",
                "MONTO ADJUDICADO BS",
                "MONTO ADJUDICADO USD",
                "PERIODO VALUACIONES",
                None,
                "MONTO VALUACION",
                "NUMERO PROFORMA",
                "OBSERVACIONES",
            ],
            [
                None, None, None, None, None, None, None, None, None, None,
                None, None, None, None, None, None, None, None, None, None,
                None, "DESDE", "HASTA", None, None, None,
            ],
            [
                1,
                "TÉCNICA",
                "INFRAESTRUCTURA",
                "ANA DEMO",
                "VALUACIÓN / PROFORMA DEMO-07",
                "VAL-DEMO-2001",
                "1.955.000,00",
                "46.000,00",
                "42,50",
                "Valuación mensual de adecuación civil (muestra sintética)",
                "SE RECIBE PARA LA FIRMA",
                "04/06/2026",
                None,
                "CARLOS DEMO",
                "PROC-VAL-DEMO-01",
                "SICAC-VAL-01",
                "SAP-VAL-01",
                "OBRAS CIVILES IOTA, C.A.",
                "45 DIAS",
                "1.870.000,00",
                "44.000,00",
                "01/05/2026",
                "31/05/2026",
                "18.500,00",
                "PROF-DEMO-007",
                "Primera valuación de ejemplo.",
            ],
        ],
        "PARA APROBACION JD": [
            [
                "N",
                "GERENCIA",
                "SUPERINTENDENCIA",
                "EMISOR",
                "DOCUMENTO",
                "SOLPED",
                "FECHA PRESUPUESTO BASE",
                "PRESUPUESTO BASE BS",
                "TIPO DE CAMBIO",
                "PRESUPUESTO BASE",
                "PLAN DE CONTRATACIONES",
                "DESCRIPCION DEL PROCESO",
                "CANTIDAD DE FRENTES",
                "ESTATUS DETALLE",
                "FECHA RECIBIDO",
                "FECHA DEVUELTO",
                "RECEPTOR",
                "TIEMPO DE EJECUCION",
                "OBSERVACIONES",
            ],
            [
                1,
                "CONTRATACIÓN",
                "CONTRATACIÓN",
                "CARLOS DEMO",
                "PRESUPUESTO BASE / PRESENTACIÓN JD DEMO",
                "APR-DEMO-3001",
                "20/05/2026",
                "3.400.000,00",
                "42,50",
                "80.000,00",
                "PLAN 2026",
                "Plan multianual de renovación de equipos de medición (demo)",
                3,
                "SE ENTREGA CON LA FIRMA",
                "02/06/2026",
                "09/06/2026",
                "ANA DEMO",
                "90 DIAS",
                "Sometido a consideración de junta demo.",
            ],
        ],
        "CERTIFICACION BDU": [
            [
                "N",
                "GERENCIA",
                "SUPERINTENDENCIA",
                "EMISOR",
                "DOCUMENTO",
                "PRESUPUESTO BASE TOTAL",
                "MONTO ADJUDICADO TOTAL",
                "MONTO DEL CONTRATO",
                "MONTO EJECUTADO",
                "MONTO PAGADO",
                "ESTATUS DETALLE",
                "FECHA RECIBIDO",
                "FECHA DEVUELTO",
                "RECEPTOR",
                "OBSERVACIONES",
            ],
            [
                1,
                "FINANZAS",
                "FINANZAS",
                "CARLOS DEMO",
                "CERTIFICACIÓN BDU / TRIMESTRE 2",
                "500.000,00",
                "480.000,00",
                "470.000,00",
                "350.000,00",
                "250.000,00",
                "SE RECIBE PARA LA FIRMA",
                "10/06/2026",
                "14/06/2026",
                "ELENA DEMO",
                "Certificación trimestral sintética.",
            ],
        ],
        "VACACIONES": [
            [
                "N",
                "GERENCIA",
                "SUPERINTENDENCIA",
                "EMISOR",
                "DOCUMENTO",
                "ANO",
                "CANTIDAD DIAS",
                "PERIODO",
                None,
                "ESTATUS DETALLE",
                "FECHA RECIBIDO",
                "FECHA DEVUELTO",
                "RECEPTOR",
                "OBSERVACIONES",
            ],
            [
                None, None, None, None, None, None, None, "DESDE", "HASTA",
                None, None, None, None, None,
            ],
            [
                1,
                "RRHH",
                "RRHH",
                "LUIS DEMO",
                "SOLICITUD DE VACACIONES DEMO 2026",
                2026,
                15,
                "03/08/2026",
                "17/08/2026",
                "SE ENTREGA CON LA FIRMA",
                "10/06/2026",
                "12/06/2026",
                "ANA DEMO",
                "Período vacacional ficticio.",
            ],
        ],
        "REPOSO MEDICO": [
            [
                "N",
                "GERENCIA",
                "SUPERINTENDENCIA",
                "EMISOR",
                "DOCUMENTO",
                "DIAS PERIODO",
                "PERIODO",
                None,
                "ESTATUS DETALLE",
                "FECHA RECIBIDO",
                "OBSERVACIONES",
            ],
            [
                None, None, None, None, None, None, "DESDE", "HASTA",
                None, None, None,
            ],
            [
                1,
                "RRHH",
                "RRHH",
                "ELENA DEMO",
                "REPOSO DEMO CENTRO DE SALUD",
                7,
                "06/07/2026",
                "12/07/2026",
                "PENDIENTE",
                "10/06/2026",
                "Reposo médico ficticio de demostración.",
            ],
        ],
    }


def write_xlsx(output_path: Path):
    """Write the synthetic 9-sheet workbook as an ``.xlsx`` file."""
    try:
        import openpyxl
    except ImportError as exc:
        raise SystemExit(
            "openpyxl is required to generate .xlsx workbooks. "
            "Install it with `pip install openpyxl` (or use `--csv-dir` for stdlib CSV output)."
        ) from exc

    workbook = openpyxl.Workbook()
    default_sheet = workbook.active
    if default_sheet is not None:
        workbook.remove(default_sheet)

    sheets = build_synthetic_sheets()
    for title, rows in sheets.items():
        ws = workbook.create_sheet(title=title)
        for row in rows:
            ws.append(row)

    output_path.parent.mkdir(parents=True, exist_ok=True)
    workbook.save(output_path)
    return output_path, len(sheets)


def write_csv_dir(csv_dir: Path):
    """Export all 9 synthetic sheets as pure-stdlib CSV files."""
    csv_dir.mkdir(parents=True, exist_ok=True)
    sheets = build_synthetic_sheets()
    written = []
    for title, rows in sheets.items():
        safe_name = title.lower().replace(" ", "_") + ".csv"
        target = csv_dir / safe_name
        with open(target, "w", encoding="utf-8", newline="") as handle:
            writer = csv.writer(handle)
            for row in rows:
                writer.writerow(["" if cell is None else cell for cell in row])
        written.append(target)
    return written


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--output",
        type=Path,
        default=DEFAULT_OUTPUT,
        help="Destination path for the synthetic .xlsx workbook (default: data/sample_control_documentos.xlsx)",
    )
    parser.add_argument(
        "--csv-dir",
        type=Path,
        help="Optional directory to export pure-stdlib CSV files (no openpyxl required)",
    )
    args = parser.parse_args()

    if args.csv_dir:
        files = write_csv_dir(args.csv_dir)
        print(f"Generated {len(files)} synthetic CSV files in {os.path.abspath(args.csv_dir)}")
        return

    path, count = write_xlsx(args.output)
    print(f"Generated synthetic {count}-sheet workbook: {os.path.abspath(path)}")


if __name__ == "__main__":
    main()
