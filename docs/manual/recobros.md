# Recobros

## Propósito
Registrar recobros por período, sus componentes económicos y el seguimiento del documento.

## Campos y reglas específicas
**Asunto del Recobro** identifica el concepto. Cada período tiene **Fecha de Inicio** y **Fecha Final**; Inicio no puede ser posterior a Final. Se pueden registrar entre uno y diez períodos. **Servicios**, **Beneficios**, **(-) Nota de Débito (Reverso)** y **Costo del Servicio ($)** son importes independientes. El costo es manual, editable, puede ser negativo y puede dejarse vacío.

![Formulario de Recobro con Servicios, Beneficios, Nota de Débito y el Costo del Servicio ingresado manualmente](img/modulo-recobros-costo-manual.png)

## Flujo recomendado
1. Escriba el asunto y defina el primer período.
2. Si corresponde, aumente la cantidad de períodos y complete cada par de fechas.
3. Introduzca Servicios y Beneficios.
4. Registre la Nota de Débito.
5. Registre el costo del servicio manualmente y complete el seguimiento.

## Cómo verificar que funcionó
La fila muestra gerencia, documentos, asunto, estatus y Servicios. Abra el registro y confirme que el costo conserva el valor manual y que todos los períodos mantienen sus fechas y posiciones.

## Advertencias
- El costo del servicio es un dato manual editable y puede ser negativo.
- El costo no se recalcula al cambiar Servicios, Beneficios o la Nota de Débito.
- Las fechas parciales no se borran ni producen una alerta destructiva. Un rango completo invertido bloquea el guardado hasta corregirlo.
- Reducir la cantidad de períodos cuando los sobrantes tienen datos exige confirmación y elimina únicamente los períodos que quedan fuera.
