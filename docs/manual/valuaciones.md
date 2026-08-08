# Valuaciones

## Propósito
Registrar una valuación asociada a un proceso contratado, con su proforma, período y monto.

## Campos y reglas específicas
Identifique el proceso con **SOLPED**, **Nro. Proceso**, **Nro. Proforma** y **Descripción del Proceso**. Registre **Presupuesto Base**, **Tipo de Cambio**, empresa adjudicada, contratos SICAC y SAP, tiempo de ejecución, montos adjudicados, **Período Valuación Desde**, **Período Valuación Hasta** y **Monto Valuación**. Con un tipo de cambio válido se muestra la equivalencia de los importes con dos decimales. Desde no puede ser posterior a Hasta; al salir de Tiempo de Ejecución se agrega “DÍAS” si falta.

![Formulario de Valuación con el proceso identificado, el tipo de cambio, el período y el monto de la valuación visibles](img/modulo-valuaciones-formulario.png)

## Flujo recomendado
1. Identifique el proceso y su proforma.
2. Registre tipo de cambio y un importe del presupuesto.
3. Complete empresa, contratos y montos adjudicados.
4. Indique período y monto de la valuación.

## Cómo verificar que funcionó
La fila muestra SOLPED, gerencia, documentos, descripción, estatus y Monto Valuación. Abra el registro y compruebe tipo de cambio, monedas, período y proforma.

## Advertencias
- Sin tipo de cambio válido no se convierte entre monedas.
- Cambiar el tipo de cambio puede actualizar la equivalencia del último monto editado; revise ambos importes.
- Monto Valuación no se calcula a partir del período ni de los montos adjudicados.
