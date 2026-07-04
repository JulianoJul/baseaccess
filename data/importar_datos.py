"""Importa el libro de control de documentos de forma atomica y validada.

OBSERVACIONES se importa exclusivamente como ``notas``. Las columnas
OBSERVACIONES HISTORIAL e HISTORIAL* pertenecen al libro y no se importan.
"""

import argparse
import datetime as dt
import json
import math
import os
import re
import sqlite3
import tempfile
import unicodedata


HERE = os.path.dirname(__file__)
DB = os.path.join(HERE, "expedientes.db")
CLEAN_DB = os.path.join(HERE, "expedientes_limpio.db")
SCHEMA_DB = os.path.join(HERE, "expedientes_schema.db")
SCHEMA_SQL = os.path.join(HERE, "expedientes_schema.sql")
EXCEL = os.path.join(HERE, "sample_control_documentos.xlsx")
SCHEMA_FILES = [
    os.path.join(HERE, "sql", "01_master_control_docs_presidencia.sql"),
    os.path.join(HERE, "sql", "02_modulos_adicionales.sql"),
    os.path.join(HERE, "sql", "03_ruta_procesos.sql"),
]
MIGRATION_DIR = os.path.join(HERE, "sql", "migrations")


def discover_migrations():
    migrations = []
    for entry in os.scandir(MIGRATION_DIR):
        match = re.fullmatch(r"(\d{3})\.sql", entry.name)
        if entry.is_file() and match:
            migrations.append((int(match.group(1)), entry.path))
    migrations.sort()
    versions = [version for version, _ in migrations]
    expected = list(range(1, versions[-1] + 1)) if versions else []
    if versions != expected:
        raise RuntimeError(f"migraciones no contiguas: {versions}")
    if not migrations:
        raise RuntimeError(f"no se encontraron migraciones en {MIGRATION_DIR}")
    return migrations


MIGRATIONS = discover_migrations()
SCHEMA_VERSION = MIGRATIONS[-1][0]

SHEETS = {
    "control_de_docs_pres_2026": "expedientes",
    "requisicion_de_materiales": "requisiciones",
    "memorandum_decision_de_gerencia": "memorandums",
    "recobros": "recobros",
    "valuaciones": "valuaciones",
    "para_aprobacion_jd": "aprobacion_jd",
    "certificacion_bdu": "certificacion_bdu",
    "vacaciones": "vacaciones",
    "reposo_medico": "reposos_medicos",
}

MODULES = {
    "expedientes": ("expedientes", "id_expediente", "expediente_documentos"),
    "requisiciones": ("req_materiales", "id_requisicion", "req_materiales_documentos"),
    "memorandums": ("memorandums", "id_memorandum", "memorandums_documentos"),
    "recobros": ("recobros", "id_recobro", "recobros_documentos"),
    "valuaciones": ("valuaciones", "id_valuacion", "valuaciones_documentos"),
    "aprobacion_jd": ("aprobacion_jd", "id_aprobacion_jd", "aprobacion_jd_documentos"),
    "certificacion_bdu": ("certificacion_bdu", "id_certificacion_bdu", "certificacion_bdu_documentos"),
    "vacaciones": ("vacaciones", "id_vacacion", "vacaciones_documentos"),
    "reposos_medicos": ("reposos_medicos", "id_reposo_medico", "reposos_medicos_documentos"),
}

# Encabezados repetidos o ambiguos se resuelven por posicion despues de
# normalizarlos. Los nombres de tabla y columna vienen solo de esta constante.
FIELD_ALIASES = {
    "n": None,
    "gerencia": "id_gerencia",
    "superintendencia": "id_superintendencia",
    "emisor": "id_emisor",
    "receptor": "id_receptor",
    "documento": "__documentos",
    "solped": "solped",
    "fecha_presupuesto_base": "fecha_presupuesto_base",
    "presupuesto_base": "presupuesto_base_usd",
    "presupuesto_base_bs": "presupuesto_base_bs",
    "tipo_de_cambio": "tipo_cambio",
    "plan_de_contrataciones": "id_plan",
    "descripcion_del_proceso": "descripcion_proceso",
    "modalidad_de_contratacion": "id_modalidad",
    "art": "id_art",
    "tipo_de_contrato": "id_tipo_contrato",
    "n_de_acta_apertura": "nro_acta_apertura",
    "cantidad_de_frentes": "cantidad_frentes",
    "n_resolucion_de_junta_directiva": "nro_resolucion_jd",
    "estatus_detalle": "id_estatus",
    "observaciones_historial": None,
    "historial": None,
    "historial_completo": None,
    "fecha_recibido": "fecha_recibido",
    "fecha_devuelto": "fecha_devuelto",
    "numero_de_proceso": "nro_proceso",
    "resultados_del_proceso": "id_resultado",
    "numero_contrato_sicac": "nro_contrato_sicac",
    "numero_contrato_sap": "nro_contrato_sap",
    "empresa_adjudicada": "id_empresa",
    "tiempo_de_ejecucion": "tiempo_ejecucion",
    "monto_adjudicado_bs": "monto_adjudicado_bs",
    "monto_adjudicado_usd": "monto_adjudicado_usd",
    "fecha_firma_del_contrato": "fecha_firma_contrato",
    "observaciones": "notas",
    "descripcion_de_materiales": "descripcion_materiales",
    "serial_del_equipo": "serial_equipo",
    "pase_sicesma": "pase_sicesma",
    "observaciones_de_la_entrega": "observaciones_entrega",
    "asunto_memorandum_decision_de_gerencia": "asunto",
    "asunto_memorandum": "asunto",
    "fecha_de_inicio": "fecha_inicio",
    "fecha_final": "fecha_final",
    "servicios": "servicios",
    "beneficios": "beneficios",
    "nota_de_debito_reverso": "nota_debito_reverso",
    "costo_del_servicio": "costo_servicio_usd",
    "presupuesto_base_total": "presupuesto_base_total_usd",
    "monto_adjudicado_total": "monto_adjudicado_total_usd",
    "monto_del_contrato": "monto_contrato",
    "monto_ejecutado": "monto_ejecutado",
    "monto_pagado": "monto_pagado",
    "ano": "anio",
    "cantidad_dias": "cantidad_dias",
    "dias_periodo": "dias_periodo",
    "desde": "__desde",
    "hasta": "__hasta",
    "monto_valuacion": "monto_valuacion",
    "numero_proforma": "nro_proforma",
}

