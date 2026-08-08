# Gestion de Expedientes con Historial

## Stack

| Capa | Tecnologia |
|---|---|
| Backend | Go 1.25+, `database/sql`, `mattn/go-sqlite3` |
| Escritorio | Wails v2, compilado con el tag `wails` |
| Servidor | `net/http`, compilacion predeterminada sin el tag `wails` |
| Render | Go `html/template` y fragmentos HTMX |
| Estado UI | Alpine.js 3, con dependencias locales embebidas |
| Datos | SQLite en WAL, schema versionado con `PRAGMA user_version` |

## Arquitectura actual

Los dos modos ensamblan el mismo `App` y el mismo `TemplateHandler`:

```text
main_http.go (!wails)                 main_wails.go (wails)
  http.Server                          wails.Run
  SIGINT/SIGTERM + Shutdown            AssetServer.Handler + OnShutdown
            \                         /
             NewApp + NewTemplateHandler
                         |
              handler.go + app.go
                         |
              SQLite + migraciones
```

- `main_http.go` escucha en `:8080` por defecto, acepta `-addr`, apaga el
  servidor con un plazo de 10 segundos y después ejecuta `App.Shutdown`.
- `main_wails.go` entrega el mismo handler al `AssetServer`, enlaza `App` para
  los dialogos nativos y usa `OnStartup`/`OnShutdown`. En Windows configura el
  runtime WebView2 portable.
- `mode_http.go`, `mode_wails.go` y `app_wails.go` aislan las diferencias de
  transporte y escritorio mediante build tags. La logica de datos no se
  duplica entre modos.
- `handler.go` embebe `web/static/`, parsea los templates y atiende paginas,
  fragmentos, JSON, exportaciones y archivos estaticos.
- `app.go` contiene apertura y migracion de BD, CRUD de nueve modulos,
  catalogos, Ruta de Procesos, backup e historiales persistentes.

## Manual de usuario

`manual.go` embebe `docs/manual/*.md`, las capturas oscuras de
`docs/manual/img/*.png` y sus variantes claras en `docs/manual/img/light/*.png`.
Convierte el Markdown con Goldmark y lo renderiza dentro de
`web/templates/manual.html`. El handler acepta `GET` en `/manual/` (indice),
`/manual/<archivo>.md` (capitulo) y `/manual/img/...` (captura embebida);
`/manual` redirige a `/manual/`. Solo se sirven archivos embebidos y los
metodos distintos de `GET` devuelven `405`. La página del manual selecciona la
variante clara u oscura según el tema activo y usa la oscura como respaldo.

La ruta global sigue siendo `/manual/`. El acceso principal al manual es el
boton "Manual de usuario" del sidebar, que abre el indice en un modal embebido;
`abrirAyudaModulo` sigue disponible en el frontend para abrir el capitulo
allowlisted de un modulo concreto. Los 21 capitulos contienen exactamente un
encabezado `## Cómo verificar que funcionó`.

MkDocs usa `docs/manual` como `docs_dir` y genera el sitio en `build/manual/`.
Los comandos Make disponibles son `manual-install`, `manual-serve`,
`manual-build`, `manual-demo`, `manual-node-install`, `manual-browser-install`,
`manual-screenshots`, `manual-pdf`, `manual-smoke` y `manual-all`. El PDF se
genera en `build/baseaccess-manual.pdf`; la BD demo y ese PDF son artefactos
derivados. El conjunto vigente contiene 38 capturas oscuras y 38 variantes
claras, distribuidas entre orientación, operaciones comunes, los nueve módulos,
historiales, Ruta, catálogos, exportación y problemas frecuentes.

`manual-smoke` compila un servidor temporal directo, reserva un puerto loopback,
verifica el proceso con un token efimero y usa Playwright en modo HTTP para
comprobar el indice global, las nueve URLs y encabezados contextuales, teclado,
contencion/restauracion de foco y visibilidad movil, sin escribir PNG. CI instala
Go y Chromium y ejecuta este smoke.

