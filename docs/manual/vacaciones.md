# Vacaciones

## Propósito
Registrar períodos de vacaciones por año, días y rango de fechas, junto con su seguimiento documental.

## Campos y reglas específicas
**Año Período** identifica el año. **Desde** y **Hasta** delimitan las vacaciones; Desde no puede ser posterior a Hasta. **Cantidad de Días** se calcula al cambiar cualquiera de esas fechas, contando ambos días, y puede editarse si aplica otro criterio laboral.

![Formulario de Vacaciones con el año del período, las fechas Desde y Hasta, y la Cantidad de Días calculada visibles](img/modulo-vacaciones-formulario.png)

## Flujo recomendado
1. Indique el año del período.
2. Registre Desde y Hasta.
3. Revise la Cantidad de Días y ajústela solo si corresponde.
4. Complete documento, responsables, estatus y fechas de circulación.

## Cómo verificar que funcionó
La fila muestra gerencia, documentos, año, días, Desde, Hasta y estatus. Compare los datos del período con el soporte de vacaciones.

## Advertencias
- Los días se calculan al cambiar fechas, pero un valor editado manualmente no se compara con el rango.
- Introduzca Año Período y Cantidad de Días como números enteros.
- La validación del rango solo actúa cuando ambas fechas tienen valor.
