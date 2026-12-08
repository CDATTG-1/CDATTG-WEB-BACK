#!/usr/bin/env bash
# Qué es: rebuild de la API, Postgres y el bot Sofia en el VPS.
# Por qué: el despliegue ya no incluye la interfaz; esa vive en el otro repo.
# Lo llama el workflow de GitHub Actions. No toca .env ni borra la base.
# @author Cristian Deysdayr Jiménez

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

if [[ ! -f .env ]]; then
  echo "error: falta .env en $ROOT (no se crea ni se sobrescribe desde CI)" >&2
  exit 1
fi

if [[ "${DEPLOY_DO_PULL:-0}" == "1" ]]; then
  if [[ -n "$(git status --porcelain)" ]]; then
    echo "error: working tree sucio; resuelva cambios locales antes del pull" >&2
    git status --short >&2
    exit 1
  fi
  git fetch origin main
  git pull --ff-only origin main
fi

docker compose up -d --build postgres backend sofia-scraper

echo "smoke: GET http://127.0.0.1:9081/api/version"
ok=0
for i in $(seq 1 30); do
  if out="$(curl -fsS --max-time 5 "http://127.0.0.1:9081/api/version" 2>/dev/null)"; then
    printf '%s\n' "$out"
    ok=1
    break
  fi
  sleep 2
done
if [[ "$ok" -ne 1 ]]; then
  echo "error: smoke /api/version no respondio a tiempo" >&2
  docker compose ps >&2 || true
  docker compose logs --tail=80 backend >&2 || true
  exit 1
fi
echo "deploy ok"