### Capturas reproducibles

Las capturas usan datos ficticios y deterministas y se generan en tres clases:

- contexto de pantalla completa: `1280x800`;
- detalle de un control o formulario: `1440x900`;
- vista móvil: `390x844`.

Antes de cada captura se restablecen tema, sidebar, scroll, filtros, foco y
diálogos; después se espera a que HTMX, las fuentes y el renderizado estén
estables. El estado se restaura incluso si una captura falla. El smoke funcional
y la escritura de PNG usan contextos y bases demo independientes para evitar
que una validación deje datos que alteren la siguiente.

Los nombres siguen `area-tarea-estado.png`, los textos alternativos describen
lo visible y las imágenes no incluyen rutas locales, anotaciones artificiales
ni elementos externos. La validación rechaza referencias repetidas, capturas
huérfanas y pérdidas de legibilidad en MkDocs o PDF A4. Las capturas de contexto
mantienen visible la navegación; Papelera, Ruta y exportación se preparan con
datos reales de la BD demo. Copias de seguridad no fuerza una captura porque no
existe una pantalla reproducible que aporte información adicional.

## Superficies principales de codigo

Las firmas Go, `TemplateHandler.ServeHTTP` y las migraciones SQL son las fuentes
ejecutables de verdad. Esta lista resume las operaciones publicas que conviene
conocer sin intentar duplicar cada funcion interna.

### Ciclo de vida y base de datos

| Metodo | Responsabilidad |
|---|---|
| `NewApp`, `Startup`, `Shutdown` | Creacion y cierre comun de HTTP/Wails |
| `AbrirBaseDatos`, `CerrarBaseDatos` | Validacion, migracion, cambio y cierre seguro de SQLite |
| `autoAbrirUltimaBD`, `guardarUltimaBaseDatos` | Reabrir la ultima BD al iniciar; la ruta se persiste en `.baseaccess-lastdb` dentro del directorio de datos |
| `OptimizarBD`, `DescargarBD` | `VACUUM` y copia consistente de la BD |
| `AbrirDialogoBD`, `GuardarDialogoBD` | Seleccion nativa de origen/destino en Wails |
| `SetBackupMaxCopies`, `GetBackupMaxCopies` | Configuracion de rotacion entre 1 y 20 copias |

### Modulos e historial

| Metodo | Responsabilidad |
|---|---|
| `ObtenerFilasPaginadoConFiltro` | Buscar, filtrar, contar, ordenar y paginar en SQLite |
| `ObtenerFilaPorId` | Leer una fila y sus documentos asociados |
| `GuardarFila`, `EliminarFila` | CRUD transaccional, documentos, reglas de negocio e historial persistente |
| `ObtenerHistorialFila` | Consultar snapshots de auditoria; no es el motor Undo |
| `UndoModulo`, `RedoModulo`, `EstadoUndoModulo` | Recorrer el historial persistente del modulo activo |
| `ObtenerCatalogos` | Leer una copia del cache de catalogos |
| `GuardarNuevoCatalogo`, `ActualizarCatalogo`, `EliminarCatalogo` | Mutar catalogos validados, invalidar cache y registrar historial contextual |
| `ObtenerDocumentosPendientesTodos` | Unir pendientes de los nueve modulos (`estatus` distinto de `FIRMADO`) con SOLPED equivalente, documentos, estatus y N° proceso |
| `PapeleraListar`, `PapeleraRestaurar`, `PapeleraBorrar` | Listar, restaurar (transaccional, con backup) y borrar definitivamente los snapshots de la papelera |
| `NukearBD` | Vaciar los nueve modulos conservando catalogos; cada registro queda en la papelera y exige backup forzado previo |
| `EliminarFilas` | Borrado en lote de una seleccion; cada registro pasa por la papelera |
| `CrearBaseDatosAnio` | Crear `expedientes_<año>.db` en el directorio de datos y abrirla aplicando schema y migraciones |