CRITICAL_FIELDS = {
    "expedientes": {"descripcion_proceso"},
    "requisiciones": {"descripcion_materiales"},
    "memorandums": {"asunto"},
    "recobros": {"asunto", "costo_servicio_usd"},
    "valuaciones": {"monto_valuacion", "__desde", "__hasta"},
    "aprobacion_jd": {"descripcion_proceso"},
    "certificacion_bdu": {"monto_contrato"},
    "vacaciones": {"anio", "__desde", "__hasta"},
    "reposos_medicos": {"dias_periodo", "__desde", "__hasta"},
}

EXPECTED_VIEWS = {
    "vw_reporte_excel_contrataciones", "vw_reporte_req_materiales",
    "vw_reporte_memorandums", "vw_reporte_recobros", "vw_reporte_valuaciones",
    "vw_reporte_aprobacion_jd", "vw_reporte_certificacion_bdu",
    "vw_reporte_vacaciones", "vw_reporte_reposos_medicos",
}

EXPECTED_TRIGGERS = {
    "trg_rec_inicial", "trg_rec_auditoria",
}

NULL_SENTINELS = {
    "", "n_a", "na", "no_aplica", "no_aplicable", "no_presenta",
    "no_presento", "no_posee", "sin_informacion", "s_i", "ninguno", "null",
}

CATALOGS = {
    "id_gerencia": "cat_gerencia", "id_superintendencia": "cat_superintendencia",
    "id_emisor": "cat_responsables", "id_receptor": "cat_responsables",
    "id_plan": "cat_plan_contratacion", "id_modalidad": "cat_modalidad",
    "id_art": "cat_art", "id_tipo_contrato": "cat_tipo_contrato",
    "id_estatus": "cat_estatus_detalle", "id_resultado": "cat_resultado_proceso",
    "id_empresa": "cat_empresas",
}

# Solo estos estatus pueden existir en el catalogo; los sinonimos del libro se
# normalizan a uno canonico y los valores desconocidos se ignoran (NULL).
ESTATUS_CANONICO = {
    "devuelto_para_correccion": "DEVUELTO PARA CORRECCIÓN",
    "devuelto_sin_firma": "DEVUELTO SIN FIRMA",
    "firmado": "FIRMADO",
    "pendiente": "PENDIENTE",
    "se_entrega_con_la_firma": "SE ENTREGA CON LA FIRMA",
    "se_entrega_con_la_modificacion": "PENDIENTE",
    "se_recibe_para_la_firma": "SE RECIBE PARA LA FIRMA",
    "entregado": "SE ENTREGA CON LA FIRMA",
    "pendiente_por_entregar": "PENDIENTE",
}

RESPONSABLE_IGNORADOS = {
    "no_aplica",
    "no_presento",
    "no_posee",
    "no_procede",
    "nadie_en_contratacion_para_recibir",
}

class ImportReport:
    def __init__(self):
        self.issues = []

    def add(self, kind, sheet, row, field, value, detail):
        self.issues.append({
            "tipo": kind, "hoja": sheet, "fila": row, "campo": field,
            "valor": text(value), "detalle": detail,
        })

    def print(self, limit=100):
        if not self.issues:
            print("Excepciones del Excel: ninguna")
            return
        print(f"Excepciones del Excel: {len(self.issues)}")
        for issue in self.issues[:limit]:
            print(
                "  [{tipo}] {hoja}!{fila} {campo}: {detalle}; valor={valor!r}".format(
                    **issue
                )
            )
        if len(self.issues) > limit:
            print(f"  ... {len(self.issues) - limit} excepciones adicionales")


def norm(value):
    value = "" if value is None else str(value)
    value = unicodedata.normalize("NFKD", value).encode("ascii", "ignore").decode()
    value = value.lower().replace("\n", " ")
    value = re.sub(r"[^a-z0-9]+", "_", value).strip("_")
    return re.sub(r"_+", "_", value)


def text(value):
    if value is None:
        return None
    value = re.sub(r"\s+", " ", str(value).replace("\n", " ")).strip()
    return value or None


def is_null_sentinel(value):
    value = text(value)
    return value is None or norm(value) in NULL_SENTINELS or value.strip() in {"-", "--"}


def responsible_value(value):
    """Normaliza un responsable compuesto al primer valor util.

    El schema actual tiene un FK por emisor/receptor. Los prefijos 01/02 del
    Excel representan responsables multiples, pero no deben convertirse en un
    nombre de catalogo literal.
    """
    value = text(value)
    if not value:
        return None
    value = re.sub(r"^\s*\d{1,2}[.)]?\s*", "", value)
    parts = re.split(r"\s+\d{1,2}[.)]?\s+(?=[A-ZÁÉÍÓÚÑ])", value)
    for part in parts:
        part = text(part)
        if part and norm(part) not in RESPONSABLE_IGNORADOS:
            return part
    return None


