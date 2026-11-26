#!/usr/bin/env bash
# Pruebas de integración: todo a través de nginx (puerta única). Cubre el
# paso 0.6, los catálogos de la Fase 1, las cirugías de la Fase 2 y las
# entregas y devoluciones de la Fase 3.
# Uso: bash scripts/prueba-integracion.sh   (con docker compose arriba)
# Lee la contraseña inicial de .env sin imprimirla. Al final deja la base
# como estaba: borra usuarios, sesiones y auditoría de prueba para que el
# Sysadmin inicial se vuelva a crear con la contraseña de .env.
set -u
# Estas pruebas borran usuarios y bitácora: NUNCA contra producción.
if [ "${COMPOSE_PROJECT_NAME:-salus-pruebas}" = "salus-prod" ]; then echo "Estas pruebas solo corren en el entorno de pruebas."; exit 1; fi
cd "$(dirname "$0")/.."
F=http://localhost:${FRONTEND_PORT:-8081}
B=http://localhost:8080
PASS=$(grep '^INITIAL_ADMIN_PASSWORD=' .env | cut -d= -f2- | tr -d '\r')
NUEVA="Integracion-Salus-2026-ok"
J='Content-Type: application/json'
T=$(mktemp -d)
ok=0; mal=0
probar() { # probar "descripción" esperado obtenido
  if [ "$2" = "$3" ]; then ok=$((ok+1)); echo "  ✔ $1"; else mal=$((mal+1)); echo "  ✘ $1 (esperado $2, obtenido $3)"; fi
}
cod() { curl -s -o "$T/r" -w '%{http_code}' "$@"; }
# El curl de Windows altera los acentos en la línea de comandos: los cuerpos
# con texto en español se mandan desde archivo (@archivo).
cuerpo() { printf "%s" "$1" > "$T/b.json"; echo "@$T/b.json"; }
# La API limita 30 escrituras/min por IP. Entre bloques se reinicia el backend
# (el contador vive en memoria) para que un bloque no consuma el cupo del otro.
reiniciar_limites() {
  docker compose restart backend >/dev/null 2>&1
  until [ "$(curl -s -o /dev/null -w '%{http_code}' $B/api/v1/health)" = 200 ]; do sleep 1; done
}
sql() { docker compose exec -T db sh -c 'isql -q -user "$FIREBIRD_USER" -password "$FIREBIRD_PASSWORD" localhost:salus'; }

# Parte del admin con la contraseña inicial de .env (sin importar si se cambió a mano).
bash scripts/usuarios-prueba.sh admin >/dev/null

echo "Frontend (nginx)"
probar "GET / sirve la app" 200 "$(cod $F/)"
probar "SPA: /login sirve index.html" 200 "$(cod $F/login)"
probar "SPA: ruta inexistente sirve index.html" 200 "$(cod $F/algo/que/no/existe)"
probar "cabecera CSP presente" 1 "$(curl -s -D - -o /dev/null $F/ | grep -ci '^content-security-policy')"
probar "/docs del backend no se expone" 404 "$(cod $F/docs)"
probar "API por nginx: /api/v1/health" 200 "$(cod $F/api/v1/health)"

echo "IP real detrás de nginx"
cod -H "$J" -H 'X-Real-IP: 1.2.3.4' -d '{"usuario":"ip-prueba","contrasena":"xxxxxxxxxxxx"}' $F/api/v1/auth/login >/dev/null
IP=$(echo "SELECT FIRST 1 TRIM(IP) FROM AUDITORIA_ACCESO WHERE IDENTIFICADOR='ip-prueba' ORDER BY FECHA DESC;" | sql | tail -2 | head -1 | tr -d ' ')
probar "se registró una IP" 1 "$(echo "$IP" | grep -cE '^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$')"
probar "nginx reemplaza X-Real-IP falsa (no es 1.2.3.4)" 0 "$(echo "$IP" | grep -c '1.2.3.4')"
probar "no se registra la IP de nginx" 0 "$(echo "$IP" | grep -c '172.28.0.10')"
cod -H "$J" -H 'X-Real-IP: 9.9.9.9' -d '{"usuario":"ip-directa","contrasena":"xxxxxxxxxxxx"}' $B/api/v1/auth/login >/dev/null
IP2=$(echo "SELECT FIRST 1 TRIM(IP) FROM AUDITORIA_ACCESO WHERE IDENTIFICADOR='ip-directa' ORDER BY FECHA DESC;" | sql | tail -2 | head -1 | tr -d ' ')
probar "directo al backend se ignora X-Real-IP" 0 "$(echo "$IP2" | grep -c '9.9.9.9')"

echo "Sesión por el mismo origen"
probar "login incorrecto → 401" 401 "$(cod -H "$J" -d '{"usuario":"admin","contrasena":"incorrecta-123"}' $F/api/v1/auth/login)"
probar "login correcto → 200" 200 "$(curl -s -c $T/c -D $T/h -o $T/r -w '%{http_code}' -H "$J" -d "{\"usuario\":\"admin\",\"contrasena\":\"$PASS\"}" $F/api/v1/auth/login)"
probar "cookie httpOnly + SameSite=Strict + ruta /api/v1/auth" 1 "$(grep -i '^set-cookie: salus_refresh' $T/h | grep -i 'httponly' | grep -i 'samesite=strict' | grep -ci 'path=/api/v1/auth')"
A=$(grep -oE '"accessToken":"[^"]+"' $T/r | cut -d'"' -f4)
probar "cambio de contraseña obligatorio bloquea /usuarios" 403 "$(cod -H "Authorization: Bearer $A" $F/api/v1/usuarios)"
probar "cambio de contraseña → 200" 200 "$(curl -s -c $T/c -o $T/r -w '%{http_code}' -X PUT -H "$J" -H "Authorization: Bearer $A" -d "{\"contrasenaActual\":\"$PASS\",\"contrasenaNueva\":\"$NUEVA\"}" $F/api/v1/auth/contrasena)"
A=$(grep -oE '"accessToken":"[^"]+"' $T/r | cut -d'"' -f4)
probar "Sysadmin entra a /usuarios" 200 "$(cod -H "Authorization: Bearer $A" $F/api/v1/usuarios)"

# Parte de catálogos vacíos: lo que se probó a mano en la vista no interfiere.
printf 'DELETE FROM CHECKLIST_ITEM;
DELETE FROM COTIZACION_CONCEPTO;
DELETE FROM CIRUGIA_INSUMO;
DELETE FROM CIRUGIA_EQUIPO;
DELETE FROM CIRUGIA_PERSONAL;
DELETE FROM CIRUGIA;
DELETE FROM CONSECUTIVO;
DELETE FROM EQUIPO_UNIDAD;
DELETE FROM TARIFA_EQUIPO;
DELETE FROM EQUIPO;
DELETE FROM INSUMO;
DELETE FROM CLAVE_CATALOGO;
DELETE FROM CONTACTO_HOSPITAL;\nDELETE FROM DOCTOR_HOSPITAL;\nDELETE FROM HOSPITAL;\nDELETE FROM DOCTOR;\nDELETE FROM TECNICO;\nDELETE FROM PROCEDIMIENTO;\nCOMMIT;
' | sql
echo "Catálogo de procedimientos (patrón CRUD)"
AU="Authorization: Bearer $A"
P=$F/api/v1/procedimientos
probar "alta → 201" 201 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"  Cirugía   General "}')" $P)"
PID=$(grep -oE '"id":"[^"]+"' $T/r | cut -d'"' -f4)
probar "guarda el nombre sin espacios de más" 1 "$(grep -c '"nombre":"Cirug[^"]*a General"' $T/r)"
probar "duplicado sin acentos ni mayúsculas → 409" 409 "$(cod -H "$AU" -H "$J" -d '{"nombre":"CIRUGIA general"}' $P)"
probar "el 409 señala el campo nombre" 1 "$(grep -c '"field":"nombre"' $T/r)"
probar "nombre vacío → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":""}' $P)"
probar "nombre con HTML → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"<b>x</b>"}' $P)"
cod -H "$AU" -H "$J" -d '{"nombre":"Holep"}' $P >/dev/null
probar "búsqueda sin acentos (?q=cirugia) → 1 resultado" 1 "$(cod -H "$AU" "$P?q=cirugia" >/dev/null; grep -o '"total":[0-9]*' $T/r | cut -d: -f2)"
probar "orden descendente (?sort=-nombre) → 200" 200 "$(cod -H "$AU" "$P?sort=-nombre")"
probar "orden por campo no permitido → 422" 422 "$(cod -H "$AU" "$P?sort=ID")"
probar "consulta por id → 200" 200 "$(cod -H "$AU" $P/$PID)"
probar "id mal formado → 404" 404 "$(cod -H "$AU" $P/123)"
probar "edición → 200" 200 "$(cod -X PUT -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"Cirugía General y Laparoscopía"}')" $P/$PID)"
probar "baja lógica → 204" 204 "$(cod -X DELETE -H "$AU" $P/$PID)"
probar "dado de baja ya no se consulta → 404" 404 "$(cod -H "$AU" $P/$PID)"
probar "dado de baja sigue en la base (historial)" 1 "$(echo "SELECT COUNT(*) FROM PROCEDIMIENTO WHERE ACTIVO = FALSE;" | sql | tail -2 | head -1 | tr -d ' ')"
probar "el nombre de uno dado de baja se puede reusar → 201" 201 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"Cirugía General y Laparoscopía"}')" $P)"
probar "sin sesión → 401" 401 "$(cod $P)"