### Ruta de Procesos

Las operaciones `Crear`, `Actualizar`, `Eliminar` y `Reordenar` cubren hojas,
juntas, semanas, procesos, leyendas y dias del cronograma. `UndoRutaProcesos`,
`RedoRutaProcesos` y `EstadoRutaProcesos` usan el motor persistente separado de
Ruta. `RutaProcesosHistoryLabel` describe la accion que se va a recorrer.

### Handler y frontend

`NewTemplateHandler` parsea los templates unificados y sirve los estaticos
embebidos. `TemplateHandler.ServeHTTP` es el registro central de rutas.
`web/static/vendor/alpine-app.js` contiene el shell y componentes de estado;
`alpine-directives.js` contiene la directiva monetaria. El store Alpine
`history` mantiene hasta 40 estados temporales por formulario.

## Templates y frontend

Los templates activos estan unificados por tipo, no duplicados por modulo:

```text
web/templates/
├── historial.html
├── pendientes.html
├── index.html
├── components.html
├── form.html
├── tabla.html
└── ruta_procesos.html
```

`form.html` y `tabla.html` cubren los nueve modulos según `ModuloConfig` y el
modulo activo.

Alpine administra estado local, dialogos, validacion, calculos, preferencias y
el historial temporal del formulario. HTMX solicita los fragmentos del
servidor. Go valida y persiste las reglas de negocio; no se debe considerar el
estado JavaScript como fuente canonica de datos.

Los formularios mantienen estos invariantes:

- al usar varios frentes, solo hay un juego activo de empresa y montos para el
  Frente A; los adicionales se serializan aparte y al reducir la cantidad se
  eliminan únicamente tras confirmación;
- los controles visuales como la cantidad de períodos no se persisten como
  columnas; las fechas canónicas y el JSON adicional son la fuente de datos;
- una fecha parcial no se borra ni genera una validación destructiva; solo un
  rango completo invertido bloquea el guardado;
- los documentos de catálogo y de texto libre se conservan al reabrir, editar,
  deshacer, rehacer y guardar de nuevo.

El cierre de un formulario con cambios sin guardar tiene un descarte en dos
pasos: primero `Descartar` y despues `Descartar definitivamente`. Cerrar con la
X, el fondo o `Esc` usa el mismo flujo; cancelar cualquiera de los dos dialogos
mantiene el formulario y su borrador abiertos.

Los catalogos se cargan globalmente, pero el formulario conserva sus reglas de
contexto. `gerencia` es un catalogo global y los modulos con `GerenciasIDs`
mantienen una lista seleccionable estatica; por ello el administrador
contextual no crea gerencias nuevas que no podrian seleccionarse en ese modulo.
Al crear o editar una superintendencia, la gerencia padre se elige por su nombre
visible entre las permitidas, no escribiendo un ID. Despues de una mutacion se
refrescan los selectores y los documentos seleccionados: sus chips adoptan el
nombre vigente y se retiran si dejan de ser validos para el modulo.

## Schema y migraciones

Las bases nuevas reciben los tres schemas base de `data/sql/` y luego las
migraciones de `data/sql/migrations/`. Las bases existentes ejecutan solo las
migraciones cuyo numero sea mayor que `PRAGMA user_version`. La version actual
es **20**:

