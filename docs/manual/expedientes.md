# Control Docs. Presidencia

## Propósito
Registrar y dar seguimiento a un expediente de contratación, desde su identificación hasta la adjudicación y firma del contrato.

## Campos y reglas específicas
Identifique el expediente con **SOLPED**, **Nro. Proceso** y **Descripción del Proceso**. También se muestran el plan, modalidad, artículo normativo, tipo de contrato, presupuesto base, tipo de cambio, acta de apertura, resultado, empresa adjudicada, contratos SICAC y SAP, tiempo de ejecución y fecha de firma.

Los **frentes** son las partes o áreas en que se divide el proceso:
- **Frente A:** primera parte del alcance.
- **Frente B:** segunda parte del alcance.
- **Frente C:** tercera parte del alcance.

Registre solo la cantidad de frentes que corresponda; nunca puede ser menor que cero. El botón de los frentes alterna los nombres por letra (A/B/C) y por número (1/2/3). Con dos o más frentes, los campos normales de empresa y montos se ocultan y aparece un único juego de campos para **Frente A** dentro del cuadro, seguido de los frentes adicionales. Al volver a un frente, el cuadro desaparece y los campos normales vuelven a mostrarse; si los frentes retirados tienen datos, la aplicación pide confirmación antes de eliminarlos.

![Formulario de un expediente con frentes A/B/C: los campos de Frente A aparecen dentro del cuadro cuando se indican dos o más frentes, y el botón permite alternar los nombres](img/modulo-expedientes-frentes.png)

Con un tipo de cambio válido, al indicar un monto en USD o Bs se muestra su equivalente con dos decimales. Al salir de **Tiempo Ejecución**, se agrega “DÍAS” si falta.

## Flujo recomendado
1. Busque o identifique el expediente mediante SOLPED, número y descripción.
2. Seleccione la clasificación contractual y registre el presupuesto base.
3. Indique cantidad de frentes, gestión y resultado del proceso.
4. Complete adjudicación, contratos, tiempo y fecha de firma cuando correspondan.
5. Revise fechas, montos y equivalencias antes de guardar.

## Cómo verificar que funcionó
La fila muestra SOLPED, gerencia, documentos, descripción, estatus y número de proceso. Al abrirla, confirme la clasificación, presupuesto, responsables, fechas, empresa, contratos y datos legales.

## Advertencias
- Sin tipo de cambio no se calcula la equivalencia entre USD y Bs.
- **Tiempo Ejecución** es texto; escriba una unidad clara y revíselo al salir del campo.
- El formulario permite guardar campos vacíos; compruebe que la fila no muestre información incompleta.
