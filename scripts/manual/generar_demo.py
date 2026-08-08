#!/usr/bin/env python3
"""Genera una base SQLite ficticia y repetible para documentar BaseAccess."""

import argparse
import json
import os
import sqlite3
import sys
from pathlib import Path


ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT))

from data.importar_datos import (  # noqa: E402
    SCHEMA_VERSION,
    apply_schema_and_migrations,
    validate_database,
)


DEFAULT_OUTPUT = ROOT / "build" / "baseaccess-demo.db"
FIXED_DATE = "2026-06-15"


def insert_rows(connection, table, rows):
    columns = tuple(rows[0])
    placeholders = ", ".join("?" for _ in columns)
    connection.executemany(
        f"INSERT INTO {table} ({', '.join(columns)}) VALUES ({placeholders})",
        [tuple(row[column] for column in columns) for row in rows],
    )


def fetch_rows(connection, query, args=()):
    cursor = connection.execute(query, args)
    columns = [description[0] for description in cursor.description]
    return [dict(zip(columns, row)) for row in cursor.fetchall()]


def seed_papelera_demo(connection):
    """Elimina de verdad los expedientes demo 8 y 9 y los deja en la papelera,
    replicando el snapshot que guarda EliminarFilas (app.go: guardarEnPapeleraTx):
    JSON de appUndoState con modulo, id, registro, documentos, frentes_adicionales
    e historial. Asi el modal-papelera los muestra con su boton Restaurar."""
    candidatos = [
        (8, [40, 18]),
        (9, [20]),
    ]
    for id_expediente, doc_ids in candidatos:
        registro = fetch_rows(
            connection, "SELECT * FROM expedientes WHERE id_expediente = ?", (id_expediente,)
        )[0]
        historial = fetch_rows(
            connection,
            "SELECT * FROM historial_movimientos WHERE id_expediente = ? ORDER BY id_movimiento",
            (id_expediente,),
        )
        frentes = fetch_rows(
            connection,
            """SELECT orden, id_empresa, monto_adjudicado_bs, monto_adjudicado_usd
               FROM expediente_frentes_adicionales
               WHERE id_expediente = ? ORDER BY orden""",
            (id_expediente,),
        )
        snapshot = json.dumps(
            {
                "modulo": "expedientes",
                "id": id_expediente,
                "registro": registro,
                "documentos": doc_ids,
                "frentes_adicionales": frentes,
                "historial": historial,
            },
            ensure_ascii=False,
        )
        connection.execute(
            "DELETE FROM historial_movimientos WHERE id_expediente = ?", (id_expediente,)
        )
        connection.execute("DELETE FROM expedientes WHERE id_expediente = ?", (id_expediente,))
        connection.execute(
            """INSERT INTO papelera (modulo, id_registro, datos_json, fecha_eliminacion, id_hoja)
               VALUES ('expedientes', ?, ?, ?, 1)""",
            (id_expediente, snapshot, f"{FIXED_DATE} 09:15:00"),
        )


