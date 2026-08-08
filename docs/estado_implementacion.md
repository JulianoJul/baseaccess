# Estado de implementacion

Actualizado: 2026-08-23.

## Resumen

| Area | Estado | Situacion comprobada |
|---|---|---|
| Ejecucion dual | Completado | `main_http.go` y `main_wails.go` ensamblan el mismo `App` y `TemplateHandler`; ambos cierran mediante `Shutdown` |
| Templates/Alpine | Completado | Formulario y tabla unificados para nueve modulos; Alpine mantiene estado UI y HTMX transporta fragmentos |
| Migraciones | Completado hasta v20 | `PRAGMA user_version`, migraciones 001-020, compatibilidad con variantes v19 y ejecución incremental sin pérdida de datos |
| Backup online | Completado | Rotacion local, ventana de dos minutos, copias forzadas y SQLite Online Backup API; `VACUUM INTO` sin CGO |
| CRUD e historial general | Completado | `app_undo_*`, scopes por modulo, documentos y catalogos, transacciones, truncado de Redo |
| Historial de Ruta | Completado con motor separado | Deltas para acciones nuevas, lectura compatible de snapshots antiguos y restauracion transaccional |
| Recobros v20 | Completado | Costo manual independiente, hasta diez períodos, validación de fechas no destructiva y conservación en historial/Undo/Papelera/exportación |
| Importacion de observaciones | Completado | Solo `OBSERVACIONES` llega a `notas`; `OBSERVACIONES HISTORIAL` e `HISTORIAL*` se omiten |
| Importador y schema v20 | Completado | Aplica 001-020; incluye `--schema` sin filas, mantiene la importacion singular como Frente A, canoniza DOCUMENTO y ESTATUS, preserva costo manual y separa períodos adicionales de Recobros |
| Apertura por arrastre | Retirado (2026-08) | El drag & drop para abrir BD se elimino; la BD se abre con el selector de archivo del sidebar (`#dbfile`), el dialogo nativo (`AbrirDialogoBD`) o las bases recientes |
| Catalogos HTTP | Completado | Catalogos globales y modal contextual ("Gestionar validaciones"); sin listas fijas por modulo: `Gerencias` se administra libremente y el padre de Superintendencia se elige por nombre visible |
| Sincronizacion de catalogos | Completado | Las mutaciones refrescan selectores y nombres de chips de documentos, y retiran selecciones que dejan de ser validas para el modulo |
| Descarte de formularios | Completado | X, fondo y `Esc` exigen `Descartar` y luego `Descartar definitivamente` cuando hay cambios sin guardar |
| Columnas de tabla | Completado | `Ver`, `Accion` y `SOLPED` tienen ancho fijo calculado por contenido; el resto de columnas se redimensiona libremente |
| Limpieza PAGE_DATA/CSS | Evaluado y completado | Los datos de catalogos se cargan de forma diferida (lazy-loaded) y se elimino el codigo muerto de selectores CSS |
| Gestion de catalogos (AJAX) | Completado | Mutaciones sin recargar la pagina ni parpadeo; el modal conserva el catalogo/indice activo y refresca solo su lista |
| Undo/Redo de catalogos | Completado | El modal de catalogos integra Deshacer/Rehacer via `/api/modulo-undo|redo` (scope `module:<modulo>`) |
| Nombres de catalogos | Completado | El selector del modal usa titulos visibles (`Gerencia`, `Superintendencia`, `Documento`, ...) alineados con `UnifiedCatalogFilters` |
| Fijados en sidebar | Completado | El pin guarda en localStorage (`sidebarFrecuentes`) y los fijados se listan en el menu lateral y en Acceso Rapido |
| Botonera reordenable | Completado | Arrastrar y soltar (HTML5) de los botones de modulo con persistencia del orden en localStorage |
| Papelera y Nukear | Completado | Migracion v8 (`papelera`), los borrados guardan snapshot completo, `nukear-bd` vacia los 9 modulos conservando catalogos, y la papelera permite restaurar o borrar definitivamente |
| Seleccion multiple | Completado | Checkboxes por fila y barra con Borrar, Exportar y Duplicar selección |
| Boton hojas (BD por anio) | Completado | El sidebar ofrece **Hojas / Años** (modal `modal-hojas`): lista, crea (año + copia de catalogos de la hoja activa) y activa hojas via `/api/hojas*`; `crear-bd-anio` queda como endpoint legacy no usado por la UI |
| Ayuda en barra superior | Completado | Se elimino el boton "Ayuda" duplicado; el acceso principal al manual queda en el sidebar |
| Orden por estatus | Completado | En la tabla de inicio, el orden predeterminado muestra primero los pendientes (`estatus` distinto de `FIRMADO`, incluido NULL); el clic en los encabezados sigue ordenando |
| Pendientes multiuso | Completado | Lee los nueve modulos; columnas SOLPED (o equivalente, `—` si no hay), Documento, Estatus y N° proceso; cada fila tiene un boton editar que abre el formulario del modulo |
| Autoabrir ultima BD | Completado | La ruta de la BD mas reciente se persiste en el directorio de datos (`.baseaccess-lastdb`) y se abre automaticamente al iniciar, sin interaccion |
| Undo de fecha de junta | Completado | El mensaje de Ruta dice "Actualizar fecha de junta" y solo deshace la fecha, sin borrar la creacion de la junta |
| Historial de observaciones | Completado | El historial se muestra en el orden del Excel (`id_movimiento` ASC) |
| Seed de responsables | Completado | Se quito "SIN IDENTIFICAR" del seed de `cat_responsables`; los responsables se crean en la importacion |
| Ruta: gantt fijo | Completado | Columnas `#` y `PROCESO` fijas (sticky) a la izquierda, thead arriba y tfoot abajo, con scroll propio |
| Ruta: multi-leyendas y PNG | Completado | `Ctrl+clic` en varias celdas asigna leyendas a la vez; el boton "Exportar" genera un PNG del gantt completo con leyendas; "Eliminar junta" es textual y el lapiz se oculta cuando la leyenda esta bloqueada |
| Tabla inicio: columnas fijas | Completado | `Ver`, `Acciones` y `SOLPED` tienen ancho fijo calculado por el contenido mas ancho; no son redimensionables. El detalle expandido se muestra en bloques responsive y conserva el orden Excel |
| Tabla inicio: zoom | Completado | Zoom solo de la tabla con botones `-`/`+` y `Ctrl+rueda`, entre 50% y 200% |
| Tabla inicio: tipografia | Completado | Tipografia uniforme tomada de N° proceso (JetBrains Mono 12px) |
| Formulario: DOCUMENTO libre | Completado | El campo DOCUMENTO admite texto libre y seleccion del catalogo; la tabla lo muestra como texto normal separado por " / " |
| Formulario: observaciones en vivo | Completado | Los cambios de estatus y fechas generan observaciones automaticas visibles al instante en el formulario |
| Formulario: dias de vacaciones | Completado | `cantidad_dias` se calcula en vivo a partir de DESDE y HASTA |
| Importador dual | Completado | `data/importar_datos.py` genera la BD cargada (`expedientes.db/.sql`) y la BD limpia (`expedientes_limpio.db/.sql`, solo catalogos incluidos los del Excel); flags `--clean-only`, `--data-only`, `--db-clean` y `--sql-output-clean` |
| Ruta: grilla completa | Completado | Grilla tipo gantt con columnas `#` y `PROCESO` fijas (sticky), celdas por dia, leyendas y semanas; cronograma por hoja; rail sticky de acciones por semana y boton "Eliminar proceso" lateral con area tactil para punteros gruesos |
| Ruta: historial persistente | Completado | 17 mutaciones (hoja/junta/semana/proceso/leyenda/cronograma: crear/actualizar/eliminar/bloquear/reordenar) con capturas transaccionales, eliminacion FK-safe, restauracion en orden ordinal sin colisiones UNIQUE y cursor Undo/Redo que sobrevive a reabrir la BD |
| Ruta: candado de leyendas | Completado | Actualizar y Eliminar leyenda rechazan `bloqueado=1` dentro de la transaccion; la UI oculta Editar/Eliminar en las leyendas bloqueadas |
| Ruta: validacion de cronograma | Completado | `GuardarCronogramaDia` valida proceso-junta-leyenda y ambito (global/hoja/junta) y rechaza leyendas cruzadas entre hojas; la UI filtra las leyendas por la junta del proceso |
| Validacion gerencia-superintendencia | Completado | `GuardarFila` valida en transaccion: rechaza superintendencia sin gerencia, gerencia no coincidente y superintendencia inexistente; el rechazo no deja historial |
| Formulario: Undo/Redo mejorado | Completado | Superintendencia vinculada al registro como fuente unica; snapshots con autoObs/autoHistorial/_pendingObs/lastSource; guarda `_historyApplying` y sincronizacion de monederos por divisa (evento `baseaccess-currency-sync`) en Undo/Redo |
| Ruta: fixes de agosto | Completado | Seleccion multiple y eliminar semanas reparados (el id de junta llegaba como texto y el mismatch string/numero rompia aplicar/limpiar); hover solo por celda (antes toda la fila); el PNG se guarda en `~/Descargas` via binding `GuardarPNGRuta` (el `<a download>` no hacia nada en Wails) |
| Ruta: junta por campo | Completado | Cada cambio de campo de junta se guarda por separado (`field`/`value`); Undo revierte solo ese campo; toasts especificos por campo; "Guardar Junta" envia solo los campos modificados |
| Paleta oscura profunda | Completado | Ajustados los tokens de superficie/header/fila del tema oscuro; hover de la tabla Gantt en oscuro por celda |
| Smoke tests de Ruta | Completado | `generar-capturas.mjs` valida seleccion multiple, eliminar semanas, hover por celda y Undo por campo de junta |
| Catalogo de documentos depurado | Completado | `cat_documento` pasa de 162 a 49 canonicos por modulo (migracion 013); los 113 especificos se eliminan y su nombre completo queda en `documentos_texto`, visible concatenado con " / " en la vista, pendientes y export |
| Catalogo de estatus limitado | Completado | `cat_estatus_detalle` con 6 valores vigentes (migracion 016): PENDIENTE y FIRMADO ocultos del formulario; DEVUELTO PARA CORRECCIÓN, DEVUELTO SIN FIRMA y SE RECIBE PARA LA FIRMA visualizan Pendiente; SE ENTREGA CON LA FIRMA visualiza Firmado |
| Leyendas de Ruta ampliadas | Completado | 14 leyendas base, con RESULTADOS (COMISIÓN) y las nuevas INSPECCIÓN TECNICA SIAHO, RESULTADOS (CONTRATACIÓN), EN ESPERA DE DOCUMENTOS PARA FIRMA DEL CONTRATO (CONTRATACIÓN) y EN ELABORACION DE CONTRATO; los colores base se asignan por nombre en la migración 017 y el seed |
| Ruta: UI y export PNG | Completado | Boton "Añadir proceso" a ancho completo; export PNG con html2canvas vendered, fuentes mayores, textos centrados y limites semanales marcados (bordes de 3px); bordes del gantt visibles por tema (#475569 claro / #94a3b8 oscuro); boton Ruta del sidebar con feedback claro en tema claro |
| Ruta: centrado vertical del export PNG | Aplicado (2026-08-07), validacion pendiente | html2canvas 1.4.1 no respeta `line-height`/`vertical-align` ni soporta grid en el clon, y recorta el texto con `overflow: hidden`; el `onclone` de `exportarRutaPNG` fuerza `font-family: monospace`, descuenta los bordes del `line-height`, usa `overflow: visible`, convierte los grids a `inline-block` y recalcula alturas con `scrollHeight`. La sonda de altura ya se verifico con 14 leyendas/5 filas y con un proceso. Validar visualmente en Windows/WebView2 y Linux/WebKitGTK, temas dark y light |
| Revision de Ruta | Aplicado | Nº de junta alfanumerico, REF, encabezado `JUNTA DIRECTIVA: X`, semanas de 1-5 dias, fechas DD/MM/AAAA, proceso expandible, scroll preservado, preview multi y ajuste de alto de leyendas en PNG |
| Revision de Formulario y estatus | Aplicado | ART, Orden Excel por defecto, titulo de modulo dinamico, visualizacion Pendiente/Firmado configurable, PENDIENTE/FIRMADO ocultos del select y eliminacion de MODIFICACION |
| Revision de hojas y schema | Aplicado | Renombrar hojas, boton `Ir a la hoja`, detalle expandido en flujo compacto, pendientes sin solapamiento y `importar_datos.py --schema` |
| Frentes multiples en Expedientes | Completado | Frente A usa un único juego activo de empresa/montos; B en adelante viven en `expediente_frentes_adicionales`. Reducir la cantidad confirma y limpia sobrantes; historial/Undo/Papelera/exportación conservan los datos |
| Calculadora y export Excel | Completado | La calculadora vuelve al `<select>` compacto por fila; el export de modulos titula la columna de identificador como "N°" |

## Manual y artefactos

| Area | Estado | Situacion comprobada |
|---|---|---|
| Manual de usuario | Completado | `docs/manual/` contiene 21 capitulos y `index.md` enlaza el contenido; es la fuente unica para los demas formatos |
| Sitio MkDocs | Completado | `mkdocs.yml` publica `docs/manual/` en `build/manual/`; `make manual-build` y MkDocs estricto ya fueron ejecutados |
| Manual integrado | Completado | `manual.go` renderiza el manual en `/manual/` para HTTP y Wails; el acceso principal es el boton "Manual de usuario" del sidebar y `abrirAyudaModulo` sigue permitiendo abrir capitulos por modulo desde el allowlist |
| Verificacion de capitulos | Completado | Los 21 capitulos tienen exactamente un `## Cómo verificar que funcionó` |
| PDF | Generable | Salida A4 numerada desde los 21 capítulos del manual; valida carga y legibilidad de sus recursos |
| Capturas | Completado | `make manual-screenshots` genera 38 capturas oscuras y 38 variantes claras, con datos demo deterministas, referencias únicas y cobertura de los nueve módulos |
| Smoke HTTP y CI | Completado | `make manual-smoke` usa servidor temporal, puerto reservado y token efimero; Playwright valida indice, nueve URLs/encabezados, teclado, foco y visibilidad movil sin PNG; CI lo ejecuta |

La BD demo y el PDF son derivados e ignorados por Git. Las capturas versionadas
cubren orientación, operaciones comunes, nueve módulos, historiales, Ruta,
catálogos, exportación y problemas frecuentes. El manual elige automáticamente
la variante clara u oscura. Los planes documentales retirados no se conservan
como historial.

## Limites conocidos

- El historial general conserva 100 acciones globales por BD; Ruta conserva
  otras 100 en un motor separado.
- El historial temporal del formulario conserva hasta 40 estados en memoria y
  se descarta al cerrar el componente.
- Los snapshots `hist_*` son auditoria, no estados de Undo/Redo.
- La administracion de catalogos se realiza desde un modal contextual del
  formulario ("Gestionar validaciones"), sin listas fijas por modulo: las
  gerencias se pueden crear, editar y eliminar libremente como el resto de los
  catalogos.
- Los motores de historial persistente general y de Ruta permanecen separados
  intencionalmente: el general registra estado de records/catalogos, mientras
  Ruta conserva snapshots/deltas. Sus cursores son independientes y Ruta debe
  mantener su formato actual por ahora. No se necesita compatibilidad hacia
  atras con historiales Undo/Redo existentes ni con snapshots antiguos de Ruta:
  los datos actuales son desechables y no importantes. La convergencia queda
  como trabajo arquitectonico futuro, no como implementacion pendiente; si se
  realiza, puede reemplazar directamente tablas, cursores y formatos y
  descartar el historial existente, preservando por separado el schema y los
  datos funcionales de la base.
- La BD regenerable canonica es `data/expedientes.db`; BD, WAL, SHM, backups y
  dumps generados permanecen fuera de Git.
- La papelera guarda snapshot solo de los borrados realizados con la aplicacion
  abierta (individuales o en lote). Los datos borrados fuera de la aplicacion no
  pasan por la papelera.
- La entrada libre de DOCUMENTO se persiste en la columna `documentos_texto`
  (migracion v9) y se muestra concatenada en la vista.
- Recobros admite como máximo diez períodos totales; el primero ocupa las
  columnas base y los restantes se serializan en `fechas_adicionales`.
- La migracion v10 limpia las columnas enteras (anio, cantidad_dias,
  dias_periodo, cantidad_frentes) que quedaron con el formato monetario
  anterior ("2.026", "15,00").
- La autoapertura de la ultima BD es silenciosa: si la ruta guardada dejo de
  existir o no puede abrirse, la aplicacion ignora el error y pide una base como
  en el primer inicio.

Los contratos detallados de arquitectura, migraciones, historiales y backup se
mantienen en [`doc.md`](doc.md). El mapeo y las reglas del importador se mantienen
en [`mapeo_excel_bd.md`](mapeo_excel_bd.md).

## Nota: centrado vertical del export PNG de Ruta

Aplicado el 2026-08-07 en el `onclone` de `exportarRutaPNG`
(web/templates/ruta_procesos.html). Causa raiz: html2canvas 1.4.1 no replica el
layout del navegador — no respeta `line-height`/`vertical-align` (el
`line-height` con la altura total de la caja descuenta los bordes), no soporta
`flex`/`grid` en el clon (el grid de leyendas se apila y se corta) y recorta el
texto en vertical cuando la caja tiene `overflow: hidden` y las metricas de
fuente del clon no coinciden con las del navegador (JetBrains Mono no cargada →
fuente por defecto).

Solucion aplicada en el clon:

- `font-family: monospace` en los textos del export: metricas de fuente
  predecibles entre plataformas.
- `line-height` con bordes verticales descontados (juntas `offsetHeight -
  bordes`; encabezado -6px, dias -5px, columna # 44px, trigger `h - 4`).
- Sin recortes: `overflow: visible` en las celdas, sin `max-height` en los `td`
  del cuerpo y `max-width: none` en los nombres de proceso.
- Grids convertidos a bloques en el clon: leyendas `inline-block` (3 por fila,
  31% de ancho) con swatch y nombre en `vertical-align: middle`; los campos de
  junta, `route-process-shell` y `route-gantt-layout` a `display: block`.
- Alturas recalculadas con `scrollHeight` (los nombres de 2-3 lineas hacen
  crecer la fila en vez de cortarse) y centrado por padding con
  `td.scrollHeight - bordes`.

Opcion descartada (nota historica): centrado por `position: absolute` +
`translateY(-50%)` — los porcentajes se resuelven contra el alto del propio
elemento, el soporte de transform en html2canvas 1.4.1 es parcial y los
absolutos pierden el flujo en contenedores sin altura fija.

Validacion pendiente: Windows/WebView2 y Linux/WebKitGTK, temas dark y light,
con la BD de prueba (nombres de 1, 2 y 3 lineas; juntas con varias semanas).

## Verificacion registrada

```text
node --check web/static/vendor/alpine-app.js
gofmt
git diff --check
go test ./...
go test -tags wails ./...
go test -race ./...
go vet ./...
make wails-build-linux-prod
make wails-build-win
make manual-demo
make manual-screenshots
make manual-smoke
make manual-pdf
```

La captura de escritorio HTTP en Linux fue regenerada e inspeccionada. La
validacion visual nativa de Wails en Linux y Windows fue completada, incluida la
validacion manual en Windows.

Existen pruebas de CRUD y documentos, catalogos, Undo/Redo, limite global,
truncado de Redo, Ruta, reordenamientos, apertura/versionado y backups. Las
pruebas Go de Recobros cubren costo manual, períodos adicionales, datos e
historial, vistas, triggers y restauraciones. Las pruebas del importador cubren
schema v20, generación de la BD limpia, normalización, omisión del historial
Excel y canonización de documentos y estatus.

## Pendiente actual (2026-08)

- Pendientes (modal): scroll horizontal visible, columna Acción de primera y el
  formulario no debe abrirse por debajo del modal de pendientes (z-index
  apilado).
- Drag & drop para abrir BD: RETIRADO (2026-08). Abrir BD se hace con el
  selector de archivo del sidebar (`#dbfile`), el diálogo nativo
  (`AbrirDialogoBD`) o las bases de datos recientes.
- Tablas: subfila desplegada y barra de scroll horizontal visible con zoom.
- Sidebar: faltan tooltips (`title`) en los botones Pendientes y Fijados.
- Leyendas: las predefinidas muestran "Esta junta" al editarlas aunque son
  globales (deben mostrar su ámbito real).
- Ruta: validar el centrado vertical del export PNG (aplicado 2026-08-07) en
  Windows/WebView2 y Linux/WebKitGTK, temas dark y light, con la BD de prueba
  (nombres de 1, 2 y 3 lineas; juntas con varias semanas).
- Estilos Tailwind vendorizados: el build manual no incluye `max-w-sm`,
  `max-w-md`, `max-w-2xl`, `max-w-5xl` ni `max-w-6xl` (los modales pierden su
  ancho maximo), `animate-spin`/`h-5`/`w-5`/`opacity-25`/`opacity-75` (spinner
  sin tamano ni animacion), `max-h-48`/`max-h-64` (listas sin limite),
  `text-ellipsis` (pendientes sin elipsis), `rotate-90` (chevron de historial),
  `btn-xs`, el espaciado generico de `space-y-4` ni `md:grid-cols-3`. Los colores
  `text-red-300`, `text-blue-500` y `text-amber-600` solo tienen ajuste adicional
  para el tema claro. Ya estan resueltos con CSS propio el badge de seleccion
  multiple de Ruta, el ancho `w-14` de la calculadora y los controles de zoom;
  no deben volver a contarse como pendientes. Corregir o regenerar el vendor y
  validar modales, spinner, listas, pendientes e historial en ambos temas y en
  vistas responsive.
- Producción: validar el comportamiento con una base de datos grande en un entorno de producción.
