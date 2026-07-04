#!/usr/bin/env python3
"""Lista el catalogo de documentos de una BD agrupado por modulo y lo deja en un txt.

Uso:
    python3 scripts/listar_documentos.py [--db data/expedientes.db] [--output documentos_por_modulo.txt]
"""

import argparse
import sqlite3

MODULOS = {
    "expedientes": "Control Docs. Presidencia",
    "requisiciones": "Requisición de Materiales",
    "memorandums": "Memorándums",
    "recobros": "Recobros",
    "valuaciones": "Valuaciones",
    "aprobacion_jd": "Aprobación JD",
    "certificacion_bdu": "Certificación BDU",
    "vacaciones": "Vacaciones",
    "reposos_medicos": "Reposos Médicos",
    "global": "Global",
}


def main():
    parser = argparse.ArgumentParser(description="Lista el catálogo de documentos por módulo")
    parser.add_argument("--db", default="data/expedientes.db", help="ruta de la BD (por defecto data/expedientes.db)")
    parser.add_argument("--output", default="documentos_por_modulo.txt", help="archivo txt de salida")
    args = parser.parse_args()

    con = sqlite3.connect(args.db)
    rows = con.execute(
        "SELECT id, nombre, COALESCE(modulo, '') FROM cat_documento ORDER BY modulo, nombre COLLATE NOCASE"
    ).fetchall()
    con.close()

    grupos = {}
    for ident, nombre, modulo in rows:
        grupos.setdefault(modulo, []).append((ident, nombre))

    lineas = [
        f"CATÁLOGO DE DOCUMENTOS",
        f"Base de datos: {args.db}",
        f"Total: {len(rows)} documentos",
        "",
    ]
    for modulo in sorted(grupos, key=lambda m: (m == "global", m)):
        nombre_mod = MODULOS.get(modulo, modulo or "SIN MÓDULO")
        lineas.append(f"=== {nombre_mod} ({len(grupos[modulo])}) ===")
        for ident, nombre in grupos[modulo]:
            lineas.append(f"{ident:>4}. {nombre}")
        lineas.append("")

    with open(args.output, "w", encoding="utf-8") as f:
        f.write("\n".join(lineas))
    print(f"Escrito en {args.output} ({len(rows)} documentos, {len(grupos)} módulos)")


if __name__ == "__main__":
    main()