def seed_modulos_demo(connection):
    """Un registro demo por cada uno de los 8 modulos adicionales, con
    documentos de catalogo propios y datos distintivos."""
    connection.executemany(
        """INSERT OR IGNORE INTO cat_documento (id, nombre, modulo) VALUES (?, ?, ?)""",
        [
            (100, "MEMORIA DESCRIPTIVA", "requisiciones"),
            (101, "COTIZACION DE REPUESTOS", "requisiciones"),
            (102, "MEMORANDUM INTERNO", "memorandums"),
            (103, "DECISION DE GERENCIA", "memorandums"),
            (104, "CONTRATO DE RECOBRO", "recobros"),
            (105, "SOPORTE DE RECOBRO", "recobros"),
            (106, "PROFORMA DE VALUACION", "valuaciones"),
            (107, "ACTA DE VALUACION", "valuaciones"),
            (108, "INFORME DE APROBACION JD", "aprobacion_jd"),
            (109, "PRESENTACION PARA JD", "aprobacion_jd"),
            (110, "CERTIFICADO BDU", "certificacion_bdu"),
            (111, "CEDULA BDU", "certificacion_bdu"),
            (112, "SOLICITUD DE VACACIONES", "vacaciones"),
            (113, "PLAN DE VACACIONES", "vacaciones"),
        ],
    )
    base = {
        "id_gerencia": 2,
        "id_superintendencia": 3,
        "id_emisor": 1,
        "id_receptor": 2,
        "fecha_recibido": "2026-06-10",
        "observaciones": "Registro de ejemplo del modulo.",
        "notas": "Datos ficticios para las capturas del manual.",
        "fecha_creacion": FIXED_DATE,
        "fecha_actualizacion": FIXED_DATE,
    }
    modulos = [
        (
            "req_materiales",
            "requisiciones",
            [100, 101],
            {
                **base,
                "descripcion_materiales": "REPUESTOS DEMO PARA BOMBA CENTRIFUGA",
                "serial_equipo": "SERIE-BOMBA-077",
                "pase_sicesma": "PASE-SICESMA-2026-88",
                "id_estatus": 1,
                "observaciones_entrega": "Entrega en almacen central de demostracion.",
                "fecha_devuelto": "2026-06-12",
                "documentos_texto": "NOTA DE ENTREGA DEMO / GUIA DE DESPACHO 015",
            },
        ),
        (
            "memorandums",
            "memorandums",
            [102, 103],
            {
                **base,
                "asunto": "MEMORANDUM DEMO DE ASIGNACION DE PRESUPUESTO",
                "id_estatus": 2,
                "fecha_devuelto": "2026-06-11",
                "documentos_texto": "MEMO INTERNO 2026-031",
            },
        ),
        (
            "recobros",
            "recobros",
            [104, 105],
            {
                **base,
                "asunto": "RECOBRO DEMO DE SERVICIOS OPERACIONALES",
                "fecha_inicio": "2026-06-01",
                "fecha_final": "2026-06-30",
                "servicios": 15000.00,
                "beneficios": 2500.00,
                "nota_debito_reverso": 500.00,
                "costo_servicio_usd": 17000.00,
                "id_estatus": 1,
                "documentos_texto": "ANEXO DE SOPORTE RECOBRO 1 / ANEXO DE SOPORTE RECOBRO 2",
            },
        ),
        (
            "valuaciones",
            "valuaciones",
            [106, 107],
            {
                **base,
                "solped": "VAL-DEMO-2001",
                "presupuesto_base_bs": 1955000.00,
                "presupuesto_base_usd": 46000.00,
                "tipo_cambio": 42.50,
                "descripcion_proceso": "VALUACION DEMO DE INFRAESTRUCTURA",
                "id_estatus": 1,
                "nro_proceso": "PROC-VAL-001",
                "nro_contrato_sicac": "SICAC-VAL-01",
                "nro_contrato_sap": "SAP-VAL-01",
                "id_empresa": 1,
                "tiempo_ejecucion": "45 DIAS",
                "monto_adjudicado_bs": 1870000.00,
                "monto_adjudicado_usd": 44000.00,
                "periodo_valuacion_desde": "2026-05-01",
                "periodo_valuacion_hasta": "2026-05-31",
                "monto_valuacion": 48500.00,
                "nro_proforma": "PROFORMA-DEMO-7",
                "documentos_texto": "PROFORMA DEMO DE VALUACION 2026-05",
            },
        ),
        (
            "aprobacion_jd",
            "aprobacion_jd",
            [108, 109],
            {
                **base,
                "solped": "APR-DEMO-3001",
                "fecha_presupuesto_base": "2026-05-20",
                "presupuesto_base_bs": 3400000.00,
                "tipo_cambio": 42.50,
                "presupuesto_base_usd": 80000.00,
                "id_plan": 2,
                "descripcion_proceso": "APROBACION JD DEMO DE ADQUISICIONES",
                "cantidad_frentes": 3,
                "id_estatus": 2,
                "fecha_devuelto": "2026-06-15",
                "tiempo_ejecucion": "90 DIAS",
                "documentos_texto": "PRESENTACION JD DEMO JUNIO 2026",
            },
        ),
        (
            "certificacion_bdu",
            "certificacion_bdu",
            [110, 111],
            {
                **base,
                "presupuesto_base_total_usd": 500000.00,
                "monto_adjudicado_total_usd": 480000.00,
                "monto_contrato": 470000.00,
                "monto_ejecutado": 350000.00,
                "monto_pagado": 250000.00,
                "id_estatus": 1,
                "fecha_devuelto": "2026-06-14",
                "documentos_texto": "CERTIFICADO BDU DEMO TRIMESTRE 2",
            },
        ),
        (
            "vacaciones",
            "vacaciones",
            [112, 113],
            {
                **base,
                "anio": 2026,
                "cantidad_dias": 15,
                "fecha_desde": "2026-08-03",
                "fecha_hasta": "2026-08-17",
                "id_estatus": 1,
                "fecha_devuelto": "2026-06-16",
                "documentos_texto": "PLAN DE VACACIONES DEMO 2026",
            },
        ),
        (
            "reposos_medicos",
            "reposos_medicos",
            [],
            {
                "id_gerencia": 2,
                "id_superintendencia": 3,
                "id_emisor": 1,
                "dias_periodo": 7,
                "fecha_desde": "2026-07-06",
                "fecha_hasta": "2026-07-12",
                "id_estatus": 1,
                "fecha_recibido": "2026-06-10",
                "observaciones": "Registro de ejemplo del modulo.",
                "notas": "Datos ficticios para las capturas del manual.",
                "documentos_texto": "REPOSO DEMO EMITIDO POR CENTRO DE SALUD",
                "fecha_creacion": FIXED_DATE,
                "fecha_actualizacion": FIXED_DATE,
            },
        ),
    ]
    for table, modulo, doc_ids, row in modulos:
        insert_rows(connection, table, [row])
        fk = {
            "req_materiales": "id_requisicion",
            "memorandums": "id_memorandum",
            "recobros": "id_recobro",
            "valuaciones": "id_valuacion",
            "aprobacion_jd": "id_aprobacion_jd",
            "certificacion_bdu": "id_certificacion_bdu",
            "vacaciones": "id_vacacion",
            "reposos_medicos": "id_reposo_medico",
        }[table]
        connection.executemany(
            f"INSERT INTO {table}_documentos({fk}, id_documento) VALUES (1, ?)",
            [(doc_id,) for doc_id in doc_ids],
        )


