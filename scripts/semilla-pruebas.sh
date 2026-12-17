#!/usr/bin/env bash
# Siembra datos de ejemplo en el entorno de PRUEBAS (como qa-admin) para recorrer
# la app en vista o enseñarla. Es repetible: lo que ya existe se omite (409).
#   bash scripts/semilla-pruebas.sh
# Requiere pruebas arriba (entorno.sh pruebas up) y qa-admin (usuarios-prueba.sh qa).
# Nunca se usa en producción: apunta al puerto 8081.
set -uo pipefail
cd "$(dirname "$0")/.."

F=${SALUS_API:-http://localhost:8081/api/v1}; J='Content-Type: application/json'; T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
QP=$(grep '^QA_ADMIN_PASSWORD=' .env | cut -d= -f2- | tr -d '\r')
[ -n "$QP" ] || { echo "Falta QA_ADMIN_PASSWORD: corre  bash scripts/usuarios-prueba.sh qa"; exit 1; }
printf '{"usuario":"qa-admin","contrasena":"%s"}' "$QP" > "$T/login.json"
A=$(curl -s -H "$J" --data-binary @"$T/login.json" "$F/auth/login" | grep -oE '"accessToken":"[^"]+"' | cut -d'"' -f4)
[ -n "$A" ] || { echo "No se pudo iniciar sesión como qa-admin (¿pruebas arriba?)"; exit 1; }
AU="Authorization: Bearer $A"

ok=0; omitidos=0
post() { # recurso, cuerpo → registra si se creó (201) o se omitió
  printf "%s" "$2" > "$T/b.json"
  local code; code=$(curl -s -o "$T/r.json" -w '%{http_code}' -H "$AU" -H "$J" --data-binary @"$T/b.json" "$F/$1")
  if [ "$code" = 201 ]; then ok=$((ok+1)); else omitidos=$((omitidos+1)); fi
}

ASEN=$(curl -s -H "$AU" "$F/codigos-postales/42000" | grep -oE '"id":"[^"]+"' | head -1 | cut -d'"' -f4)
[ -n "$ASEN" ] || { echo "No se encontró el código postal 42000"; exit 1; }
dir() { printf '{"calle":"%s","numExterior":"%s","asentamientoId":"%s"}' "$1" "$2" "$ASEN"; }

# Procedimientos
post procedimientos '{"nombre":"Cirugía General","duracionHoras":2}'
post procedimientos '{"nombre":"Artroscopia / Morcelación"}'
post procedimientos '{"nombre":"Laparoscopia Ginecológica","duracionHoras":3}'
post procedimientos '{"nombre":"Colecistectomía Laparoscópica","duracionHoras":2}'
post procedimientos '{"nombre":"Histeroscopia","duracionHoras":1}'

# Técnicos
post tecnicos '{"nombre":"Rodrigo Hernández","puesto":"AYUDANTE"}'
post tecnicos '{"nombre":"Dylan Ortiz","puesto":"AYUDANTE"}'
post tecnicos '{"nombre":"Marco Reyes","puesto":"AYUDANTE"}'

# Doctores
post doctores '{"nombre":"Dr. Aguayo","correo":"aguayo@mail.com"}'
post doctores '{"nombre":"Dra. Peña","correo":"pena@mail.com"}'
post doctores '{"nombre":"Dr. Villanueva","correo":"villanueva@mail.com"}'

# Hospitales
post hospitales '{"nombre":"Hospital Ángeles Pachuca","telefono":"771 123 4567","direccion":'"$(dir 'Av Revolución' 434)"',"contactos":[{"nombre":"Juan Pérez","puesto":"Quirófano","telefono":"771 000 1111"}]}'
post hospitales '{"nombre":"Hospital Star Médica","telefono":"771 222 3344","direccion":'"$(dir 'Blvd Everardo Márquez' 1200)"',"contactos":[{"nombre":"Laura Gómez","puesto":"Compras","telefono":"771 000 2222"}]}'
post hospitales '{"nombre":"Clínica San Rafael","telefono":"771 555 6677","direccion":'"$(dir 'Calle Hidalgo' 85)"',"contactos":[{"nombre":"Carlos Ruiz","puesto":"Enfermería","telefono":"771 000 3333"}]}'

# Equipos (modelo + unidades)
post equipos '{"nombre":"Torre de Laparoscopia","marcaModelo":"Karl Storz","cicloMax":50,"costoHora":800,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":0},{"fechaAlta":"2026-01-15","usosPrevios":0}]}'
post equipos '{"nombre":"Morcelador Quirúrgico","marcaModelo":"Simai","cicloMax":50,"requierePurga":true,"purgaCada":5,"costoHora":600,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":0}]}'
post equipos '{"nombre":"Artroscopio","marcaModelo":"Stryker","cicloMax":40,"costoHora":700,"unidades":[{"fechaAlta":"2026-02-01","usosPrevios":0},{"fechaAlta":"2026-02-01","usosPrevios":0}]}'
post equipos '{"nombre":"Electrobisturí","marcaModelo":"Valleylab","cicloMax":60,"costoHora":500,"unidades":[{"fechaAlta":"2026-02-10","usosPrevios":0}]}'

# Insumos
post insumos '{"descripcion":"Sonda Foley 3 vías 22 fr","unidad":"PIEZA","precio":350,"stockActual":10,"stockMinimo":2}'
post insumos '{"descripcion":"Funda de cámara estéril","unidad":"PIEZA","precio":300,"stockActual":10,"stockMinimo":2}'
post insumos '{"descripcion":"Cánula de 10 mm","unidad":"PIEZA","precio":450,"stockActual":8,"stockMinimo":3}'
post insumos '{"descripcion":"Bolsa de recuperación","unidad":"PIEZA","precio":280,"stockActual":12,"stockMinimo":4}'
post insumos '{"descripcion":"Suero fisiológico 3 L","unidad":"PIEZA","precio":120,"stockActual":1,"stockMinimo":5}'

echo "Listo: $ok creados, $omitidos omitidos (ya existían o con error)."