reiniciar_limites
echo "Catálogo de técnicos"
TC=$F/api/v1/tecnicos
probar "alta con puesto y teléfono → 201" 201 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Rodrigo","puesto":"AYUDANTE","telefono":"+52 477 123 4567"}' $TC)"
TID=$(grep -oE '"id":"[^"]+"' $T/r | cut -d'"' -f4)
probar "alta sin teléfono → 201" 201 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Dylan","puesto":"AYUDANTE"}' $TC)"
probar "nombre repetido se permite (personas distintas) → 201" 201 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Rodrigo","puesto":"LOGISTICA"}' $TC)"
probar "puesto fuera de la lista → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","puesto":"JEFE"}' $TC)"
probar "teléfono inválido → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","puesto":"OTRO","telefono":"abc"}' $TC)"
probar "el CHECK de la base también rechaza un puesto inválido" 1 "$(printf "INSERT INTO TECNICO (ID, NOMBRE, PUESTO, CREADO_EN, ACTUALIZADO_EN) VALUES (GEN_UUID(), 'X', 'JEFE', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);\nROLLBACK;\n" | sql 2>&1 | grep -c CK_TECNICO_PUESTO)"
probar "búsqueda por teléfono (?q=477) → 1 resultado" 1 "$(cod -H "$AU" "$TC?q=477" >/dev/null; grep -o '"total":[0-9]*' $T/r | cut -d: -f2)"
probar "orden por puesto → 200" 200 "$(cod -H "$AU" "$TC?sort=-puesto")"
probar "edición quita el teléfono → 200" 200 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Rodrigo","puesto":"ENFERMERIA","telefono":""}' $TC/$TID)"
probar "el teléfono vacío queda vacío" 1 "$(grep -c '"telefono":""' $T/r)"
probar "baja lógica → 204" 204 "$(cod -X DELETE -H "$AU" $TC/$TID)"
probar "dado de baja → 404" 404 "$(cod -H "$AU" $TC/$TID)"
reiniciar_limites
echo "Catálogo de direcciones (C.P.)"
probar "C.P. 42000 → 200" 200 "$(cod -H "$AU" $F/api/v1/codigos-postales/42000)"
probar "trae la colonia Centro de Pachuca, HGO" 1 "$(grep -c '"nombre":"Centro".*"municipio":"Pachuca de Soto","estado":"HGO"' $T/r)"
ASEN=$(grep -oE '"id":"[^"]+","cp":"42000","nombre":"Centro"' $T/r | cut -d'"' -f4)
probar "C.P. fuera del catálogo → 404" 404 "$(cod -H "$AU" $F/api/v1/codigos-postales/99999)"
probar "C.P. mal escrito → 422" 422 "$(cod -H "$AU" $F/api/v1/codigos-postales/4200)"
probar "C.P. sin sesión → 401" 401 "$(cod $F/api/v1/codigos-postales/42000)"
echo "Catálogo de doctores"
DC=$F/api/v1/doctores
probar "alta mínima (nombre + correo) → 201" 201 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Dr. Aguayo","correo":"Aguayo@Mail.com"}' $DC)"
DID=$(grep -oE '"id":"[^"]+"' $T/r | cut -d'"' -f4)
probar "correo se guarda en minúsculas" 1 "$(grep -c '"correo":"aguayo@mail.com"' $T/r)"
probar "alta completa con colonia del catálogo → 201" 201 "$(cod -H "$AU" -H "$J" -d "{\"numero\":\"doc-001\",\"nombre\":\"Dr. Westendarp\",\"correo\":\"west@mail.com\",\"telPersonal\":\"477 111 2222\",\"direccion\":{\"calle\":\"Av. Juarez\",\"numExterior\":\"434\",\"asentamientoId\":\"$ASEN\"}}" $DC)"
probar "la respuesta completa C.P., municipio y estado" 1 "$(grep -c '"cp":"42000","colonia":"Centro","municipio":"Pachuca de Soto","estado":"HGO"' $T/r)"
probar "número interno generado (DOC-####)" 1 "$(grep -cE '"numero":"DOC-[0-9]{4}"' $T/r)"
probar "el número enviado se ignora (lo genera el sistema)" 0 "$(cod -H "$AU" -H "$J" -d '{"numero":"DOC-9999","nombre":"Dr. Garcia","correo":"garcia@mail.com"}' $DC >/dev/null; grep -c '"numero":"DOC-9999"' $T/r)"
probar "correo repetido con mayúsculas → 409 en correo" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","correo":"AGUAYO@mail.com"}' $DC >/dev/null; grep -c '"field":"correo"' $T/r)"
probar "colonia que no existe en el catálogo → 422 en asentamientoId" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","correo":"y@mail.com","direccion":{"asentamientoId":"0193f1c2-0000-7000-8000-000000000000"}}' $DC >/dev/null; grep -c '"field":"asentamientoId"' $T/r)"
probar "correo inválido → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","correo":"no-es-correo"}' $DC)"
probar "búsqueda por correo → 1" 1 "$(cod -H "$AU" "$DC?q=west@" >/dev/null; grep -o '"total":[0-9]*' $T/r | cut -d: -f2)"
probar "baja → 204" 204 "$(cod -X DELETE -H "$AU" $DC/$DID)"
probar "correo de uno dado de baja se reusa → 201" 201 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Dr. Aguayo Segundo","correo":"aguayo@mail.com"}' $DC)"

reiniciar_limites
echo "Catálogo de hospitales"
HC=$F/api/v1/hospitales
CUERPO_H='{"clave":"XYZ-999","nombre":"Hospital Angeles Pachuca","telefono":"771 123 4567","direccion":{"calle":"Av Revolucion","numExterior":"434","asentamientoId":"'$ASEN'"},"latitud":20.1,"longitud":-98.7,"ligaMapa":"https://maps.google.com/?q=pachuca","contactos":[{"nombre":"Juan Perez","puesto":"Quirofano","telefono":"771 000 1111"},{"nombre":"Ana Lopez","puesto":"Almacen"}]}'
probar "alta con 2 contactos → 201" 201 "$(cod -H "$AU" -H "$J" -d "$CUERPO_H" $HC)"
HID=$(grep -oE '"id":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
probar "clave generada con el estado de la colonia (ignora la enviada)" 1 "$(grep -c '"clave":"HGO-001"' $T/r)"
probar "contactos en el orden capturado" 1 "$(grep -c '"contactos":\[{"nombre":"Juan Perez".*{"nombre":"Ana Lopez"' $T/r)"
probar "dirección completa desde el catálogo" 1 "$(grep -c '"municipio":"Pachuca de Soto","estado":"HGO"' $T/r)"
probar "segundo hospital del estado → HGO-002" 1 "$(cod -H "$AU" -H "$J" -d "${CUERPO_H/Angeles/Otro}" $HC >/dev/null; grep -c '"clave":"HGO-002"' $T/r)"
probar "latitud fuera de rango → 422" 422 "$(cod -H "$AU" -H "$J" -d "${CUERPO_H/20.1/200}" $HC)"
probar "liga sin https → 422" 422 "$(cod -H "$AU" -H "$J" -d "${CUERPO_H/https:/http:}" $HC)"
probar "contacto sin nombre → 422 en contactos[1].nombre" 1 "$(cod -H "$AU" -H "$J" -d "${CUERPO_H/Ana Lopez/}" $HC >/dev/null; grep -c '"field":"contactos\[1\].nombre"' $T/r)"
probar "un alta rechazada no consume el consecutivo (sigue HGO-003)" 1 "$(cod -H "$AU" -H "$J" -d "${CUERPO_H/Angeles/Tercero}" $HC >/dev/null; grep -c '"clave":"HGO-003"' $T/r)"
probar "sin dirección → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X"}' $HC)"
probar "edición deja solo los contactos enviados → 200" 200 "$(cod -X PUT -H "$AU" -H "$J" -d "${CUERPO_H/',{"nombre":"Ana Lopez","puesto":"Almacen"}'/}" $HC/$HID)"
probar "queda un solo contacto" 0 "$(grep -c 'Ana Lopez' $T/r)"
probar "la edición no cambia la clave" 1 "$(grep -c '"clave":"HGO-001"' $T/r)"
probar "búsqueda por municipio (?q=pachuca) → 3" 3 "$(cod -H "$AU" "$HC?q=pachuca" >/dev/null; grep -o '"total":[0-9]*' $T/r | cut -d: -f2)"
probar "baja → 204" 204 "$(cod -X DELETE -H "$AU" $HC/$HID)"

reiniciar_limites
echo "Insumos"
IC=$F/api/v1/insumos
probar "alta → 201" 201 "$(cod -H "$AU" -H "$J" -d '{"clave":"MIA-1","descripcion":"Sonda Foley 3 vias 18 fr","unidad":"PIEZA","precio":125.5,"codigoBarras":"7501234567890","stockActual":2,"stockMinimo":3}' $IC)"
IID=$(grep -oE '"id":"[^"]+"' $T/r | cut -d'"' -f4)
probar "clave generada INS-0001 (ignora la enviada)" 1 "$(grep -c '"clave":"INS-0001"' $T/r)"
probar "marca bajo mínimo (2 < 3)" 1 "$(grep -c '"bajoMinimo":true' $T/r)"
probar "precio con 2 decimales" 1 "$(grep -c '"precio":125.5' $T/r)"
probar "código de barras repetido → 409" 1 "$(cod -H "$AU" -H "$J" -d '{"descripcion":"X","unidad":"PIEZA","precio":1,"codigoBarras":"7501234567890","stockActual":0,"stockMinimo":0}' $IC >/dev/null; grep -c '"field":"codigoBarras"' $T/r)"
probar "el alta rechazada no consumió clave (sigue INS-0002)" 1 "$(cod -H "$AU" -H "$J" -d '{"descripcion":"Sonda 20 fr","unidad":"PIEZA","precio":1,"stockActual":0,"stockMinimo":0}' $IC >/dev/null; grep -c '"clave":"INS-0002"' $T/r)"
probar "la clave quedó reservada en CLAVE_CATALOGO como INSUMO" 1 "$(echo "SELECT COUNT(*) FROM CLAVE_CATALOGO WHERE CLAVE = 'INS-0002' AND TIPO = 'INSUMO';" | sql | tail -2 | head -1 | tr -d ' ')"
probar "precio con 3 decimales → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"descripcion":"X","unidad":"PIEZA","precio":1.005,"stockActual":0,"stockMinimo":0}' $IC)"
probar "precio negativo → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"descripcion":"X","unidad":"PIEZA","precio":-1,"stockActual":0,"stockMinimo":0}' $IC)"
probar "stock negativo → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"descripcion":"X","unidad":"PIEZA","precio":1,"stockActual":-1,"stockMinimo":0}' $IC)"
probar "unidad fuera de la lista → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"descripcion":"X","unidad":"LITRO","precio":1,"stockActual":0,"stockMinimo":0}' $IC)"
probar "el CHECK de la base rechaza stock negativo" 1 "$(printf "UPDATE INSUMO SET STOCK_ACTUAL = -1;\nROLLBACK;\n" | sql 2>&1 | grep -c CK_INSUMO_STOCK)"
probar "edición → 200" 200 "$(cod -X PUT -H "$AU" -H "$J" -d '{"clave":"OTRA","descripcion":"Sonda Foley 3 vias 18 fr","unidad":"PIEZA","precio":125.5,"codigoBarras":"7501234567890","stockActual":5,"stockMinimo":3}' $IC/$IID)"
probar "la edición no cambia la clave" 1 "$(grep -c '"clave":"INS-0001"' $T/r)"
probar "ya no está bajo mínimo (5 >= 3)" 1 "$(grep -c '"bajoMinimo":false' $T/r)"
probar "búsqueda por código de barras → 1" 1 "$(cod -H "$AU" "$IC?q=750123" >/dev/null; grep -o '"total":[0-9]*' $T/r | cut -d: -f2)"
probar "orden por precio → 200" 200 "$(cod -H "$AU" "$IC?sort=-precio")"
probar "baja → 204" 204 "$(cod -X DELETE -H "$AU" $IC/$IID)"