| Version | Contenido |
|---|---|
| 1 | Baseline del schema existente |
| 2 | Indices de Ruta de Procesos |
| 3 | `app_undo_entries` y `app_undo_cursors` |
| 4 | `tipo_cambio` en Valuaciones, historial, triggers y vista |
| 5 | Columnas numericas de Recobros, reconstruccion de tablas, triggers, vista e indices |
| 6 | Formula canonica de Recobros en datos, historial, triggers de validacion y vista |
| 7 | Indices inversos de Ruta por `id_leyenda` en cronograma y asociaciones de junta |
| 8 | `papelera`: snapshots de registros borrados (`modulo`, `id_registro`, `datos_json`, `fecha_eliminacion`) e indice por modulo |
| 9 | Hojas/años dentro de la misma BD: `bd_hojas`, `cat_hojas`, `id_hoja` en los nueve modulos y en la papelera, vistas recreadas y columna `documentos_texto` |
| 10 | Limpieza de columnas enteras (anio, cantidad_dias, dias_periodo, cantidad_frentes) con el formato monetario anterior |
| 11 | `nombre` de texto libre en `bd_hojas` |
| 12 | Catalogo de estatus reducido a 7 valores canonicos y leyendas de Ruta ampliadas a 14 |
| 13 | Catalogo de documentos depurado a 49 canonicos por modulo; los nombres especificos pasan a `documentos_texto` |
| 14 | El estatus importado se conserva; la derivación por fecha solo aplica cuando llega sin estatus |
| 15 | N° de reunión de Ruta acepta valores alfanuméricos |
| 16 | `cat_estatus_detalle.visualizacion`, seis estatus vigentes y retiro de `SE ENTREGA CON LA MODIFICACIÓN` |
| 17 | Colores canónicos de las 14 leyendas base de Ruta |
| 18 | `expediente_frentes_adicionales` y snapshot de frentes en historial |
| 19 | Vistas sin separador inicial al combinar documentos de catálogo y texto libre |
| 20 | Costo manual y períodos adicionales de Recobros en datos, historial, triggers y vista |

La migracion v5 establece la base numérica y la v6 introdujo el cálculo derivado
histórico. El contrato vigente lo sustituye en v20: `costo_servicio_usd` es un
valor manual, independiente, admite negativos y puede permanecer vacío. La v20
retira los triggers que forzaban la fórmula, usa el valor guardado en la vista y
preserva `fechas_adicionales` tanto en `recobros` como en `hist_recobros`.

El runner de migraciones contempla las dos variantes v19 conocidas: bases sin
`fechas_adicionales` y bases que ya tenían la columna en `recobros` pero no en
`hist_recobros`. En ambos casos actualiza schema, triggers y vista sin perder
datos.

La auditoria de indices de Ruta justifico en v7 solo
`idx_ruta_cronograma_leyenda` e `idx_ruta_junta_leyenda_leyenda` para las
capturas inversas usadas al eliminar leyendas. No se eliminaron indices
redundantes ni se agregaron indices generales sin evidencia.

La migracion v9 implementa el mecanismo de hojas/años dentro de la misma BD,
sustituyendo a `expedientes_<año>.db`: la tabla `bd_hojas` (con `nombre` libre
desde v11), la tabla M2M `cat_hojas` para compartir catalogos entre hojas sin
duplicar valores, la columna `id_hoja` en los nueve modulos y en la papelera, y
las vistas recreadas para exponer `id_hoja` y concatenar la entrada libre de
DOCUMENTO (`documentos_texto`) con los documentos del catalogo, separados por
" / ". La v12 preparó siete valores y la v16 dejó seis vigentes
(PENDIENTE, FIRMADO, DEVUELTO PARA CORRECCIÓN, DEVUELTO SIN FIRMA, SE ENTREGA
CON LA FIRMA y SE RECIBE PARA LA FIRMA), agrupados visualmente como pendiente o
firmado sin reemplazar el nombre real de los estados devueltos. La v12 también
amplia las leyendas de Ruta a 14, renombrando RESULTADOS a RESULTADOS
(COMISIÓN) y agregando INSPECCIÓN TECNICA SIAHO, RESULTADOS (CONTRATACIÓN), EN
ESPERA DE DOCUMENTOS PARA FIRMA DEL CONTRATO (CONTRATACIÓN) y EN ELABORACION
DE CONTRATO. La v13 depura `cat_documento` de 162 a 49 documentos canonicos
por modulo: los nombres especificos (numeros, fechas, codigos operativos, "(A)",
periodos, nombres de persona) se eliminan del catalogo y su texto completo se
conserva en `documentos_texto` de cada registro, visible concatenado en la
vista y la exportacion. El orden predeterminado de las tablas por estatus
(pendientes primero) esta vigente e independiente de estas migraciones.

