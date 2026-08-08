# Ruta de Procesos

Esta pantalla permite consultar y completar el cronograma de una junta. En él
puede organizar hojas, juntas, semanas, procesos y actividades por día.

## Abrir Ruta

1. Abra el menú lateral de la aplicación y seleccione **Ruta de Procesos**.

![Menú lateral abierto con Ruta de Procesos seleccionada y la lista de hojas disponible](img/ruta-contexto.png)

2. En la lista, elija la hoja que desea consultar.
3. Elija la junta. Revise que el encabezado muestre su **REF** y su número.

**Resultado esperado:** se muestra la junta con sus semanas, procesos, leyendas y
actividades.

## Preparar la hoja y la junta

1. Para crear una hoja, pulse **Nueva**, escriba su nombre y seleccione **Crear
   Hoja**.
2. En la hoja, pulse **Nueva Junta**.
3. Complete o revise **REF**, número, nombre y fecha, y pulse **Guardar Junta**.

**Resultado esperado:** la hoja o la junta queda seleccionada y sus datos se ven
en el encabezado. Al eliminar una hoja o junta, la aplicación solicita
confirmación antes de quitar su contenido.

![Ruta abierta con la hoja activa seleccionada y el encabezado de la junta mostrando su REF y número](img/ruta-hoja-junta.png)

## Añadir semanas y procesos

1. En el cronograma, pulse **Añadir semanas**.
2. Indique las fechas de **Desde** y **Hasta**. Puede usar entre 1 y 5 días.
3. Pulse **Confirmar Semana**.
4. Pulse **Añadir proceso**, escriba el nombre y confirme.
5. Para ver u ocultar el contenido de un proceso, pulse su nombre para
   **expandirlo** o contraerlo.

**Resultado esperado:** la semana aparece con sus días y el proceso aparece como
una fila del cronograma. Para quitar una semana, use **Eliminar semanas**,
selecciónela, confirme y revise el resultado.

![Cronograma con las semanas agregadas y los procesos visibles como filas expandibles](img/ruta-semanas-procesos.png)

## Usar leyendas y celdas

1. Pulse **Añadir leyenda**, escriba el nombre, elija un color y pulse
   **Guardar**. La leyenda se muestra en el panel y queda disponible para las
   celdas.
2. Seleccione la celda donde se cruzan un proceso y un día.
3. En **Agregar etapa**, elija una leyenda, escriba una nota si lo necesita y
   pulse **Agregar**.

**Resultado esperado:** la celda muestra una franja con el color elegido. Al
abrirla de nuevo puede revisar sus datos; una celda puede tener varias
actividades. La `x` permite quitar una actividad después de confirmar.

![Panel de leyendas de Ruta y una celda del cronograma marcada con una actividad de color](img/ruta-leyendas-celdas.png)

Las flechas de las leyendas cambian su orden. El candado oculta las opciones de
edición y eliminación; desbloquéelo para mostrarlas.

## Selección múltiple y vista previa

1. Pulse **Selección múltiple** en la junta y haga clic en las celdas que quiera
   marcar. También puede mantener `Ctrl` mientras hace clic.
2. Revise el contador de días seleccionados y la **vista previa** de la
   selección.
3. Elija una leyenda y pulse **Aplicar**. Use **Limpiar** para cancelar la
   selección.

![Tres celdas seleccionadas en el cronograma: el contador de días y la vista previa se actualizan y el botón Aplicar queda habilitado](img/ruta-seleccion-multiple.png)

**Resultado esperado:** las celdas seleccionadas reciben la misma leyenda en
una sola operación.

## Deshacer, rehacer y exportar

1. Use **Deshacer** o **Rehacer** en el encabezado para recorrer los cambios de
   Ruta. Después de cada acción, revise la notificación y la cuadrícula.
2. Pulse **Exportar** para generar un PNG del cronograma visible, con semanas,
   procesos, leyendas y actividades, sin los controles de edición.

**Resultado esperado:** la acción se revierte o se recupera, o bien se obtiene
la imagen `ruta-procesos.png`.

## Confirmaciones y problemas comunes

- Si una acción de eliminación muestra una confirmación, léala y pulse la
  opción correspondiente; pulse **Cancelar** si no desea continuar.
- Si no ve una hoja, junta, semana o proceso, revise que haya seleccionado la
  hoja y junta correctas y que el proceso no esté contraído.
- Si una celda no cambia, compruebe que seleccionó una leyenda y que pulsó
  **Agregar** o **Aplicar**.
- Si la exportación no coincide con lo esperado, expanda los procesos y revise
  la selección antes de pulsar **Exportar**.

## Cómo verificar que funcionó

Abra Ruta, seleccione una junta y confirme que se ven su REF, número, semanas y
procesos. Agregue una leyenda a una celda, pruebe **Deshacer** y **Rehacer**, y
compruebe que **Exportar** genera el PNG del cronograma.