def date_value(value):
    if is_null_sentinel(value):
        return None
    if isinstance(value, (dt.datetime, dt.date)):
        return value.strftime("%Y-%m-%d")
    value = text(value)
    if value is None:
        return None
    for pattern in ("%d/%m/%Y", "%d/%m/%y", "%Y-%m-%d", "%d-%m-%Y", "%d-%m-%y"):
        try:
            return dt.datetime.strptime(value, pattern).strftime("%Y-%m-%d")
        except ValueError:
            pass
    return None


def number(value):
    if is_null_sentinel(value):
        return None
    if isinstance(value, (int, float)) and not isinstance(value, bool):
        return value if math.isfinite(value) else None
    value = text(value)
    if value is None:
        return None
    negative = value.startswith("(") and value.endswith(")")
    value = value.strip("() ")
    value = re.sub(r"[^0-9,.'+\-]", "", value).replace("'", "")
    if "," in value and "." in value:
        if value.rfind(",") > value.rfind("."):
            value = value.replace(".", "").replace(",", ".")
        else:
            value = value.replace(",", "")
    elif "," in value:
        value = value.replace(",", ".")
    try:
        result = float(value)
        if not math.isfinite(result):
            return None
        return -result if negative else result
    except ValueError:
        return None


def atomic_documents(value):
    if value is None:
        return []
    raw = str(value).replace("\r", "")
    if norm(raw) in {"no_aplica", "no_presento", "no_posee"}:
        return []
    # Solo separa slash/coma cuando introducen otro texto; así no rompe fechas.
    parts = re.split(r"\s+/\s+|\s*,\s*(?=[A-ZÁÉÍÓÚÑ])|\n+\s*(?=[A-ZÁÉÍÓÚÑ])", raw)
    result = []
    for part in parts:
        part = re.sub(
            r"\s*\(?\s*\d+\s+ejemplares?(?:\s+(?:de\s+)?c/?u)?\s*\)?\s*$",
            "",
            part,
            flags=re.I,
        )
        part = text(part)
        if part and norm(part) not in {"no_aplica", "no_presento", "no_posee"} and part not in result:
            result.append(part)
    return result


# Solo estos nombres entran a cat_documento; todo lo demás (números, fechas,
# códigos operativos, "(A)", períodos, etc.) queda como texto libre en documentos_texto.
DOCUMENTOS_CANONICOS = {
    "aprobacion_jd": ["PRESUPUESTO BASE"],
    "certificacion_bdu": ["CERTIFICACIÓN BDU"],
    "expedientes": [
        "ACTA DE INICIO SOLICITUD",
        "ACTA DE MODIFICACIÓN DEL CONTRATO",
        "ACTA DE OTRAS CONSIDERACIONES",
        "ACTA DE OTORGAMIENTO",
        "NOTIFICACIÓN DE ADJUDICACIÓN",
        "ACTA DE RESULTADOS DE CALIFICACIÓN Y EVALUACIÓN",
        "ACTO MOTIVADO",
        "ANÁLISIS ECONÓMICO",
        "ACTUALIZACIÓN DE PRESUPUESTO BASE",
        "ADDENDUM",
        "CONTRATO",
        "CONTRATO DE SERVICIOS",
        "DECISIÓN DE GERENCIA",
        "DECISIÓN DE GERENCIA INICIO",
        "DECISIÓN DE GERENCIA MODIFICACIÓN",
        "ESPECIFICACIONES TÉCNICAS",
        "JUSTIFICACIÓN",
        "PRESUPUESTO BASE",
        "INFORME TÉCNICO DE PRECALIFICACIÓN",
        "NOTIFICACIÓN",
        "SOLPED",
        "DESCRIPCIÓN DEL PROCESO",
        "NOTIFICACIÓN DE OTORGAMIENTO DE ADJUDICACIÓN",
        "REGULARIZACIÓN DE ANÁLISIS ECONÓMICO",
    ],
    "memorandums": [
        "DECISIÓN DE GERENCIA",
        "CERTIFICACIÓN",
        "DOCUMENTO",
        "ADDENDUM",
        "MEMORÁNDUM",
        "CARACTERIZACIÓN DE USUARIO SICESMA",
        "ACTA DE OTRAS CONSIDERACIONES",
        "NOTAS TÉCNICAS DE POZOS",
        "BONO OPERACIONAL",
        "NOTA RESUMEN APROBATORIA POR PRESUPUESTO CONTÍNUO",
        "CONTRATO ALQUILER DE OFICINAS",
        "MODIFICACIÓN DE CONTRATO",
        "PRESUPUESTO BASE",
    ],
    "recobros": [
        "RECOBRO",
        "REPORTE DE ACTIVIDADES",
        "VALUACIÓN",
        "PROFORMA DE SERVICIO DE TALADRO",
        "CUADRO RESUMEN",
        "TESTIGOS DE OBRA",
        "RESUMEN DE PARTIDAS",
    ],
    "requisiciones": ["MATERIALES REQUERIDOS", "SOLICITUD DE MATERIALES"],
    "valuaciones": ["VALUACIÓN"],
}

_CANON_NORM = {
    module: {norm(name): name for name in names}
    for module, names in DOCUMENTOS_CANONICOS.items()
}

