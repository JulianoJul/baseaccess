# Deshacer y rehacer

La aplicación ya está abierta y lista. **Deshacer** vuelve un paso atrás y
**Rehacer** recupera un paso que acaba de deshacer. El contexto activo decide
qué cambia.

## Elegir el contexto

- **Formulario abierto:** cambia el borrador que todavía no ha guardado. Al
  cerrar el formulario, este historial desaparece.
- **Tabla de un módulo:** cambia una creación, edición o eliminación que ya
  guardó. Primero compruebe que está en el módulo correcto.
- **Ruta de Procesos abierta:** sus propios botones cambian solo lo que ocurre
  dentro de esa ventana.

En un formulario con cambios, **Deshacer** y **Rehacer** aparecen junto a las
acciones del formulario y solo afectan el borrador sin guardar.

![Controles Deshacer y Rehacer dentro de un formulario con cambios sin guardar](img/historial-formulario.png)

En la tabla de un módulo, los mismos botones aparecen en la barra lateral y
afectan las acciones ya guardadas.

![Controles Deshacer y Rehacer del módulo en la barra lateral con la acción de deshacer disponible](img/historial-modulo.png)

Use los botones visibles del contexto. También puede usar `Ctrl+Z`/`Cmd+Z` para
deshacer y `Ctrl+Y`, `Cmd+Y` o `Ctrl+Mayús+Z`/`Cmd+Mayús+Z` para rehacer.

**Resultado esperado:** aparece un aviso y la zona correspondiente muestra el
estado anterior o siguiente.

## Pasos seguros

1. Mire si está en un formulario, en una tabla o en Ruta de Procesos.
2. Pulse **Deshacer** y revise el cambio mostrado.
3. Si era lo que necesitaba, continúe. Si no, pulse **Rehacer**.
4. En el formulario, pulse **Guardar** solo cuando el borrador sea correcto.

Después de deshacer, una acción nueva elimina los pasos disponibles para
rehacer en ese contexto. Un botón desactivado significa que no hay otro paso.

## Auditoría

El **Historial** de un registro sirve para consultar versiones anteriores; no es
el botón **Deshacer** y no restaura datos por sí solo. Abra el detalle de una fila
y pulse **Ver Historial** para revisar sus valores.

**Fallos comunes:** si el atajo cambia el formulario, cierre o guarde el
formulario antes de deshacer en la tabla. Si Ruta de Procesos está abierta, sus
controles tienen prioridad.

## Cómo verificar que funcionó

Haga un cambio de prueba en el contexto activo, deshágalo y compruebe el aviso y
la vista; después rehágalo si corresponde.
