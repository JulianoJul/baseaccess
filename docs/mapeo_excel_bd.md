# Mapeo Excel → Vista (exportación)

## Reglas generales

| Excel | Destino del importador |
|-------|-------|
| OBSERVACIONES | `notas`: nota actual del registro |
| OBSERVACIONES HISTORIAL | No se importa como historial ni como observacion actual |
| HISTORIAL / HISTORIAL COMPLETO | No se importa como texto ni se transforma en snapshots |

Los snapshots de las tablas `hist_*` creados por la aplicacion despues de la
importacion son la fuente de auditoria para cambios posteriores. No se intentara
reconstruir un historial retrospectivo a partir de las columnas acumuladas del
Excel.

El importador ya asigna `OBSERVACIONES` exclusivamente a `notas` y omite las
columnas historicas del Excel.

> **Nota:** El importador produce dos bases: la cargada (registros) y la limpia
> (solo catalogos, incluidos los del Excel). Vease [Reglas de
> importacion](#reglas-de-importacion).

> **Nota:** Las vistas SQL renombran columnas mediante alias. Por ejemplo, `g.nombre AS gerencia`. El `OrdenExcel` en `app.go` usa estos nombres de vista, no los de tabla.

## Orden de columnas por módulo

El orden listado corresponde al de las hojas del libro de entrada (por ejemplo, el generado por `data/generate_sample_excel.py`).

### Expedientes (Control Docs. Presidencia)
```
N°                          → id_expediente
GERENCIA                    → gerencia
SUPERINTENDENCIA            → superintendencia
EMISOR                      → emisor
DOCUMENTO                   → documentos (documentos atomicos en tabla pivote)
SOLPED                      → solped
FECHA PRESUPUESTO BASE      → fecha_presupuesto_base
PRESUPUESTO BASE ($.)       → presupuesto_base_usd
TIPO DE CAMBIO              → tipo_cambio
PRESUPUESTO BASE (Bs.)      → presupuesto_base_bs
PLAN DE CONTRATACIONES      → plan_contrataciones
DESCRIPCIÓN DEL PROCESO     → descripcion_proceso
Modalidad de Contratación   → modalidad_contratacion
ART                         → art
TIPO DE CONTRATO            → tipo_contrato
N° DE ACTA APERTURA         → nro_acta_apertura
CANTIDAD DE FRENTES         → cantidad_frentes
N° RESOLUCIÓN JD            → nro_resolucion_jd
ESTATUS DETALLE             → estatus_detalle
OBSERVACIONES HISTORIAL
  + HISTORIAL COMPLETO      → no importado
FECHA RECIBIDO              → fecha_recibido
FECHA DEVUELTO              → fecha_devuelto
RECEPTOR                    → receptor
NUMERO DE PROCESO           → nro_proceso
RESULTADOS DEL PROCESO      → resultados_proceso
NÚMERO CONTRATO SICAC       → nro_contrato_sicac
NÚMERO CONTRATO SAP         → nro_contrato_sap
EMPRESA ADJUDICADA          → empresa_adjudicada
TIEMPO DE EJECUCIÓN         → tiempo_ejecucion
MONTO ADJUDICADO (BS.)      → monto_adjudicado_bs
MONTO ADJUDICADO (USD)      → monto_adjudicado_usd
FECHA FIRMA DEL CONTRATO    → fecha_firma_contrato
OBSERVACIONES               → notas
```

### Requisición de Materiales
```
N°                          → id_requisicion
GERENCIA                    → gerencia
SUPERINTENDENCIA            → superintendencia
EMISOR                      → emisor
DOCUMENTO                   → documentos (tabla pivote)
DESCRIPCIÓN DE MATERIALES   → descripcion_materiales
SERIAL DEL EQUIPO           → serial_equipo
PASE SICESMA                → pase_sicesma
ESTATUS DETALLE             → estatus_detalle
OBSERVACIONES DE LA ENTREGA → observaciones_entrega
HISTORIAL                   → no importado
FECHA RECIBIDO              → fecha_recibido
FECHA DEVUELTO              → fecha_devuelto
RECEPTOR                    → receptor
OBSERVACIONES               → notas
```

### Memorándums
```
N°                          → id_memorandum
GERENCIA                    → gerencia
SUPERINTENDENCIA            → superintendencia
EMISOR                      → emisor
DOCUMENTO                   → documentos (tabla pivote)
ASUNTO MEMORÁNDUM / DECISIÓN → asunto
ESTATUS DETALLE             → estatus_detalle
OBSERVACIONES HISTORIAL
  + HISTORIAL               → no importado
FECHA RECIBIDO              → fecha_recibido
FECHA DEVUELTO              → fecha_devuelto
RECEPTOR                    → receptor
OBSERVACIONES               → notas
```

### Recobros
```
N°                          → id_recobro
GERENCIA                    → gerencia
SUPERINTENDENCIA            → superintendencia
EMISOR                      → emisor
DOCUMENTO                   → documentos (tabla pivote)
ASUNTO MEMORÁNDUM           → asunto
FECHA DE INICIO             → fecha_inicio
FECHA FINAL                 → fecha_final
SERVICIOS                   → servicios
BENEFICIOS                  → beneficios
(-) NOTA DE DEBITO (REVERSO) → nota_debito_reverso
COSTO DEL SERVICIO $        → costo_servicio_usd
ESTATUS DETALLE             → estatus_detalle
OBSERVACIONES HISTORIAL
  + HISTORIAL               → no importado
FECHA RECIBIDO              → fecha_recibido
FECHA DEVUELTO              → fecha_devuelto
RECEPTOR                    → receptor
OBSERVACIONES               → notas
```

`costo_servicio_usd` es un valor manual e independiente: se normaliza si viene
informado, puede ser negativo y permanece `NULL` si la celda está vacía. No se
calcula ni se infiere a partir de Servicios, Beneficios o Nota de Débito.

Las columnas Fecha de Inicio y Fecha Final pueden contener períodos separados
por ` / `. El primer par se guarda en `fecha_inicio`/`fecha_final`; los pares
restantes se guardan alineados en `fechas_adicionales`. Se admiten hasta diez
períodos totales, se conservan posiciones vacías y el reporte identifica fechas
inválidas o períodos descartados por exceso.

### Valuaciones
```
N°                          → id_valuacion
GERENCIA                    → gerencia
SUPERINTENDENCIA            → superintendencia
EMISOR                      → emisor
DOCUMENTO                   → documentos (tabla pivote)
SOLPED                      → solped
PRESUPUESTO BASE (Bs.)      → presupuesto_base_bs
PRESUPUESTO BASE ($.)       → presupuesto_base_usd
TIPO DE CAMBIO              → tipo_cambio
DESCRIPCIÓN DEL PROCESO     → descripcion_proceso
ESTATUS DETALLE             → estatus_detalle
OBSERVACIONES HISTORIAL
  + HISTORIAL COMPLETO      → no importado
FECHA RECIBIDO              → fecha_recibido
FECHA DEVUELTO              → fecha_devuelto
RECEPTOR                    → receptor
NUMERO DE PROCESO           → nro_proceso
NÚMERO CONTRATO SICAC       → nro_contrato_sicac
NÚMERO CONTRATO SAP         → nro_contrato_sap
EMPRESA ADJUDICADA          → empresa_adjudicada
TIEMPO DE EJECUCIÓN         → tiempo_ejecucion
MONTO ADJUDICADO (BS.)      → monto_adjudicado_bs
MONTO ADJUDICADO (USD)      → monto_adjudicado_usd
PERÍODO VALUACIONES DESDE   → periodo_valuacion_desde
PERÍODO VALUACIONES HASTA   → periodo_valuacion_hasta
MONTO VALUACIÓN             → monto_valuacion
NÚMERO PROFORMA             → nro_proforma
OBSERVACIONES               → notas
```

### Aprobación JD
```
N°                          → id_aprobacion_jd
GERENCIA                    → gerencia
SUPERINTENDENCIA            → superintendencia
EMISOR                      → emisor
DOCUMENTO                   → documentos (tabla pivote)
SOLPED                      → solped
FECHA PRESUPUESTO BASE      → fecha_presupuesto_base
PRESUPUESTO BASE (Bs.)      → presupuesto_base_bs
TIPO DE CAMBIO              → tipo_cambio
PRESUPUESTO BASE ($.)       → presupuesto_base_usd
PLAN DE CONTRATACIONES      → plan_contrataciones
DESCRIPCIÓN DEL PROCESO     → descripcion_proceso
CANTIDAD DE FRENTES         → cantidad_frentes
ESTATUS DETALLE             → estatus_detalle
OBSERVACIONES HISTORIAL
  + HISTORIAL COMPLETO      → no importado
FECHA RECIBIDO              → fecha_recibido
FECHA DEVUELTO              → fecha_devuelto
RECEPTOR                    → receptor
TIEMPO DE EJECUCIÓN         → tiempo_ejecucion
OBSERVACIONES               → notas
```

### Certificación BDU
```
N°                          → id_certificacion_bdu
GERENCIA                    → gerencia
SUPERINTENDENCIA            → superintendencia
EMISOR                      → emisor
DOCUMENTO                   → documentos (tabla pivote)
PRESUPUESTO BASE TOTAL ($.) → presupuesto_base_total_usd
MONTO ADJUDICADO TOTAL ($.) → monto_adjudicado_total_usd
MONTO DEL CONTRATO          → monto_contrato
MONTO EJECUTADO             → monto_ejecutado
MONTO PAGADO                → monto_pagado
ESTATUS DETALLE             → estatus_detalle
OBSERVACIONES HISTORIAL
  + HISTORIAL COMPLETO      → no importado
FECHA RECIBIDO              → fecha_recibido
FECHA DEVUELTO              → fecha_devuelto
RECEPTOR                    → receptor
OBSERVACIONES               → notas
```

### Vacaciones
```
N°                          → id_vacacion
GERENCIA                    → gerencia
SUPERINTENDENCIA            → superintendencia
EMISOR                      → emisor
DOCUMENTO                   → documentos (tabla pivote)
AÑO                         → anio
CANTIDAD / DIAS             → cantidad_dias
DESDE                       → fecha_desde
HASTA                       → fecha_hasta
ESTATUS DETALLE             → estatus_detalle
OBSERVACIONES HISTORIAL
  + HISTORIAL COMPLETO      → no importado
FECHA RECIBIDO              → fecha_recibido
FECHA DEVUELTO              → fecha_devuelto
RECEPTOR                    → receptor
OBSERVACIONES               → notas
```

### Reposos Médicos
```
N°                          → id_reposo_medico
GERENCIA                    → gerencia
SUPERINTENDENCIA            → superintendencia
EMISOR                      → emisor
DOCUMENTO                   → documentos (tabla pivote)
DÍAS PERÍODO                → dias_periodo
DESDE                       → fecha_desde
HASTA                       → fecha_hasta
ESTATUS DETALLE             → estatus_detalle
OBSERVACIONES HISTORIAL
  + HISTORIAL COMPLETO      → no importado
FECHA RECIBIDO              → fecha_recibido
OBSERVACIONES               → notas
```

## Reglas de importacion

- El importador solo acepta filas con `N°` numerico. Las filas finales de cada
  hoja que enumeran gerencias, superintendencias, planes o estatus se descartan.
- En expedientes, las filas se consolidan si comparten SOLPED, NRO PROCESO,
  SICAC, SAP o fecha y presupuesto base.
- `HISTORIAL` no se usa para fabricar fechas o snapshots. La fila consolidada
  representa el estado importado actual; su auditoria empieza con los snapshots
  posteriores de la aplicacion.
- `OBSERVACIONES` se guarda como `notas`. `OBSERVACIONES HISTORIAL`,
  `HISTORIAL` e `HISTORIAL COMPLETO` se ignoran.
- `tipo_cambio` se importa donde la tabla y el formulario lo exponen:
  Expedientes, Valuaciones y Aprobacion JD.
- En Recobros se normalizan por separado `servicios`, `beneficios`,
  `nota_debito_reverso` y `costo_servicio_usd`; no se recalculan ni se infieren
  valores. Los períodos de inicio/final se separan, normalizan y mantienen
  alineados hasta un máximo de diez.
- Los nombres de `DOCUMENTO` se canonizan con `canonical_documents()`: se
  resuelven contra los 49 documentos canonicos de `DOCUMENTOS_CANONICOS` del
  modulo (coincidencia exacta o prefijo mas largo, con aliases para variantes
  que el `norm` cambia en medio de la palabra, como singular/plural); el
  sobrante del nombre crudo (numeros, fechas, codigos operativos, "(A)", periodos,
  nombres de persona) se guarda como texto libre en `documentos_texto` del
  registro y la vista lo concatena con los canonicos separados por " / ".
- `ESTATUS DETALLE` se mapea a los 6 valores vigentes de
  `cat_estatus_detalle`; los sinonimos del libro se normalizan (ENTREGADO →
  SE ENTREGA CON LA FIRMA, PENDIENTE POR ENTREGAR → PENDIENTE) y los valores
  desconocidos se ignoran (NULL).
- El importador descubre y aplica las migraciones 001-020, valida
  `PRAGMA user_version = 20` y fue verificado con pruebas. La migración v20
  define el costo manual y la persistencia de períodos adicionales.
- El importador genera dos juegos de salida: la BD cargada
  (`expedientes.db`/`.sql`, con registros) y la BD limpia
  (`expedientes_limpio.db`/`.sql`, con el schema y todos los catalogos, incluidos
  los que el importador crea a partir del Excel, pero sin registros). Los flags
  `--clean-only` y `--data-only` limitan la generacion a un solo juego, y
  `--db-clean` con `--sql-output-clean` cambian las rutas de la BD limpia.