reiniciar_limites
echo "Equipos y tarifas"
EC=$F/api/v1/equipos
CUERPO_E='{"nombre":"Torre de Laparoscopia","marcaModelo":"Gimmi","cicloMax":50,"requierePurga":false,"purgaCada":5,"costoHora":1500}'
probar "alta → 201" 201 "$(cod -H "$AU" -H "$J" -d "$CUERPO_E" $EC)"
EID=$(grep -oE '"id":"[^"]+"' $T/r | cut -d'"' -f4)
probar "clave generada EQ-001" 1 "$(grep -c '"clave":"EQ-001"' $T/r)"
probar "costo vigente 1500" 1 "$(grep -c '"costoHora":1500,' $T/r)"
probar "sin purga no guarda 'cada cuántos'" 1 "$(grep -c '"requierePurga":false,"purgaCada":null' $T/r)"
probar "una tarifa en el historial" 1 "$(grep -o '"vigenteDesde"' $T/r | wc -l | tr -d ' ')"
probar "la clave quedó reservada como EQUIPO" 1 "$(echo "SELECT COUNT(*) FROM CLAVE_CATALOGO WHERE CLAVE = 'EQ-001' AND TIPO = 'EQUIPO';" | sql | tail -2 | head -1 | tr -d ' ')"
probar "purga sin 'cada cuántos' → 422" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Morcelador","marcaModelo":"Simai","cicloMax":50,"requierePurga":true,"costoHora":900}' $EC >/dev/null; grep -c '"field":"purgaCada"' $T/r)"
probar "con purga cada 5 → 201 y clave EQ-002" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Morcelador","marcaModelo":"Simai","cicloMax":50,"requierePurga":true,"purgaCada":5,"costoHora":900}' $EC >/dev/null; grep -c '"clave":"EQ-002".*"requierePurga":true,"purgaCada":5' $T/r)"
probar "costo con 3 decimales → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","marcaModelo":"X","cicloMax":50,"costoHora":1.005}' $EC)"
probar "ciclo 0 → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","marcaModelo":"X","cicloMax":0,"costoHora":1}' $EC)"
probar "editar sin cambiar el costo → no agrega tarifa" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "${CUERPO_E/Gimmi/Gimmi LX}" $EC/$EID >/dev/null; grep -o '"vigenteDesde"' $T/r | wc -l | tr -d ' ')"
probar "editar con otro costo el mismo día corrige la tarifa de hoy" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "${CUERPO_E/1500/1800}" $EC/$EID >/dev/null; grep -o '"vigenteDesde"' $T/r | wc -l | tr -d ' ')"
probar "el costo vigente cambió a 1800" 1 "$(grep -c '"costoHora":1800,' $T/r)"
printf "UPDATE TARIFA_EQUIPO SET VIGENTE_DESDE = DATEADD(-10 DAY TO VIGENTE_DESDE) WHERE EQUIPO_ID = (SELECT ID FROM EQUIPO WHERE CLAVE = 'EQ-001');\nCOMMIT;\n" | sql
probar "con una tarifa anterior, un cambio agrega historial (2 tarifas)" 2 "$(cod -X PUT -H "$AU" -H "$J" -d "${CUERPO_E/1500/2000}" $EC/$EID >/dev/null; grep -o '"vigenteDesde"' $T/r | wc -l | tr -d ' ')"
probar "la más reciente primero" 1 "$(grep -c '"tarifas":\[{"costoHora":2000' $T/r)"
probar "búsqueda por marca (?q=simai) → 1" 1 "$(cod -H "$AU" "$EC?q=simai" >/dev/null; grep -o '"total":[0-9]*' $T/r | cut -d: -f2)"
probar "el listado trae el costo vigente" 1 "$(cod -H "$AU" "$EC?q=gimmi" >/dev/null; grep -c '"costoHora":2000' $T/r)"
probar "baja → 204" 204 "$(cod -X DELETE -H "$AU" $EC/$EID)"

reiniciar_limites
echo "Unidades de equipo"
BASE_U='"nombre":"Lámpara LED","marcaModelo":"Gimmi LX-300","cicloMax":50,"costoHora":300'
probar "alta con 2 unidades → 201" 201 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo "{$BASE_U,\"unidades\":[{\"numSerie\":\"lx300-1\",\"fechaAlta\":\"2026-01-15\",\"usosPrevios\":3},{\"fechaAlta\":\"2026-01-15\",\"usosPrevios\":0}]}")" $EC)"
UEID=$(grep -oE '"id":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
UID1=$(grep -oE '"unidades":\[\{"id":"[^"]+"' $T/r | cut -d'"' -f6)
probar "claves EQ-003-01 y EQ-003-02 generadas" 2 "$(grep -oE '"clave":"EQ-003-0[12]"' $T/r | wc -l | tr -d ' ')"
probar "serie en mayúsculas y numUnidades 2" 1 "$(grep -c '"numSerie":"LX300-1".*"numUnidades":2\|"numUnidades":2.*"numSerie":"LX300-1"' $T/r)"
probar "serie repetida en la captura → 422 en su fila" 1 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo "{$BASE_U,\"unidades\":[{\"numSerie\":\"S-9\",\"fechaAlta\":\"2026-01-15\",\"usosPrevios\":0},{\"numSerie\":\"s-9\",\"fechaAlta\":\"2026-01-15\",\"usosPrevios\":0}]}")" $EC >/dev/null; grep -c '"field":"unidades\[1\].numSerie"' $T/r)"
probar "fecha de alta futura → 422" 1 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo "{$BASE_U,\"unidades\":[{\"fechaAlta\":\"2099-01-01\",\"usosPrevios\":0}]}")" $EC >/dev/null; grep -c '"field":"unidades\[0\].fechaAlta"' $T/r)"
probar "usos previos negativos → 422" 422 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo "{$BASE_U,\"unidades\":[{\"fechaAlta\":\"2026-01-15\",\"usosPrevios\":-1}]}")" $EC)"
probar "serie con ; → 422" 422 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo "{$BASE_U,\"unidades\":[{\"numSerie\":\"AB;1\",\"fechaAlta\":\"2026-01-15\",\"usosPrevios\":0}]}")" $EC)"
probar "serie de otra unidad activa → 422 en su fila" 1 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"Atomico","marcaModelo":"X","cicloMax":50,"costoHora":1,"unidades":[{"numSerie":"LX300-1","fechaAlta":"2026-01-15","usosPrevios":0}]}')" $EC >/dev/null; grep -c '"field":"unidades\[0\].numSerie"' $T/r)"
probar "atomicidad: ese equipo no quedó guardado" 0 "$(echo "SELECT COUNT(*) FROM EQUIPO WHERE NOMBRE = 'Atomico';" | sql | tail -2 | head -1 | tr -d ' ')"
probar "editar: cambia serie, quita la -02 y agrega otra → 200" 200 "$(cod -X PUT -H "$AU" -H "$J" --data-binary "$(cuerpo "{$BASE_U,\"unidades\":[{\"id\":\"$UID1\",\"numSerie\":\"LX300-1B\",\"fechaAlta\":\"2026-01-15\",\"usosPrevios\":4},{\"fechaAlta\":\"2026-01-20\",\"usosPrevios\":0}]}")" $EC/$UEID)"
probar "la nueva sigue el consecutivo (EQ-003-03) y la -02 ya no está" "1 0" "$(grep -c '"clave":"EQ-003-03"' $T/r) $(grep -c '"clave":"EQ-003-02"' $T/r)"
probar "la -01 conserva su clave con la serie nueva" 1 "$(grep -c "\"id\":\"$UID1\",\"clave\":\"EQ-003-01\",\"numSerie\":\"LX300-1B\"" $T/r)"
probar "editar sin 'unidades' no las toca" 1 "$(cod -X PUT -H "$AU" -H "$J" --data-binary "$(cuerpo "{$BASE_U}")" $EC/$UEID >/dev/null; grep -c '"numUnidades":2' $T/r)"
probar "el listado trae numUnidades" 1 "$(cod -H "$AU" "$EC?q=LX-300" >/dev/null; grep -c '"numUnidades":2' $T/r)"
probar "baja del equipo → 204" 204 "$(cod -X DELETE -H "$AU" $EC/$UEID)"
probar "sus unidades quedan de baja" 0 "$(echo "SELECT COUNT(*) FROM EQUIPO_UNIDAD WHERE ACTIVO = TRUE;" | sql | tail -2 | head -1 | tr -d ' ')"

reiniciar_limites
echo "Cirugías: programar (C3–C13)"
CI=$F/api/v1/cirugias
AA=$(date +%y)
id1() { grep -oE '"id":"[^"]+"' $T/r | head -1 | cut -d'"' -f4; }
cod -H "$AU" -H "$J" -d '{"nombre":"Colecistectomia"}' $P >/dev/null; CPID=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Tecnico Uno","puesto":"AYUDANTE"}' $TC >/dev/null; T1=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Tecnico Dos","puesto":"AYUDANTE"}' $TC >/dev/null; T2=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Dr. Cirujano","correo":"cirujano@mail.com"}' $DC >/dev/null; CDID=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Dr. Baja","correo":"baja@mail.com"}' $DC >/dev/null; CDB=$(id1)
cod -X DELETE -H "$AU" $DC/$CDB >/dev/null
cod -H "$AU" -H "$J" -d "${CUERPO_H/Angeles/Cirugias}" $HC >/dev/null; CHID=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Torre de Laparoscopia","marcaModelo":"Karl Storz","cicloMax":50,"costoHora":800,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":0}]}' $EC >/dev/null; EQT=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Lampara Quirurgica","marcaModelo":"Gimmi","cicloMax":50,"costoHora":300,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":0},{"fechaAlta":"2026-01-15","usosPrevios":0}]}' $EC >/dev/null; EQL=$(id1)
L1=$(grep -oE '"unidades":\[\{"id":"[^"]+"' $T/r | cut -d'"' -f6)
cod -H "$AU" -H "$J" -d '{"descripcion":"Gasa esteril","unidad":"PIEZA","precio":125.5,"stockActual":10,"stockMinimo":0}' $IC >/dev/null; INS=$(id1)
# cir fecha entrega inicio fin devolucion equipos insumos personal [extra]
cir() { echo "{\"procedimientoId\":\"$CPID\",\"hospitalId\":\"$CHID\",\"doctorId\":\"${DOCTOR:-$CDID}\",\"fecha\":\"$1\",\"entrega\":\"$2\",\"inicio\":\"$3\",\"fin\":\"$4\",\"devolucion\":\"$5\",\"equipos\":[$6],\"insumos\":[$7],\"personal\":[$8]${9:-}}"; }
TORRE="{\"equipoId\":\"$EQT\",\"cantidad\":1}"
LAMPARAS="{\"equipoId\":\"$EQL\",\"cantidad\":2}"
GASAS="{\"insumoId\":\"$INS\",\"piezas\":2}"