## Backups

- Las copias rotan como `<base>.bak.1` hasta el maximo configurable de 1 a 20.
- Las escrituras normales agrupan la solicitud de backup en una ventana de dos
  minutos.
- Eliminar, optimizar, cambiar y cerrar una BD fuerzan una copia inmediata.
- Con CGO se usa SQLite Online Backup API por paginas. Sin CGO se usa
  `VACUUM INTO` como alternativa consistente.
- "Online" describe la API de SQLite: el backup es local y no usa red ni un
  servicio externo.
- `DescargarBD` usa el mismo mecanismo consistente para generar una copia en el
  destino elegido.

## Historiales actuales

Hay dos motores persistentes, deliberadamente separados porque sus modelos de
estado difieren:

| Motor | Tablas | Cobertura | Limite real |
|---|---|---|---|
| Modulos y catalogos | `app_undo_entries`, `app_undo_cursors` | CRUD de los nueve modulos, documentos y mutaciones de catalogos, por scope `module:<modulo>` | 100 acciones globales por BD entre todos los scopes |
| Ruta de Procesos | `ruta_procesos_historico`, `ruta_procesos_historico_cursor` | Mutaciones de Ruta | 100 acciones propias por BD |

El motor general registra estado de records y catalogos; Ruta guarda deltas para
acciones nuevas y actualmente puede leer snapshots completos anteriores.
Ambos motores truncan su rama Redo al divergir y restauran dentro de
transacciones, pero no comparten tabla, cursor, endpoint de mutacion ni limite
combinado. Ruta expone su propio endpoint de estado. Sus cursores permanecen
independientes.
`RutaProcesosHistoryLabel(redo)` consulta la accion
siguiente y la convierte en una descripcion legible antes de Undo/Redo.

El store Alpine `history` es un tercer historial solo en el sentido de UX:
mantiene hasta 40 estados de un formulario en memoria, se destruye al cerrar el
componente y nunca sustituye el historial persistente ni la auditoria.

En Recobros, auditoría, Undo/Redo y Papelera conservan el costo manual, los
períodos adicionales y los documentos libres. Los períodos se serializan
alineados para que las fechas de inicio y final mantengan sus posiciones,
incluidos los huecos.

Las tablas `hist_*` y `historial_movimientos` son snapshots de auditoria
generados por triggers. No son motores de Undo/Redo.

Decisiones vigentes:

- Una accion nueva despues de Undo elimina el Redo futuro de su motor y
  contexto.
- Las restauraciones persistentes y la mutacion que registran son
  transaccionales.
- Los dos limites de 100 acciones no se combinan ni coordinan.
- El borrador Alpine no persiste al cerrar el formulario o la aplicacion.
- La convergencia de ambos motores es una opcion arquitectonica futura, fuera
  del alcance actual. El proyecto no necesita compatibilidad hacia atras con
  historiales Undo/Redo existentes ni con snapshots antiguos de Ruta, porque
  los datos actuales son desechables y no importantes. Una futura unificacion
  puede reemplazar directamente tablas, cursores y formatos, descartando el
  historial existente. Esto no autoriza perder el schema ni los datos
  funcionales de la base, que deben preservarse por separado.

## API HTTP actual

Todas las rutas usan el mismo `TemplateHandler` en HTTP y dentro de Wails.

### Registros y vistas

