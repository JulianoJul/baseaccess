# Reposos Médicos

## Propósito
Registrar reposos médicos con duración, fechas, documento de soporte, unidad responsable y estatus.

## Campos y reglas específicas
**Días Período** indica la duración; **Desde** y **Hasta** delimitan el reposo y Desde no puede ser posterior a Hasta; **Fecha Recibido** registra cuándo llegó el soporte. Este módulo muestra Emisor, Estatus y Fecha Recibido, pero no Receptor ni Fecha Devuelto.

![Formulario de Reposos Médicos con los días del período, las fechas del reposo y el estatus visibles](img/modulo-reposos-formulario.png)

## Flujo recomendado
1. Seleccione el documento de soporte y la unidad.
2. Registre Desde, Hasta y Días Período.
3. Complete Emisor, Estatus y Fecha Recibido.
4. Añada en Observaciones o Notas solo información pertinente.

## Cómo verificar que funcionó
La fila muestra gerencia, documentos, días, Desde, Hasta y estatus. Compruebe que el rango y la duración coincidan con el soporte recibido.

## Advertencias
- Días Período no se calcula a partir de las fechas ni se compara con ellas.
- Introduzca Días Período como un número entero.
- No busque Receptor ni Fecha Devuelto: no forman parte de este formulario.
