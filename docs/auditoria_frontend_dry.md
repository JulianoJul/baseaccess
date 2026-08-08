# Auditoría Frontend: DRY e Inconsistencias

## Alcance

Auditoría estática de las plantillas HTML, CSS propio y JavaScript de Alpine.
El objetivo es reducir duplicación, corregir contratos visuales rotos y
uniformar estados y accesibilidad.

**Restricción de implementación:** esta auditoría identifica problemas en
`Ruta de Procesos`, pero la implementación solicitada no debe modificar
`web/templates/ruta_procesos.html` ni los estilos o scripts específicos de
Ruta. Esos hallazgos quedan documentados como trabajo futuro separado.

## Hallazgos prioritarios

### 1. Variantes CSS usadas pero no definidas

- **Severidad:** Alta.
- **Referencias:** `web/templates/form.html:18-46,227,243,282,387`,
  `web/templates/index.html:514,525-528`,
  `web/static/vendor/styles.css:39-114`.
- Se usan `btn-xs`, `btn-warning` e `input-xs`, pero solo existen `btn-sm`,
  `btn-lg`, `btn-primary`, `btn-secondary` y `btn-danger`.
- El botón de advertencia pierde su tratamiento semántico y los controles
  `xs` conservan el tamaño normal.
- **Corrección:** definir variantes reutilizables y mantener una escala de
  tamaños única.

### 2. Utilidades de color declaradas en HTML sin selector efectivo

- **Severidad:** Alta.
- **Referencias:** `web/templates/form.html:35,227,243,282,387`,
  `web/templates/index.html:152,175,372,410,519,637,675-679`,
  `web/static/vendor/styles.css:607-630`.
- Varias clases Tailwind con opacidad fueron purgadas o nunca se generaron:
  `bg-amber-500/10`, `border-amber-500/50`, `border-emerald-500/30`,
  `bg-red-900/30`, `border-teal-700/50` y varios estados `hover:border-*`.
- Alertas, estados activos y tarjetas pierden fondos o bordes previstos.
- **Corrección:** preferir clases semánticas estables para alertas, selección,
  tarjetas y estados; completar la safelist solo cuando una utilidad sea
  realmente necesaria.

### 3. Overlays Alpine sin `x-cloak`

- **Severidad:** Alta.
- **Referencias:** `web/templates/index.html:224-606` y la regla
  `[x-cloak]` de `web/static/vendor/styles.css:1198`.
- Los modales gobernados por `x-show` nacen visibles hasta que Alpine procesa
  la página.
- Puede aparecer un flash de modales o quedar bloqueada temporalmente la UI.
- **Corrección:** todo overlay inicialmente oculto debe incluir `x-cloak`.

### 4. Tres implementaciones de modal sin shell común

- **Severidad:** Alta.
- **Referencias:** `web/templates/index.html:224-696`,
  `web/templates/index.html:268-286` y los submodales de
  `web/templates/ruta_procesos.html:218-348`.
- Se mezclan Alpine con `x-show`, modales imperativos con `hidden` y submodales
  de Ruta con otra API.
- Cabecera, overlay, cierre, transiciones, semántica y foco no son uniformes.
- **Corrección fuera de Ruta:** estandarizar los modales de la aplicación
  principal con un shell común o, como mínimo, con atributos y clases comunes.
  No modificar los submodales de Ruta en esta tarea.

### 5. Tema inicial no validado y posible flash oscuro

- **Severidad:** Media-alta.
- **Referencias:** `web/templates/index.html:20-22` y
  `web/static/vendor/alpine-app.js:305-313,382-385`.
- El `body` no nace con `data-theme`; Alpine lo aplica después.
- El valor de `localStorage` se usa sin validar en el arranque, aunque el
  setter sí limita el valor a `light` o `dark`.
- **Corrección:** validar el valor inicial y aplicar un tema seguro antes de
  que el estado se use; evitar estados híbridos.

### 6. El bloqueo de scroll de modales no tiene una única autoridad

- **Severidad:** Media.
- **Referencias:** store de modales y `AppUI.close()` en
  `web/static/vendor/alpine-app.js`.
- El stack de modales bloquea `body.style.overflow`, pero un diálogo de
  confirmación puede restaurarlo aunque el modal inferior siga abierto.
- **Corrección:** centralizar el contador o consultar el stack antes de
  restaurar el scroll.

### 7. Duplicación de tablas por módulo

