# Validación de integración del LMS

Esta guía valida el LMS completo contra una base de datos de integración. Ejecútala en un entorno aislado con TLS y autenticación configurados. No uses fichas ni cuentas de producción.

## Datos requeridos

Prepara una ficha activa con un instructor asignado y dos aprendices activos. Crea cuentas que correspondan a esas personas y confirma que el instructor tenga los permisos LMS y los aprendices puedan entrar al aula. Prepara también una segunda ficha ajena a esas tres cuentas, un administrador de sistema y una cuenta autenticada sin permisos LMS.

Registra los IDs de usuario, ficha, actividad, aprendices y entrega de prueba. La API requiere un JWT válido y recibe `multipart/form-data` para archivos.

## Esquema y persistencia

- Arranca el backend contra una base existente que contenga datos de integración. Confirma que las tablas LMS se creen y que los datos previos sigan presentes.
- Reinicia el backend y confirma que el proceso de verificación del esquema termina correctamente por segunda vez.
- Publica una actividad con un PDF adjunto y una entrega PDF. Confirma que los archivos estén bajo `storage/lms` y que la respuesta contenga metadatos, sin exponer la ruta física.
- Reinicia el servicio y descarga ambos adjuntos usando sus rutas LMS autenticadas. El contenido debe coincidir con el archivo subido.
- Confirma que no se pueda recuperar el archivo desde una ruta estática pública.

## Flujo por rol

1. El aprendiz A lista sus aulas y abre la ficha asignada.
2. El instructor publica una actividad con plazo y puntaje máximo de 80.
3. El aprendiz A entrega un PDF antes del plazo. La respuesta debe marcar la entrega como enviada y no tardía.
4. El aprendiz A deshace la entrega. Debe quedar como borrador y conservar sus adjuntos.
5. El aprendiz A reenvía sin subir archivos nuevos. La entrega debe volver a estado enviado usando los adjuntos guardados.
6. El instructor consulta la actividad, descarga la entrega y asigna 80 puntos con comentario.
7. El aprendiz A ve la nota y el comentario. Las acciones para editar o deshacer deben estar ocultas o deshabilitadas.
8. Intenta calificar con 81 puntos y modificar la entrega calificada. El servidor debe rechazar ambas acciones.
9. En una segunda actividad, entrega después del plazo. La respuesta debe marcarla tardía y el instructor aún debe poder revisarla.

## Matriz de autorización

Ejecuta cada caso con una cuenta independiente y conserva el código HTTP y el cuerpo de respuesta.

| Actor | Acción | Resultado esperado |
| --- | --- | --- |
| Sin autenticar | Llamar cualquier ruta `/api/lms` | `401` |
| Cuenta sin permiso LMS | Listar aulas o entrar a una actividad | `403` |
| Aprendiz A | Abrir aulas, actividades y archivos de la ficha asignada | Permitido |
| Aprendiz A | Abrir la ficha ajena o descargar archivos de otra entrega | Rechazado, sin filtrar contenido |
| Aprendiz A | Consultar o deshacer la entrega del aprendiz B | Rechazado |
| Instructor asignado | Publicar y calificar en su ficha | Permitido |
| Instructor asignado | Publicar o calificar en la ficha ajena | Rechazado |
| Instructor | Consultar auditoría LMS | `403` |
| Superadministrador | Consultar auditoría LMS | Permitido |

## Archivos y límites

- Una entrega acepta hasta ocho PDF de máximo 10 MiB cada uno.
- La entrega rechaza archivos con extensión no PDF, contenido que no inicia con `%PDF`, archivos mayores al límite y lotes de más de ocho archivos.
- La publicación acepta los tipos documentados en `implementation-plan.md`, hasta ocho archivos de máximo 10 MiB.
- Cuando una carga falla, confirma que no queden archivos temporales ni registros parciales.

## Cierre

Guarda los resultados de la matriz, el SHA desplegado y la versión de esquema con el registro del despliegue. Elimina las cuentas y archivos de prueba al terminar la validación.