# Variantes que el prefijo no resuelve porque el norm cambia en medio de la
# palabra (singular/plural): clave (modulo, prefijo normalizado) -> canónico.
_ALIASES_DOCUMENTOS = {
    ("expedientes", "descripcion_de_proceso"): "DESCRIPCIÓN DEL PROCESO",
    ("memorandums", "notas_tecnica_de_pozos"): "NOTAS TÉCNICAS DE POZOS",
    ("expedientes", "acta_modificacion_del_contrato"): "ACTA DE MODIFICACIÓN DEL CONTRATO",
    ("expedientes", "acta_resultados_de_calificacion_y_evaluacion"): "ACTA DE RESULTADOS DE CALIFICACIÓN Y EVALUACIÓN",
}


def canonical_documents(module, raw_text):
    """Resuelve un nombre crudo a (canonicos, detalle).

    Los canónicos alimentan cat_documento y las tablas pivote; el detalle
    (lo que sobra del nombre crudo) va como texto libre a documentos_texto.
    """
    raw_text = "" if raw_text is None else str(raw_text).strip()
    if not raw_text:
        return [], None
    key = norm(raw_text)
    canon_by_norm = _CANON_NORM.get(module, {})
    if key in canon_by_norm:
        return [canon_by_norm[key]], None
    best = None
    for norm_name, canon_name in canon_by_norm.items():
        if len(norm_name) >= 1 and key.startswith(norm_name):
            if best is None or len(norm_name) > len(best[0]):
                best = (norm_name, canon_name)
    if best is not None:
        canon_name = best[1]
        detail = raw_text[len(canon_name):].strip(" /-:.,")
        return [canon_name], (detail or None)
    for (alias_module, alias_key), canon_name in _ALIASES_DOCUMENTOS.items():
        if alias_module == module and (key == alias_key or key.startswith(alias_key)):
            detail = raw_text[len(alias_key):].strip(" /-:.,")
            return [canon_name], (detail or None)
    return [], raw_text


def catalog_id(con, table, value):
    value = text(value)
    if not value:
        return None
    if table == "cat_estatus_detalle":
        canonico = ESTATUS_CANONICO.get(norm(value))
        if canonico is None:
            return None
        value = canonico
    if table == "cat_responsables":
        value = responsible_value(value)
        if not value:
            return None
    if norm(value) in {"no_aplica", "no_presento", "no_posee", "no_procede"}:
        return None
    key = norm(value)
    rows = con.execute(f"SELECT id, nombre FROM {table}").fetchall()
    for ident, name in rows:
        if norm(name) == key:
            return ident
    # Excel antepone a veces el numero del catalogo: "7 CONTRATACION".
    stripped = re.sub(r"^\d+(?:\.\d+)?\s*", "", value)
    for ident, name in rows:
        if norm(name) == norm(stripped):
            return ident
    # El libro suele contener responsables, modalidades o empresas que aun no
    # estaban en los catalogos iniciales. Se conservan como nuevos catalogos.
    con.execute(f"INSERT OR IGNORE INTO {table} (nombre) VALUES (?)", (stripped,))
    row = con.execute(f"SELECT id FROM {table} WHERE nombre = ?", (stripped,)).fetchone()
    return row[0] if row else None


def superintendencia_id(con, value, gerencia_id):
    ident = catalog_id(con, "cat_superintendencia", value)
    if ident is not None and gerencia_id is not None:
        con.execute(
            "UPDATE cat_superintendencia SET id_gerencia = ? "
            "WHERE id = ? AND id_gerencia IS NULL",
            (gerencia_id, ident),
        )
    return ident


def headers(ws):
    for row_number in range(1, min(ws.max_row, 8) + 1):
        values = [norm(v) for v in next(ws.iter_rows(min_row=row_number, max_row=row_number, values_only=True))]
        if "gerencia" in values and "documento" in values:
            if row_number < ws.max_row:
                second = [
                    norm(v) for v in next(ws.iter_rows(
                        min_row=row_number + 1, max_row=row_number + 1, values_only=True
                    ))
                ]
                for index, subheader in enumerate(second):
                    if subheader in {"desde", "hasta"}:
                        values[index] = subheader
            return row_number, values
    raise ValueError(f"no se encontro encabezado en {ws.title}")


def field_map(header):
    result = {}
    for index, name in enumerate(header):
        field = FIELD_ALIASES.get(name)
        if field is not None:
            result.setdefault(field, index)
    return result


def insert_document(con, module, name, cache):
    key = (module, norm(name))
    if key in cache:
        return cache[key]
    row = None
    for ident, existing_name in con.execute("SELECT id, nombre FROM cat_documento WHERE modulo = ?", (module,)):
        if norm(existing_name) == key[1]:
            row = (ident,)
            break
    if row is None:
        con.execute("INSERT INTO cat_documento (nombre, modulo) VALUES (?, ?)", (name, module))
        row = (con.execute("SELECT last_insert_rowid()").fetchone()[0],)
    cache[key] = row[0]
    return row[0]