probar "C6 vista previa 9:00 → 14:20 (no son horas completas) → 422 en devolucion" 1 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-10 09:00 11:00 13:00 14:20 "$TORRE" "$GASAS" "")" $CI/previsualizacion >/dev/null; grep -c '"field":"devolucion","message":"La ventana de renta debe ser de horas completas"' $T/r)"
probar "C6 alta 9:00 → 14:20 → 422" 422 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-10 09:00 11:00 13:00 14:20 "$TORRE" "$GASAS" "")" $CI)"
probar "C6 vista previa 9:20 → 14:20 = 300 min, 5 h de cobro" 1 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-10 09:20 11:00 13:00 14:20 "$TORRE" "$GASAS" "")" $CI/previsualizacion >/dev/null; grep -c '"minutosRenta":300,"horasCobro":5' $T/r)"
probar "C7 cotización: 5 h × 800 + 2 × 125.50 = 4251" 1 "$(grep -c '"total":4251' $T/r)"
probar "la vista previa no guarda nada" 0 "$(echo "SELECT COUNT(*) FROM CIRUGIA;" | sql | tail -2 | head -1 | tr -d ' ')"
probar "C3 alta válida → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-10 09:20 11:00 13:00 14:20 "$TORRE" "$GASAS" "\"$T1\"" ',"confirmarChoques":true')" $CI)"
C1ID=$(id1)
probar "C3 folio CIR-001-$AA, estado PROGRAMADA" 1 "$(grep -c "\"folio\":\"CIR-001-$AA\",\"estado\":\"PROGRAMADA\"" $T/r)"
probar "C8 asigna la primera unidad libre (-01)" 1 "$(grep -cE '"unidadClave":"EQ-[0-9]+-01"' $T/r)"
probar "horas en México y fecha" 1 "$(grep -c '"fecha":"2026-12-10","entrega":"09:20","inicio":"11:00","fin":"13:00","devolucion":"14:20","minutosRenta":300,"horasCobro":5' $T/r)"
probar "cotización inicial guardada (total 4251)" 1 "$(grep -c '"cotizacionInicial":.*"total":4251' $T/r)"
probar "las horas se guardan en UTC (09:20 México = 15:20 UTC)" 1 "$(echo "SELECT COUNT(*) FROM CIRUGIA WHERE EXTRACT(HOUR FROM (ENTREGA AT TIME ZONE 'UTC')) = 15 AND EXTRACT(MINUTE FROM (ENTREGA AT TIME ZONE 'UTC')) = 20;" | sql | tail -2 | head -1 | tr -d ' ')"
probar "C5 doctor dado de baja → 422 en doctorId" 1 "$(cod -H "$AU" -H "$J" -d "$(DOCTOR=$CDB cir 2026-12-11 09:00 10:00 11:00 12:00 "" "" "")" $CI >/dev/null; grep -c '"field":"doctorId"' $T/r)"
probar "C4 segunda alta: CIR-002-$AA (la rechazada no consumió folio)" 1 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-11 09:00 10:00 11:00 12:00 "$LAMPARAS" "" "")" $CI >/dev/null; grep -c "\"folio\":\"CIR-002-$AA\"" $T/r)"
C2ID=$(id1)
probar "C12 cantidad 2 con 2 libres asigna las dos" 2 "$(grep -oE '"unidadClave":"EQ-[0-9]+-0[12]"' $T/r | wc -l | tr -d ' ')"
probar "C9 traslape con el modelo de 1 unidad → 409 CHOQUE" 409 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-10 10:00 11:00 12:00 15:00 "$TORRE" "" "")" $CI)"
probar "C9 el choque señala equipos.0 con el folio" 1 "$(grep -c "\"code\":\"CHOQUE\".*\"field\":\"equipos.0\",\"message\":\"Torre de Laparoscopia: sin unidad libre (ocupada en CIR-001-$AA)\"" $T/r)"
probar "C9 la vista previa muestra sinUnidad 1 y el folio" 1 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-10 10:00 11:00 12:00 15:00 "$TORRE" "" "")" $CI/previsualizacion >/dev/null; grep -c "\"sinUnidad\":1,\"choques\":\[\"CIR-001-$AA\"\]" $T/r)"
probar "C9 con confirmarChoques (se ignora) sigue en 409" 409 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-10 10:00 11:00 12:00 15:00 "$TORRE" "" "" ',"confirmarChoques":true')" $CI)"
probar "C9 no se guardó (siguen 2 cirugías, sin renglones Sin unidad)" "2 0" "$(echo "SELECT COUNT(*) FROM CIRUGIA;" | sql | tail -2 | head -1 | tr -d ' ') $(echo "SELECT COUNT(*) FROM CIRUGIA_EQUIPO WHERE UNIDAD_ID IS NULL;" | sql | tail -2 | head -1 | tr -d ' ')"
probar "C10 ventanas que solo se tocan (14:20) no chocan → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-10 14:20 15:00 16:00 17:20 "$TORRE" "" "")" $CI)"
C4ID=$(id1)
probar "C10 toma la unidad -01 (folio CIR-003-$AA)" "1 1" "$(grep -cE '"unidadClave":"EQ-[0-9]+-01"' $T/r) $(grep -c "\"folio\":\"CIR-003-$AA\"" $T/r)"
probar "C11 técnico en una ventana traslapada → 409 en personal.0" 1 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-10 12:00 12:30 13:00 14:00 "" "" "\"$T1\"")" $CI >/dev/null; grep -c "\"code\":\"CHOQUE\".*\"field\":\"personal.0\",\"message\":\"Tecnico Uno ya est[^\"]* CIR-001-$AA\"" $T/r)"
probar "C11 no se guardó (siguen 3 cirugías)" 3 "$(echo "SELECT COUNT(*) FROM CIRUGIA;" | sql | tail -2 | head -1 | tr -d ' ')"
probar "C13 insumo con 0 piezas → 422 en insumos[0].piezas" 1 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-12 09:00 10:00 11:00 12:00 "" "{\"insumoId\":\"$INS\",\"piezas\":0}" "")" $CI >/dev/null; grep -c '"field":"insumos\[0\].piezas"' $T/r)"
probar "C13 insumo repetido → 422 en insumos[1].insumoId" 1 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-12 09:00 10:00 11:00 12:00 "" "$GASAS,$GASAS" "")" $CI >/dev/null; grep -c '"field":"insumos\[1\].insumoId"' $T/r)"
probar "horas fuera de orden → 422 en fin y devolucion" 2 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-12 09:00 11:00 10:00 09:30 "" "" "")" $CI >/dev/null; grep -oE '"field":"(fin|devolucion)"' $T/r | wc -l | tr -d ' ')"
probar "cantidad 21 → 422 en equipos[0].cantidad" 1 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-12 09:00 10:00 11:00 12:00 "{\"equipoId\":\"$EQT\",\"cantidad\":21}" "" "")" $CI >/dev/null; grep -c '"field":"equipos\[0\].cantidad"' $T/r)"
probar "alta sin procedimiento, hospital ni doctor → 422 en los tres" 3 "$(cod -H "$AU" -H "$J" -d '{"fecha":"2026-12-12","entrega":"09:00","inicio":"10:00","fin":"11:00","devolucion":"12:00"}' $CI >/dev/null; grep -oE '"field":"(procedimientoId|hospitalId|doctorId)"' $T/r | wc -l | tr -d ' ')"
probar "hora mal escrita → 422" 1 "$(cod -H "$AU" -H "$J" -d "$(cir 2026-12-12 9:00 10:00 11:00 12:00 "" "" "")" $CI >/dev/null; grep -c '"field":"entrega"' $T/r)"

reiniciar_limites
echo "Cirugías: listado y ficha (L1–L6)"
probar "listado → 200, la entrega más reciente primero" 1 "$(cod -H "$AU" $CI >/dev/null; grep -c "^{\"data\":\[{\"id\":\"$C2ID\",\"folio\":\"CIR-002-$AA\"" $T/r)"
probar "trae procedimiento, hospital, doctor y total" 1 "$(grep -c "\"folio\":\"CIR-001-$AA\",\"estado\":\"PROGRAMADA\",\"fecha\":\"2026-12-10\",\"entrega\":\"09:20\",\"devolucion\":\"14:20\",\"procedimiento\":\"Colecistectomia\",\"hospital\":\"Hospital Cirugias Pachuca\",\"doctor\":\"Dr. Cirujano\",\"total\":4251" $T/r)"
probar "última página: nextCursor nulo" 1 "$(grep -c '"meta":{"pageSize":20,"nextCursor":null}' $T/r)"
FOLIOS=""; CUR=""
for _ in 1 2 3 4; do
  cod -H "$AU" "$CI?pageSize=2${CUR:+&cursor=$CUR}" >/dev/null
  FOLIOS="$FOLIOS $(grep -oE '"folio":"[^"]+"' $T/r | cut -d'"' -f4 | tr '\n' ' ')"
  CUR=$(grep -oE '"nextCursor":"[^"]+"' $T/r | cut -d'"' -f4)
  [ -z "$CUR" ] && break
done
probar "L4 por cursor de 2 en 2: 3 cirugías sin repetir" "3 3" "$(echo $FOLIOS | wc -w | tr -d ' ') $(echo $FOLIOS | tr ' ' '\n' | sort -u | wc -l | tr -d ' ')"
probar "cursor inválido → 422" 422 "$(cod -H "$AU" "$CI?cursor=xyz")"
probar "L2 filtro por estado CANCELADA → 0" 0 "$(cod -H "$AU" "$CI?estado=CANCELADA" >/dev/null; grep -o '"folio"' $T/r | wc -l | tr -d ' ')"
probar "L2 estado fuera de la lista → 422" 422 "$(cod -H "$AU" "$CI?estado=BORRADA")"
probar "L2 desde 2026-12-11 → 1" 1 "$(cod -H "$AU" "$CI?desde=2026-12-11" >/dev/null; grep -o '"folio"' $T/r | wc -l | tr -d ' ')"
probar "L2 hasta 2026-12-10 por hospital y doctor → 2" 2 "$(cod -H "$AU" "$CI?hasta=2026-12-10&hospitalId=$CHID&doctorId=$CDID" >/dev/null; grep -o '"folio"' $T/r | wc -l | tr -d ' ')"
probar "L3 buscar por folio (?q=002) → 1" 1 "$(cod -H "$AU" "$CI?q=002" >/dev/null; grep -o '"folio"' $T/r | wc -l | tr -d ' ')"
probar "L5 ficha → 200" 200 "$(cod -H "$AU" $CI/$C1ID)"
probar "L5 hospital con dirección armada y primer contacto" 1 "$(grep -c '"direccion":"Av Revolucion 434, Centro, Pachuca de Soto, Hidalgo","contacto":"Juan Perez"' $T/r)"
probar "L5 personal, insumos y creadoPor" 1 "$(grep -c '"puesto":"AYUDANTE".*"piezas":2,"precio":125.5.*"creadoPor":' $T/r)"
probar "L6 id inexistente → 404" 404 "$(cod -H "$AU" $CI/0193f1c2-0000-7000-8000-000000000000)"

echo "Cirugías: reprogramar y cancelar (R1–R8)"
probar "R2/C18 reprogramar sin cambiar la ventana → 200 (sus unidades cuentan como libres)" 200 "$(cod -X PUT -H "$AU" -H "$J" -d "$(cir 2026-12-10 09:20 11:00 13:00 14:20 "$TORRE" "$GASAS" "\"$T1\"")" $CI/$C1ID)"
probar "R2 conserva folio y unidad -01" "1 1" "$(grep -c "\"folio\":\"CIR-001-$AA\"" $T/r) $(grep -cE '"unidadClave":"EQ-[0-9]+-01"' $T/r)"
probar "R1 reprogramar a 06:00 → 09:00: 3 h, total 2651" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "$(cir 2026-12-10 06:00 07:00 08:00 09:00 "$TORRE" "$GASAS" "\"$T2\"")" $CI/$C1ID >/dev/null; grep -c "\"folio\":\"CIR-001-$AA\".*\"horasCobro\":3.*\"tecnicoId\":\"$T2\".*\"total\":2651" $T/r)"
probar "reprogramar a una ventana que no es de horas completas → 422" 422 "$(cod -X PUT -H "$AU" -H "$J" -d "$(cir 2026-12-10 06:00 07:00 08:00 09:30 "$TORRE" "" "")" $CI/$C1ID)"
probar "R8 quitar una unidad reservada del equipo → 409 con el folio" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Lampara Quirurgica\",\"marcaModelo\":\"Gimmi\",\"cicloMax\":50,\"costoHora\":300,\"unidades\":[{\"id\":\"$L1\",\"fechaAlta\":\"2026-01-15\",\"usosPrevios\":0}]}" $EC/$EQL >/dev/null; grep -c "\"code\":\"CONFLICT\".*CIR-002-$AA" $T/r)"
probar "R8 no se guardó nada (siguen 2 unidades)" 1 "$(cod -H "$AU" $EC/$EQL >/dev/null; grep -c '"numUnidades":2' $T/r)"
probar "R7 baja de un equipo con reserva vigente → 409" 409 "$(cod -X DELETE -H "$AU" $EC/$EQT)"
probar "R7 el mensaje trae el folio" 1 "$(grep -c "CIR-00[0-9]-$AA" $T/r)"
probar "R3 reprogramar a una ventana ocupada → 409 CHOQUE" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "$(cir 2026-12-10 15:00 15:30 16:00 17:00 "$TORRE" "" "")" $CI/$C2ID >/dev/null; grep -c "\"code\":\"CHOQUE\".*CIR-003-$AA" $T/r)"
probar "R3 no cambió nada (sigue con las 2 lámparas el 11)" 1 "$(cod -H "$AU" $CI/$C2ID >/dev/null; grep -c '"fecha":"2026-12-11".*"unidadClave":"EQ-[0-9]*-02"' $T/r)"
probar "R4 cancelar → 200 CANCELADA" 1 "$(cod -X POST -H "$AU" -H "$J" -d '{}' $CI/$C4ID/cancelacion >/dev/null; grep -c '"estado":"CANCELADA"' $T/r)"
probar "R5 tras cancelar, la unidad sale libre → 200" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "$(cir 2026-12-10 15:00 15:30 16:00 17:00 "$TORRE" "" "")" $CI/$C2ID >/dev/null; grep -cE '"unidadClave":"EQ-[0-9]+-01"' $T/r)"
probar "R6 reprogramar una cancelada → 409" 409 "$(cod -X PUT -H "$AU" -H "$J" -d "$(cir 2026-12-10 14:20 15:00 16:00 17:20 "$TORRE" "" "")" $CI/$C4ID)"
probar "R6 cancelar una cancelada → 409" 409 "$(cod -X POST -H "$AU" -H "$J" -d '{}' $CI/$C4ID/cancelacion)"
probar "filtro por estado CANCELADA → 1" 1 "$(cod -H "$AU" "$CI?estado=CANCELADA" >/dev/null; grep -o '"folio"' $T/r | wc -l | tr -d ' ')"
probar "sin DELETE de cirugías (404/405)" 1 "$(cod -X DELETE -H "$AU" $CI/$C4ID | grep -cE '^40[45]$')"

