# Certificación BDU

## Propósito
Registrar la certificación económica de BDU mediante los totales de presupuesto, adjudicación, contrato, ejecución y pago.

## Campos y reglas específicas
Registre **Presupuesto Base Total ($)**, **Monto Adjudicado Total ($)**, **Monto del Contrato**, **Monto Ejecutado** y **Monto Pagado**. Los cinco importes se capturan por separado; el módulo ofrece la gerencia CONTRATACIÓN y sus superintendencias asociadas.

![Formulario de Certificación BDU con los montos de presupuesto, adjudicación, contrato, ejecución y pago visibles](img/modulo-certificacion-bdu-formulario.png)

## Flujo recomendado
1. Seleccione documento, emisor y unidad.
2. Registre presupuesto y monto adjudicado.
3. Complete contrato, ejecución y pago usando un criterio monetario consistente.
4. Actualice estatus, responsables y fechas de circulación.

## Cómo verificar que funcionó
La fila muestra gerencia, documentos, Presupuesto Total USD, Monto Contrato y estatus. Abra el registro para comprobar también los montos adjudicado, ejecutado y pagado.

## Advertencias
- El módulo no calcula diferencias, porcentajes ni saldos entre importes.
- No impide que Pagado sea mayor que Ejecutado o Contrato; revise la coherencia.
- El formulario no exige montos y los vacíos pueden aparecer como `N/A`.
