# Despliegue - Vision General

## Modelo de despliegue actual

Este repo despliega con Docker Compose tres servicios:

- `postgres` (PostgreSQL)
- `backend` (API Go)
- `sofia-scraper` (bot de SofiaPlus y Betowa)

El puerto de `backend` se publica solo en `127.0.0.1:9081`. La interfaz vive en `CDATTG-WEB-FRONT` y se une a la red `cdattg_net`. Nginx en el host publica los dominios.

## Artefactos relevantes

- `docker-compose.yml`
- `README.Docker.md`
- `cdattg_web_golang/Dockerfile`
- `cdattg_sofia_scraper/Dockerfile`
- `docker/nginx/apicdattg.dataguaviare.site.example`

## Flujo operativo resumido

1. Preparar `.env` en raiz.
2. Levantar stack con `docker compose up -d --build`.
3. Ejecutar migraciones/seeders segun necesidad (`make db-seed`).
4. Configurar Nginx host y TLS con Certbot.

## Estado de madurez

- Despliegue manual documentado: **si**.
- Separacion explicita por archivos de entorno (dev/staging/prod): **parcial**.
- CI/CD versionado en repo: **si** (GitHub Actions: tests en PR/`develop`/`main`; deploy SSH a VPS en push a `main`). Ver `README.Docker.md` (seccion CI/CD) y `.github/workflows/ci.yml`.