reiniciar_limites
echo "Duración típica del procedimiento (P5)"
probar "alta con duración 2 h → 201" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Artroscopia","duracionHoras":2}' $P >/dev/null; grep -c '"nombre":"Artroscopia","duracionHoras":2' $T/r)"
PDUR=$(id1)
probar "P5 duración 0 → 422 en duracionHoras" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","duracionHoras":0}' $P >/dev/null; grep -c '"field":"duracionHoras"' $T/r)"
probar "P5 duración 25 → 422 en duracionHoras" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","duracionHoras":25}' $P >/dev/null; grep -c '"field":"duracionHoras"' $T/r)"
probar "P5 duración con decimales → 422 en duracionHoras" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"X","duracionHoras":2.5}' $P >/dev/null; grep -c '"field":"duracionHoras"' $T/r)"
probar "P5 sin duración se permite (null)" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Holep Dos"}' $P >/dev/null; grep -c '"duracionHoras":null' $T/r)"
probar "editar y vaciar la duración → null" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Artroscopia","duracionHoras":null}' $P/$PDUR >/dev/null; grep -c '"duracionHoras":null' $T/r)"
probar "el listado trae la duración" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Artroscopia","duracionHoras":3}' $P/$PDUR >/dev/null; cod -H "$AU" "$P?q=artroscopia" >/dev/null; grep -c '"duracionHoras":3' $T/r)"
probar "el CHECK de la base rechaza 25" 1 "$(printf "UPDATE PROCEDIMIENTO SET DURACION_HORAS = 25;\nROLLBACK;\n" | sql 2>&1 | grep -c CK_PROCEDIMIENTO_DURACION)"

echo "Hospitales del doctor (D19–D20)"
cod -H "$AU" -H "$J" -d "${CUERPO_H/Angeles/Norte}" $HC >/dev/null; HN=$(id1)
cod -H "$AU" -H "$J" -d "${CUERPO_H/Angeles/Sur}" $HC >/dev/null; HS=$(id1)
DOCH='{"nombre":"Dr. Hospitales","correo":"hospitales@mail.com"'
probar "D19 alta con 2 hospitales → 201" 201 "$(cod -H "$AU" -H "$J" -d "$DOCH,\"hospitales\":[\"$HS\",\"$HN\"]}" $DC)"
DHID=$(id1)
probar "D19 los devuelve por nombre (Norte, Sur)" 1 "$(grep -cE "\"hospitales\":\[\{\"id\":\"$HN\",\"clave\":\"HGO-[0-9]+\",\"nombre\":\"Hospital Norte Pachuca\"\},\{\"id\":\"$HS\"" $T/r)"
probar "D19 al reabrir aparecen los 2" 2 "$(cod -H "$AU" $DC/$DHID >/dev/null; grep -oE "\"id\":\"($HN|$HS)\"" $T/r | wc -l | tr -d ' ')"
probar "editar sin 'hospitales' no los toca" 2 "$(cod -X PUT -H "$AU" -H "$J" -d "$DOCH}" $DC/$DHID >/dev/null; grep -oE "\"id\":\"($HN|$HS)\"" $T/r | wc -l | tr -d ' ')"
probar "D20 quitar uno al editar deja exactamente el otro" "1 0" "$(cod -X PUT -H "$AU" -H "$J" -d "$DOCH,\"hospitales\":[\"$HS\"]}" $DC/$DHID >/dev/null; grep -c "\"hospitales\":\[{\"id\":\"$HS\"" $T/r) $(grep -c "$HN" $T/r)"
probar "el listado trae los hospitales" 1 "$(cod -H "$AU" "$DC?q=hospitales@" >/dev/null; grep -c "\"hospitales\":\[{\"id\":\"$HS\"" $T/r)"
probar "hospital repetido → 422 en hospitales[1]" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "$DOCH,\"hospitales\":[\"$HS\",\"$HS\"]}" $DC/$DHID >/dev/null; grep -c '"field":"hospitales\[1\]"' $T/r)"
probar "hospital dado de baja → 422 en hospitales[0]" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "$DOCH,\"hospitales\":[\"$HID\"]}" $DC/$DHID >/dev/null; grep -c '"field":"hospitales\[0\]"' $T/r)"
probar "hospital inexistente → 422 en hospitales[1]" 1 "$(cod -H "$AU" -H "$J" -d "{\"nombre\":\"Dr. Otro\",\"correo\":\"otro@mail.com\",\"hospitales\":[\"$HN\",\"0193f1c2-0000-7000-8000-000000000000\"]}" $DC >/dev/null; grep -c '"field":"hospitales\[1\]"' $T/r)"
probar "atomicidad: ese doctor no quedó guardado" 0 "$(echo "SELECT COUNT(*) FROM DOCTOR WHERE CORREO = 'otro@mail.com';" | sql | tail -2 | head -1 | tr -d ' ')"
probar "la lista rechazada no cambió la guardada" 1 "$(cod -H "$AU" $DC/$DHID >/dev/null; grep -c "\"hospitales\":\[{\"id\":\"$HS\"" $T/r)"

reiniciar_limites
echo "Disponibilidad (C16, T5)"
DI=$F/api/v1/disponibilidad
# Estado: CIR-001 (12-10 06:00–09:00, Torre -01, Tecnico Dos) y CIR-002 (12-10 15:00–17:00, Torre -01); CIR-003 cancelada.
probar "equipos 08:00 → 16:00: Torre sin libres" 1 "$(cod -H "$AU" "$DI/equipos?desde=2026-12-10T08:00&hasta=2026-12-10T16:00" >/dev/null; grep -c '"nombre":"Torre de Laparoscopia","marcaModelo":"Karl Storz","numUnidades":1,"libres":0,"unidadesLibres":\[\]' $T/r)"
probar "T5 las ocupadas traen unidad y folio (CIR-001 y CIR-002)" 1 "$(grep -cE "\"ocupadas\":\[\{\"unidadId\":\"[^\"]+\",\"clave\":\"EQ-[0-9]+-01\",\"folio\":\"CIR-001-$AA\",\"cirugiaId\":\"$C1ID\"\},\{[^}]*\"folio\":\"CIR-002-$AA\"" $T/r)"
probar "C16 la Lámpara tiene 2 libres de 2" 1 "$(grep -c '"nombre":"Lampara Quirurgica","marcaModelo":"Gimmi","numUnidades":2,"libres":2' $T/r)"
probar "solo modelos activos (la Lámpara LED dada de baja no sale)" 0 "$(grep -c 'LX-300' $T/r)"
probar "excluir la cirugía que se reprograma (cirugiaId)" "0 1" "$(cod -H "$AU" "$DI/equipos?desde=2026-12-10T08:00&hasta=2026-12-10T16:00&cirugiaId=$C1ID" >/dev/null; grep -c "CIR-001-$AA" $T/r) $(grep -c "CIR-002-$AA" $T/r)"
probar "ventanas que solo se tocan (09:00 → 15:00): Torre libre" 1 "$(cod -H "$AU" "$DI/equipos?desde=2026-12-10T09:00&hasta=2026-12-10T15:00" >/dev/null; grep -c '"nombre":"Torre de Laparoscopia","marcaModelo":"Karl Storz","numUnidades":1,"libres":1' $T/r)"
probar "días distintos (9 de dic 20:00 → 11 de dic 10:00): Torre ocupada" 1 "$(cod -H "$AU" "$DI/equipos?desde=2026-12-09T20:00&hasta=2026-12-11T10:00" >/dev/null; grep -c '"nombre":"Torre de Laparoscopia","marcaModelo":"Karl Storz","numUnidades":1,"libres":0' $T/r)"
probar "desde = hasta → 422 en hasta" 1 "$(cod -H "$AU" "$DI/equipos?desde=2026-12-10T08:00&hasta=2026-12-10T08:00" >/dev/null; grep -c '"field":"hasta"' $T/r)"
probar "fecha mal escrita → 422 en desde" 1 "$(cod -H "$AU" "$DI/equipos?desde=2026-12-10&hasta=2026-12-10T08:00" >/dev/null; grep -c '"field":"desde"' $T/r)"
probar "sin rango → 422" 422 "$(cod -H "$AU" "$DI/tecnicos")"
probar "técnicos 08:00 → 10:00: Tecnico Dos ocupado en CIR-001" 1 "$(cod -H "$AU" "$DI/tecnicos?desde=2026-12-10T08:00&hasta=2026-12-10T10:00" >/dev/null; grep -c "\"nombre\":\"Tecnico Dos\",\"puesto\":\"AYUDANTE\",\"libre\":false,\"folios\":\[\"CIR-001-$AA\"\]" $T/r)"
probar "técnicos: Tecnico Uno libre" 1 "$(grep -c '"nombre":"Tecnico Uno","puesto":"AYUDANTE","libre":true,"folios":\[\]' $T/r)"
probar "técnicos excluyendo CIR-001: Tecnico Dos libre" 1 "$(cod -H "$AU" "$DI/tecnicos?desde=2026-12-10T08:00&hasta=2026-12-10T10:00&cirugiaId=$C1ID" >/dev/null; grep -c '"nombre":"Tecnico Dos","puesto":"AYUDANTE","libre":true' $T/r)"