def split_recobro_fechas(data, values, fields, report, sheet, row):
    """Divide las fechas de recobros separadas por " / " en periodos.

    La primera fecha de cada columna queda en fecha_inicio/fecha_final y el
    resto viaja en fechas_adicionales (JSON de pares), estilo frentes. Cada
    fragmento se normaliza con date_value; los fragmentos invalidos se
    reportan y quedan vacíos. El total se limita a 10 periodos (1 base + 9
    adicionales); el excedente se descarta y se reporta como
    ``periodos_descartados``.
    """
    inicio_raw = values[fields["fecha_inicio"]] if "fecha_inicio" in fields else None
    final_raw = values[fields["fecha_final"]] if "fecha_final" in fields else None
    if inicio_raw is None and final_raw is None:
        return
    partes_inicio = re.split(r"\s+/\s+", str(inicio_raw)) if inicio_raw is not None else []
    partes_final = re.split(r"\s+/\s+", str(final_raw)) if final_raw is not None else []
    cantidad = max(len(partes_inicio), len(partes_final))
    if cantidad <= 1:
        return
    total = cantidad
    descartados = total - 10
    if descartados > 0:
        report.add(
            "periodos_descartados", sheet, row, "fecha_inicio/fecha_final",
            str(inicio_raw),
            f"celda con {total} periodos; se conservaron 10; "
            f"{descartados} descartado{'s' if descartados != 1 else ''}",
        )
        partes_inicio = partes_inicio[:10]
        partes_final = partes_final[:10]
        cantidad = 10

    def normalize(fragmento, campo):
        fecha = date_value(fragmento.strip())
        if fecha is None:
            report.add(
                "fecha_invalida", sheet, row, campo,
                fragmento.strip(), "periodo adicional convertido a vacío",
            )
        return fecha

    if partes_inicio:
        data["fecha_inicio"] = normalize(partes_inicio[0], "fecha_inicio")
    if partes_final:
        data["fecha_final"] = normalize(partes_final[0], "fecha_final")
    extras = []
    for i in range(1, cantidad):
        extra = {}
        if i < len(partes_inicio):
            extra["fecha_inicio"] = normalize(partes_inicio[i], "fecha_inicio")
        else:
            extra["fecha_inicio"] = None
        if i < len(partes_final):
            extra["fecha_final"] = normalize(partes_final[i], "fecha_final")
        else:
            extra["fecha_final"] = None
        extras.append(extra)
    data["fechas_adicionales"] = json.dumps(extras, ensure_ascii=False)
    report.add(
        "fechas_multiples", sheet, row, "fecha_inicio/fecha_final",
        str(inicio_raw),
        f"{total} periodos separados por ' / '; {len(extras)} guardados como adicionales",
    )


def import_sheet(con, ws, module, doc_cache, report, catalogs_only=False):
    """Importa una hoja del libro.

    Con ``catalogs_only=True`` solo crea las entradas de catalogo (incluidos
    los documentos por modulo) sin insertar registros ni historial.
    """
    header_row, header = headers(ws)
    fields = field_map(header)
    missing_headers = {"n", "gerencia", "documento"} - set(header)
    missing_fields = CRITICAL_FIELDS[module] - set(fields)
    if missing_headers or missing_fields:
        missing = sorted(missing_headers | missing_fields)
        raise ValueError(f"columnas criticas ausentes en {ws.title}: {', '.join(missing)}")
    table, id_column, rel_table = MODULES[module]
    table_info = con.execute(f"PRAGMA table_info({table})").fetchall()
    columns = [row[1] for row in table_info]
    column_types = {row[1]: row[2].upper() for row in table_info}
    importable = [c for c in columns if c != id_column]
    number_column = header.index("n")
    records = []
    rows = ws.iter_rows(min_row=header_row + 1, values_only=True)
    for excel_row, values in enumerate(rows, header_row + 1):
        row_number = text(values[number_column] if number_column < len(values) else None)
        if not row_number or not re.fullmatch(r"\d+", row_number):
            continue
        if not any(text(v) for v in values):
            continue
        data = {}
        raw_catalogs = {}
        for field, index in fields.items():
            if field.startswith("__") or field not in importable or index >= len(values):
                continue
            raw = values[index]
            value = raw
            if field.startswith("id_"):
                raw_catalogs[field] = raw
                if field == "id_superintendencia":
                    continue
                value = catalog_id(con, CATALOGS[field], raw)
            elif "DATE" in column_types[field]:
                if module == "recobros" and field in {"fecha_inicio", "fecha_final"} and "/" in text(raw):
                    # Varios periodos en una celda: los normaliza split_recobro_fechas.
                    data[field] = None
                    continue
                value = date_value(raw)
                if value is None and not is_null_sentinel(raw):
                    report.add("fecha_invalida", ws.title, excel_row, field, raw, "convertido a NULL")
            elif "REAL" in column_types[field] or "INTEGER" in column_types[field]:
                value = number(raw)
                if value is None and not is_null_sentinel(raw):
                    report.add("numero_invalido", ws.title, excel_row, field, raw, "convertido a NULL")
                elif value is not None and "INTEGER" in column_types[field]:
                    if float(value).is_integer():
                        value = int(value)
                    else:
                        report.add("entero_invalido", ws.title, excel_row, field, raw, "convertido a NULL")
                        value = None
            else:
                value = text(raw)
            data[field] = value

        if "id_superintendencia" in raw_catalogs:
            data["id_superintendencia"] = superintendencia_id(
                con, raw_catalogs["id_superintendencia"], data.get("id_gerencia")
            )
            if data["id_superintendencia"] is not None:
                parent = con.execute(
                    "SELECT id_gerencia FROM cat_superintendencia WHERE id = ?",
                    (data["id_superintendencia"],),
                ).fetchone()[0]
                if parent is not None and data.get("id_gerencia") not in {None, parent}:
                    old = data["id_gerencia"]
                    data["id_gerencia"] = parent
                    report.add(
                        "asociacion_corregida", ws.title, excel_row, "id_gerencia",
                        raw_catalogs.get("id_gerencia"),
                        f"gerencia {old} sustituida por {parent}, padre de la superintendencia",
                    )

        if module == "valuaciones":
            period_fields = (
                ("periodo_valuacion_desde", "__desde"),
                ("periodo_valuacion_hasta", "__hasta"),
            )
        elif module in {"vacaciones", "reposos_medicos"}:
            period_fields = (("fecha_desde", "__desde"), ("fecha_hasta", "__hasta"))
        else:
            period_fields = ()
        for destination, source in period_fields:
            raw = values[fields[source]]
            data[destination] = date_value(raw)
            if data[destination] is None and not is_null_sentinel(raw):
                report.add("fecha_invalida", ws.title, excel_row, destination, raw, "convertido a NULL")

        if module == "recobros":
            split_recobro_fechas(data, values, fields, report, ws.title, excel_row)

        data["fecha_creacion"] = data.get("fecha_recibido")
        data["fecha_actualizacion"] = data.get("fecha_devuelto") or data.get("fecha_recibido")
        if not data or not any(value is not None for value in data.values()):
            continue
        raw_names = atomic_documents(values[fields["__documentos"]])
        canonical_names = []
        details = []
        for raw_name in raw_names:
            canonicals, detail = canonical_documents(module, raw_name)
            for canonical in canonicals:
                if canonical not in canonical_names:
                    canonical_names.append(canonical)
            if detail is not None and detail not in canonical_names and detail not in details:
                details.append(detail)
        if details and "documentos_texto" not in data:
            data["documentos_texto"] = " / ".join(details)
        records.append((data, canonical_names, [(dict(data), list(canonical_names))]))

    if module == "expedientes":
        records = consolidate_expedientes(records)

    count = 0
    history_table = {"expedientes": "historial_movimientos", "requisiciones": "hist_req_materiales",
                     "memorandums": "hist_memorandums", "recobros": "hist_recobros",
                     "valuaciones": "hist_valuaciones", "aprobacion_jd": "hist_aprobacion_jd",
                     "certificacion_bdu": "hist_certificacion_bdu", "vacaciones": "hist_vacaciones",
                     "reposos_medicos": "hist_reposos_medicos"}[module]
    for data, canonical_names, history in records:
        if catalogs_only:
            for name in canonical_names:
                insert_document(con, module, name, doc_cache)
            continue
        cols = [c for c in importable if c in data]
        vals = [data[c] for c in cols]
        placeholders = ",".join("?" for _ in cols)
        con.execute(f"INSERT INTO {table} ({','.join(cols)}) VALUES ({placeholders})", vals)
        record_id = con.execute("SELECT last_insert_rowid()").fetchone()[0]
        for name in canonical_names:
            doc_id = insert_document(con, module, name, doc_cache)
            con.execute(f"INSERT OR IGNORE INTO {rel_table} ({id_column}, id_documento) VALUES (?, ?)", (record_id, doc_id))
        con.execute(f"DELETE FROM {history_table} WHERE id_movimiento = (SELECT MAX(id_movimiento) FROM {history_table} WHERE {id_column} = ?)", (record_id,))
        for snapshot_data, snapshot_names in history:
            insert_import_snapshot(con, module, record_id, snapshot_data, snapshot_names, doc_cache)
        count += 1
    return count


