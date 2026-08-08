# Aprobación JD

## Propósito
Registrar procesos remitidos para aprobación de Junta Directiva, con presupuesto, plan, frentes y tiempo de ejecución.

## Campos y reglas específicas
Identifique el proceso con **SOLPED**, **Plan Contrataciones** y **Descripción del Proceso**. Complete **Fecha Presupuesto Base**, **Presupuesto Base (Bs)**, **Tipo de Cambio**, **Presupuesto Base (USD)**, **Cant. Frentes** y **Tiempo de Ejecución**. Con tipo de cambio válido se muestra la equivalencia monetaria con dos decimales. Cant. Frentes no puede ser negativa y al salir de Tiempo de Ejecución se agrega “DÍAS” si falta.

![Formulario de Aprobación JD con SOLPED, plan, cantidad de frentes, presupuesto base y tiempo de ejecución visibles](img/modulo-aprobacion-jd-formulario.png)

## Flujo recomendado
1. Identifique el proceso con SOLPED y descripción.
2. Seleccione el plan y registre la cantidad de frentes.
3. Complete fecha, tipo de cambio y presupuesto base.
4. Registre responsables, estatus, fechas y tiempo de ejecución.

## Cómo verificar que funcionó
La fila muestra SOLPED, gerencia, documentos, descripción, estatus y Presupuesto (Bs). Abra el registro y confirme plan, conversión, frentes y tiempo.

## Advertencias
- Sin tipo de cambio no se calcula el segundo importe.
- Si escribe Cant. Frentes directamente, revise que sea un entero no negativo.
- Tiempo de Ejecución es texto y no se obtiene de fechas.