echo "Tablero de unidades (T1–T6)"
EN2=$(date -d '+2 days' +%F); EN1=$(date -d '+1 day' +%F)
probar "programar en 2 días 1 lámpara → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(cir $EN2 09:00 10:00 11:00 12:00 "{\"equipoId\":\"$EQL\",\"cantidad\":1}" "" "")" $CI)"
CRES=$(id1)
cod -H "$AU" -H "$J" -d "$(cir $EN1 09:00 10:00 11:00 12:00 "$TORRE" "" "")" $CI >/dev/null; CCAN=$(id1)
probar "cancelar la de mañana con la Torre → 200" 200 "$(cod -X POST -H "$AU" -H "$J" -d '{}' $CI/$CCAN/cancelacion)"
probar "T1 tablero → 200 con las 3 unidades activas" "200 3" "$(cod -H "$AU" $DI/unidades) $(grep -o '"unidadId"' $T/r | wc -l | tr -d ' ')"
probar "T2 lámpara -01 Reservado con su próxima reserva (CIR-004)" 1 "$(grep -cE "\"clave\":\"EQ-[0-9]+-01\",\"equipoId\":\"$EQL\",\"equipoClave\":\"EQ-[0-9]+\",\"equipoNombre\":\"Lampara Quirurgica\",\"posicion\":1,\"numUnidades\":2,\"estado\":\"RESERVADO\",\"hospital\":null,\"cirugiaActual\":null,\"libreDesde\":\"[^\"]+\",\"proximaReserva\":\{\"cirugiaId\":\"$CRES\",\"folio\":\"CIR-004-$AA\"" $T/r)"
probar "T3 lámpara -02 Disponible (libre ahora, sin reserva)" 1 "$(grep -cE "\"posicion\":2,\"numUnidades\":2,\"estado\":\"DISPONIBLE\",\"hospital\":null,\"cirugiaActual\":null,\"libreDesde\":null,\"proximaReserva\":null" $T/r)"
probar "T3/T6 Torre Disponible (la cancelada no reserva; la del 10 de dic queda como próxima)" 1 "$(grep -cE "\"equipoNombre\":\"Torre de Laparoscopia\",\"posicion\":1,\"numUnidades\":1,\"estado\":\"DISPONIBLE\",\"hospital\":null,\"cirugiaActual\":null,\"libreDesde\":null,\"proximaReserva\":\{\"cirugiaId\":\"$C1ID\",\"folio\":\"CIR-001-$AA\",\"entrega\":\"2026-12-10T12:00:00Z\",\"hospital\":\"Hospital Cirugias Pachuca\"\}" $T/r)"
probar "T4 filtro estado=RESERVADO → 1" 1 "$(cod -H "$AU" "$DI/unidades?estado=RESERVADO" >/dev/null; grep -o '"unidadId"' $T/r | wc -l | tr -d ' ')"
probar "T4 filtro estado=DISPONIBLE → 2" 2 "$(cod -H "$AU" "$DI/unidades?estado=DISPONIBLE" >/dev/null; grep -o '"unidadId"' $T/r | wc -l | tr -d ' ')"
probar "estado fuera de la lista → 422" 422 "$(cod -H "$AU" "$DI/unidades?estado=MANTENIMIENTO")"
probar "buscar por modelo sin acentos (?q=LAMPARA) → 2" 2 "$(cod -H "$AU" "$DI/unidades?q=LAMPARA" >/dev/null; grep -o '"unidadId"' $T/r | wc -l | tr -d ' ')"
probar "buscar por clave de unidad conserva posición y total" 1 "$(cod -H "$AU" "$DI/unidades?q=-02" >/dev/null; grep -c '"posicion":2,"numUnidades":2' $T/r)"