- **Severidad:** Media.
- **Referencias:** `web/templates/tabla.html:15-75,113-172`.
- Nueve ramas repiten encabezados, celdas, clases de truncado y badges de
  estatus.
- El componente obsoleto `tabla_action_buttons_alpine` también difiere de la
  tabla real y no pasa el módulo al manejar fijados.
- **Corrección:** extraer badge y acciones a parciales; describir las columnas
  por módulo mediante configuración, preservando las diferencias reales.

### 8. Duplicación de campos complejos en formularios

- **Severidad:** Media.
- **Referencias:** `web/templates/form.html:213-219,340-346,422-427`,
  `web/templates/form.html:366-382` y
  `web/templates/components.html:69-87`.
- `Tiempo Ejecución` aparece tres veces con wrappers y etiquetas distintas.
- El spinner de fechas repite el spinner de frentes.
- **Corrección:** extraer parciales para tiempo, spinner y fila de fechas,
  manteniendo sus expresiones específicas como parámetros.

### 9. Etiquetas y controles manuales sin asociación accesible

- **Severidad:** Media.
- **Referencias:** `web/templates/form.html:213-219,340-346,422-427,438-454`,
  `web/templates/components.html:125-184` y
  `web/templates/ruta_procesos.html:43-56`.
- Los componentes genéricos sí usan `for`/`id`, pero varios campos manuales no.
- **Corrección fuera de Ruta:** completar `for`/`id` en los campos generales,
  formularios y filtros de la aplicación. No modificar los campos de Ruta en
  esta tarea.

### 10. CSS con varias fuentes de verdad para la paleta

- **Severidad:** Alta como deuda DRY.
- **Referencias:** `web/static/vendor/styles.css:1-37,893-917,1315-1521,
  2176-2188,2436-2546,2706-2735`.
- Existen varios `:root`, bloques light/dark y capas llamadas “authoritative”
  y “final”. Valores iguales reciben nombres distintos o se sobrescriben con
  `!important`.
- **Corrección fuera de Ruta:** consolidar tokens genéricos de la aplicación
  en una única capa. No tocar tokens ni reglas específicas de Ruta en esta
  implementación.

### 11. Barra de módulos con modelos de posicionamiento contradictorios

- **Severidad:** Media.
- **Referencias:** `web/static/vendor/styles.css:2087-2111`.
- La barra se configura primero como `fixed` y después como `static`.
- Las coordenadas y compensaciones de la primera implementación quedan
  inoperantes.
- **Corrección:** elegir un único modelo para la barra principal y eliminar
  reglas muertas.

### 12. Estados de foco y errores no uniformes

- **Severidad:** Media.
- **Referencias:** estilos de foco en `web/static/vendor/styles.css:301-308,
  1576-1578` y controles de formularios en
  `web/templates/components.html:33-41`.
- Inputs, botones, celdas y controles especiales tienen tratamientos distintos;
  el foco puede ocultar el estado inválido de un campo.
- **Corrección fuera de Ruta:** definir un estado `:focus-visible` común y
  conservar el contraste de `aria-invalid`/`user-invalid` durante el foco.

## Hallazgos excluidos de esta implementación

Estos puntos son válidos, pero no deben modificarse ahora porque afectan a
Ruta de Procesos:

- El Gantt reserva paneles laterales fijos y se recorta en móvil:
  `web/static/vendor/styles.css:1742-1749`.
- La barra de selección múltiple de Ruta no tiene estrategia completa de
  reflujo móvil.
- `route-multi-toggle` no declara `data-junta`, aunque el JavaScript lo busca.
- La paleta de Ruta combina colores hardcodeados con tokens y el Gantt ignora
  tokens anteriores en `web/static/vendor/styles.css:3162-3189`.
- Existen selectores históricos de Ruta sin consumidores actuales, como
  `.route-week-actions`, `.route-gantt-actions-cell` y `.route-process-row`.
- Las etiquetas y estilos inline de `web/templates/ruta_procesos.html` quedan
  fuera del alcance de esta ronda.

## Orden sugerido de implementación

1. Corregir `x-cloak`, tema inicial, variantes CSS y utilidades semánticas.
2. Uniformar los modales de la aplicación principal sin tocar Ruta.
3. Corregir asociaciones `label`/`id`, foco y estados inválidos.
4. Extraer componentes repetidos de formularios y tablas.
5. Eliminar reglas CSS genéricas obsoletas y consolidar tokens genéricos.
6. Ejecutar `go test ./...`, `make manual-build` y pruebas visuales en tema claro,
   tema oscuro y viewport móvil.