def consolidate_expedientes(records):
    """Agrupa filas conectadas por cualquier identificador del proceso."""
    identifiers = ("nro_proceso", "solped", "nro_contrato_sicac", "nro_contrato_sap")
    invalid = {"no_aplica", "no_presento", "no_posee"}
    parent = list(range(len(records)))

    def find(value):
        while parent[value] != value:
            parent[value] = parent[parent[value]]
            value = parent[value]
        return value

    def union(left, right):
        left, right = find(left), find(right)
        if left != right:
            parent[right] = left

    seen = {}
    for index, (data, _, _) in enumerate(records):
        keys = []
        for field in identifiers:
            value = text(data.get(field))
            if value and norm(value) not in invalid:
                keys.append(field + ":" + norm(value))
        budget_date = text(data.get("fecha_presupuesto_base"))
        if budget_date and norm(budget_date) not in invalid:
            for field in ("presupuesto_base_usd", "presupuesto_base_bs"):
                value = text(data.get(field))
                if value and norm(value) not in invalid:
                    keys.append("presupuesto:" + field + ":" + norm(budget_date) + ":" + norm(value))
        for key in keys:
            if key in seen:
                union(index, seen[key])
            else:
                seen[key] = index

    groups = {}
    order = []
    for index, (data, names, history) in enumerate(records):
        root = find(index)
        if root not in groups:
            groups[root] = (dict(data), list(names), [])
            order.append(root)
        merged_data, merged_names, merged_history = groups[root]
        if index != root:
            created = [v for v in (merged_data.get("fecha_creacion"), data.get("fecha_creacion")) if v]
            updated = [v for v in (merged_data.get("fecha_actualizacion"), data.get("fecha_actualizacion")) if v]
            for field, value in data.items():
                if value is not None and value != "":
                    merged_data[field] = value
            if created:
                merged_data["fecha_creacion"] = min(created)
            if updated:
                merged_data["fecha_actualizacion"] = max(updated)
        for name in names:
            if name not in merged_names:
                merged_names.append(name)
        for snapshot_data, _ in history:
            merged_history.append((dict(snapshot_data), list(merged_names)))
    return [groups[root] for root in order]


def insert_import_snapshot(con, module, record_id, data, names, doc_cache):
    table, id_column, _ = MODULES[module]
    history = {"expedientes": "historial_movimientos", "requisiciones": "hist_req_materiales",
               "memorandums": "hist_memorandums", "recobros": "hist_recobros",
               "valuaciones": "hist_valuaciones", "aprobacion_jd": "hist_aprobacion_jd",
               "certificacion_bdu": "hist_certificacion_bdu", "vacaciones": "hist_vacaciones",
               "reposos_medicos": "hist_reposos_medicos"}[module]
    history_columns = {row[1] for row in con.execute(f"PRAGMA table_info({history})")}
    columns = [id_column, "documentos"]
    values = [record_id, " / ".join(names) if names else None]
    for field, value in data.items():
        if field in history_columns and field not in columns:
            columns.append(field)
            values.append(value)
    placeholders = ",".join("?" for _ in columns)
    con.execute(f"INSERT INTO {history} ({','.join(columns)}) VALUES ({placeholders})", values)