reiniciar_limites
echo "Entregas y devoluciones (ED1–ED18)"
ED=$F/api/v1/entregas-devoluciones
HOY=$(date +%F); AYER=$(date -d '-1 day' +%F)
sel() { echo "$1" | sql | tail -2 | head -1 | tr -d ' '; }
# Equipo de 1 unidad (2 usos previos) e insumo con 5 piezas, solo para este flujo.
cod -H "$AU" -H "$J" -d '{"nombre":"Monitor Signos","marcaModelo":"Mindray","cicloMax":50,"costoHora":500,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":2}]}' $EC >/dev/null; EQM=$(id1)
cod -H "$AU" -H "$J" -d '{"descripcion":"Sutura Vicryl","unidad":"PIEZA","precio":100,"stockActual":5,"stockMinimo":0}' $IC >/dev/null; SUT=$(id1)
stock() { cod -H "$AU" $IC/$SUT >/dev/null; grep -oE '"stockActual":[0-9]+' $T/r | cut -d: -f2; }
probar "programar hoy 06:00 → 09:00 con monitor, 3 suturas y técnico → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(cir $HOY 06:00 07:00 08:00 09:00 "{\"equipoId\":\"$EQM\",\"cantidad\":1}" "{\"insumoId\":\"$SUT\",\"piezas\":3}" "\"$T1\"")" $CI)"
XID=$(id1); XF=$(grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
probar "programar más piezas que el stock → 422 en insumos[0].piezas" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $AYER 10:00 11:00 12:00 13:00 "" "{\"insumoId\":\"$SUT\",\"piezas\":6}" "")" $CI >/dev/null; grep -c '"field":"insumos\[0\].piezas","message":"Solo hay 5 en stock de Sutura Vicryl"' $T/r)"
# Se programa con stock suficiente y luego otra salida lo baja (caso real de ED5).
echo "UPDATE INSUMO SET STOCK_ACTUAL = 6 WHERE DESCRIPCION = 'Sutura Vicryl'; COMMIT;" | sql >/dev/null
probar "ayer, 6 suturas (con stock 6) → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(cir $AYER 10:00 11:00 12:00 13:00 "" "{\"insumoId\":\"$SUT\",\"piezas\":6}" "")" $CI)"
YID=$(id1); YF=$(grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
echo "UPDATE INSUMO SET STOCK_ACTUAL = 5 WHERE DESCRIPCION = 'Sutura Vicryl'; COMMIT;" | sql >/dev/null
probar "la ficha nueva no trae entrega, devolución ni cotización final" 1 "$(cod -H "$AU" $CI/$XID >/dev/null; grep -c '"registroEntrega":null,"registroDevolucion":null,"cerradaEn":null,"cerradaPor":null,"cotizacionFinal":null' $T/r)"
probar "ED1 lista de hoy: entrega pendiente con 3 elementos" 1 "$(cod -H "$AU" $ED >/dev/null; grep -c "\"tipo\":\"ENTREGA\",\"cirugiaId\":\"$XID\",\"folio\":\"$XF\",\"procedimiento\":\"Colecistectomia\",\"hospital\":\"Hospital Cirugias Pachuca\",\"hora\":\"06:00\",\"fecha\":\"$HOY\",\"estado\":\"PROGRAMADA\",\"situacion\":\"PENDIENTE\",\"atrasada\":false,\"revisados\":0,\"total\":3" $T/r)"
probar "ED1 y su devolución pendiente con 2 (sin personal)" 1 "$(grep -c "\"tipo\":\"DEVOLUCION\",\"cirugiaId\":\"$XID\",[^}]*\"hora\":\"09:00\",[^}]*\"situacion\":\"PENDIENTE\",\"atrasada\":false,\"revisados\":0,\"total\":2" $T/r)"
probar "ED3 la entrega de ayer sin confirmar sale hoy como atrasada" 1 "$(grep -c "\"tipo\":\"ENTREGA\",\"cirugiaId\":\"$YID\",[^}]*\"fecha\":\"$AYER\",\"estado\":\"PROGRAMADA\",\"situacion\":\"PENDIENTE\",\"atrasada\":true" $T/r)"
probar "ED3 la devolución de ayer (programada) no sale hoy" 0 "$(grep -c "\"tipo\":\"DEVOLUCION\",\"cirugiaId\":\"$YID\"" $T/r)"
probar "ED1 ordenada por fecha y hora (la atrasada primero)" 1 "$(grep -c "^{\"data\":\[{\"tipo\":\"ENTREGA\",\"cirugiaId\":\"$YID\"" $T/r)"
probar "ED2 lista de ayer: la de ayer sin marca de atrasada, sin la de hoy" "1 0" "$(cod -H "$AU" "$ED?fecha=$AYER" >/dev/null; grep -c "\"cirugiaId\":\"$YID\",[^}]*\"atrasada\":false" $T/r) $(grep -c "$XID" $T/r)"
probar "fecha mal escrita → 422 en fecha" 1 "$(cod -H "$AU" "$ED?fecha=10-12-2026" >/dev/null; grep -c '"field":"fecha"' $T/r)"
probar "ED16 confirmar entrega sin iniciarla → 409" 409 "$(cod -H "$AU" -H "$J" -d '{"recibe":"Ana Lopez"}' $CI/$XID/entrega/confirmacion)"
probar "ED16 cerrar una programada → 409 con el estado" 1 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/cierre >/dev/null; grep -c '"code":"CONFLICT","message":"La cirug[^"]* est[^"]* Programada: no se puede cerrar"' $T/r)"
probar "ED16 iniciar devolución de una programada → 409" 409 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/devolucion/inicio)"
probar "revisión de una etapa sin iniciar → 404" 404 "$(cod -H "$AU" $CI/$XID/revision/entrega)"
probar "etapa inexistente → 404" 404 "$(cod -H "$AU" $CI/$XID/revision/otra)"
probar "ED5 iniciar entrega sin stock → 409 con insumo y piezas" 1 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$YID/entrega/inicio >/dev/null; grep -c '"code":"CONFLICT","message":"Stock insuficiente de Sutura Vicryl: hay 5, se llevan 6","details":\[{"field":"insumos.0"' $T/r)"
probar "ED5 no cambió nada (stock 5, sigue Programada, sin revisión)" "5 1 0" "$(stock) $(cod -H "$AU" $CI/$YID >/dev/null; grep -c '"estado":"PROGRAMADA"' $T/r) $(sel "SELECT COUNT(*) FROM CHECKLIST_ITEM;")"
probar "ED4 iniciar entrega → 200 con la revisión (3 elementos, 0 revisados)" 1 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/entrega/inicio >/dev/null; grep -c "\"cirugiaId\":\"$XID\",\"folio\":\"$XF\",\"etapa\":\"ENTREGA\",\"estado\":\"EN_ENTREGA\",\"procedimiento\":\"Colecistectomia\",\"hospital\":{\"id\":\"$CHID\",\"nombre\":\"Hospital Cirugias Pachuca\",\"contactos\":\[{\"nombre\":\"Juan Perez\",\"telefono\":\"771 000 1111\"},{\"nombre\":\"Ana Lopez\",\"telefono\":null}\]},\"hora\":\"06:00\",\"fecha\":\"$HOY\",\"iniciadaEn\":\"[^\"]*\",\"confirmadaEn\":null,\"persona\":null,\"confirmable\":false,\"revisados\":0,\"total\":3" $T/r)"
probar "ED4 elementos por tipo: unidad, insumo (llevados 3) y técnico" 1 "$(grep -cE '"tipo":"EQUIPO","nombre":"Monitor Signos","clave":"EQ-[0-9]+-01","detalle":"Mindray","llevados":null,"retornados":null,"revisado":false,"revisadoEn":null\},\{"id":"[^"]+","tipo":"INSUMO","nombre":"Sutura Vicryl","clave":"INS-[0-9]+","detalle":"PIEZA","llevados":3,"retornados":null,"revisado":false,"revisadoEn":null\},\{"id":"[^"]+","tipo":"PERSONAL","nombre":"Tecnico Uno","clave":null,"detalle":"AYUDANTE"' $T/r)"
IT=$(grep -oE '"id":"[^"]+","tipo":"(EQUIPO|INSUMO|PERSONAL)"' $T/r | cut -d'"' -f4)
IE1=$(echo "$IT" | sed -n 1p); IE2=$(echo "$IT" | sed -n 2p); IE3=$(echo "$IT" | sed -n 3p)
probar "ED4 el stock bajó 3 (5 → 2)" 2 "$(stock)"
probar "ED4 la unidad sale En tránsito en el tablero" 1 "$(cod -H "$AU" "$DI/unidades?q=Monitor" >/dev/null; grep -c "\"estado\":\"EN_TRANSITO\",\"hospital\":{\"id\":\"$CHID\"[^}]*},\"cirugiaActual\":{\"cirugiaId\":\"$XID\"" $T/r)"
probar "ED4 la ficha trae quién inició la entrega" 1 "$(cod -H "$AU" $CI/$XID >/dev/null; grep -c '"registroEntrega":{"iniciadaEn":"[^"]*","iniciadaPor":"[^"]\+","confirmadaEn":null,"confirmadaPor":null,"recibe":null}' $T/r)"
probar "iniciar la entrega otra vez → 409" 409 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/entrega/inicio)"
probar "ED17 reprogramar una En entrega → 409" 409 "$(cod -X PUT -H "$AU" -H "$J" -d "$(cir $HOY 06:00 07:00 08:00 09:00 "" "" "")" $CI/$XID)"
probar "ED17 cancelar una En entrega → 409" 409 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/cancelacion)"
probar "ED7 confirmar sin revisar → 409 FALTAN_REVISAR" 1 "$(cod -H "$AU" -H "$J" -d '{"recibe":"Ana Lopez"}' $CI/$XID/entrega/confirmacion >/dev/null; grep -c '"code":"FALTAN_REVISAR","message":"Faltan 3 elementos por revisar"' $T/r)"
probar "ED8 confirmar sin quién recibe → 422 en recibe" 1 "$(cod -H "$AU" -H "$J" -d '{"recibe":"  "}' $CI/$XID/entrega/confirmacion >/dev/null; grep -c '"field":"recibe"' $T/r)"
probar "quién recibe con números → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"recibe":"Ana 123"}' $CI/$XID/entrega/confirmacion)"
reiniciar_limites
probar "ED6 marcar la unidad → revisado con hora" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true}' $CI/$XID/revision/entrega/items/$IE1 >/dev/null; grep -c "\"id\":\"$IE1\",\"tipo\":\"EQUIPO\".*\"revisado\":true,\"revisadoEn\":\"" $T/r)"
probar "ED6 el avance se guarda (1 de 3 al recargar)" 1 "$(cod -H "$AU" $CI/$XID/revision/entrega >/dev/null; grep -c '"revisados":1,"total":3' $T/r)"
probar "ED6 la lista también lleva el avance (en curso, 1 de 3)" 1 "$(cod -H "$AU" $ED >/dev/null; grep -c "\"tipo\":\"ENTREGA\",\"cirugiaId\":\"$XID\",[^}]*\"situacion\":\"EN_CURSO\",\"atrasada\":false,\"revisados\":1,\"total\":3" $T/r)"
probar "ED6 desmarcar → sin revisar y sin hora" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":false}' $CI/$XID/revision/entrega/items/$IE1 >/dev/null; grep -c '"revisado":false,"revisadoEn":null' $T/r)"
probar "marcar sin 'revisado' → 422" 422 "$(cod -X PUT -H "$AU" -H "$J" -d '{}' $CI/$XID/revision/entrega/items/$IE1)"
probar "retornados en la entrega → 422 en retornados" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true,"retornados":1}' $CI/$XID/revision/entrega/items/$IE2 >/dev/null; grep -c '"field":"retornados"' $T/r)"
probar "elemento de otra etapa o inexistente → 404" 404 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true}' $CI/$XID/revision/entrega/items/0193f1c2-0000-7000-8000-000000000000)"
for i in $IE1 $IE2 $IE3; do cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true}' $CI/$XID/revision/entrega/items/$i >/dev/null; done
probar "con todo revisado la revisión es confirmable" 1 "$(cod -H "$AU" $CI/$XID/revision/entrega >/dev/null; grep -c '"confirmable":true,"revisados":3,"total":3' $T/r)"
probar "ED9 confirmar entrega → 200 En hospital" 1 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"recibe":"  Enfermera   López "}')" $CI/$XID/entrega/confirmacion >/dev/null; grep -c '"estado":"EN_HOSPITAL"' $T/r)"
probar "ED9 guarda quién recibió (sin espacios de más) y la hora" 1 "$(grep -c '"registroEntrega":{"iniciadaEn":"[^"]*","iniciadaPor":"[^"]\+","confirmadaEn":"[^"]\+","confirmadaPor":"[^"]\+","recibe":"Enfermera L[^"]*pez"}' $T/r)"
probar "ED9 la unidad queda entregada (entregadoEn) y sin devolver" 1 "$(grep -c '"entregadoEn":"[^"]\+","devueltoEn":null' $T/r)"
probar "ED9 la unidad sale En hospital ‹hospital› en el tablero" 1 "$(cod -H "$AU" "$DI/unidades?q=Monitor" >/dev/null; grep -c "\"estado\":\"EN_HOSPITAL\",\"hospital\":{\"id\":\"$CHID\",\"clave\":\"[^\"]*\",\"nombre\":\"Hospital Cirugias Pachuca\"}" $T/r)"
probar "ED9 en la lista la entrega queda confirmada" 1 "$(cod -H "$AU" $ED >/dev/null; grep -c "\"tipo\":\"ENTREGA\",\"cirugiaId\":\"$XID\",[^}]*\"estado\":\"EN_HOSPITAL\",\"situacion\":\"CONFIRMADA\"" $T/r)"
probar "marcar la entrega ya confirmada → 409" 409 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":false}' $CI/$XID/revision/entrega/items/$IE1)"
probar "confirmar la entrega otra vez → 409" 409 "$(cod -H "$AU" -H "$J" -d '{"recibe":"Ana Lopez"}' $CI/$XID/entrega/confirmacion)"
probar "ED16 confirmar devolución sin iniciarla → 409" 1 "$(cod -H "$AU" -H "$J" -d '{"entrega":"Ana Lopez"}' $CI/$XID/devolucion/confirmacion >/dev/null; grep -c '"message":"Primero inicia la devoluci' $T/r)"
# Atrasada: la misma cirugía movida a ayer (en hospital) sale hoy como devolución atrasada.
printf "UPDATE CIRUGIA SET FECHA = FECHA - 1, ENTREGA = DATEADD(-1 DAY TO ENTREGA), INICIO = DATEADD(-1 DAY TO INICIO), FIN = DATEADD(-1 DAY TO FIN), DEVOLUCION = DATEADD(-1 DAY TO DEVOLUCION) WHERE FOLIO = '$XF';\nCOMMIT;\n" | sql
probar "ED3 devolución de ayer en hospital → hoy atrasada (y su entrega ya no)" "1 0" "$(cod -H "$AU" $ED >/dev/null; grep -c "\"tipo\":\"DEVOLUCION\",\"cirugiaId\":\"$XID\",[^}]*\"fecha\":\"$AYER\",\"estado\":\"EN_HOSPITAL\",\"situacion\":\"PENDIENTE\",\"atrasada\":true" $T/r) $(grep -c "\"tipo\":\"ENTREGA\",\"cirugiaId\":\"$XID\"" $T/r)"
printf "UPDATE CIRUGIA SET FECHA = FECHA + 1, ENTREGA = DATEADD(1 DAY TO ENTREGA), INICIO = DATEADD(1 DAY TO INICIO), FIN = DATEADD(1 DAY TO FIN), DEVOLUCION = DATEADD(1 DAY TO DEVOLUCION) WHERE FOLIO = '$XF';\nCOMMIT;\n" | sql
probar "ED10 iniciar devolución → 200 con unidad e insumo (sin personal), retornó 0 de 3" 1 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/devolucion/inicio >/dev/null; grep -cE '"etapa":"DEVOLUCION","estado":"EN_HOSPITAL",.*"hora":"09:00",.*"persona":null,"confirmable":false,"revisados":0,"total":2,"items":\[\{[^}]*"tipo":"EQUIPO"[^}]*\},\{[^}]*"tipo":"INSUMO"[^}]*"llevados":3,"retornados":0,"revisado":false[^}]*\}\]' $T/r)"
DT=$(grep -oE '"id":"[^"]+","tipo":"(EQUIPO|INSUMO)"' $T/r | cut -d'"' -f4)
ID1=$(echo "$DT" | sed -n 1p); ID2=$(echo "$DT" | sed -n 2p)
probar "iniciar la devolución otra vez → 200 con la misma revisión" "200 1" "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/devolucion/inicio) $(grep -c "\"id\":\"$ID1\"" $T/r)"
probar "la revisión no se duplicó (2 elementos de devolución)" 2 "$(sel "SELECT COUNT(*) FROM CHECKLIST_ITEM WHERE ETAPA = 'DEVOLUCION';")"
probar "en la lista la devolución va en curso" 1 "$(cod -H "$AU" $ED >/dev/null; grep -c "\"tipo\":\"DEVOLUCION\",\"cirugiaId\":\"$XID\",[^}]*\"situacion\":\"EN_CURSO\",\"atrasada\":false,\"revisados\":0,\"total\":2" $T/r)"
probar "ED11 retornadas más que llevadas → 422 en retornados" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true,"retornados":4}' $CI/$XID/revision/devolucion/items/$ID2 >/dev/null; grep -c '"field":"retornados","message":"Debe estar entre 0 y 3"' $T/r)"
probar "ED11 retornadas negativas → 422" 422 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true,"retornados":-1}' $CI/$XID/revision/devolucion/items/$ID2)"
probar "retornados en una unidad → 422" 422 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true,"retornados":1}' $CI/$XID/revision/devolucion/items/$ID1)"
reiniciar_limites
probar "ED12 1 de 3 retornadas → 200" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true,"retornados":1}' $CI/$XID/revision/devolucion/items/$ID2 >/dev/null; grep -c '"llevados":3,"retornados":1,"revisado":true' $T/r)"
probar "confirmar devolución con la unidad sin revisar → 409 FALTAN_REVISAR" 1 "$(cod -H "$AU" -H "$J" -d '{"entrega":"Ana Lopez"}' $CI/$XID/devolucion/confirmacion >/dev/null; grep -c '"code":"FALTAN_REVISAR","message":"Falta 1 elemento por revisar"' $T/r)"
cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true}' $CI/$XID/revision/devolucion/items/$ID1 >/dev/null
probar "confirmar devolución sin quién entrega → 422 en entrega" 1 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/devolucion/confirmacion >/dev/null; grep -c '"field":"entrega"' $T/r)"
probar "ED12 confirmar devolución → 200 Devuelta" 1 "$(cod -H "$AU" -H "$J" -d '{"entrega":"Jose Ruiz"}' $CI/$XID/devolucion/confirmacion >/dev/null; grep -c '"estado":"DEVUELTA"' $T/r)"
probar "ED12 insumo con 1 retornada y 2 consumidas" 1 "$(grep -c '"descripcion":"Sutura Vicryl","unidad":"PIEZA","piezas":3,"precio":100,"retornados":1,"consumidos":2' $T/r)"
probar "ED12 guarda quién entregó y la unidad queda devuelta" "1 1" "$(grep -c '"registroDevolucion":{"iniciadaEn":"[^"]\+","iniciadaPor":"[^"]\+","confirmadaEn":"[^"]\+","confirmadaPor":"[^"]\+","entrega":"Jose Ruiz"}' $T/r) $(grep -c '"entregadoEn":"[^"]\+","devueltoEn":"[^"]\+"' $T/r)"
probar "ED13 cotización final: equipo igual (3 h × 500) y 2 piezas × 100 = 1700" 1 "$(grep -cE '"cotizacionFinal":\{"conceptos":\[\{"tipo":"EQUIPO","equipoId":"[^"]+","insumoId":null,"descripcion":"Monitor Signos","unidad":"HORA","cantidad":3,"precioUnitario":500,"importe":1500\},\{"tipo":"INSUMO","equipoId":null,"insumoId":"[^"]+","descripcion":"Sutura Vicryl","unidad":"PIEZA","cantidad":2,"precioUnitario":100,"importe":200\}\],"total":1700\}' $T/r)"
probar "ED13 la inicial no cambia (1800)" 1 "$(grep -c '"cotizacionInicial":{[^]]*\],"total":1800}' $T/r)"
probar "ED12 el stock sube 1 (2 → 3)" 3 "$(stock)"
probar "ED14 la unidad vuelve a Disponible" 1 "$(cod -H "$AU" "$DI/unidades?q=Monitor" >/dev/null; grep -c '"estado":"DISPONIBLE","hospital":null,"cirugiaActual":null' $T/r)"
probar "en la lista la devolución queda confirmada" 1 "$(cod -H "$AU" $ED >/dev/null; grep -c "\"tipo\":\"DEVOLUCION\",\"cirugiaId\":\"$XID\",[^}]*\"estado\":\"DEVUELTA\",\"situacion\":\"CONFIRMADA\",\"atrasada\":false,\"revisados\":2,\"total\":2" $T/r)"
probar "confirmar la devolución otra vez → 409" 409 "$(cod -H "$AU" -H "$J" -d '{"entrega":"Jose Ruiz"}' $CI/$XID/devolucion/confirmacion)"
probar "marcar la devolución ya confirmada → 409" 409 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":false}' $CI/$XID/revision/devolucion/items/$ID1)"
probar "la revisión confirmada se sigue leyendo (no confirmable)" 1 "$(cod -H "$AU" $CI/$XID/revision/devolucion >/dev/null; grep -c '"persona":"Jose Ruiz","confirmable":false,"revisados":2,"total":2' $T/r)"
probar "usos antes de cerrar: 2 (solo los previos)" 1 "$(cod -H "$AU" $EC/$EQM >/dev/null; grep -c '"usosPrevios":2,"usos":2' $T/r)"
probar "ED15 cerrar → 200 Cerrada con hora y usuario" 1 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/cierre >/dev/null; grep -c '"estado":"CERRADA".*"cerradaEn":"[^"]\+","cerradaPor":"[^"]\+"' $T/r)"
probar "ED15 los usos de la unidad suben 1 (2 → 3)" 1 "$(cod -H "$AU" $EC/$EQM >/dev/null; grep -c '"usosPrevios":2,"usos":3' $T/r)"
probar "cerrar otra vez → 409" 409 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$XID/cierre)"
probar "el CHECK de la base rechaza un elemento con dos renglones" 1 "$(printf "UPDATE CHECKLIST_ITEM SET CIRUGIA_INSUMO_ID = (SELECT FIRST 1 ID FROM CIRUGIA_INSUMO) WHERE TIPO = 'EQUIPO';\nROLLBACK;\n" | sql 2>&1 | grep -c CK_CHECKLIST_ITEM_TIPO)"