def seed_demo(connection):
    connection.execute("DELETE FROM cat_empresas")
    connection.execute("DELETE FROM cat_responsables")
    connection.executemany(
        "INSERT INTO cat_empresas(id, nombre) VALUES (?, ?)",
        [(1, "EMPRESA DEMOSTRACION ALFA, C.A."), (2, "SERVICIOS FICTICIOS ORION, C.A.")],
    )
    connection.executemany(
        "INSERT INTO cat_responsables(id, nombre) VALUES (?, ?)",
        [(1, "PERSONA DEMO A"), (2, "PERSONA DEMO B"), (3, "PERSONA DEMO C")],
    )

    common = {
        "fecha_presupuesto_base": "2026-05-04",
        "tipo_cambio": 42.50,
        "id_plan": 2,
        "id_modalidad": 1,
        "id_art": 2,
        "id_tipo_contrato": 1,
        "cantidad_frentes": 2,
        "id_emisor": 1,
        "id_receptor": 2,
        "id_resultado": 1,
        "fecha_creacion": FIXED_DATE,
        "fecha_actualizacion": FIXED_DATE,
    }
    examples = [
        {
            **common,
            "id_expediente": 1,
            "solped": "DEMO-1001",
            "id_gerencia": 2,
            "id_superintendencia": 3,
            "presupuesto_base_usd": 125000.00,
            "presupuesto_base_bs": 5312500.00,
            "descripcion_proceso": "Mantenimiento ficticio de equipos de demostracion",
            "nro_acta_apertura": "ACT-DEMO-01",
            "nro_resolucion_jd": "RES-DEMO-01",
            "id_estatus": 2,
            "fecha_recibido": "2026-05-05",
            "fecha_devuelto": "2026-05-08",
            "nro_proceso": "PROC-DEMO-001",
            "nro_contrato_sicac": "SICAC-DEMO-01",
            "nro_contrato_sap": "SAP-DEMO-01",
            "id_empresa": 1,
            "tiempo_ejecucion": "90 DIAS",
            "monto_adjudicado_bs": 4930000.00,
            "monto_adjudicado_usd": 116000.00,
            "fecha_firma_contrato": "2026-06-02",
            "observaciones": "Ejemplo completamente ficticio.",
            "notas": "Preparado solo para capturas del manual.",
        },
        {
            **common,
            "id_expediente": 2,
            "solped": "DEMO-1002",
            "id_gerencia": 3,
            "id_superintendencia": 6,
            "presupuesto_base_usd": 82000.00,
            "presupuesto_base_bs": 3485000.00,
            "descripcion_proceso": "Suministro simulado de materiales operacionales",
            "nro_acta_apertura": "ACT-DEMO-02",
            "nro_resolucion_jd": None,
            "id_estatus": 1,
            "fecha_recibido": "2026-05-12",
            "fecha_devuelto": None,
            "nro_proceso": "PROC-DEMO-002",
            "nro_contrato_sicac": None,
            "nro_contrato_sap": None,
            "id_empresa": None,
            "tiempo_ejecucion": "60 DIAS",
            "monto_adjudicado_bs": None,
            "monto_adjudicado_usd": None,
            "fecha_firma_contrato": None,
            "observaciones": "Registro de ejemplo pendiente.",
            "notas": "No corresponde a una contratacion real.",
        },
        {
            **common,
            "id_expediente": 3,
            "solped": "DEMO-1003",
            "id_gerencia": 4,
            "id_superintendencia": 8,
            "presupuesto_base_usd": 45600.00,
            "presupuesto_base_bs": 1938000.00,
            "descripcion_proceso": "Servicio ficticio de adecuacion de espacios",
            "nro_acta_apertura": "ACT-DEMO-03",
            "nro_resolucion_jd": "RES-DEMO-03",
            "id_estatus": 2,
            "fecha_recibido": "2026-05-18",
            "fecha_devuelto": "2026-05-22",
            "nro_proceso": "PROC-DEMO-003",
            "nro_contrato_sicac": "SICAC-DEMO-03",
            "nro_contrato_sap": "SAP-DEMO-03",
            "id_empresa": 2,
            "tiempo_ejecucion": "45 DIAS",
            "monto_adjudicado_bs": 1870000.00,
            "monto_adjudicado_usd": 44000.00,
            "fecha_firma_contrato": "2026-06-06",
            "observaciones": "Caso ficticio firmado.",
            "notas": "Valores redondos para facilitar la lectura.",
        },
        {
            **common,
            "id_expediente": 4,
            "solped": "DEMO-1004",
            "id_gerencia": 6,
            "id_superintendencia": 10,
            "presupuesto_base_usd": 31000.00,
            "presupuesto_base_bs": 1317500.00,
            "descripcion_proceso": "Consultoria financiera simulada",
            "nro_acta_apertura": "ACT-DEMO-04",
            "nro_resolucion_jd": None,
            "id_estatus": 1,
            "fecha_recibido": "2026-06-01",
            "fecha_devuelto": None,
            "nro_proceso": "PROC-DEMO-004",
            "nro_contrato_sicac": None,
            "nro_contrato_sap": None,
            "id_empresa": None,
            "tiempo_ejecucion": "30 DIAS",
            "monto_adjudicado_bs": None,
            "monto_adjudicado_usd": None,
            "fecha_firma_contrato": None,
            "observaciones": "Ejemplo sin adjudicacion.",
            "notas": "Datos sinteticos.",
        },
        {
            **common,
            "id_expediente": 5,
            "solped": "DEMO-1005",
            "id_gerencia": 7,
            "id_superintendencia": 11,
            "presupuesto_base_usd": 97500.00,
            "presupuesto_base_bs": 4143750.00,
            "descripcion_proceso": "Compra demostrativa de repuestos industriales",
            "nro_acta_apertura": "ACT-DEMO-05",
            "nro_resolucion_jd": "RES-DEMO-05",
            "id_estatus": 2,
            "fecha_recibido": "2026-05-20",
            "fecha_devuelto": "2026-05-26",
            "nro_proceso": "PROC-DEMO-005",
            "nro_contrato_sicac": "SICAC-DEMO-05",
            "nro_contrato_sap": "SAP-DEMO-05",
            "id_empresa": 1,
            "tiempo_ejecucion": "75 DIAS",
            "monto_adjudicado_bs": 3995000.00,
            "monto_adjudicado_usd": 94000.00,
            "fecha_firma_contrato": "2026-06-10",
            "observaciones": "Caso sintetico para la tabla.",
            "notas": "Sin personas ni operaciones reales.",
        },
        {
            **common,
            "id_expediente": 6,
            "solped": "DEMO-1006",
            "id_gerencia": 2,
            "id_superintendencia": 2,
            "presupuesto_base_usd": 150000.00,
            "presupuesto_base_bs": 6375000.00,
            "descripcion_proceso": "Proyecto demostrativo de infraestructura temporal",
            "nro_acta_apertura": "ACT-DEMO-06",
            "nro_resolucion_jd": "RES-DEMO-06",
            "id_estatus": 2,
            "fecha_recibido": "2026-06-03",
            "fecha_devuelto": "2026-06-07",
            "nro_proceso": "PROC-DEMO-006",
            "nro_contrato_sicac": "SICAC-DEMO-06",
            "nro_contrato_sap": "SAP-DEMO-06",
            "id_empresa": 2,
            "tiempo_ejecucion": "120 DIAS",
            "monto_adjudicado_bs": 6120000.00,
            "monto_adjudicado_usd": 144000.00,
            "fecha_firma_contrato": "2026-06-12",
            "observaciones": "Registro ficticio usado en el formulario.",
            "notas": "Todos los nombres e identificadores son de demostracion.",
        },
    ]
    insert_rows(connection, "expedientes", examples)

    # Expediente con SOLO texto libre (sin documentos de catalogo): la captura
    # de documentos debe mostrar unicamente la entrada libre, sin separador.
    insert_rows(connection, "expedientes", [
        {
            **common,
            "id_expediente": 7,
            "solped": "EXP-TEXTO-LIBRE-1",
            "id_gerencia": 2,
            "id_superintendencia": 2,
            "presupuesto_base_usd": 60000.00,
            "presupuesto_base_bs": 2550000.00,
            "descripcion_proceso": "Expediente demo con documento de texto libre",
            "nro_acta_apertura": "ACT-TXT-01",
            "nro_resolucion_jd": None,
            "id_estatus": 1,
            "fecha_recibido": "2026-06-05",
            "fecha_devuelto": None,
            "nro_proceso": "PROC-TXT-001",
            "nro_contrato_sicac": None,
            "nro_contrato_sap": None,
            "id_empresa": None,
            "tiempo_ejecucion": "40 DIAS",
            "monto_adjudicado_bs": None,
            "monto_adjudicado_usd": None,
            "fecha_firma_contrato": None,
            "observaciones": "No tiene documentos de catalogo asociados.",
            "notas": "Solo texto libre para la captura.",
            "documentos_texto": "OFICIO DD-2026-0041 / ANEXO DE INFORME TECNICO / COMUNICACION INTERNA 023",
        },
    ])

    # Expedientes que se eliminaran de verdad y quedaran en la papelera con
    # su snapshot (mismo formato que guarda EliminarFilas en app.go).
    insert_rows(connection, "expedientes", [
        {
            **common,
            "id_expediente": 8,
            "solped": "EXP-PAPELERA-1",
            "id_gerencia": 4,
            "id_superintendencia": 8,
            "presupuesto_base_usd": 98000.00,
            "presupuesto_base_bs": 4165000.00,
            "descripcion_proceso": "Expediente eliminado de demostracion",
            "nro_acta_apertura": "ACT-PAP-01",
            "nro_resolucion_jd": "RES-PAP-01",
            "id_estatus": 2,
            "fecha_recibido": "2026-05-25",
            "fecha_devuelto": "2026-05-29",
            "nro_proceso": "PROC-PAP-001",
            "nro_contrato_sicac": "SICAC-PAP-01",
            "nro_contrato_sap": "SAP-PAP-01",
            "id_empresa": 1,
            "tiempo_ejecucion": "60 DIAS",
            "monto_adjudicado_bs": 3915000.00,
            "monto_adjudicado_usd": 92000.00,
            "fecha_firma_contrato": "2026-06-04",
            "observaciones": "Borrado para demostrar la papelera.",
            "notas": "Aparece en el modal con boton Restaurar.",
        },
        {
            **common,
            "id_expediente": 9,
            "solped": "EXP-PAPELERA-2",
            "id_gerencia": 7,
            "id_superintendencia": 11,
            "presupuesto_base_usd": 27000.00,
            "presupuesto_base_bs": 1147500.00,
            "descripcion_proceso": "Segundo expediente eliminado de demostracion",
            "nro_acta_apertura": "ACT-PAP-02",
            "nro_resolucion_jd": None,
            "id_estatus": 1,
            "fecha_recibido": "2026-06-08",
            "fecha_devuelto": None,
            "nro_proceso": "PROC-PAP-002",
            "nro_contrato_sicac": None,
            "nro_contrato_sap": None,
            "id_empresa": None,
            "tiempo_ejecucion": "30 DIAS",
            "monto_adjudicado_bs": None,
            "monto_adjudicado_usd": None,
            "fecha_firma_contrato": None,
            "observaciones": "Segundo registro de la papelera.",
            "notas": "Con un documento de catalogo.",
        },
    ])
    connection.execute(
        "INSERT OR IGNORE INTO cat_documento (id, nombre, modulo) VALUES (40, 'DESCRIPCIÓN DEL PROCESO', 'expedientes')"
    )
    connection.executemany(
        "INSERT INTO expediente_documentos(id_expediente, id_documento) VALUES (?, ?)",
        [
            (1, 40), (1, 18), (2, 20), (2, 19), (3, 12), (3, 5),
            (4, 14), (5, 8), (5, 6), (6, 40), (6, 18), (6, 20),
            (8, 40), (8, 18), (9, 20),
        ],
    )
    connection.execute(
        """INSERT INTO expediente_frentes_adicionales
           (id_expediente, orden, id_empresa, monto_adjudicado_bs, monto_adjudicado_usd)
           VALUES (8, 2, 2, 152000.00, 3600.00)"""
    )
    connection.execute(
        """UPDATE historial_movimientos
           SET documentos = COALESCE((
               SELECT GROUP_CONCAT(d.nombre, ' / ')
               FROM expediente_documentos ed
               JOIN cat_documento d ON d.id = ed.id_documento
               WHERE ed.id_expediente = historial_movimientos.id_expediente
           ), ''), fecha_creacion = ?""",
        (FIXED_DATE,),
    )

    seed_papelera_demo(connection)
    seed_modulos_demo(connection)

    connection.execute("INSERT INTO ruta_procesos_hoja(id, nombre) VALUES (1, 'JUNIO 2026 - DEMO')")
    connection.execute(
        """INSERT INTO ruta_procesos_junta(id, id_hoja, numero, consecutiva, fecha, nombre)
           VALUES (1, 1, 24, 1, '2026-06-18', 'JUNTA DEMOSTRACION')"""
    )
    connection.executemany(
        """INSERT INTO ruta_procesos_junta_semana
           (id, id_junta, numero, fecha_inicio, fecha_fin) VALUES (?, 1, ?, ?, ?)""",
        [
            (1, 1, "2026-06-15", "2026-06-19"),
            (2, 2, "2026-06-22", "2026-06-26"),
        ],
    )
    connection.executemany(
        """INSERT INTO ruta_procesos_junta_proceso
           (id, id_junta, numero, proceso) VALUES (?, 1, ?, ?)""",
        [
            (1, 1, "PROCESO DEMO ALFA"),
            (2, 2, "PROCESO DEMO BETA"),
            (3, 3, "PROCESO DEMO GAMMA"),
            (4, 4, "PROCESO DEMO DELTA"),
        ],
    )
    connection.executemany(
        """INSERT INTO ruta_procesos_junta_leyenda
           (id, id_junta, id_leyenda, orden) VALUES (?, 1, ?, ?)""",
        [(1, 1, 1), (2, 2, 2), (3, 6, 3), (4, 8, 4)],
    )
    connection.executemany(
        """INSERT INTO ruta_procesos_cronograma
           (id, id_junta_proceso, fecha, id_leyenda, nota) VALUES (?, ?, ?, ?, ?)""",
        [
            (1, 1, "2026-06-15", 1, "Revision inicial ficticia"),
            (2, 1, "2026-06-16", 2, "Inicio de demostracion"),
            (3, 1, "2026-06-22", 6, "Analisis tecnico sintetico"),
            (4, 2, "2026-06-17", 2, "Inicio programado"),
            (5, 2, "2026-06-18", 6, "Evaluacion de ejemplo"),
            (6, 2, "2026-06-23", 8, "Resultado ficticio"),
            (7, 3, "2026-06-19", 1, "Preparacion"),
            (8, 3, "2026-06-24", 6, "Revision"),
            (9, 4, "2026-06-25", 8, "Cierre de demostracion"),
        ],
    )


