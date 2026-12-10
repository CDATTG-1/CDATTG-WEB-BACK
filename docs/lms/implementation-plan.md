# LMS en el backend: alcance e implementación

## Objetivo

Incorporar al backend actual un módulo LMS ligado a las fichas de caracterización. El módulo debe permitir que instructores y aprendices trabajen dentro de las fichas a las que pertenecen, con permisos verificados en servidor y archivos almacenados fuera del directorio público.

## Estado

El backend y el frontend del primer alcance están implementados: aulas por ficha, publicaciones y adjuntos, entregas PDF, revisión y calificación, historial de notas y auditoría restringida a superadministración. La compilación de ambos proyectos está verificada. La validación funcional en una base de integración con usuarios por rol está documentada en [`integration-validation.md`](integration-validation.md) y queda pendiente de ejecutarse contra un entorno con datos de prueba.

## Alcance funcional

- Listar aulas y consultar el aula de una ficha.
- Publicar avisos y actividades con fecha límite y archivos de apoyo.
- Entregar evidencias, consultar el estado de entrega y permitir retractarla cuando las reglas lo permitan.
- Revisar y calificar entregas, con retroalimentación e historial de calificaciones.
- Consultar auditoría de carpetas y actividad del LMS con acceso restringido a superadministración.

## Fases

1. **Auditoría y adaptación:** contrastar la implementación histórica `feature/LMS` del monolito con el modelo actual de personas, fichas, matrículas, instructores, permisos y almacenamiento. Completado.
2. **Persistencia y permisos:** agregar modelos y parches de esquema idempotentes, registrar los permisos LMS en Casbin y sincronizarlos al iniciar la API. Completado.
3. **Servicios y API:** incorporar repositorios, validaciones de acceso por ficha, gestión de actividades, entregas, calificaciones, descargas e historial. Completado.
4. **Archivos y controles de acceso:** conservar los archivos en almacenamiento privado, comprobar pertenencia y relación con la actividad en cada descarga, y limitar acciones según rol y estado. Completado.
5. **Integración y documentación:** conectar la matrícula y el estado de instructor con el acceso LMS, integrar las pantallas en las rutas protegidas del frontend y documentar rutas y configuración. Completado. La matriz funcional de integración está preparada, pendiente de ejecutarse en un entorno con datos de prueba.

## Criterios de aceptación

- Un usuario no puede consultar aulas, actividades, entregas ni archivos de fichas ajenas.
- Un aprendiz solo puede gestionar sus propias entregas.
- Un instructor solo puede publicar y calificar en fichas que tenga asignadas.
- La fecha límite y el estado de la actividad se validan en el servidor.
- Los cambios de esquema no eliminan ni reinician datos existentes.
- El historial de notas y las consultas de auditoría respetan los permisos establecidos.

## Rutas del API

Todas las rutas requieren autenticación. Los permisos de Casbin habilitan el módulo y los servicios además comprueban la relación real del usuario con la ficha.

| Método | Ruta | Acceso y uso |
| --- | --- | --- |
| `GET` | `/api/lms/aulas` | Permiso `VER LMS`; lista fichas vinculadas al usuario. El personal administrativo autorizado puede consultar las fichas del sistema. |
| `GET` | `/api/lms/aulas/:fichaId` | Permiso `ENTRAR AULA`; detalle de ficha, aprendices y publicaciones visibles. |
| `GET` | `/api/lms/aulas/:fichaId/actividades/:actividadId` | Permiso `ENTRAR AULA`; detalle de publicación, entrega propia o entregas del instructor. |
| `POST` | `/api/lms/aulas/:fichaId/actividades` | Permiso `PUBLICAR ACTIVIDAD`; crea publicación con plazo, puntaje máximo y adjuntos. Acepta JSON o multipart. |
| `PUT` | `/api/lms/aulas/:fichaId/actividades/:actividadId` | Permiso `PUBLICAR ACTIVIDAD`; edita publicación propia y agrega adjuntos. Acepta JSON o multipart. |
| `DELETE` | `/api/lms/aulas/:fichaId/actividades/:actividadId` | Permiso `PUBLICAR ACTIVIDAD`; elimina publicación propia, sus entregas y archivos asociados. |
| `POST` | `/api/lms/aulas/:fichaId/actividades/:actividadId/entregas` | Permiso `ENTRAR AULA`; el aprendiz matriculado envía uno o más PDF. |
| `POST` | `/api/lms/aulas/:fichaId/actividades/:actividadId/entregas/deshacer` | Permiso `ENTRAR AULA`; permite retractar la entrega según su estado. |
| `PUT` | `/api/lms/aulas/:fichaId/actividades/:actividadId/entregas/:entregaId/nota` | Permiso `PUBLICAR ACTIVIDAD`; el instructor asignado califica y deja comentario. La nota no puede superar el máximo de la actividad. |
| `GET` | `/api/lms/aulas/:fichaId/actividades/:actividadId/archivos/:archivoId` | Permiso `ENTRAR AULA`; descarga un adjunto validando ficha y actividad. |
| `GET` | `/api/lms/aulas/:fichaId/actividades/:actividadId/entregas/:entregaId/archivos/:archivoId` | Permiso `ENTRAR AULA`; descarga un adjunto validando ficha, actividad y entrega. |
| `GET` | `/api/lms/aulas/:fichaId/calificaciones` | Permiso `ENTRAR AULA` y acceso de instructor con historial o superadministrador; historial de calificaciones. |
| `GET` | `/api/lms/auditoria/personas` | Solo superadministrador; búsqueda de registros de auditoría de personas. |
| `GET` | `/api/lms/auditoria/fichas/:fichaId/personas` | Solo superadministrador; auditoría de personas de una ficha. |
| `GET` | `/api/lms/auditoria/personas/:personaId` | Solo superadministrador; historial LMS de una persona. |
| `GET` | `/api/lms/auditoria/personas/:personaId/tipos/:tipo` | Solo superadministrador; historial por tipo de formación. |

Los adjuntos de publicaciones admiten PDF, documentos de Office/OpenDocument, texto, ZIP e imágenes: hasta 8 archivos de 10 MB cada uno. Las entregas aceptan solo PDF, con el mismo tope por archivo y por cantidad. El cuerpo multipart se limita a 82 MiB y los archivos permanecen bajo `storage/lms`, fuera de la carpeta pública. Si falla la escritura de un grupo de adjuntos, se eliminan los archivos temporales y no se guardan registros parciales.

La nota y el puntaje máximo usan escala de 0 a 100; cada nota debe estar entre cero y el máximo configurado en su actividad. Solo se califican entregas enviadas. Una entrega posterior al plazo se acepta y queda marcada como tardía. Cada aprendiz solo puede leer y retractar su propia entrega; no puede reemplazar ni retractar una entrega calificada, y el documento de sus compañeros no se incluye en la respuesta del aula. Los instructores solo administran las publicaciones que ellos crearon en sus fichas asignadas.

## Fuera del MVP

Cuestionarios, compatibilidad SCORM/LTI, certificados y analítica avanzada se evaluarán después de validar el flujo de publicación, entrega y revisión.
