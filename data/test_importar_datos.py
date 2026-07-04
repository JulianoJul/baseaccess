import json
import os
import sqlite3
import tempfile
import unittest
from unittest import mock

import openpyxl

from data.importar_datos import (
    ImportReport,
    MIGRATIONS,
    SCHEMA_VERSION,
    apply_schema_and_migrations,
    date_value,
    import_database,
    import_sheet,
    number,
    split_recobro_fechas,
)


class ImportarDatosTest(unittest.TestCase):
    def setUp(self):
        self.con = sqlite3.connect(":memory:")
        apply_schema_and_migrations(self.con)

    def tearDown(self):
        self.con.close()

    def test_normaliza_numeros_localizados_y_fechas_invalidas(self):
        self.assertEqual(number("USD 1.234,56"), 1234.56)
        self.assertEqual(number("1,234.56"), 1234.56)
        self.assertEqual(number("(25,50)"), -25.5)
        self.assertIsNone(number("NO PRESENTO"))
        self.assertEqual(date_value("02/11/2025"), "2025-11-02")
        self.assertIsNone(date_value("22/24/2026"))

    def test_descubre_y_aplica_todas_las_migraciones(self):
        self.assertEqual(
            [version for version, _ in MIGRATIONS],
            list(range(1, SCHEMA_VERSION + 1)),
        )
        self.assertEqual(self.con.execute("PRAGMA user_version").fetchone()[0], SCHEMA_VERSION)
        indexes = {
            row[0]
            for row in self.con.execute(
                "SELECT name FROM sqlite_master WHERE type = 'index'"
            )
        }
        self.assertIn("idx_ruta_cronograma_leyenda", indexes)
        self.assertIn("idx_ruta_junta_leyenda_leyenda", indexes)

    def test_recobros_conserva_costo_y_no_infiere_componentes(self):
        ws = openpyxl.Workbook().active
        assert ws is not None
        ws.title = "RECOBROS"
        ws.append([
            "N", "GERENCIA", "SUPERINTENDENCIA", "DOCUMENTO", "ASUNTO MEMORANDUM",
            "SERVICIOS", "BENEFICIOS", "(-) NOTA DE DEBITO (REVERSO)",
            "COSTO DEL SERVICIO $", "OBSERVACIONES HISTORIAL", "HISTORIAL",
            "OBSERVACIONES",
        ])
        ws.append([1, "TECNICA", "PERFORACION", "REC-1", "Completo", "1.000,50", "20,25", "5,00", 99, "historica", "historial", "nota actual"])
        ws.append([2, "TECNICA", "PERFORACION", "REC-2", "Componentes faltantes", None, 20, None, "55,75", "historica", "historial", None])
        ws.append([3, "TECNICA", "PERFORACION", "REC-3", "Sin costo", 10, 5, 2, None, None, None, None])
        report = ImportReport()

        self.assertEqual(import_sheet(self.con, ws, "recobros", {}, report), 3)
        rows = self.con.execute(
            "SELECT servicios, beneficios, nota_debito_reverso, costo_servicio_usd, observaciones, notas "
            "FROM recobros ORDER BY id_recobro"
        ).fetchall()
        self.assertEqual(rows[0], (1000.5, 20.25, 5.0, 99.0, None, "nota actual"))
        self.assertEqual(rows[1], (None, 20.0, None, 55.75, None, None))
        self.assertEqual(rows[2], (10.0, 5.0, 2.0, None, None, None))
        self.assertEqual(report.issues, [])
        # El costo es manual: se guarda tal cual y puede divergir de la formula.
        self.con.execute("UPDATE recobros SET costo_servicio_usd = 999 WHERE id_recobro = 2")

    def test_recobros_divide_periodos_y_normaliza_fechas(self):
        ws = openpyxl.Workbook().active
        assert ws is not None
        ws.title = "RECOBROS"
        ws.append([
            "N", "GERENCIA", "SUPERINTENDENCIA", "DOCUMENTO", "ASUNTO MEMORANDUM",
            "FECHA DE INICIO", "FECHA FINAL", "SERVICIOS", "BENEFICIOS",
            "(-) NOTA DE DEBITO (REVERSO)", "COSTO DEL SERVICIO $",
            "OBSERVACIONES HISTORIAL", "HISTORIAL", "OBSERVACIONES",
        ])
        ws.append([1, "TECNICA", "PERFORACION", "REC-1", "Varios periodos",
                   "02/03/2026 / 10/03/2026 / 20/03/2026", "05/03/2026 / 12/03/2026",
                   10, 5, 2, 13, None, None, None])
        ws.append([2, "TECNICA", "PERFORACION", "REC-2", "Fecha parcial",
                   "02/03/2026 / 22/24/2026", "05/03/2026", 10, 5, 2, 13, None, None, None])
        report = ImportReport()

        self.assertEqual(import_sheet(self.con, ws, "recobros", {}, report), 2)
        self.assertEqual(
            self.con.execute(
                "SELECT fecha_inicio, fecha_final, fechas_adicionales FROM recobros ORDER BY id_recobro"
            ).fetchall(),
            [
                (
                    "2026-03-02", "2026-03-05",
                    '[{"fecha_inicio": "2026-03-10", "fecha_final": "2026-03-12"}, '
                    '{"fecha_inicio": "2026-03-20", "fecha_final": null}]',
                ),
                ("2026-03-02", "2026-03-05", '[{"fecha_inicio": null, "fecha_final": null}]'),
            ],
        )
        self.assertEqual(
            sorted(issue["tipo"] for issue in report.issues),
            ["fecha_invalida", "fechas_multiples", "fechas_multiples"],
        )
        for table in ("recobros", "hist_recobros"):
            columns = {row[1] for row in self.con.execute(f"PRAGMA table_info({table})")}
            self.assertIn("fechas_adicionales", columns)

    def test_split_recobro_fechas_un_periodo_no_genera_adicionales(self):
        data = {}
        report = ImportReport()
        fields = {"fecha_inicio": 0, "fecha_final": 1}
        split_recobro_fechas(
            data,
            ["02/03/2026", "05/03/2026"],
            fields, report, "RECOBROS", 3,
        )
        self.assertEqual(data, {})
        self.assertEqual(report.issues, [])

    def test_split_recobro_fechas_limita_a_10_periodos_sin_descarte(self):
        data = {}
        report = ImportReport()
        fields = {"fecha_inicio": 0, "fecha_final": 1}
        periodos = [f"{dia:02d}/03/2026" for dia in range(1, 11)]
        inicio = " / ".join(periodos)
        final = " / ".join(periodos)
        split_recobro_fechas(data, [inicio, final], fields, report, "RECOBROS", 3)
        self.assertEqual(data["fecha_inicio"], "2026-03-01")
        self.assertEqual(data["fecha_final"], "2026-03-01")
        self.assertEqual(len(json.loads(data["fechas_adicionales"])), 9)
        self.assertEqual(
            [issue["tipo"] for issue in report.issues],
            ["fechas_multiples"],
        )
        self.assertEqual(
            report.issues[0]["detalle"],
            "10 periodos separados por ' / '; 9 guardados como adicionales",
        )

    def test_split_recobro_fechas_descarta_periodos_extra(self):
        data = {}
        report = ImportReport()
        fields = {"fecha_inicio": 0, "fecha_final": 1}
        periodos = [f"{dia:02d}/03/2026" for dia in range(1, 12)]
        inicio = " / ".join(periodos)
        split_recobro_fechas(data, [inicio, inicio], fields, report, "RECOBROS", 7)
        self.assertEqual(len(json.loads(data["fechas_adicionales"])), 9)
        descartes = [issue for issue in report.issues if issue["tipo"] == "periodos_descartados"]
        self.assertEqual(len(descartes), 1)
        self.assertEqual(descartes[0]["fila"], 7)
        self.assertEqual(descartes[0]["detalle"], "celda con 11 periodos; se conservaron 10; 1 descartado")
        self.assertEqual(
            sorted(issue["tipo"] for issue in report.issues),
            ["fechas_multiples", "periodos_descartados"],
        )

    def test_valuaciones_acepta_encabezado_de_dos_niveles(self):
        ws = openpyxl.Workbook().active
        assert ws is not None
        ws.title = "VALUACIONES"
        ws.append([
            "N", "GERENCIA", "SUPERINTENDENCIA", "DOCUMENTO", "MONTO VALUACION",
            "PERIODO VALUACIONES", None,
        ])
        ws.append([None, None, None, None, None, "DESDE", "HASTA"])
        ws.append([1, "OPERACIONES", "OPERACION DE PRODUCCION", "VAL-1", "1.250,75", "13/10/2025", "19/10/2025"])

        count = import_sheet(self.con, ws, "valuaciones", {}, ImportReport())

        self.assertEqual(count, 1)
        self.assertEqual(
            self.con.execute(
                "SELECT periodo_valuacion_desde, periodo_valuacion_hasta, monto_valuacion FROM valuaciones"
            ).fetchone(),
            ("2025-10-13", "2025-10-19", 1250.75),
        )

    def test_fallo_no_sobrescribe_base_existente(self):
        with tempfile.TemporaryDirectory() as directory:
            db_path = os.path.join(directory, "destino.db")
            dump_path = os.path.join(directory, "destino.sql")
            original = b"base-valida-existente"
            with open(db_path, "wb") as stream:
                stream.write(original)

            with self.assertRaises(FileNotFoundError):
                import_database(os.path.join(directory, "no-existe.xlsx"), db_path, dump_path)

            with open(db_path, "rb") as stream:
                self.assertEqual(stream.read(), original)
            self.assertFalse(os.path.exists(dump_path))

    def test_fallo_del_dump_no_publica_ningun_destino(self):
        workbook = openpyxl.Workbook()
        default = workbook.active
        assert default is not None
        workbook.remove(default)
        sheets = {
            "CONTROL_DE_DOCS_PRES_2026": ["N", "GERENCIA", "DOCUMENTO", "DESCRIPCION DEL PROCESO"],
            "REQUISICION_DE_MATERIALES": ["N", "GERENCIA", "DOCUMENTO", "DESCRIPCION DE MATERIALES"],
            "MEMORANDUM_DECISION_DE_GERENCIA": ["N", "GERENCIA", "DOCUMENTO", "ASUNTO MEMORANDUM"],
            "RECOBROS": ["N", "GERENCIA", "DOCUMENTO", "ASUNTO MEMORANDUM", "COSTO DEL SERVICIO"],
            "VALUACIONES": ["N", "GERENCIA", "DOCUMENTO", "MONTO VALUACION", "DESDE", "HASTA"],
            "PARA_APROBACION_JD": ["N", "GERENCIA", "DOCUMENTO", "DESCRIPCION DEL PROCESO"],
            "CERTIFICACION_BDU": ["N", "GERENCIA", "DOCUMENTO", "MONTO DEL CONTRATO"],
            "VACACIONES": ["N", "GERENCIA", "DOCUMENTO", "ANO", "DESDE", "HASTA"],
            "REPOSO_MEDICO": ["N", "GERENCIA", "DOCUMENTO", "DIAS PERIODO", "DESDE", "HASTA"],
        }
        for title, header in sheets.items():
            workbook.create_sheet(title).append(header)

        with tempfile.TemporaryDirectory() as directory:
            excel_path = os.path.join(directory, "entrada.xlsx")
            db_path = os.path.join(directory, "destino.db")
            dump_path = os.path.join(directory, "destino.sql")
            workbook.save(excel_path)
            with open(db_path, "wb") as stream:
                stream.write(b"db-anterior")
            with open(dump_path, "wb") as stream:
                stream.write(b"dump-anterior")

            with mock.patch("data.importar_datos.write_dump", side_effect=OSError("sin espacio")):
                with self.assertRaisesRegex(OSError, "sin espacio"):
                    import_database(excel_path, db_path, dump_path)

            with open(db_path, "rb") as stream:
                self.assertEqual(stream.read(), b"db-anterior")
            with open(dump_path, "rb") as stream:
                self.assertEqual(stream.read(), b"dump-anterior")


if __name__ == "__main__":
    unittest.main()
