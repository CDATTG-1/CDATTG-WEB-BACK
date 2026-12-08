# Despliegue - Docker

## Servicios en `docker-compose.yml`

- **postgres**
  - Imagen: `postgres:16-alpine`
  - Volumen: `postgres_data`
  - Puerto host: `${DB_PORT}:5432`
- **backend**
  - Build desde `cdattg_web_golang/Dockerfile`
  - Puerto host: `127.0.0.1:9081:8080`
  - Volumen: `backend_storage`
- **sofia-scraper**
  - Build desde `cdattg_sofia_scraper/Dockerfile`
  - Solo red interna (`sofia-scraper:8090`). La API lo llama por `SOFIA_SCRAPER_URL`.
- La interfaz está en `CDATTG-WEB-FRONT` y usa la red `cdattg_net`.

## Dockerfile backend (Go)

- Multi-stage build (compilacion + runtime liviano).
- Genera binarios `cdattg-api` y `seed`.
- Usa `entrypoint.sh` y ejecuta app con usuario no root (`nobody`).

## Dockerfile del bot (Python)

- Imagen con Scrapling y Chromium.
- Escucha en el puerto 8090, sin publicarlo al host.
- El Dockerfile de la interfaz está en `CDATTG-WEB-FRONT`.

## Ejecucion local con Docker

1. Copiar variables:

```bash
cp .env.example .env
```

2. Ajustar secretos obligatorios:

- `DB_PASSWORD`
- `JWT_SECRET`

3. Levantar servicios:

```bash
docker compose up -d --build
```

4. Cargar datos base (opcional):

```bash
make db-seed
```

## Operacion en produccion (Docker + Nginx host)

- Mantener frontend/backend en localhost.
- Publicar solo Nginx (80/443) en host.
- Configurar certificados TLS con Certbot.
- Evitar exponer puertos administrativos innecesarios.