| Metodo | Ruta | Funcion |
|---|---|---|
| POST | `/api/guardar-expediente` | Crea o actualiza un registro del modulo indicado |
| POST | `/api/eliminar-expediente` | Elimina un registro y sus relaciones |
| GET | `/api/cargar-expediente` | Renderiza el formulario de edicion |
| GET | `/api/filtrar-expedientes` | Busca, ordena, filtra y pagina en SQL |
| GET | `/api/cambiar-modulo` | Renderiza la tabla del modulo |
| GET | `/api/exportar-excel` | Exporta columnas seleccionadas; acepta `ids` separados por coma para exportar solo una seleccion |
| GET | `/api/columnas-modulo` | Devuelve columnas exportables en JSON |
| GET | `/api/historial` | Renderiza snapshots de auditoria del registro |
| GET | `/api/pendientes` | Renderiza documentos pendientes de los nueve modulos con SOLPED equivalente, documento, estatus y N° proceso |

### Papelera, seleccion y bases por año

| Metodo | Ruta | Funcion |
|---|---|---|
| GET | `/api/papelera-listar` | Lista los snapshots de registros borrados |
| POST | `/api/papelera-restaurar` | Restaura un snapshot en su modulo y lo retira de la papelera |
| POST | `/api/papelera-borrar` | Borra definitivamente un snapshot de la papelera |
| POST | `/api/nukear-bd` | Vacia los nueve modulos conservando catalogos; los registros pasan a la papelera |
| POST | `/api/eliminar-seleccion` | Mueve a la papelera los IDs enviados (JSON) del modulo indicado |
| POST | `/api/crear-bd-anio` | Crea `expedientes_<año>.db` en el directorio de datos y la abre aplicando schema y migraciones |
| GET | `/api/hojas` | Lista las hojas de la BD y la hoja activa |
| POST | `/api/hojas/crear` | Crea una hoja (año) copiando los catalogos de la hoja activa |
| POST | `/api/hojas/activar` | Activa una hoja como hoja de trabajo |

Los endpoints `/api/hojas*` corresponden al mecanismo de hojas/años de la
migracion v9 (implementado), que sustituye a `crear-bd-anio`.

### Base de datos y catalogos

Los catalogos son globales para la aplicacion y se administran desde el
formulario con las restricciones del modulo activo. `Gerencias` permanece como
un catalogo unico, aunque los selectores limitados por `GerenciasIDs` no admiten
IDs nuevos; el administrador contextual no ofrece crear una gerencia
inutilizable. Para una superintendencia se selecciona la gerencia padre por su
nombre visible y la interfaz envia el ID correspondiente. Las mutaciones
refrescan los selectores y los nombres de los chips de documentos seleccionados.

| Metodo | Ruta | Funcion |
|---|---|---|
| POST | `/api/abrir-bd` | Abre ruta local en Wails o procesa ruta/subida validada en HTTP |
| POST | `/api/optimizar-bd` | Fuerza backup y ejecuta `VACUUM` |
| GET | `/api/catalogos` | Devuelve globalmente la copia en cache de los catalogos |
| POST | `/api/guardar-catalogo` | Crea un valor de catalogo |
| POST | `/api/actualizar-catalogo` | Actualiza un valor de catalogo |
| POST | `/api/eliminar-catalogo` | Elimina un valor sin referencias incompatibles |

### Historial persistente

| Metodo | Ruta | Funcion |
|---|---|---|
| POST | `/api/modulo-undo` | Deshace en el scope del modulo |
| POST | `/api/modulo-redo` | Rehace en el scope del modulo |
| GET | `/api/modulo-history-status` | Devuelve `canUndo` y `canRedo` |
| GET | `/api/ruta-procesos-history-status` | Devuelve `canUndo` y `canRedo` del historial separado de Ruta |
| POST | `/api/ruta-procesos-undo` | Deshace una accion de Ruta y devuelve su etiqueta |
| POST | `/api/ruta-procesos-redo` | Rehace una accion de Ruta y devuelve su etiqueta |

### Ruta de Procesos

