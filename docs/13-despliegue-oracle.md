# 13 · Despliegue en Oracle Cloud (Always Free)

Servidor de **producción real y gratis**: una VM ARM de Oracle con el mismo `docker compose` de siempre, dominio gratis (DuckDNS) y certificado Let's Encrypt. HTTPS válido, necesario para la cámara en celular.

## 1. Cuenta y VM (una sola vez)
1. Crear cuenta en oracle.com/cloud/free (pide tarjeta solo para verificar; no cobra dentro de Always Free). Recomendado pasar a *Pay As You Go*: sigue en $0 y evita que Oracle reclame instancias inactivas.
2. Región: la más cercana con capacidad (la región de origen no se puede cambiar después).
3. Compute › Instances › Create:
   - Imagen **Ubuntu 24.04**, forma **VM.Standard.A1.Flex** (ARM): 2 OCPU y 12 GB de RAM bastan.
   - Si dice *Out of capacity*, reintentar más tarde o en otro dominio de disponibilidad. No usar la forma AMD micro (1 GB): no alcanza para compilar.
   - Subir tu llave SSH pública (o descargar la que genera).
   - Disco de arranque: 50 GB.
4. Red de la VM: Subnet › Security List › Ingress: agregar TCP **80** y **443** desde `0.0.0.0/0` (el 22 ya viene).
5. Anotar la **IP pública**.

## 2. Dominio gratis
1. duckdns.org › entrar › crear subdominio (p. ej. `salus-demo` → `salus-demo.duckdns.org`) apuntando a la IP pública.

## 3. Preparar la VM
```bash
ssh ubuntu@<IP>
# Firewall del sistema (las imágenes de Oracle bloquean todo salvo SSH)
sudo iptables -I INPUT 6 -p tcp --dport 80 -j ACCEPT
sudo iptables -I INPUT 6 -p tcp --dport 443 -j ACCEPT
sudo apt-get update && sudo apt-get install -y iptables-persistent && sudo netfilter-persistent save
# Docker + git
curl -fsSL https://get.docker.com | sudo sh && sudo usermod -aG docker ubuntu
exit   # y volver a entrar para que aplique el grupo
```

## 4. Instalar SALUS
```bash
git clone <URL-del-repo> salus && cd salus
bash scripts/preparar.sh              # crea .env.produccion con secretos nuevos
```
Editar `.env.produccion`:
- `BIND_IP=0.0.0.0`, `HTTP_PORT=80`, `HTTPS_PORT=443`
- `INITIAL_ADMIN_*` con tu usuario/correo/contraseña inicial (se cambia en el primer acceso).

Certificado real y arranque:
```bash
sudo bash scripts/servidor-cert.sh salus-demo.duckdns.org tu@correo.com
bash scripts/entorno.sh produccion up      # la primera compilación tarda varios minutos
bash scripts/entorno.sh produccion probar
```
Abrir `https://salus-demo.duckdns.org`.

## 5. Mantenimiento
- **Renovación del certificado** (cada 90 días; el script es idempotente): `sudo crontab -e` y agregar
  `0 4 1 * * cd /home/ubuntu/salus && bash scripts/servidor-cert.sh salus-demo.duckdns.org tu@correo.com >> /var/log/salus-cert.log 2>&1`
- **Respaldo diario**: `crontab -e` → `0 3 * * * cd /home/ubuntu/salus && bash scripts/entorno.sh produccion respaldar`. Copiar `respaldos/` fuera de la VM (otra nube o tu PC con `scp`); un respaldo en el mismo disco no protege de una falla.
- **Actualizar**: `git pull && bash scripts/entorno.sh produccion respaldar && bash scripts/entorno.sh produccion up`.
- **Datos de demo** (hospitales, equipos, insumos): cargarlos por la API o la pantalla; producción nace vacía.

## Notas
- Solo 80/443 salen a internet; Firebird y el backend quedan internos.
- Si el repo es privado, usar un *deploy key* o token para clonar.
- Antes de datos reales: contraseñas nuevas, respaldo fuera de la VM probado (restaurar una vez) y cuenta Oracle con verificación en dos pasos.
