#!/usr/bin/env bash
# Certificado Let's Encrypt para el servidor (solo en el servidor, con sudo).
#   sudo bash scripts/servidor-cert.sh <dominio> <correo>
# Primera vez: obtiene el certificado, lo copia a infra/certs/ y reinicia nginx.
# Renovación: el mismo comando (cron mensual). Libera el puerto 80 unos segundos.
set -euo pipefail
cd "$(dirname "$0")/.."

dominio=${1:?Uso: sudo bash scripts/servidor-cert.sh <dominio> <correo>}
correo=${2:?Uso: sudo bash scripts/servidor-cert.sh <dominio> <correo>}
dc="docker compose -p salus-prod -f docker-compose.yml -f docker-compose.prod.yml --env-file .env.produccion"

command -v certbot >/dev/null || { apt-get update -qq && apt-get install -y -qq certbot; }

# certbot necesita el puerto 80 libre: se detiene nginx un momento.
$dc stop frontend 2>/dev/null || true
certbot certonly --standalone -d "$dominio" -m "$correo" --agree-tos --no-eff-email --keep-until-expiring
mkdir -p infra/certs
cp -L "/etc/letsencrypt/live/$dominio/fullchain.pem" infra/certs/salus.crt
cp -L "/etc/letsencrypt/live/$dominio/privkey.pem" infra/certs/salus.key
chmod 644 infra/certs/salus.key   # nginx no root dentro del contenedor debe poder leerla
$dc up -d frontend 2>/dev/null || true
echo "✔ Certificado de $dominio en infra/certs/"