| Metodo | Ruta |
|---|---|
| GET | `/api/ruta-procesos` |
| POST | `/api/ruta-procesos-hoja-crear` |
| POST | `/api/ruta-procesos-hoja-eliminar` |
| POST | `/api/ruta-procesos-junta-crear` |
| POST | `/api/ruta-procesos-junta-actualizar` |
| POST | `/api/ruta-procesos-junta-eliminar` |
| POST | `/api/ruta-procesos-semana-agregar` |
| POST | `/api/ruta-procesos-semana-eliminar` |
| POST | `/api/ruta-procesos-proceso-agregar` |
| POST | `/api/ruta-procesos-proceso-eliminar` |
| POST | `/api/ruta-procesos-proceso-reordenar` |
| POST | `/api/ruta-procesos-leyenda-crear` |
| POST | `/api/ruta-procesos-leyenda-actualizar` |
| POST | `/api/ruta-procesos-leyenda-eliminar` |
| POST | `/api/ruta-procesos-leyenda-reordenar` |
| POST | `/api/ruta-procesos-leyenda-bloquear` |
| POST | `/api/ruta-procesos-cronograma-guardar` |
| POST | `/api/ruta-procesos-cronograma-eliminar` |

## Importacion Excel

El importador se ejecuta con `python3 data/importar_datos.py`. Ya aplica estas
reglas de contenido:

- `OBSERVACIONES` representa la nota actual y se guarda en `notas`.
- `OBSERVACIONES HISTORIAL` no se importa como historial ni como observacion
  actual.
- `HISTORIAL` y `HISTORIAL COMPLETO` tampoco se importan como texto.
- Los snapshots `hist_*` generados despues de la importacion son la fuente de
  auditoria de cambios posteriores.
- Recobros normaliza Servicios, Beneficios, Nota de Débito y el costo informado
  de forma independiente. El costo manual puede ser negativo o permanecer
  vacío y no se infiere a partir de los otros importes.
- Las columnas de inicio y final admiten hasta diez períodos alineados: el
  primero ocupa los campos base y los restantes se guardan en
  `fechas_adicionales`. Los huecos se conservan y los excesos o valores
  inválidos se registran en el reporte.

El importador descubre y aplica las migraciones contiguas 001-020, genera una BD
con `PRAGMA user_version = 20` y valida la version final. Genera dos juegos de
salida: la BD cargada (`expedientes.db`/`.sql`, con registros) y la BD limpia
(`expedientes_limpio.db`/`.sql`, solo con los catalogos, incluidos los creados
desde el Excel). Los flags `--clean-only` y `--data-only` limitan la generacion
a uno de los dos juegos; `--db-clean` y `--sql-output-clean` cambian las rutas
de la BD limpia. El costo manual, los períodos múltiples y la importacion real
ya fueron verificados. El detalle
esta en [`mapeo_excel_bd.md`](mapeo_excel_bd.md).

La salida canonica regenerable es `data/expedientes.db` junto con su contraparte
limpia `data/expedientes_limpio.db`; no se mantienen otras BD en la raiz del
repositorio. El script tambien reemplaza `data/expedientes.sql` y el respaldo
limpio solo despues de validar integridad, claves foraneas y schema.

## Build y verificacion

```bash
go test ./...
go test -tags wails ./...
make wails-build-linux-prod
make wails-build-win
make manual-smoke
```

La captura de escritorio HTTP en Linux fue regenerada e inspeccionada. La
validacion visual del runtime nativo Wails en Linux y Windows fue completada,
incluida la validacion manual en Windows.
La unica validacion pendiente es con una base de datos grande en un entorno de
produccion.

El estado de verificaciones y pendientes se mantiene en
[`estado_implementacion.md`](estado_implementacion.md).

## Notas técnicas

- Las conclusiones vigentes sobre utilidades faltantes del build vendorizado de
  Tailwind, junto con los problemas de estilos que siguen pendientes, se
  mantienen en [`estado_implementacion.md`](estado_implementacion.md).