def validate_demo(connection):
    validate_database(connection)
    if connection.execute("PRAGMA foreign_keys").fetchone()[0] != 1:
        raise RuntimeError("PRAGMA foreign_keys no esta activo")
    expected = {
        "expedientes": 7,
        "papelera": 2,
        "req_materiales": 1,
        "memorandums": 1,
        "recobros": 1,
        "valuaciones": 1,
        "aprobacion_jd": 1,
        "certificacion_bdu": 1,
        "vacaciones": 1,
        "reposos_medicos": 1,
        "ruta_procesos_hoja": 1,
        "ruta_procesos_junta": 1,
        "ruta_procesos_junta_proceso": 4,
        "ruta_procesos_cronograma": 9,
    }
    for table, count in expected.items():
        actual = connection.execute(f"SELECT COUNT(*) FROM {table}").fetchone()[0]
        if actual != count:
            raise RuntimeError(f"{table}: se esperaban {count} filas, se obtuvieron {actual}")


def generate(output):
    output = output.resolve()
    output.parent.mkdir(parents=True, exist_ok=True)
    temporary = output.with_name(f".{output.name}.tmp")
    temporary.unlink(missing_ok=True)
    connection = None
    try:
        connection = sqlite3.connect(temporary)
        connection.execute("PRAGMA page_size = 4096")
        apply_schema_and_migrations(connection)
        with connection:
            seed_demo(connection)
        connection.execute("VACUUM")
        connection.execute("PRAGMA journal_mode = DELETE")
        validate_demo(connection)
        connection.close()
        connection = None
        os.replace(temporary, output)
        os.chmod(output, 0o644)
    finally:
        if connection is not None:
            connection.close()
        temporary.unlink(missing_ok=True)
    return output


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    args = parser.parse_args()
    output = generate(args.output)
    print(f"BD demo: {output}")
    print(f"Esquema: {SCHEMA_VERSION}; integrity_check: ok; foreign_key_check: ok")


if __name__ == "__main__":
    main()
