# CDATTG-WEB-BACK

API de CDATTG (Go, Gin, GORM), PostgreSQL y el bot Sofia.

Lo separé del monorepo para dejar aquí solo lo del servidor. La interfaz está en [CDATTG-WEB-FRONT](https://github.com/CDATTG-1/CDATTG-WEB-FRONT). La API y el bot hacen lo mismo que antes: el bot vive en `cdattg_sofia_scraper` y la API lo llama por `SOFIA_SCRAPER_URL`.

## Qué hay aquí

- `cdattg_web_golang`: API REST.
- `cdattg_sofia_scraper`: bot de SofiaPlus y Betowa.
- `docker-compose.yml`: Postgres, API y bot, en la red `cdattg_net`.
- `docs`: arquitectura, base de datos y despliegue.

## Cómo levantarlo

1. Copiar la plantilla y completar `DB_PASSWORD` y `JWT_SECRET`:

```bash
cp .env.example .env
```

2. Levantar API, base y bot:

```bash
docker compose up -d --build
```

La API queda en `127.0.0.1:9081`. El front, en el otro repo, se une a `cdattg_net` y sigue hablando con el servicio `backend`.

Puertos, Nginx y la base: `README.Docker.md`.
