# Plan de implementación del LMS en el backend

## Objetivo

Incorporar al backend actual un módulo LMS ligado a las fichas de caracterización. El módulo debe permitir que instructores y aprendices trabajen dentro de las fichas a las que pertenecen, con permisos verificados en servidor y archivos almacenados fuera del directorio público.

## Alcance funcional

- Listar aulas y consultar el aula de una ficha.
- Publicar avisos y actividades con fecha límite y archivos de apoyo.
- Entregar evidencias, consultar el estado de entrega y permitir retractarla cuando las reglas lo permitan.
- Revisar y calificar entregas, con retroalimentación e historial de calificaciones.
- Consultar auditoría de carpetas y actividad del LMS con acceso restringido a superadministración.

## Fases

1. **Auditoría y adaptación:** contrastar la implementación histórica `feature/LMS` del monolito con el modelo actual de personas, fichas, matrículas, instructores, permisos y almacenamiento.
2. **Persistencia y permisos:** agregar modelos y parches de esquema idempotentes, registrar los permisos LMS en Casbin y sincronizarlos al iniciar la API.
3. **Servicios y API:** incorporar repositorios, validaciones de acceso por ficha, gestión de actividades, entregas, calificaciones, descargas e historial.
4. **Archivos y controles de acceso:** conservar los archivos en almacenamiento privado, comprobar pertenencia y relación con la actividad en cada descarga, y limitar acciones según rol y estado.
5. **Integración y validación:** documentar rutas y configuración, compilar, ejecutar las pruebas del backend y revisar los flujos de instructor, aprendiz y superadministrador.

## Criterios de aceptación

- Un usuario no puede consultar aulas, actividades, entregas ni archivos de fichas ajenas.
- Un aprendiz solo puede gestionar sus propias entregas.
- Un instructor solo puede publicar y calificar en fichas que tenga asignadas.
- La fecha límite y el estado de la actividad se validan en el servidor.
- Los cambios de esquema no eliminan ni reinician datos existentes.
- El historial de notas y las consultas de auditoría respetan los permisos establecidos.

## Rutas del API

El contrato inicial se agrupa bajo `/api/lms`, con listados de aulas, consulta de aula, creación y edición de actividades, entregas, calificación, descarga de archivos e historial. Las rutas exactas se documentarán junto con el registro de la API una vez integrada la implementación.

## Fuera del MVP

Cuestionarios, compatibilidad SCORM/LTI, certificados y analítica avanzada se evaluarán después de validar el flujo de publicación, entrega y revisión.
