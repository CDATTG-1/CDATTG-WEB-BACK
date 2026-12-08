# Despliegue del backend

Postgres, la API Go y el bot Sofia. Nginx del host publica la API. Los puertos `9081` y el de Postgres no deben quedar abiertos a Internet.

La interfaz se despliega desde CDATTG-WEB-FRONT y se conecta a la red Docker `cdattg_net`.

## Servicios

| Servicio | Dónde queda |
|----------|-------------|
| postgres | host, puerto `DB_PORT` |
| backend | `127.0.0.1:9081` |
| sofia-scraper | solo red interna, puerto 8090 |

## Levantar

```bash
cp .env.example .env
docker compose up -d --build
```

Obligatorios en `.env`: `DB_PASSWORD` y `JWT_SECRET`.

## Nginx del VPS

Plantilla: `docker/nginx/apicdattg.dataguaviare.site.example`.

```bash
sudo cp docker/nginx/apicdattg.dataguaviare.site.example /etc/nginx/sites-available/apicdattg.dataguaviare.site
sudo ln -sf /etc/nginx/sites-available/apicdattg.dataguaviare.site /etc/nginx/sites-enabled/
sudo nginx -t && sudo systemctl reload nginx
sudo certbot --nginx -d apicdattg.dataguaviare.site
```

El sitio del front está en el otro repo.

## Base de datos

| Comando | Para qué |
|---------|----------|
| `make db-seed` | Migraciones y seeders |
| `make db-fresh` | Recrear la base (solo desarrollo) |
| `make db-reset` | Borrar el volumen y sembrar (solo desarrollo) |

En producción no corras `db-fresh` ni `db-reset`. Ver `docs/deployment/production-safety.md`.

## CI

En push a `main`, Actions prueba `go test ./...` y ejecuta `scripts/deploy-vps.sh`.

Secrets: `DEPLOY_HOST`, `DEPLOY_USER`, `DEPLOY_SSH_KEY`, `DEPLOY_PATH`, `DEPLOY_PORT`.

`DEPLOY_PATH` debe ser la carpeta de este repo en el VPS, distinta de la del front. El `.env` se crea a mano en el servidor.