def refresh_snapshot_documents(con, module):
    table, id_column, rel_table = MODULES[module]
    history = {"expedientes": "historial_movimientos", "requisiciones": "hist_req_materiales",
               "memorandums": "hist_memorandums", "recobros": "hist_recobros",
               "valuaciones": "hist_valuaciones", "aprobacion_jd": "hist_aprobacion_jd",
               "certificacion_bdu": "hist_certificacion_bdu", "vacaciones": "hist_vacaciones",
               "reposos_medicos": "hist_reposos_medicos"}[module]
    con.execute(f"""UPDATE {history} SET documentos = (
        SELECT GROUP_CONCAT(d.nombre, ' / ')
        FROM {rel_table} md JOIN cat_documento d ON d.id = md.id_documento
        WHERE md.{id_column} = {history}.{id_column})""")


def ensure_recobros_fechas_columns(con):
    """Guarantee fechas_adicionales in recobros/hist_recobros (migración 020).

    La 019 histórica pudo (o no) añadir la columna a recobros; hist_recobros
    nunca la tuvo. La migración 020 la usa en triggers y vista, así que se
    garantiza en ambas antes de aplicarla.
    """
    for table in ("recobros", "hist_recobros"):
        columns = {row[1] for row in con.execute(f"PRAGMA table_info({table})")}
        if "fechas_adicionales" not in columns:
            con.execute(f"ALTER TABLE {table} ADD COLUMN fechas_adicionales TEXT")


def apply_schema_and_migrations(con):
    con.execute("PRAGMA foreign_keys = OFF")
    for schema in SCHEMA_FILES:
        with open(schema, encoding="utf-8") as stream:
            con.executescript(stream.read())
    for version, migration in MIGRATIONS:
        with open(migration, encoding="utf-8") as stream:
            sql = stream.read()
        if version == 20:
            ensure_recobros_fechas_columns(con)
        con.executescript(f"BEGIN;\n{sql}\nPRAGMA user_version = {version};\nCOMMIT;")
    con.execute("PRAGMA foreign_keys = ON")


def match_sheets(workbook):
    matched = {}
    for sheet in workbook.worksheets:
        sheet_name = norm(sheet.title)
        candidates = [
            module for known_name, module in SHEETS.items()
            if sheet_name == known_name or sheet_name.startswith(known_name) or known_name.startswith(sheet_name)
        ]
        if len(set(candidates)) == 1:
            module = candidates[0]
            if module in matched:
                raise ValueError(f"hoja duplicada para {module}: {matched[module].title}, {sheet.title}")
            matched[module] = sheet
    missing = sorted(set(MODULES) - set(matched))
    if missing:
        raise ValueError(f"hojas esperadas ausentes: {', '.join(missing)}")
    return matched


def validate_database(con):
    version = con.execute("PRAGMA user_version").fetchone()[0]
    if version != SCHEMA_VERSION:
        raise RuntimeError(f"user_version esperado {SCHEMA_VERSION}, obtenido {version}")
    integrity = con.execute("PRAGMA integrity_check").fetchall()
    if integrity != [("ok",)]:
        raise RuntimeError(f"integrity_check: {integrity[:3]}")
    invalid = con.execute("PRAGMA foreign_key_check").fetchall()
    if invalid:
        raise RuntimeError(f"foreign_key_check: {invalid[:3]}")
    objects = {
        (kind, name) for kind, name in con.execute(
            "SELECT type, name FROM sqlite_master WHERE type IN ('table', 'view', 'trigger')"
        )
    }
    required_tables = {table for table, _, _ in MODULES.values()} | {
        "cat_gerencia", "cat_superintendencia", "cat_documento",
        "ruta_procesos_hoja", "app_undo_entries", "app_undo_cursors",
    }
    missing_tables = sorted(name for name in required_tables if ("table", name) not in objects)
    missing_views = sorted(name for name in EXPECTED_VIEWS if ("view", name) not in objects)
    missing_triggers = sorted(name for name in EXPECTED_TRIGGERS if ("trigger", name) not in objects)
    if missing_tables or missing_views or missing_triggers:
        raise RuntimeError(
            "esquema incompleto; "
            f"tablas={missing_tables}, vistas={missing_views}, triggers={missing_triggers}"
        )
    for view in EXPECTED_VIEWS:
        con.execute(f"SELECT * FROM {view} LIMIT 0")
    for table in ("recobros", "hist_recobros"):
        columns = {row[1] for row in con.execute(f"PRAGMA table_info({table})")}
        if "fechas_adicionales" not in columns:
            raise RuntimeError(f"columna fechas_adicionales ausente en {table}")


def write_dump(con, path):
    with open(path, "w", encoding="utf-8", newline="\n") as stream:
        for statement in con.iterdump():
            stream.write(statement)
            stream.write("\n")
        stream.write(f"PRAGMA user_version={SCHEMA_VERSION};\n")
        stream.flush()
        os.fsync(stream.fileno())