echo "Formatos de texto"
probar "nombre de procedimiento con ; → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Holep; DROP TABLE X"}' $P)"
probar "nombre de técnico con llaves → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"{{x}}","puesto":"OTRO"}' $TC)"
probar "nombre de doctor con número → 422" 422 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Dr 007","correo":"z@mail.com"}' $DC)"

reiniciar_limites
DPASS="Doctor-Integracion-2026"
DHASH=$(printf '%s\n' "$DPASS" | (cd backend && PATH="$PATH:/c/Program Files/Go/bin" go run ./cmd/hash))
printf "INSERT INTO USUARIO (ID, USUARIO, CORREO, NOMBRE, HASH_CONTRASENA, ROL_ID, ACTIVO, DEBE_CAMBIAR_CONTRASENA, CREADO_EN, ACTUALIZADO_EN) VALUES (GEN_UUID(), 'doctor-prueba', 'doctor-prueba@salus.local', 'Doctor Prueba', '%s', (SELECT ID FROM ROL WHERE CLAVE = 'DOCTOR'), TRUE, FALSE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);\nCOMMIT;\n" "$DHASH" | sql
cod -H "$J" -d "{\"usuario\":\"doctor-prueba\",\"contrasena\":\"$DPASS\"}" $F/api/v1/auth/login >/dev/null
AD=$(grep -oE '"accessToken":"[^"]+"' $T/r | cut -d'"' -f4)
probar "rol Doctor no ve el catálogo → 403" 403 "$(cod -H "Authorization: Bearer $AD" $P)"
probar "rol Doctor no ve los técnicos → 403" 403 "$(cod -H "Authorization: Bearer $AD" $TC)"
probar "rol Doctor no ve el catálogo de doctores → 403" 403 "$(cod -H "Authorization: Bearer $AD" $DC)"
probar "rol Doctor no ve los hospitales → 403" 403 "$(cod -H "Authorization: Bearer $AD" $HC)"
probar "rol Doctor no ve los insumos → 403" 403 "$(cod -H "Authorization: Bearer $AD" $IC)"
probar "rol Doctor no ve los equipos → 403" 403 "$(cod -H "Authorization: Bearer $AD" $EC)"
probar "C14 rol Doctor no ve las cirugías → 403" 403 "$(cod -H "Authorization: Bearer $AD" $CI)"
probar "C14 rol Doctor no programa cirugías → 403" 403 "$(cod -H "Authorization: Bearer $AD" -H "$J" -d "{}" $CI)"
probar "T8 rol Doctor no ve el tablero de unidades → 403" 403 "$(cod -H "Authorization: Bearer $AD" $DI/unidades)"
probar "rol Doctor no consulta disponibilidad → 403" 403 "$(cod -H "Authorization: Bearer $AD" "$DI/equipos?desde=2026-12-10T08:00&hasta=2026-12-10T16:00")"
probar "ED18 rol Doctor no ve entregas y devoluciones → 403" 403 "$(cod -H "Authorization: Bearer $AD" $ED)"
probar "ED18 rol Doctor no inicia entregas → 403" 403 "$(cod -H "Authorization: Bearer $AD" -H "$J" -d "{}" $CI/$YID/entrega/inicio)"
probar "ED18 rol Doctor no ve revisiones → 403" 403 "$(cod -H "Authorization: Bearer $AD" $CI/$XID/revision/entrega)"
probar "ruta inexistente de la API sigue en 404" 404 "$(cod -H "$AU" $F/api/v1/no-existe)"
probar "refresh con la cookie (recarga de página)" 200 "$(curl -s -b $T/c -c $T/c -o $T/r -w '%{http_code}' -X POST $F/api/v1/auth/refresh)"
probar "logout → 204" 204 "$(curl -s -b $T/c -c $T/c -o /dev/null -w '%{http_code}' -X POST $F/api/v1/auth/logout)"
probar "refresh tras logout → 401" 401 "$(curl -s -b $T/c -o /dev/null -w '%{http_code}' -X POST $F/api/v1/auth/refresh)"

echo "Limpieza"
printf 'DELETE FROM CHECKLIST_ITEM;
DELETE FROM COTIZACION_CONCEPTO;
DELETE FROM CIRUGIA_INSUMO;
DELETE FROM CIRUGIA_EQUIPO;
DELETE FROM CIRUGIA_PERSONAL;
DELETE FROM CIRUGIA;
DELETE FROM CONSECUTIVO;
DELETE FROM EQUIPO_UNIDAD;
DELETE FROM TARIFA_EQUIPO;
DELETE FROM EQUIPO;
DELETE FROM INSUMO;
DELETE FROM CLAVE_CATALOGO;
DELETE FROM CONTACTO_HOSPITAL;\nDELETE FROM DOCTOR_HOSPITAL;\nDELETE FROM HOSPITAL;\nDELETE FROM DOCTOR;\nDELETE FROM TECNICO;\nDELETE FROM PROCEDIMIENTO;\nDELETE FROM AUDITORIA_ACCESO;\nDELETE FROM SESION;\nDELETE FROM USUARIO;\nCOMMIT;\n' | sql
docker compose restart backend >/dev/null 2>&1
rm -rf "$T"
echo
echo "Resultado: $ok correctas, $mal fallidas"
[ "$mal" -eq 0 ]