def backfill_catalog_membership(con):
    """Asocia cada valor de catálogo a la hoja activa (mecanismo de hojas).

    El importador inserta valores en los catálogos sin fila en cat_hojas; sin
    esto la app (que filtra los catálogos por hoja activa) no los mostraría en
    el gestor de catálogos ni en los formularios.
    """
    if con.execute(
        "SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'cat_hojas'"
    ).fetchone() is None:
        return
    fila = con.execute("SELECT id FROM bd_hojas WHERE activo = 1 LIMIT 1").fetchone()
    if fila is None:
        return
    hoja = fila[0]
    for catalogo in sorted(set(CATALOGS.values())):
        con.execute(
            "INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja) "
            "SELECT ?, id, ? FROM %s" % catalogo,
            (catalogo, hoja),
        )


def create_database(excel_path, db_path, sql_output=None, catalogs_only=False):
    """Crea una BD aplicando schema + migraciones.

    Con ``excel_path`` importa del libro; ``catalogs_only=True`` puebla solo
    los catalogos (documentos incluidos) sin insertar registros. Con
    ``excel_path=None`` genera solo el schema (sin filas, para diagramas).
    """
    import openpyxl

    db_path = os.path.abspath(db_path)
    sql_output = os.path.abspath(sql_output or os.path.splitext(db_path)[0] + ".sql")
    if db_path == sql_output:
        raise ValueError("la BD y el dump SQL no pueden usar la misma ruta")
    db_dir = os.path.dirname(db_path)
    sql_dir = os.path.dirname(sql_output)
    if not os.path.isdir(db_dir) or not os.path.isdir(sql_dir):
        raise FileNotFoundError("el directorio destino de la BD o del dump no existe")

    db_fd, temp_db = tempfile.mkstemp(prefix=".importar-", suffix=".db", dir=db_dir)
    os.close(db_fd)
    sql_fd, temp_sql = tempfile.mkstemp(prefix=".importar-", suffix=".sql", dir=sql_dir)
    os.close(sql_fd)
    con = None
    workbook = None
    report = ImportReport()
    try:
        con = sqlite3.connect(temp_db)
        apply_schema_and_migrations(con)
        totals = {module: 0 for module in MODULES}
        if excel_path is not None:
            workbook = openpyxl.load_workbook(excel_path, data_only=True, read_only=True)
            matched = match_sheets(workbook)
            cache = {}
            with con:
                for module in MODULES:
                    totals[module] = import_sheet(
                        con, matched[module], module, cache, report,
                        catalogs_only=catalogs_only,
                    )
        with con:
            backfill_catalog_membership(con)
        validate_database(con)
        write_dump(con, temp_sql)
        con.close()
        con = None
        os.replace(temp_sql, sql_output)
        temp_sql = None
        os.replace(temp_db, db_path)
        temp_db = None
        return totals, report
    finally:
        if workbook is not None:
            workbook.close()
        if con is not None:
            con.close()
        for path in (temp_db, temp_sql):
            if path and os.path.exists(path):
                os.remove(path)


def import_database(excel_path, db_path, sql_output=None):
    """Importa el Excel completo: registros + catalogos."""
    return create_database(excel_path, db_path, sql_output)


def clean_database(db_path, sql_output=None, excel_path=None):
    """Genera una BD limpia: schema + catalogos completos (del Excel), sin registros."""
    return create_database(excel_path or EXCEL, db_path, sql_output, catalogs_only=True)


def schema_database(db_path, sql_output=None):
    """Genera una BD solo con el esquema: schema + migraciones, sin filas.

    Para diagramas de tablas/vistas/triggers.
    """
    return create_database(None, db_path, sql_output)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--db", default=DB)
    parser.add_argument("--db-clean", default=CLEAN_DB)
    parser.add_argument("--excel", default=EXCEL)
    parser.add_argument("--sql-output", help="ruta del respaldo SQL de la BD con datos; por defecto junto a la BD")
    parser.add_argument("--sql-output-clean", help="ruta del respaldo SQL de la BD limpia; por defecto junto a la BD")
    parser.add_argument("--clean-only", action="store_true", help="genera solo la BD limpia (sin registros)")
    parser.add_argument("--data-only", action="store_true", help="genera solo la BD con datos")
    parser.add_argument("--schema", action="store_true", help="genera solo el esquema (tablas/vistas/triggers, sin filas) para diagramas")
    parser.add_argument("--db-schema", default=SCHEMA_DB, help="ruta de la BD de solo esquema (por defecto junto a la BD, archivo aparte)")
    parser.add_argument("--sql-output-schema", default=SCHEMA_SQL, help="ruta del respaldo SQL del esquema (por defecto junto a la BD)")
    args = parser.parse_args()

    if args.schema:
        totals, report = schema_database(args.db_schema, args.sql_output_schema)
        print("Esquema generado:", ", ".join(f"{k}={v}" for k, v in totals.items()))
        print("Base de datos (schema):", os.path.abspath(args.db_schema))
        print("Respaldo SQL:", os.path.abspath(args.sql_output_schema))
        report.print()
        return

    if not args.data_only:
        totals, report = clean_database(args.db_clean, args.sql_output_clean, args.excel)
        print("BD limpia generada:", ", ".join(f"{k}={v}" for k, v in totals.items()))
        print("Base de datos limpia:", os.path.abspath(args.db_clean))
        print("Respaldo SQL limpio:", os.path.abspath(args.sql_output_clean or os.path.splitext(args.db_clean)[0] + ".sql"))
        report.print()

    if not args.clean_only:
        totals, report = import_database(args.excel, args.db, args.sql_output)
        print("Importacion completada:", ", ".join(f"{k}={v}" for k, v in totals.items()))
        print("Base de datos:", os.path.abspath(args.db))
        print("Respaldo SQL:", os.path.abspath(args.sql_output or os.path.splitext(args.db)[0] + ".sql"))
        report.print()


if __name__ == "__main__":
    main()
