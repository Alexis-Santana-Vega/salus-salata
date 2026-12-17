#!/usr/bin/env bash
# Pruebas de integración: todo a través de nginx (puerta única). Cubre el
# paso 0.6, los catálogos de la Fase 1, las cirugías de la Fase 2 y las
# entregas y devoluciones de la Fase 3, el mantenimiento de la Fase 4 y el
# dashboard y la agenda de la Fase 5, los usuarios y el portal Doctor de
# la Fase 6, proveedores, movimientos de insumo y gastos de la Fase 7, y el
# lector de códigos de la Fase 8.
# Uso: bash scripts/prueba-integracion.sh   (con docker compose arriba)
# Lee la contraseña inicial de .env sin imprimirla. Usa su propio Sysadmin y
# al final borra solo los usuarios, sesiones y auditoría que creó: los usuarios
# que ya existían (y sus contraseñas) no se tocan.
set -u
# Estas pruebas borran usuarios y bitácora: NUNCA contra producción.
if [ "${COMPOSE_PROJECT_NAME:-salus-pruebas}" = "salus-prod" ]; then echo "Estas pruebas solo corren en el entorno de pruebas."; exit 1; fi
cd "$(dirname "$0")/.."
F=http://localhost:${FRONTEND_PORT:-8081}
B=http://localhost:${BACKEND_PORT:-8080}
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
# Usuarios que ya existen: se conservan. La prueba usa su propio Sysadmin y al final borra solo lo que creó.
CONSERVAR=$(echo "SELECT 'CHAR_TO_UUID(''' || UUID_TO_CHAR(ID) || ''')' FROM USUARIO WHERE USUARIO <> 'sysadmin-prueba';" | sql | grep "CHAR_TO_UUID" | paste -sd, -)
CONSERVAR=${CONSERVAR:-CHAR_TO_UUID('00000000-0000-0000-0000-000000000000')}
bash scripts/usuarios-prueba.sh sysadmin-prueba >/dev/null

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
probar "login incorrecto → 401" 401 "$(cod -H "$J" -d '{"usuario":"sysadmin-prueba","contrasena":"incorrecta-123"}' $F/api/v1/auth/login)"
probar "login correcto → 200" 200 "$(curl -s -c $T/c -D $T/h -o $T/r -w '%{http_code}' -H "$J" -d "{\"usuario\":\"sysadmin-prueba\",\"contrasena\":\"$PASS\"}" $F/api/v1/auth/login)"
probar "cookie httpOnly + SameSite=Strict + ruta /api/v1/auth" 1 "$(grep -i '^set-cookie: salus_refresh' $T/h | grep -i 'httponly' | grep -i 'samesite=strict' | grep -ci 'path=/api/v1/auth')"
A=$(grep -oE '"accessToken":"[^"]+"' $T/r | cut -d'"' -f4)
probar "cambio de contraseña obligatorio bloquea /usuarios" 403 "$(cod -H "Authorization: Bearer $A" $F/api/v1/usuarios)"
probar "cambio de contraseña → 200" 200 "$(curl -s -c $T/c -o $T/r -w '%{http_code}' -X PUT -H "$J" -H "Authorization: Bearer $A" -d "{\"contrasenaActual\":\"$PASS\",\"contrasenaNueva\":\"$NUEVA\"}" $F/api/v1/auth/contrasena)"
A=$(grep -oE '"accessToken":"[^"]+"' $T/r | cut -d'"' -f4)
probar "Sysadmin entra a /usuarios" 200 "$(cod -H "Authorization: Bearer $A" $F/api/v1/usuarios)"

# Parte de catálogos vacíos: lo que se probó a mano en la vista no interfiere.
printf 'DELETE FROM CHECKLIST_ITEM;
DELETE FROM GASTO;
DELETE FROM MOVIMIENTO_INSUMO;
DELETE FROM COTIZACION_CONCEPTO;
DELETE FROM CIRUGIA_INSUMO;
DELETE FROM CIRUGIA_EQUIPO;
DELETE FROM CIRUGIA_PERSONAL;
DELETE FROM HISTORIAL_CIRUGIA;
DELETE FROM CIRUGIA;
DELETE FROM CONSECUTIVO;
DELETE FROM PLANTILLA_DETALLE;
DELETE FROM KIT;
DELETE FROM MANTENIMIENTO;
DELETE FROM EQUIPO_UNIDAD;
DELETE FROM TARIFA_EQUIPO;
DELETE FROM EQUIPO;
DELETE FROM INSUMO;
DELETE FROM PROVEEDOR;
DELETE FROM CLAVE_CATALOGO;
UPDATE USUARIO SET DOCTOR_ID = NULL, ACTIVO = FALSE WHERE DOCTOR_ID IS NOT NULL;
DELETE FROM HOSPITAL_FOTO;
DELETE FROM CONTACTO_HOSPITAL;\nDELETE FROM DOCTOR_HOSPITAL;\nDELETE FROM HOSPITAL;\nDELETE FROM DOCTOR;\nDELETE FROM TECNICO;\nDELETE FROM PROCEDIMIENTO;\nCOMMIT;
' | sql
echo "DELETE FROM TIPO_MATERIAL WHERE NOMBRE STARTING WITH 'Prueba'; DELETE FROM CATEGORIA_GASTO WHERE NOMBRE STARTING WITH 'Prueba'; COMMIT;" | sql >/dev/null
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
probar "dado de baja se sigue consultando con activo:false; editarlo → 404" "200 1 404" "$(cod -H "$AU" $P/$PID) $(grep -c '"activo":false' $T/r) $(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"X"}' $P/$PID)"
probar "dado de baja sigue en la base (historial)" 1 "$(echo "SELECT COUNT(*) FROM PROCEDIMIENTO WHERE ACTIVO = FALSE;" | sql | tail -2 | head -1 | tr -d ' ')"
probar "RA1 ?estado: activos por omisión, inactivos lo muestra, todos suma; otro valor → 422" "0 1 1 422" "$(cod -H "$AU" "$P?pageSize=100" >/dev/null; grep -c "\"id\":\"$PID\"" $T/r) $(cod -H "$AU" "$P?estado=inactivos&pageSize=100" >/dev/null; grep -c "\"id\":\"$PID\"" $T/r) $(cod -H "$AU" "$P?estado=todos&pageSize=100" >/dev/null; grep -c "\"id\":\"$PID\"" $T/r) $(cod -H "$AU" "$P?estado=x")"
probar "el nombre de uno dado de baja se puede reusar → 201" 201 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"Cirugía General y Laparoscopía"}')" $P)"
probar "RA2 reactivar con su nombre ya en otro activo → 409 en nombre; id inexistente → 404" "409 1 404" "$(cod -X POST -H "$AU" $P/$PID/reactivar) $(grep -c '"field":"nombre"' $T/r) $(cod -X POST -H "$AU" $P/00000000-0000-7000-8000-000000000000/reactivar)"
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
probar "dado de baja → 200 con activo:false" "200 1" "$(cod -H "$AU" $TC/$TID) $(grep -c '"activo":false' $T/r)"
probar "RA3 reactivar → 200 activo:true; otra vez → 409 YA_ACTIVO; baja de nuevo → 204" "200 1 409 1 204" "$(cod -X POST -H "$AU" $TC/$TID/reactivar) $(grep -c '"activo":true' $T/r) $(cod -X POST -H "$AU" $TC/$TID/reactivar) $(grep -c '"code":"YA_ACTIVO"' $T/r) $(cod -X DELETE -H "$AU" $TC/$TID)"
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
probar "MV2 el PUT ignora stockActual (sigue 2)" 1 "$(grep -c '"stockActual":2,' $T/r)"
probar "una entrada de 3 → ya no está bajo mínimo (5 >= 3)" 1 "$(cod -H "$AU" -H "$J" -d '{"cantidad":3}' $IC/$IID/entradas >/dev/null; grep -c '"stockActual":5,"stockMinimo":3,"bajoMinimo":false' $T/r)"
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
probar "T5 las ocupadas traen unidad y folio (CIR-001 y CIR-002)" 1 "$(grep -cE "\"ocupadas\":\[\{\"unidadId\":\"[^\"]+\",\"clave\":\"EQ-[0-9]+-01\",\"folio\":\"CIR-001-$AA\",\"cirugiaId\":\"$C1ID\",\"motivo\":null,\"semaforo\":\"VERDE\"[^}]*\},\{[^}]*\"folio\":\"CIR-002-$AA\"" $T/r)"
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
# La próxima reserva es la de CIR-001 (10 de dic) solo mientras esa fecha no haya pasado; después no hay ninguna.
if [[ "$(date +%F)" < "2026-12-10" ]]; then PR="{\"cirugiaId\":\"$C1ID\",\"folio\":\"CIR-001-$AA\",\"entrega\":\"2026-12-10T12:00:00Z\",\"hospital\":\"Hospital Cirugias Pachuca\"}"; else PR="null"; fi
probar "T3/T6 Torre Disponible (la cancelada no reserva; la próxima es la del 10 de dic mientras no pase)" 1 "$(grep -cE "\"equipoNombre\":\"Torre de Laparoscopia\",\"posicion\":1,\"numUnidades\":1,\"estado\":\"DISPONIBLE\",\"hospital\":null,\"cirugiaActual\":null,\"libreDesde\":null,\"proximaReserva\":$PR" $T/r)"
probar "T4 filtro estado=RESERVADO → 1" 1 "$(cod -H "$AU" "$DI/unidades?estado=RESERVADO" >/dev/null; grep -o '"unidadId"' $T/r | wc -l | tr -d ' ')"
probar "T4 filtro estado=DISPONIBLE → 2" 2 "$(cod -H "$AU" "$DI/unidades?estado=DISPONIBLE" >/dev/null; grep -o '"unidadId"' $T/r | wc -l | tr -d ' ')"
probar "estado fuera de la lista → 422" 422 "$(cod -H "$AU" "$DI/unidades?estado=BORRADO")"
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
probar "programar más piezas que las disponibles (5 − 3 apartadas) → 422 en insumos[0].piezas" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $AYER 10:00 11:00 12:00 13:00 "" "{\"insumoId\":\"$SUT\",\"piezas\":6}" "")" $CI >/dev/null; grep -c '"field":"insumos\[0\].piezas","message":"Solo hay 2 disponibles de Sutura Vicryl (3 apartadas en otras cirug' $T/r)"
# Se programa con stock suficiente y luego otra salida lo baja (caso real de ED5).
echo "UPDATE INSUMO SET STOCK_ACTUAL = 9 WHERE DESCRIPCION = 'Sutura Vicryl'; COMMIT;" | sql >/dev/null
probar "ayer, 6 suturas (con stock 9 y 3 apartadas) → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(cir $AYER 10:00 11:00 12:00 13:00 "" "{\"insumoId\":\"$SUT\",\"piezas\":6}" "")" $CI)"
YID=$(id1); YF=$(grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
echo "UPDATE INSUMO SET STOCK_ACTUAL = 5 WHERE DESCRIPCION = 'Sutura Vicryl'; COMMIT;" | sql >/dev/null
probar "la ficha nueva no trae entrega, devolución ni cotización final" 1 "$(cod -H "$AU" $CI/$XID >/dev/null; grep -c '"registroEntrega":null,"registroDevolucion":null,"cerradaEn":null,"cerradaPor":null,"cotizacionFinal":null' $T/r)"
probar "ED1 lista de hoy: entrega pendiente con 3 elementos" 1 "$(cod -H "$AU" $ED >/dev/null; grep -c "\"tipo\":\"ENTREGA\",\"cirugiaId\":\"$XID\",\"folio\":\"$XF\",\"procedimiento\":\"Colecistectomia\",\"hospital\":\"Hospital Cirugias Pachuca\",\"hora\":\"06:00\",\"fecha\":\"$HOY\",\"estado\":\"PROGRAMADA\",\"situacion\":\"PENDIENTE\",\"atrasada\":false,\"revisados\":0,\"total\":3" $T/r)"
probar "ED1 y su devolución pendiente con 2 (sin personal)" 1 "$(grep -c "\"tipo\":\"DEVOLUCION\",\"cirugiaId\":\"$XID\",[^}]*\"hora\":\"09:00\",[^}]*\"situacion\":\"PENDIENTE\",\"atrasada\":false,\"revisados\":0,\"total\":2" $T/r)"
probar "ED3 la entrega de ayer sin confirmar sale hoy como atrasada" 1 "$(grep -c "\"tipo\":\"ENTREGA\",\"cirugiaId\":\"$YID\",[^}]*\"fecha\":\"$AYER\",\"estado\":\"PROGRAMADA\",\"situacion\":\"PENDIENTE\",\"atrasada\":true" $T/r)"
probar "ED3 la devolución de ayer (programada) no sale hoy" 0 "$(grep -c "\"tipo\":\"DEVOLUCION\",\"cirugiaId\":\"$YID\"" $T/r)"
probar "ED1 ordenada por fecha y hora (la atrasada de ayer antes que la de hoy)" 1 "$([ "$(grep -ob "\"cirugiaId\":\"$YID\"" $T/r | head -1 | cut -d: -f1)" -lt "$(grep -ob "\"cirugiaId\":\"$XID\"" $T/r | head -1 | cut -d: -f1)" ] && echo 1 || echo 0)"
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
probar "ED4 elementos por tipo: unidad, insumo (llevados 3) y técnico" 1 "$(grep -cE '"tipo":"EQUIPO","nombre":"Monitor Signos","clave":"EQ-[0-9]+-01","detalle":"Mindray","llevados":null,"retornados":null,"revisado":false,"revisadoEn":null,"metodo":null\},\{"id":"[^"]+","tipo":"INSUMO","nombre":"Sutura Vicryl","clave":"INS-[0-9]+","detalle":"PIEZA","llevados":3,"retornados":null,"revisado":false,"revisadoEn":null,"metodo":null\},\{"id":"[^"]+","tipo":"PERSONAL","nombre":"Tecnico Uno","clave":null,"detalle":"AYUDANTE"' $T/r)"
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

reiniciar_limites
echo "Mantenimiento y semáforo (MT1–MT12, MT14, AV1–AV4, FE)"
UN=$F/api/v1/unidades
dia() { date -d "+$1 days" +%F; }
MESES=(ene feb mar abr may jun jul ago sep oct nov dic)
# Una unidad de la ficha del modelo $2 (un objeto por línea).
fu() { cod -H "$AU" $EC/$2/ficha >/dev/null; sed 's/},{"id":/}\n{"id":/g' $T/r | grep "\"clave\":\"$1\""; }
uid() { sel "SELECT UUID_TO_CHAR(ID) FROM EQUIPO_UNIDAD WHERE CLAVE = '$1';" | tr 'A-F' 'a-f'; }
usos() { echo "UPDATE EQUIPO_UNIDAD SET USOS_PREVIOS = $2 WHERE CLAVE = '$1'; COMMIT;" | sql >/dev/null; }
probar "modelo con 3 unidades, purga cada 5 y notas → 201" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Bisturi Armonico","marcaModelo":"Ethicon","cicloMax":50,"requierePurga":true,"purgaCada":5,"costoHora":400,"notas":"Revisar cable","unidades":[{"fechaAlta":"2026-01-15","usosPrevios":0},{"fechaAlta":"2026-01-15","usosPrevios":0},{"fechaAlta":"2026-01-15","usosPrevios":0}]}' $EC >/dev/null; grep -c '"notas":"Revisar cable"' $T/r)"
EQB=$(id1); BCL=$(grep -oE '"clave":"EQ-[0-9]+"' $T/r | head -1 | cut -d'"' -f4)
B1=$(uid $BCL-01); B2=$(uid $BCL-02); B3=$(uid $BCL-03)
probar "FE4 notas con < → 422" 422 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Bisturi Armonico","marcaModelo":"Ethicon","cicloMax":50,"requierePurga":true,"purgaCada":5,"costoHora":400,"notas":"<b>x</b>"}' $EC/$EQB)"
usos $BCL-01 41; usos $BCL-02 20; usos $BCL-03 21
probar "FE1 ficha → 200 con el modelo y sus notas" 1 "$(cod -H "$AU" $EC/$EQB/ficha >/dev/null; grep -c "^{\"data\":{\"equipo\":{\"id\":\"$EQB\",\"clave\":\"$BCL\",\"nombre\":\"Bisturi Armonico\",\"marcaModelo\":\"Ethicon\",\"costoHora\":400,\"cicloMax\":50,\"requierePurga\":true,\"purgaCada\":5,\"notas\":\"Revisar cable\",\"numUnidades\":3,\"proveedor\":null},\"resumen\":{\"disponibles\":3,\"enUso\":0,\"mantenimiento\":0,\"fuera\":0}" $T/r)"
probar "MT1 41 usos (ciclo 50) → rojo · 41/50, purga pendiente" 1 "$(fu $BCL-01 $EQB | grep -c '"usosPrevios":41,"usos":41,"ciclo":{"usos":41,"max":50,"semaforo":"ROJO"},"purga":{"cada":5,"desde":41,"pendiente":true},"servicio":{"estado":"ACTIVA","desde":null,"regresoEstimado":null,"motivo":null},"estado":"DISPONIBLE"')"
probar "MT2 20 usos → verde" 1 "$(fu $BCL-02 $EQB | grep -c '"ciclo":{"usos":20,"max":50,"semaforo":"VERDE"}')"
probar "MT2 21 usos → amarillo" 1 "$(fu $BCL-03 $EQB | grep -c '"ciclo":{"usos":21,"max":50,"semaforo":"AMARILLO"}')"
usos $BCL-03 40
probar "MT2 40 usos → amarillo" 1 "$(fu $BCL-03 $EQB | grep -c '"ciclo":{"usos":40,"max":50,"semaforo":"AMARILLO"}')"
usos $BCL-03 21
probar "FE2 sin mantenimientos: último mantenimiento null" 1 "$(fu $BCL-02 $EQB | grep -c '"ultimoMantenimiento":null')"
probar "MT4 fecha futura → 422 en fecha" 1 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"PREVENTIVO\",\"fecha\":\"$(dia 1)\",\"responsable\":\"Taller Medico\"}" $UN/$B1/mantenimientos >/dev/null; grep -c '"field":"fecha","message":"La fecha no puede ser futura"' $T/r)"
probar "MT4 costo negativo → 422 en costo" 1 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\",\"responsable\":\"Taller Medico\",\"costo\":-1}" $UN/$B1/mantenimientos >/dev/null; grep -c '"field":"costo"' $T/r)"
probar "MT4 costo con 3 decimales → 422" 422 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\",\"responsable\":\"Taller Medico\",\"costo\":1.005}" $UN/$B1/mantenimientos)"
probar "MT4 tipo inválido → 422 en tipo" 1 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"LIMPIEZA\",\"fecha\":\"$HOY\",\"responsable\":\"Taller Medico\"}" $UN/$B1/mantenimientos >/dev/null; grep -c '"field":"tipo"' $T/r)"
probar "MT4 fecha antes del alta → 422 en fecha" 1 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"PREVENTIVO\",\"fecha\":\"2025-12-31\",\"responsable\":\"Taller Medico\"}" $UN/$B1/mantenimientos >/dev/null; grep -c '"field":"fecha"' $T/r)"
probar "MT4 sin responsable → 422 en responsable" 1 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\",\"responsable\":\"  \"}" $UN/$B1/mantenimientos >/dev/null; grep -c '"field":"responsable"' $T/r)"
probar "unidad inexistente → 404" 404 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\",\"responsable\":\"Taller Medico\"}" $UN/0193f1c2-0000-7000-8000-000000000000/mantenimientos)"
probar "MT5 20 usos sin purgas → purga pendiente" 1 "$(fu $BCL-02 $EQB | grep -c '"purga":{"cada":5,"desde":20,"pendiente":true}')"
probar "MT5 purgar ahora → 201 con uso n.º 20" 1 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"PURGA\",\"fecha\":\"$HOY\",\"responsable\":\"Taller Medico\",\"costo\":150.5}" $UN/$B2/mantenimientos >/dev/null; grep -c "\"tipo\":\"PURGA\",\"fecha\":\"$HOY\",\"usoNumero\":20,\"responsable\":\"Taller Medico\",\"costo\":150.5,\"notas\":null,\"creadoPor\":\"[^\"]\+\"" $T/r)"
probar "MT5 el contador de purga vuelve a 0 y el ciclo no cambia" 1 "$(fu $BCL-02 $EQB | grep -c '"ciclo":{"usos":20,"max":50,"semaforo":"VERDE"},"purga":{"cada":5,"desde":0,"pendiente":false}')"
probar "FE2 último mantenimiento: la purga" 1 "$(fu $BCL-02 $EQB | grep -c "\"ultimoMantenimiento\":{\"tipo\":\"PURGA\",\"fecha\":\"$HOY\",\"usoNumero\":20}")"

reiniciar_limites
D1=$(dia 3); R5=$(dia 5); R6=$(dia 6)
BIS="{\"equipoId\":\"$EQB\",\"cantidad\":1}"
probar "AV1 rojo (-01), verde (-02) y amarillo con purga (-03): la vista previa asigna la verde sin avisos" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $D1 09:00 10:00 11:00 12:00 "$BIS" "" "")" $CI/previsualizacion >/dev/null; grep -c "\"unidades\":\[{\"unidadId\":\"$B2\",\"clave\":\"$BCL-02\",\"semaforo\":\"VERDE\",\"cicloUsos\":20,\"cicloMax\":50,\"purgaPendiente\":false}\],\"sinUnidad\":0,\"choques\":\[\],\"avisos\":\[\]" $T/r)"
probar "AV1 al programar se asigna la verde" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $D1 09:00 10:00 11:00 12:00 "$BIS" "" "")" $CI >/dev/null; grep -c "\"unidadClave\":\"$BCL-02\"" $T/r)"
CB1=$(id1); CB1F=$(grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
probar "AV2 quedan la roja y la de purga: asigna la roja (por clave) con aviso de ciclo y purga" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $D1 09:00 10:00 11:00 12:00 "$BIS" "" "")" $CI/previsualizacion >/dev/null; grep -c "\"clave\":\"$BCL-01\",\"semaforo\":\"ROJO\",\"cicloUsos\":41,\"cicloMax\":50,\"purgaPendiente\":true}\],\"sinUnidad\":0,\"choques\":\[\],\"avisos\":\[\"$BCL-01: ciclo en rojo · 41/50\",\"$BCL-01: purga pendiente\"\]" $T/r)"
probar "programar con la roja → 201 (el aviso no bloquea)" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $D1 09:00 10:00 11:00 12:00 "$BIS" "" "")" $CI >/dev/null; grep -c "\"unidadClave\":\"$BCL-01\"" $T/r)"
CB2=$(id1)
probar "AV3 única libre con purga pendiente → aviso \"purga pendiente\"" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $D1 09:00 10:00 11:00 12:00 "$BIS" "" "")" $CI/previsualizacion >/dev/null; grep -c "\"clave\":\"$BCL-03\",\"semaforo\":\"AMARILLO\",\"cicloUsos\":21,\"cicloMax\":50,\"purgaPendiente\":true}\],\"sinUnidad\":0,\"choques\":\[\],\"avisos\":\[\"$BCL-03: purga pendiente\"\]" $T/r)"
probar "disponibilidad: las libres traen su semáforo" 1 "$(cod -H "$AU" "$DI/equipos?desde=${D1}T09:00&hasta=${D1}T12:00" >/dev/null; grep -c "\"unidadesLibres\":\[{\"unidadId\":\"$B3\",\"clave\":\"$BCL-03\",\"semaforo\":\"AMARILLO\",\"cicloUsos\":21,\"cicloMax\":50,\"purgaPendiente\":true}\]" $T/r)"
probar "MT9/regreso: regresar a servicio una unidad activa → 409" 409 "$(cod -H "$AU" -H "$J" -d '{}' $UN/$B2/regreso-a-servicio)"
probar "MT6 regreso antes de hoy → 422 en regresoEstimado" 1 "$(cod -H "$AU" -H "$J" -d "{\"regresoEstimado\":\"$AYER\"}" $UN/$B2/envio-mantenimiento >/dev/null; grep -c '"field":"regresoEstimado"' $T/r)"
probar "MT7 enviar a mantenimiento la -02 (reservada en $CB1F, la -03 libre) → 200 y se reasigna" 1 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo "{\"regresoEstimado\":\"$R5\",\"motivo\":\"Calibracion\"}")" $UN/$B2/envio-mantenimiento >/dev/null; grep -c "\"servicio\":{\"estado\":\"MANTENIMIENTO\",\"desde\":\"[^\"]\+\",\"regresoEstimado\":\"$R5\",\"motivo\":\"Calibracion\"},\"estado\":\"MANTENIMIENTO\".*\"reasignadas\":\[\"$CB1F\"\]" $T/r)"
probar "MT7 la cirugía pasó a la -03" 1 "$(cod -H "$AU" $CI/$CB1 >/dev/null; grep -c "\"unidadClave\":\"$BCL-03\"" $T/r)"
probar "enviar otra vez a mantenimiento → 409" 409 "$(cod -H "$AU" -H "$J" -d "{\"regresoEstimado\":\"$R5\"}" $UN/$B2/envio-mantenimiento)"
probar "MT8 enviar la -03 sin otra libre → 409 CHOQUE con el folio" 1 "$(cod -H "$AU" -H "$J" -d "{\"regresoEstimado\":\"$R5\"}" $UN/$B3/envio-mantenimiento >/dev/null; grep -c "\"code\":\"CHOQUE\".*\"details\":\[{\"field\":\"$CB1F\",\"message\":\"$CB1F: no hay otra unidad libre de Bisturi Armonico en su horario\"}\]" $T/r)"
probar "MT8 nada cambió: la -03 sigue activa y con la cirugía" "1 1" "$(fu $BCL-03 $EQB | grep -c '"servicio":{"estado":"ACTIVA"') $(cod -H "$AU" $CI/$CB1 >/dev/null; grep -c "\"unidadClave\":\"$BCL-03\"" $T/r)"
M5=$(date -d "+5 days" +%-m); DIA5=$(date -d "+5 days" +%-d)
probar "MT6/AV4 disponibilidad antes del regreso: la -02 \"En mantenimiento hasta $DIA5 ${MESES[$((M5-1))]}\" sin folio" 1 "$(cod -H "$AU" "$DI/equipos?desde=${R5}T20:00&hasta=${R5}T22:00" >/dev/null; grep -c "{\"unidadId\":\"$B2\",\"clave\":\"$BCL-02\",\"folio\":null,\"cirugiaId\":null,\"motivo\":\"En mantenimiento hasta $DIA5 ${MESES[$((M5-1))]}\",\"semaforo\":\"VERDE\"" $T/r)"
probar "MT6 al día siguiente del regreso la -02 ya está libre" 1 "$(cod -H "$AU" "$DI/equipos?desde=${R6}T09:00&hasta=${R6}T10:00" >/dev/null; grep -c "\"unidadesLibres\":\[[^]]*\"unidadId\":\"$B2\"" $T/r)"
probar "MT6/AV4 la vista previa antes del regreso no la asigna (solo la -03)" "0 1" "$(cod -H "$AU" -H "$J" -d "$(cir $R5 09:00 10:00 11:00 12:00 "{\"equipoId\":\"$EQB\",\"cantidad\":2}" "" "")" $CI/previsualizacion >/dev/null; grep -c "\"clave\":\"$BCL-02\"" $T/r) $(grep -c '"sinUnidad":0' $T/r)"
probar "MT12 tablero: la -02 en Mantenimiento, libre al terminar su regreso" 1 "$(cod -H "$AU" "$DI/unidades?estado=MANTENIMIENTO" >/dev/null; grep -c "\"clave\":\"$BCL-02\",[^}]*\"estado\":\"MANTENIMIENTO\",\"hospital\":null,\"cirugiaActual\":null,\"libreDesde\":\"${R6}T06:00:00Z\"" $T/r)"
probar "FE1 resumen: 2 disponibles y 1 en mantenimiento" 1 "$(cod -H "$AU" $EC/$EQB/ficha >/dev/null; grep -c '"resumen":{"disponibles":2,"enUso":0,"mantenimiento":1,"fuera":0}' $T/r)"

reiniciar_limites
probar "MT10 preventivo de la -02 en mantenimiento → 201 con uso n.º 20" 1 "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo "{\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\",\"responsable\":\"Taller Médico\",\"costo\":1200,\"notas\":\"Cambio de cable\"}")" $UN/$B2/mantenimientos >/dev/null; grep -c "\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\",\"usoNumero\":20,\"responsable\":\"Taller M[^\"]*dico\",\"costo\":1200,\"notas\":\"Cambio de cable\"" $T/r)"
probar "MT10 vuelve a activa (sin regreso ni motivo) y a Disponible" 1 "$(fu $BCL-02 $EQB | grep -c '"servicio":{"estado":"ACTIVA","desde":null,"regresoEstimado":null,"motivo":null},"estado":"DISPONIBLE"')"
probar "MT14 historial: el más reciente primero (preventivo y luego purga)" 1 "$(cod -H "$AU" $UN/$B2/mantenimientos >/dev/null; grep -c "^{\"data\":\[{\"id\":\"[^\"]\+\",\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\",\"usoNumero\":20,\"responsable\":\"Taller M[^\"]*dico\",\"costo\":1200,[^}]*},{\"id\":\"[^\"]\+\",\"tipo\":\"PURGA\",\"fecha\":\"$HOY\",\"usoNumero\":20,\"responsable\":\"Taller Medico\",\"costo\":150.5" $T/r)"
probar "MT3 correctivo de la -01 (41 usos) → uso n.º 41" 1 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"CORRECTIVO\",\"fecha\":\"$AYER\",\"responsable\":\"Taller Medico\"}" $UN/$B1/mantenimientos >/dev/null; grep -c '"tipo":"CORRECTIVO","fecha":"'$AYER'","usoNumero":41' $T/r)"
probar "MT3 el ciclo vuelve a 0 y el semáforo a verde (los usos totales siguen en 41)" 1 "$(fu $BCL-01 $EQB | grep -c '"usosPrevios":41,"usos":41,"ciclo":{"usos":0,"max":50,"semaforo":"VERDE"}')"
probar "FE3 historial de uso de la -03: la cirugía con folio, fecha, hospital, doctor y horas" 1 "$(cod -H "$AU" $UN/$B3/usos >/dev/null; grep -c "^{\"data\":\[{\"cirugiaId\":\"$CB1\",\"folio\":\"$CB1F\",\"estado\":\"PROGRAMADA\",\"fecha\":\"$D1\",\"entrega\":\"09:00\",\"devolucion\":\"12:00\",\"hospital\":\"Hospital Cirugias Pachuca\",\"doctor\":\"Dr. Cirujano\",\"horas\":3}\]}" $T/r)"
probar "FE3 la -02 ya no tiene usos (su reserva pasó a la -03)" 1 "$(cod -H "$AU" $UN/$B2/usos >/dev/null; grep -c '^{"data":\[\]}' $T/r)"
probar "FE2 próxima reserva de la -03" 1 "$(fu $BCL-03 $EQB | grep -c "\"proximaReserva\":{\"cirugiaId\":\"$CB1\",\"folio\":\"$CB1F\"")"

reiniciar_limites
echo "Fuera de servicio y unidad en uso (MT9, MT11)"
cod -H "$AU" -H "$J" -d '{"nombre":"Aspirador Quirurgico","marcaModelo":"Medela","cicloMax":50,"costoHora":200,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":0}]}' $EC >/dev/null; EQA=$(id1)
ACL=$(grep -oE '"clave":"EQ-[0-9]+"' $T/r | head -1 | cut -d'"' -f4); A1=$(uid $ACL-01)
ASP="{\"equipoId\":\"$EQA\",\"cantidad\":1}"
cod -H "$AU" -H "$J" -d "$(cir $(dia 8) 09:00 10:00 11:00 12:00 "$ASP" "" "")" $CI >/dev/null; CA1=$(id1); CA1F=$(grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
probar "fuera de servicio sin motivo → 422 en motivo" 1 "$(cod -H "$AU" -H "$J" -d '{}' $UN/$A1/fuera-de-servicio >/dev/null; grep -c '"field":"motivo"' $T/r)"
probar "MT11 fuera de servicio con una reserva y sin otra unidad → 409 CHOQUE" 1 "$(cod -H "$AU" -H "$J" -d '{"motivo":"Motor danado"}' $UN/$A1/fuera-de-servicio >/dev/null; grep -c "\"code\":\"CHOQUE\".*\"field\":\"$CA1F\"" $T/r)"
probar "cancelar esa reserva → 200" 200 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$CA1/cancelacion)"
probar "purga en un equipo que no la requiere → 422 en tipo" 1 "$(cod -H "$AU" -H "$J" -d "{\"tipo\":\"PURGA\",\"fecha\":\"$HOY\",\"responsable\":\"Taller Medico\"}" $UN/$A1/mantenimientos >/dev/null; grep -c '"field":"tipo","message":"Este equipo no requiere purga"' $T/r)"
probar "MT11 fuera de servicio → 200 sin reasignadas" 1 "$(cod -H "$AU" -H "$J" -d '{"motivo":"Motor danado"}' $UN/$A1/fuera-de-servicio >/dev/null; grep -c '"servicio":{"estado":"FUERA","desde":"[^"]\+","regresoEstimado":null,"motivo":"Motor danado"},"estado":"FUERA".*"reasignadas":\[\]' $T/r)"
probar "MT11 mientras está fuera no se asigna (sin unidad, dice por qué)" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $(dia 30) 09:00 10:00 11:00 12:00 "$ASP" "" "")" $CI/previsualizacion >/dev/null; grep -c '"sinUnidad":1.*"message":"Aspirador Quirurgico: sin unidad libre (en mantenimiento o fuera de servicio)"' $T/r)"
probar "MT11 programar con ella → 409" 409 "$(cod -H "$AU" -H "$J" -d "$(cir $(dia 30) 09:00 10:00 11:00 12:00 "$ASP" "" "")" $CI)"
probar "disponibilidad: \"Fuera de servicio\" sin folio" 1 "$(cod -H "$AU" "$DI/equipos?desde=$(dia 30)T09:00&hasta=$(dia 30)T12:00" >/dev/null; grep -c "{\"unidadId\":\"$A1\",\"clave\":\"$ACL-01\",\"folio\":null,\"cirugiaId\":null,\"motivo\":\"Fuera de servicio\"" $T/r)"
probar "MT12 tablero: Fuera de servicio, sin libre a partir de" 1 "$(cod -H "$AU" "$DI/unidades?estado=FUERA" >/dev/null; grep -c "\"clave\":\"$ACL-01\",[^}]*\"estado\":\"FUERA\",\"hospital\":null,\"cirugiaActual\":null,\"libreDesde\":null" $T/r)"
probar "enviar a mantenimiento una unidad fuera → 409" 409 "$(cod -H "$AU" -H "$J" -d "{\"regresoEstimado\":\"$R5\"}" $UN/$A1/envio-mantenimiento)"
probar "MT11 regresar a servicio → 200 activa" 1 "$(cod -H "$AU" -H "$J" -d '{}' $UN/$A1/regreso-a-servicio >/dev/null; grep -c '"servicio":{"estado":"ACTIVA","desde":null,"regresoEstimado":null,"motivo":null},"estado":"DISPONIBLE"' $T/r)"
probar "MT11 al regresar sí se asigna" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $(dia 30) 09:00 10:00 11:00 12:00 "$ASP" "" "")" $CI >/dev/null; grep -c "\"unidadClave\":\"$ACL-01\"" $T/r)"
CA2=$(id1)
probar "iniciar la entrega de esa cirugía → 200" 200 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$CA2/entrega/inicio)"
probar "MT9 enviar a mantenimiento una unidad en entrega → 409" 1 "$(cod -H "$AU" -H "$J" -d "{\"regresoEstimado\":\"$R5\"}" $UN/$A1/envio-mantenimiento >/dev/null; grep -c '"code":"CONFLICT","message":"La unidad est[^"]* en la cirug' $T/r)"
echo "UPDATE CIRUGIA SET ESTADO = 'EN_HOSPITAL' WHERE ID = CHAR_TO_UUID('$CA2'); COMMIT;" | sql >/dev/null
probar "MT9 enviar a mantenimiento una unidad en hospital → 409" 409 "$(cod -H "$AU" -H "$J" -d "{\"regresoEstimado\":\"$R5\"}" $UN/$A1/envio-mantenimiento)"
probar "MT9 fuera de servicio una unidad en hospital → 409" 409 "$(cod -H "$AU" -H "$J" -d '{"motivo":"Motor danado"}' $UN/$A1/fuera-de-servicio)"
probar "FE1 resumen con la unidad en hospital: 1 en uso" 1 "$(cod -H "$AU" $EC/$EQA/ficha >/dev/null; grep -c '"resumen":{"disponibles":0,"enUso":1,"mantenimiento":0,"fuera":0}' $T/r)"

reiniciar_limites
echo "Apartado de stock de insumos"
cod -H "$AU" -H "$J" -d '{"descripcion":"Guante esteril","unidad":"PIEZA","precio":10,"stockActual":10,"stockMinimo":0}' $IC >/dev/null; GUA=$(id1)
GU() { echo "{\"insumoId\":\"$GUA\",\"piezas\":$1}"; }
ap() { cod -H "$AU" $IC/$GUA >/dev/null; echo "$(grep -oE '"apartado":[0-9]+,"disponible":-?[0-9]+' $T/r)"; }
probar "insumo nuevo: apartado 0, disponible 10" '"apartado":0,"disponible":10' "$(ap)"
probar "programar 6 guantes → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(cir $(dia 20) 09:00 10:00 11:00 12:00 "" "$(GU 6)" "")" $CI)"
G1=$(id1)
probar "apartado 6, disponible 4 (detalle y listado)" "\"apartado\":6,\"disponible\":4 1" "$(ap) $(cod -H "$AU" "$IC?q=Guante" >/dev/null; grep -c '"apartado":6,"disponible":4' $T/r)"
probar "otra cirugía con 5 → 422 con lo disponible y lo apartado" 1 "$(cod -H "$AU" -H "$J" -d "$(cir $(dia 21) 09:00 10:00 11:00 12:00 "" "$(GU 5)" "")" $CI >/dev/null; grep -c '"field":"insumos\[0\].piezas","message":"Solo hay 4 disponibles de Guante esteril (6 apartadas en otras cirug' $T/r)"
probar "otra cirugía con 4 → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(cir $(dia 21) 09:00 10:00 11:00 12:00 "" "$(GU 4)" "")" $CI)"
G2=$(id1)
probar "reprogramar la primera con sus 6 → 200 (se excluye a sí misma)" 200 "$(cod -X PUT -H "$AU" -H "$J" -d "$(cir $(dia 20) 09:00 10:00 11:00 12:00 "" "$(GU 6)" "")" $CI/$G1)"
probar "reprogramar la primera con 7 → 422" 422 "$(cod -X PUT -H "$AU" -H "$J" -d "$(cir $(dia 20) 09:00 10:00 11:00 12:00 "" "$(GU 7)" "")" $CI/$G1)"
probar "ajuste de −1 (10 apartadas de 10) → 409 STOCK_INSUFICIENTE en cantidad" 1 "$(cod -H "$AU" -H "$J" -d '{"cantidad":-1,"motivo":"Merma"}' $IC/$GUA/ajustes >/dev/null; grep -c '"code":"STOCK_INSUFICIENTE","message":"No alcanza el stock de Guante esteril: hay 10 y 10 est[^"]*n apartadas en cirug[^"]*as programadas; se quieren restar 1","details":\[{"field":"cantidad"' $T/r)"
probar "cancelar la segunda libera su apartado" "200 \"apartado\":6,\"disponible\":4" "$(cod -H "$AU" -H "$J" -d '{}' $CI/$G2/cancelacion) $(ap)"
probar "iniciar la entrega baja el stock y libera el apartado (disponible igual)" "200 \"apartado\":0,\"disponible\":4" "$(cod -H "$AU" -H "$J" -d '{}' $CI/$G1/entrega/inicio) $(ap)"
probar "con nada apartado el stock se puede bajar con un ajuste → 201" "201 1" "$(cod -H "$AU" -H "$J" -d '{"cantidad":-1,"motivo":"Merma"}' $IC/$GUA/ajustes) $(grep -c '"stockActual":3,' $T/r)"

reiniciar_limites
echo "Dashboard y agenda (DB1–DB6, AG1–AG9)"
DB=$F/api/v1/dashboard; AG=$F/api/v1/agenda
LUN=$(date -d "-$(( $(date +%u) - 1 )) days" +%F); DOM=$(date -d "$LUN +6 days" +%F)
# num 'regex que termina en número': el número del primer acierto en $T/r.
num() { grep -oE "$1" $T/r | head -1 | grep -oE '[0-9]+$'; }
dash() { cod -H "$AU" $DB >/dev/null; }
dia_total() { num "\{\"fecha\":\"$1\",\"total\":[0-9]+"; }
cuantas() { grep -o '"folio":' $T/r | wc -l | tr -d ' '; }
probar "DB1 dashboard → 200 con la semana de lunes a domingo" 1 "$(cod -H "$AU" $DB >/dev/null; grep -c "^{\"data\":{\"semana\":{\"desde\":\"$LUN\",\"hasta\":\"$DOM\"},\"equipos\":{\"total\":" $T/r)"
probar "DB3 trae los 7 días" 7 "$(grep -oE '"porDia":.*,"hospitales"' $T/r | grep -oE '\{"fecha":"[0-9-]+","total"' | wc -l | tr -d ' ')"
B_TOT=$(num '"cirugiasSemana":\{"total":[0-9]+'); B_LUN=$(dia_total $LUN); B_DOM=$(dia_total $DOM)
B_ALE=$(num '"ciclo":\{"alerta":[0-9]+'); B_INS=$(num '"insumos":\{"total":[0-9]+'); B_BAJO=$(num '"bajoMinimo":[0-9]+')

# Datos propios: hospital, doctor, modelo (ciclo 10, purga cada 5, 10 usos) e insumo bajo mínimo.
cod -H "$AU" -H "$J" -d "${CUERPO_H/Angeles/Semana}" $HC >/dev/null; HS=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Dr. Semana","correo":"semana@mail.com"}' $DC >/dev/null; DS=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Monitor Semana","marcaModelo":"Mindray","cicloMax":10,"requierePurga":true,"purgaCada":5,"costoHora":100,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":10}]}' $EC >/dev/null; EQS=$(id1)
SCL=$(grep -oE '"clave":"EQ-[0-9]+"' $T/r | head -1 | cut -d'"' -f4); SU=$(uid $SCL-01)
cod -H "$AU" -H "$J" -d '{"descripcion":"Sutura Semana","unidad":"PIEZA","precio":50,"stockActual":1,"stockMinimo":5}' $IC >/dev/null; SID=$(id1)
# cs hospital doctor fecha equipos personal
cs() { echo "{\"procedimientoId\":\"$CPID\",\"hospitalId\":\"$1\",\"doctorId\":\"$2\",\"fecha\":\"$3\",\"entrega\":\"06:00\",\"inicio\":\"06:30\",\"fin\":\"07:30\",\"devolucion\":\"08:00\",\"equipos\":[$4],\"insumos\":[],\"personal\":[$5]}"; }
cod -H "$AU" -H "$J" -d "$(cs $HS $DS $LUN "{\"equipoId\":\"$EQS\",\"cantidad\":1}" "\"$T2\"")" $CI >/dev/null; S1=$(id1); S1F=$(grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
cod -H "$AU" -H "$J" -d "$(cs $HS $CDID $DOM "" "")" $CI >/dev/null; S2=$(id1); S2F=$(grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
cod -H "$AU" -H "$J" -d "$(cs $CHID $DS $LUN "" "")" $CI >/dev/null; S3=$(id1); S3F=$(grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
probar "se programaron las 3 cirugías de la semana" 1 "$([ -n "$S1F" ] && [ -n "$S2F" ] && [ -n "$S3F" ] && echo 1)"

dash
probar "DB3 con 3 nuevas: total +3, lunes +2, domingo +1" "$((B_TOT+3)) $((B_LUN+2)) $((B_DOM+1))" "$(num '"cirugiasSemana":\{"total":[0-9]+') $(dia_total $LUN) $(dia_total $DOM)"
probar "DB3 el día trae sus folios" 1 "$(grep -oE "\{\"fecha\":\"$LUN\",\"total\":[0-9]+,\"folios\":\[[^]]*\]" $T/r | grep "\"$S1F\"" | grep -c "\"$S3F\"")"
probar "DB3 los hospitales de la semana incluyen el nuevo (sin repetir)" 1 "$(grep -oE '"hospitales":\[[^]]*\]' $T/r | grep -o '"Hospital Semana Pachuca"' | wc -l | tr -d ' ')"
probar "cancelar una → 200" 200 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$S3/cancelacion)"
dash
probar "DB3 la cancelada no cuenta: total +2, lunes +1, sin su folio" "$((B_TOT+2)) $((B_LUN+1)) 0" "$(num '"cirugiasSemana":\{"total":[0-9]+') $(dia_total $LUN) $(grep -oE '"porDia":.*,"hospitales"' $T/r | grep -c "\"$S3F\"")"

ESTADOS="DISPONIBLE RESERVADO EN_TRANSITO EN_HOSPITAL MANTENIMIENTO FUERA"
D_EST=""; for e in $ESTADOS; do D_EST="$D_EST $(num "\"$e\":[0-9]+")"; done; D_TOT=$(num '"equipos":\{"total":[0-9]+')
T_EST=""; for e in $ESTADOS; do T_EST="$T_EST $(cod -H "$AU" "$DI/unidades?estado=$e" >/dev/null; grep -o '"unidadId":' $T/r | wc -l | tr -d ' ')"; done
T_TOT=$(cod -H "$AU" $DI/unidades >/dev/null; grep -o '"unidadId":' $T/r | wc -l | tr -d ' ')
probar "DB2 equipos por estado cuadra con el tablero ($D_EST)" "$T_TOT$T_EST" "$D_TOT$D_EST"
dash
probar "DB4 la unidad 10/10 suma a la alerta y va primero, con su purga" 1 "$([ "$(num '"ciclo":\{"alerta":[0-9]+')" = "$((B_ALE+1))" ] && grep -c "\"ciclo\":{\"alerta\":[0-9]*,\"unidades\":\[{\"unidadId\":\"$SU\",\"clave\":\"$SCL-01\",\"equipoId\":\"$EQS\",\"equipo\":\"Monitor Semana\",\"cicloUsos\":10,\"cicloMax\":10,\"semaforo\":\"ROJO\",\"purga\":{\"desde\":10,\"cada\":5,\"pendiente\":true}}" $T/r)"
probar "DB4 lista a lo más 5 unidades" 1 "$(N=$(grep -oE '"ciclo":\{.*\]\},"purgasPendientes"' $T/r | grep -o '"unidadId":' | wc -l); [ "$N" -ge 1 ] && [ "$N" -le 5 ] && echo 1)"
probar "DB5 la purga pendiente sale en alertas" 1 "$(grep -oE '"purgasPendientes":\[[^]]*\]' $T/r | grep -c "{\"unidadId\":\"$SU\",\"clave\":\"$SCL-01\",\"equipoId\":\"$EQS\",\"equipo\":\"Monitor Semana\",\"desde\":10,\"cada\":5}")"
probar "DB6 insumos: total +1, bajo mínimo +1" "$((B_INS+1)) $((B_BAJO+1))" "$(num '"insumos":\{"total":[0-9]+') $(num '"bajoMinimo":[0-9]+')"
probar "DB6 el bajo mínimo sale primero en la lista con su stock" 1 "$(grep -c "\"lista\":\[{\"insumoId\":\"$SID\",\"clave\":\"[^\"]*\",\"descripcion\":\"Sutura Semana\",\"stockActual\":1,\"stockMinimo\":5,\"disponible\":1}" $T/r)"
probar "DB6 la lista tiene a lo más 8" 1 "$(N=$(grep -oE '"lista":\[[^]]*\]' $T/r | grep -o '"insumoId":' | wc -l); [ "$N" -le 8 ] && echo 1)"
PROX=$(grep -oE '"proximas":\[.*\]' $T/r)
probar "próximas: a lo más 5, solo Programadas o En entrega" "1 0" "$([ "$(echo "$PROX" | grep -o '"folio":' | wc -l)" -le 5 ] && echo 1) $(echo "$PROX" | grep -oE '"estado":"[A-Z_]+"' | grep -vcE 'PROGRAMADA|EN_ENTREGA')"
probar "próximas: por entrega, desde hoy" 1 "$(L=$(echo "$PROX" | grep -oE '"fecha":"[0-9-]+","entrega":"[0-9:]+"' | sed -E 's/"fecha":"([^"]+)","entrega":"([^"]+)"/\1 \2/'); echo "$L" | sort -c 2>/dev/null && [ -z "$L" -o "$(echo "$L" | head -1 | cut -c1-10)" \> "$AYER" ] && echo 1)"

reiniciar_limites
AGS="$AG?desde=$LUN&hasta=$DOM"
probar "AG1 agenda de la semana → 200" 200 "$(cod -H "$AU" "$AGS")"
probar "AG1 orden por fecha y entrega" 1 "$(grep -oE '"fecha":"[0-9-]+","entrega":"[0-9:]+"' $T/r | sort -c 2>/dev/null && echo 1)"
probar "AG1/AG9 trae las 2 del hospital nuevo y no la cancelada" "1 1 0" "$(grep -c "\"$S1F\"" $T/r) $(grep -c "\"$S2F\"" $T/r) $(grep -c "\"$S3F\"" $T/r)"
probar "AG1 cuenta igual que el dashboard" "$((B_TOT+2))" "$(cuantas)"
probar "AG5 filtro por hospital: solo esas 2, con horario, equipos y personal" "2 1 1" "$(cod -H "$AU" "$AGS&hospitalId=$HS" >/dev/null; cuantas) $(grep -c "^{\"data\":\[{\"id\":\"$S1\",\"folio\":\"$S1F\",\"estado\":\"PROGRAMADA\",\"procedimiento\":\"Colecistectomia\",\"doctor\":\"Dr. Semana\",\"hospital\":\"Hospital Semana Pachuca\",\"fecha\":\"$LUN\",\"entrega\":\"06:00\",\"inicio\":\"06:30\",\"fin\":\"07:30\",\"devolucion\":\"08:00\",\"equipos\":\[{\"clave\":\"$SCL\",\"nombre\":\"Monitor Semana\"}\],\"personal\":\[\"Tecnico Dos\"\]}" $T/r) $(grep -c "{\"id\":\"$S2\",\"folio\":\"$S2F\",[^}]*\"fecha\":\"$DOM\",[^}]*\"equipos\":\[\],\"personal\":\[\]}" $T/r)"
probar "AG6 filtro por doctor: solo la suya (la cancelada no)" "1 1" "$(cod -H "$AU" "$AGS&doctorId=$DS" >/dev/null; cuantas) $(grep -c "\"$S1F\"" $T/r)"
probar "AG7 filtro por equipo: solo la que lleva ese modelo" "1 1" "$(cod -H "$AU" "$AGS&equipoId=$EQS" >/dev/null; cuantas) $(grep -c "\"$S1F\"" $T/r)"
probar "AG3 un solo día (domingo) del hospital: solo esa" "1 1" "$(cod -H "$AU" "$AG?desde=$DOM&hasta=$DOM&hospitalId=$HS" >/dev/null; cuantas) $(grep -c "\"$S2F\"" $T/r)"
probar "AG4 rango de 42 días → 200" 200 "$(cod -H "$AU" "$AG?desde=2026-11-01&hasta=2026-12-12")"
probar "rango de 43 días → 422 en hasta" 1 "$(cod -H "$AU" "$AG?desde=2026-11-01&hasta=2026-12-13" >/dev/null; grep -c '"field":"hasta","message":"El rango es de m[^"]*ximo 42 d[^"]*as"' $T/r)"
probar "desde después de hasta → 422 en hasta" 1 "$(cod -H "$AU" "$AG?desde=2026-12-10&hasta=2026-12-01" >/dev/null; grep -c '"field":"hasta"' $T/r)"
probar "sin fechas → 422 en desde y hasta" 2 "$(cod -H "$AU" "$AG" >/dev/null; grep -oE '"field":"(desde|hasta)"' $T/r | wc -l | tr -d ' ')"
probar "fecha mal escrita → 422 en desde" 1 "$(cod -H "$AU" "$AG?desde=2026-13-01&hasta=2026-12-01" >/dev/null; grep -c '"field":"desde"' $T/r)"
probar "ids mal formados → 422 en hospitalId, doctorId y equipoId" 3 "$(cod -H "$AU" "$AGS&hospitalId=x&doctorId=1&equipoId=abc" >/dev/null; grep -oE '"field":"(hospitalId|doctorId|equipoId)"' $T/r | wc -l | tr -d ' ')"
probar "agenda sin sesión → 401" 401 "$(cod "$AGS")"

reiniciar_limites
echo "Usuarios y correo del técnico (US1–US14)"
US=$F/api/v1/usuarios
act() { grep -oE '"token":"[0-9a-f]{64}"' $T/r | cut -d'"' -f4; }
# Enlace de activación (docs/09 §25): consultar token / activar usuario token contraseña.
AC=$F/api/v1/auth/activacion
consultar() { curl -s -o $T/r -w '%{http_code}' -H "$J" -d "{\"token\":\"$1\"}" $AC/consulta; }
activar() { curl -s -c "$T/c_$1" -o $T/r -w '%{http_code}' -H "$J" -d "{\"token\":\"$2\",\"contrasena\":\"$3\"}" $AC; }
tok() { grep -oE '"accessToken":"[^"]+"' $T/r | cut -d'"' -f4; }
# entrar usuario contraseña: guarda la cookie del usuario en $T/c_<usuario>.
entrar() { curl -s -c "$T/c_$1" -o $T/r -w '%{http_code}' -H "$J" -d "{\"usuario\":\"$1\",\"contrasena\":\"$2\"}" $F/api/v1/auth/login; }
# cambiar usuario token actual nueva
cambiar() { curl -s -b "$T/c_$1" -c "$T/c_$1" -o $T/r -w '%{http_code}' -X PUT -H "$J" -H "Authorization: Bearer $2" -d "{\"contrasenaActual\":\"$3\",\"contrasenaNueva\":\"$4\"}" $F/api/v1/auth/contrasena; }
renovar() { curl -s -b "$T/c_$1" -c "$T/c_$1" -o $T/r -w '%{http_code}' -X POST $F/api/v1/auth/refresh; }
cod -H "$AU" $F/api/v1/auth/me >/dev/null; YO=$(id1)
probar "US13 técnico con correo → 201 y en minúsculas" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Tecnico Correo","puesto":"LOGISTICA","correo":"Tec.Correo@Mail.com"}' $TC >/dev/null; grep -c '"correo":"tec.correo@mail.com"' $T/r)"
TCO=$(id1)
probar "US13 correo repetido entre activos → 409 en correo" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Otro Tecnico","puesto":"OTRO","correo":"TEC.correo@mail.com"}' $TC >/dev/null; grep -c '"field":"correo"' $T/r)"
probar "US13 correo con formato inválido → 422 en correo" 1 "$(cod -H "$AU" -H "$J" -d '{"nombre":"Otro Tecnico","puesto":"OTRO","correo":"no-es-correo"}' $TC >/dev/null; grep -c '"field":"correo"' $T/r)"
probar "US13 sin correo (opcional) → 201 con correo vacío" "201 1" "$(cod -H "$AU" -H "$J" -d '{"nombre":"Sin Correo","puesto":"OTRO"}' $TC) $(grep -c '"correo":""' $T/r)"
probar "US13 dado de baja, su correo se puede reusar" "204 201" "$(cod -X DELETE -H "$AU" $TC/$TCO) $(cod -H "$AU" -H "$J" -d '{"nombre":"Tecnico Nuevo","puesto":"OTRO","correo":"tec.correo@mail.com"}' $TC)"
probar "US13 edición con teléfono y correo → 200" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Tecnico Dos","puesto":"AYUDANTE","telefono":"771 222 3333","correo":"Tecnico.Dos@Mail.com"}' $TC/$T2 >/dev/null; grep -c '"telefono":"771 222 3333","correo":"tecnico.dos@mail.com"' $T/r)"

probar "US1 listado: el Sysadmin con usuario, nombre, correo, rol, estado y último acceso" 1 "$(cod -H "$AU" "$US?q=admin" >/dev/null; grep -cE "\{\"id\":\"$YO\",\"usuario\":\"sysadmin-prueba\",\"correo\":\"[^\"]+\",\"nombre\":\"[^\"]+\",\"rol\":\"SYSADMIN\",\"activo\":true,\"debeCambiarContrasena\":false,\"ultimoAcceso\":\"[^\"]+\",\"creadoEn\":\"[^\"]+\",\"doctor\":null\}" $T/r)"
probar "US1 orden por último acceso descendente → 200" 200 "$(cod -H "$AU" "$US?sort=-ultimoAcceso&pageSize=5")"
probar "US1 orden por un campo no permitido → 422 en sort" 1 "$(cod -H "$AU" "$US?sort=hashContrasena" >/dev/null; grep -c '"field":"sort"' $T/r)"
probar "US1 el listado nunca trae el hash" 0 "$(cod -H "$AU" "$US?pageSize=100" >/dev/null; grep -ci 'hash\|argon' $T/r)"
probar "US3 alta Admin → 201 con enlace de activación (usuario y correo en minúsculas)" 1 "$(cod -D $T/h -H "$AU" -H "$J" -d '{"usuario":"  Admin.Prueba ","nombre":"Admin Prueba","correo":"Admin.Prueba@Mail.com","rol":"ADMIN"}' $US >/dev/null; grep -cE '^\{"data":\{"usuario":\{"id":"[^"]+","usuario":"admin.prueba","correo":"admin.prueba@mail.com","nombre":"Admin Prueba","rol":"ADMIN","activo":true,"debeCambiarContrasena":true,"ultimoAcceso":null,"creadoEn":"[^"]+","doctor":null\},"activacion":\{"token":"[0-9a-f]{64}","expiraEn":"[^"]+"\}\}\}$' $T/r)"
UA=$(id1); TA=$(act)
probar "US3 la respuesta con el enlace no se guarda en caché" 1 "$(grep -ci '^cache-control: no-store' $T/h)"
probar "AC1 en la base: hash argon2id inutilizable y del enlace solo su SHA-256 (vence en 24 h)" "1 0 1" "$(sel "SELECT COUNT(*) FROM USUARIO WHERE USUARIO = 'admin.prueba' AND HASH_CONTRASENA STARTING WITH '\$argon2id\$';") $(sel "SELECT COUNT(*) FROM ACTIVACION WHERE TOKEN_HASH = '$TA';") $(sel "SELECT COUNT(*) FROM ACTIVACION WHERE USUARIO_ID = CHAR_TO_UUID('$UA') AND USADA_EN IS NULL AND DATEDIFF(HOUR FROM CREADA_EN TO EXPIRA_EN) = 24;")"
probar "AC1 sin activar no entra con ninguna contraseña" 401 "$(entrar admin.prueba "$TA")"
probar "US3 la auditoría registra el alta" 1 "$(sel "SELECT COUNT(*) FROM AUDITORIA_ACCESO WHERE EVENTO = 'USUARIO_ALTA' AND USUARIO_ID = CHAR_TO_UUID('$UA') AND IDENTIFICADOR = 'sysadmin-prueba';")"
probar "US7 usuario con espacios en medio → 422 en usuario" 1 "$(cod -H "$AU" -H "$J" -d '{"usuario":"admin prueba","nombre":"X","correo":"x1@mail.com","rol":"ADMIN"}' $US >/dev/null; grep -c '"field":"usuario"' $T/r)"
probar "US7 usuario con @ → 422 en usuario" 1 "$(cod -H "$AU" -H "$J" -d '{"usuario":"x@y","nombre":"X","correo":"x1@mail.com","rol":"ADMIN"}' $US >/dev/null; grep -c '"field":"usuario"' $T/r)"
probar "US6 usuario repetido (con mayúsculas) → 409 en usuario" 1 "$(cod -H "$AU" -H "$J" -d '{"usuario":"ADMIN.prueba","nombre":"X","correo":"x1@mail.com","rol":"ADMIN"}' $US >/dev/null; grep -c '"code":"CONFLICT".*"field":"usuario"' $T/r)"
probar "US6 correo repetido → 409 en correo" 1 "$(cod -H "$AU" -H "$J" -d '{"usuario":"otro.admin","nombre":"X","correo":"ADMIN.prueba@mail.com","rol":"ADMIN"}' $US >/dev/null; grep -c '"code":"CONFLICT".*"field":"correo"' $T/r)"
probar "rol fuera de la lista → 422 en rol" 1 "$(cod -H "$AU" -H "$J" -d '{"usuario":"otro.admin","nombre":"X","correo":"x1@mail.com","rol":"ROOT"}' $US >/dev/null; grep -c '"field":"rol"' $T/r)"
probar "US4 rol Doctor sin doctor → 422 en doctorId" 1 "$(cod -H "$AU" -H "$J" -d '{"usuario":"dr.semana","nombre":"Dr Semana","correo":"dr.semana@mail.com","rol":"DOCTOR"}' $US >/dev/null; grep -c '"field":"doctorId"' $T/r)"
probar "rol Admin con doctor → 422 en doctorId" 1 "$(cod -H "$AU" -H "$J" -d "{\"usuario\":\"otro.admin\",\"nombre\":\"X\",\"correo\":\"x1@mail.com\",\"rol\":\"ADMIN\",\"doctorId\":\"$DS\"}" $US >/dev/null; grep -c '"field":"doctorId"' $T/r)"
probar "doctor que no existe → 422 en doctorId" 1 "$(cod -H "$AU" -H "$J" -d '{"usuario":"dr.x","nombre":"X","correo":"x1@mail.com","rol":"DOCTOR","doctorId":"0193f1c2-0000-7000-8000-000000000000"}' $US >/dev/null; grep -c '"field":"doctorId"' $T/r)"
probar "alta Doctor vinculado → 201 con su doctor" 1 "$(cod -H "$AU" -H "$J" -d "{\"usuario\":\"dr.semana\",\"nombre\":\"Dr Semana\",\"correo\":\"dr.semana@mail.com\",\"rol\":\"DOCTOR\",\"doctorId\":\"$DS\"}" $US >/dev/null; grep -cE "\"rol\":\"DOCTOR\",.*\"doctor\":\{\"id\":\"$DS\",\"numero\":\"DOC-[0-9]{4}\",\"nombre\":\"Dr. Semana\"\}\},\"activacion\":\{\"token\":\"" $T/r)"
UD=$(id1); TD=$(act)
probar "US5 otro usuario para el mismo doctor → 409 en doctorId" 1 "$(cod -H "$AU" -H "$J" -d "{\"usuario\":\"dr.semana2\",\"nombre\":\"Dr Semana\",\"correo\":\"dr.semana2@mail.com\",\"rol\":\"DOCTOR\",\"doctorId\":\"$DS\"}" $US >/dev/null; grep -c '"code":"CONFLICT".*"field":"doctorId","message":"Este doctor ya tiene un usuario de acceso"' $T/r)"
probar "US14 el doctor muestra su acceso al portal" 1 "$(cod -H "$AU" $DC/$DS >/dev/null; grep -c "\"usuario\":{\"id\":\"$UD\",\"usuario\":\"dr.semana\"}" $T/r)"
probar "US14 en el listado de doctores también (y null sin acceso)" "1 1" "$(cod -H "$AU" "$DC?q=Semana" >/dev/null; grep -c "\"usuario\":{\"id\":\"$UD\",\"usuario\":\"dr.semana\"}" $T/r) $(cod -H "$AU" $DC/$CDID >/dev/null; grep -c '"usuario":null' $T/r)"
probar "consulta de un usuario por id → 200" 1 "$(cod -H "$AU" $US/$UD >/dev/null; grep -c "^{\"data\":{\"id\":\"$UD\",\"usuario\":\"dr.semana\"" $T/r)"
probar "usuario inexistente → 404" 404 "$(cod -H "$AU" $US/0193f1c2-0000-7000-8000-000000000000)"

reiniciar_limites
NA="Admin-Prueba-2026-nueva"
probar "AC3 consultar el enlace → 200 con su usuario, sin caché y sin hash" "200 1 1 0" "$(curl -s -D $T/h -o $T/r -w '%{http_code}' -H "$J" -d "{\"token\":\"$TA\"}" $AC/consulta) $(grep -cE '^\{"data":\{"usuario":"admin.prueba","nombre":"Admin Prueba","correo":"admin.prueba@mail.com","primerAcceso":true,"expiraEn":"[^"]+"\}\}$' $T/r) $(grep -ci '^cache-control: no-store' $T/h) $(grep -ci 'hash\|argon\|"id"' $T/r)"
probar "AC4 contraseña corta o con su usuario → 422 en contrasena (el enlace sigue vigente)" "422 422 1" "$(activar admin.prueba "$TA" "corta") $(activar admin.prueba "$TA" "xx-admin.prueba-xx") $(sel "SELECT COUNT(*) FROM ACTIVACION WHERE TOKEN_HASH = '$(printf %s "$TA" | sha256sum | cut -d' ' -f1)' AND USADA_EN IS NULL;")"
probar "AC5 activar → 200 con sesión y cookie; ya no debe cambiarla" "200 1 1" "$(activar admin.prueba "$TA" "$NA") $(grep -c '"debeCambiarContrasena":false' $T/r) $(grep -c 'salus_refresh' "$T/c_admin.prueba")"
AA=$(tok)
probar "AC5 entra directo: /cirugias → 200" 200 "$(cod -H "Authorization: Bearer $AA" $CI)"
probar "AC5 la auditoría registra CUENTA_ACTIVADA" 1 "$(sel "SELECT COUNT(*) FROM AUDITORIA_ACCESO WHERE EVENTO = 'CUENTA_ACTIVADA' AND USUARIO_ID = CHAR_TO_UUID('$UA');")"
probar "AC6 reusar el enlace → 410 ENLACE_INVALIDO (consultar y activar)" "410 410 1" "$(consultar "$TA") $(activar otro "$TA" "Otra-Contrasena-2026") $(grep -c '"code":"ENLACE_INVALIDO"' $T/r)"
probar "AC7 token alterado, en mayúsculas, corto, con SQL o vacío → 410 con el mismo mensaje" "410:1 410:1 410:1 410:1 410:1" "$(for t in "${TA%?}$([ "${TA: -1}" = 0 ] && echo 1 || echo 0)" "$(printf %s "$TA" | tr a-f A-F)" abc "' OR 1=1 --" ''; do printf '%s:%s ' "$(consultar "$t")" "$(grep -c 'El enlace ya no es v' $T/r)"; done | sed 's/ $//')"
probar "AC7 sin cuerpo JSON → 400; token de otro tipo → 400" "400 400" "$(curl -s -o $T/r -w '%{http_code}' -H "$J" -d 'x' $AC/consulta) $(curl -s -o $T/r -w '%{http_code}' -H "$J" -d '{"token":123}' $AC/consulta)"
reiniciar_limites
probar "AC5 con la contraseña elegida entra por el login" 200 "$(entrar admin.prueba "$NA")"
AA=$(tok)
probar "US2 Admin no entra a Usuarios → 403" 403 "$(cod -H "Authorization: Bearer $AA" $US)"
probar "US2 Admin no da de alta usuarios → 403" 403 "$(cod -H "Authorization: Bearer $AA" -H "$J" -d '{"usuario":"x.y","nombre":"X","correo":"xy@mail.com","rol":"SYSADMIN"}' $US)"
probar "Admin en el portal Doctor → 403" "403 403" "$(cod -H "Authorization: Bearer $AA" $F/api/v1/mi/perfil) $(cod -H "Authorization: Bearer $AA" "$F/api/v1/mi/agenda?desde=$LUN&hasta=$DOM")"
probar "Sysadmin en el portal Doctor → 403" 403 "$(cod -H "$AU" $F/api/v1/mi/perfil)"
probar "el Admin programa una cirugía → 201" 201 "$(cod -H "Authorization: Bearer $AA" -H "$J" -d "$(cir $(dia 45) 09:00 10:00 11:00 12:00 "" "" "")" $CI)"
CUA=$(id1)
probar "US8 editar nombre y correo → 200" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"usuario":"no.cambia","nombre":"Admin Editado","correo":"admin.editado@mail.com","rol":"ADMIN"}' $US/$UA >/dev/null; grep -c '"usuario":"admin.prueba","correo":"admin.editado@mail.com","nombre":"Admin Editado","rol":"ADMIN"' $T/r)"
probar "US8 sin cambiar el rol, su sesión sigue" 200 "$(renovar admin.prueba)"
probar "US8 cambiar a Doctor sin doctor → 422 en doctorId" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Admin Editado","correo":"admin.editado@mail.com","rol":"DOCTOR"}' $US/$UA >/dev/null; grep -c '"field":"doctorId"' $T/r)"
probar "US8 cambiar a Doctor de un doctor que ya tiene usuario → 409 en doctorId" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Admin Editado\",\"correo\":\"admin.editado@mail.com\",\"rol\":\"DOCTOR\",\"doctorId\":\"$DS\"}" $US/$UA >/dev/null; grep -c '"field":"doctorId"' $T/r)"
probar "US8 cambiar a Doctor con otro doctor → 200" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Admin Editado\",\"correo\":\"admin.editado@mail.com\",\"rol\":\"DOCTOR\",\"doctorId\":\"$CDID\"}" $US/$UA >/dev/null; grep -c "\"rol\":\"DOCTOR\",.*\"doctor\":{\"id\":\"$CDID\"" $T/r)"
probar "US8 al cambiar el rol se cierran sus sesiones" 401 "$(renovar admin.prueba)"
probar "US8 de vuelta a Admin con el doctor puesto → 422 en doctorId" 1 "$(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Admin Editado\",\"correo\":\"admin.editado@mail.com\",\"rol\":\"ADMIN\",\"doctorId\":\"$CDID\"}" $US/$UA >/dev/null; grep -c '"field":"doctorId"' $T/r)"
probar "US8 de vuelta a Admin quitando el doctor → 200" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Admin Editado","correo":"admin.editado@mail.com","rol":"ADMIN","doctorId":null}' $US/$UA >/dev/null; grep -c '"rol":"ADMIN",.*"doctor":null' $T/r)"
probar "US8 correo de otro usuario → 409 en correo" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Admin Editado","correo":"dr.semana@mail.com","rol":"ADMIN"}' $US/$UA >/dev/null; grep -c '"field":"correo"' $T/r)"
probar "US8 entra de nuevo con su contraseña" 200 "$(entrar admin.prueba "$NA")"
probar "US9 restablecer → 200 con un enlace nuevo" 1 "$(cod -D $T/h -H "$AU" -H "$J" -d '{}' $US/$UA/restablecimiento >/dev/null; grep -cE '^\{"data":\{"activacion":\{"token":"[0-9a-f]{64}","expiraEn":"[^"]+"\}\}\}$' $T/r)"
TA2=$(act)
probar "US9 el enlace nuevo es distinto y no se guarda en caché" "1 1" "$([ "$TA2" != "$TA" ] && echo 1) $(grep -ci '^cache-control: no-store' $T/h)"
probar "US9 sus sesiones se cierran" 401 "$(renovar admin.prueba)"
probar "US9 con la contraseña anterior ya no entra" 401 "$(entrar admin.prueba "$NA")"
TA3=$(curl -s -H "$AU" -H "$J" -d '{}' $US/$UA/restablecimiento | grep -oE '"token":"[0-9a-f]{64}"' | cut -d'"' -f4)
probar "AC2 otro restablecimiento invalida el enlace anterior" "410 200" "$(consultar "$TA2") $(consultar "$TA3")"
probar "AC3 tras restablecer ya no es primer acceso" 1 "$(grep -c '"primerAcceso":false' $T/r)"
NA2="Admin-Prueba-2026-otra"
probar "AC2 con el enlace elige otra contraseña y entra" "200 1" "$(activar admin.prueba "$TA3" "$NA2") $(grep -c '"debeCambiarContrasena":false' $T/r)"
probar "US9 la auditoría registra el restablecimiento" 1 "$(sel "SELECT COUNT(*) FROM AUDITORIA_ACCESO WHERE EVENTO = 'CONTRASENA_RESTABLECIDA' AND USUARIO_ID = CHAR_TO_UUID('$UA');" | awk '{print ($1>0)}')"

reiniciar_limites
TA4=$(curl -s -H "$AU" -H "$J" -d '{}' $US/$UA/restablecimiento | grep -oE '"token":"[0-9a-f]{64}"' | cut -d'"' -f4)
probar "US10 baja → 204" 204 "$(cod -X DELETE -H "$AU" $US/$UA)"
probar "US10 sus sesiones se cierran" 401 "$(renovar admin.prueba)"
probar "US10 ya no entra" 401 "$(entrar admin.prueba "$NA2")"
probar "AC7 su enlace pendiente deja de servir (y se borra)" "410 0" "$(consultar "$TA4") $(sel "SELECT COUNT(*) FROM ACTIVACION WHERE USUARIO_ID = CHAR_TO_UUID('$UA');")"
probar "US10 dado de baja → 200 con activo:false y fuera del listado por omisión" "200 1 0" "$(cod -H "$AU" $US/$UA) $(grep -c '"activo":false' $T/r) $(cod -H "$AU" "$US?pageSize=100" >/dev/null; grep -c "\"id\":\"$UA\"" $T/r)"
probar "US10 su historial se conserva (cirugía programada por él)" 1 "$(cod -H "$AU" $CI/$CUA >/dev/null; grep -c '"creadoPor":"Admin Editado"' $T/r)"
probar "US10 sigue en la base y la auditoría registra la baja" "1 1" "$(sel "SELECT COUNT(*) FROM USUARIO WHERE ID = CHAR_TO_UUID('$UA') AND ACTIVO = FALSE;") $(sel "SELECT COUNT(*) FROM AUDITORIA_ACCESO WHERE EVENTO = 'USUARIO_BAJA' AND USUARIO_ID = CHAR_TO_UUID('$UA');")"
probar "US10 el usuario de uno dado de baja no se reusa → 409 en usuario" 1 "$(cod -H "$AU" -H "$J" -d '{"usuario":"admin.prueba","nombre":"X","correo":"x2@mail.com","rol":"ADMIN"}' $US >/dev/null; grep -c '"field":"usuario"' $T/r)"
probar "editar o restablecer a uno dado de baja → 404" "404 404" "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"X","correo":"x3@mail.com","rol":"ADMIN"}' $US/$UA) $(cod -H "$AU" -H "$J" -d '{}' $US/$UA/restablecimiento)"
probar "RA4 reactivar usuario → 200; sus sesiones siguen cerradas; queda en la auditoría; baja de nuevo → 204" "200 1 401 1 204" "$(cod -X POST -H "$AU" $US/$UA/reactivar) $(grep -c '"activo":true' $T/r) $(renovar admin.prueba) $(sel "SELECT COUNT(*) FROM AUDITORIA_ACCESO WHERE EVENTO = 'USUARIO_REACTIVADO' AND USUARIO_ID = CHAR_TO_UUID('$UA');") $(cod -X DELETE -H "$AU" $US/$UA)"
probar "US11 darse de baja a sí mismo → 409" 1 "$(cod -X DELETE -H "$AU" $US/$YO >/dev/null; grep -c '"code":"CONFLICT","message":"No puedes darte de baja a ti mismo"' $T/r)"
probar "US11 quitarse el rol de Sysadmin → 409" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Administrador del sistema","correo":"admin@salus.local","rol":"ADMIN"}' $US/$YO >/dev/null; grep -c '"code":"CONFLICT","message":"No puedes cambiar tu propio rol"' $T/r)"
probar "US11/US12 el Sysadmin sigue activo y con su rol" 1 "$(sel "SELECT COUNT(*) FROM USUARIO U JOIN ROL R ON R.ID = U.ROL_ID WHERE U.ID = CHAR_TO_UUID('$YO') AND U.ACTIVO = TRUE AND R.CLAVE = 'SYSADMIN';")"
probar "otro Sysadmin → 201; con dos, se puede dar de baja al otro → 204" "201 204" "$(cod -H "$AU" -H "$J" -d '{"usuario":"sys.dos","nombre":"Sistema Dos","correo":"sys.dos@mail.com","rol":"SYSADMIN"}' $US) $(cod -X DELETE -H "$AU" $US/$(id1))"

reiniciar_limites
echo "Portal Doctor (PD1–PD12)"
MI=$F/api/v1/mi
ND="Portal-Doctor-2026-nueva"
probar "PD1 el Doctor activa su cuenta con su enlace y entra" 200 "$(activar dr.semana "$TD" "$ND")"
AM=$(tok)
probar "PD10 cambia su contraseña → 200" 200 "$(cambiar dr.semana "$AM" "$ND" "$ND-2")"
ND="$ND-2"; AM=$(tok); MU="Authorization: Bearer $AM"
probar "PD10 perfil con sus datos y los de su doctor" 1 "$(cod -H "$MU" $MI/perfil >/dev/null; grep -cE "^\{\"data\":\{\"usuario\":\"dr.semana\",\"nombre\":\"Dr Semana\",\"correo\":\"dr.semana@mail.com\",\"doctor\":\{\"id\":\"$DS\",\"numero\":\"DOC-[0-9]{4}\",\"nombre\":\"Dr. Semana\",\"correo\":\"semana@mail.com\",\"telPersonal\":\"\",\"telConsultorio\":\"\"\}\}\}$" $T/r)"
probar "PD1 agenda de la semana: solo la suya (ni la de otro doctor ni la cancelada)" "1 0 0" "$(cod -H "$MU" "$MI/agenda?desde=$LUN&hasta=$DOM" >/dev/null; grep -c "{\"id\":\"$S1\",\"folio\":\"$S1F\",\"estado\":\"PROGRAMADA\",\"procedimiento\":\"Colecistectomia\",\"hospital\":\"Hospital Semana Pachuca\",\"fecha\":\"$LUN\",\"entrega\":\"06:00\",\"inicio\":\"06:30\",\"fin\":\"07:30\",\"devolucion\":\"08:00\"}" $T/r) $(grep -c "\"$S2F\"" $T/r) $(grep -c "\"$S3F\"" $T/r)"
probar "PD1 la agenda no lleva doctor, equipos ni personal" 0 "$(grep -c '"doctor"\|"equipos"\|"personal"' $T/r)"
probar "PD2 rango de 42 días → 200; 43 → 422 en hasta" "200 1" "$(cod -H "$MU" "$MI/agenda?desde=2026-11-01&hasta=2026-12-12") $(cod -H "$MU" "$MI/agenda?desde=2026-11-01&hasta=2026-12-13" >/dev/null; grep -c '"field":"hasta"' $T/r)"
probar "PD2 sin fechas → 422" 422 "$(cod -H "$MU" $MI/agenda)"
probar "PD2 el filtro de doctor no deja ver a otro" 0 "$(cod -H "$MU" "$MI/agenda?desde=$LUN&hasta=$DOM&doctorId=$CDID" >/dev/null; grep -c "\"$S2F\"" $T/r)"

cod -H "$AU" -H "$J" -d '{"descripcion":"Gasa Portal","unidad":"PIEZA","precio":5,"stockActual":10,"stockMinimo":0}' $IC >/dev/null; GP=$(id1)
FP=$(dia 40)
probar "cirugía del doctor con equipo, insumo y personal → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(DOCTOR=$DS cir $FP 09:00 10:00 11:00 12:00 "{\"equipoId\":\"$EQS\",\"cantidad\":1}" "{\"insumoId\":\"$GP\",\"piezas\":3}" "\"$T2\"")" $CI)"
PC=$(id1); PCF=$(grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
probar "PD1 la nueva sale en su agenda" 1 "$(cod -H "$MU" "$MI/agenda?desde=$FP&hasta=$FP" >/dev/null; grep -c "\"id\":\"$PC\",\"folio\":\"$PCF\"" $T/r)"
probar "PD3/HC6 detalle: su nombre, hospital, horario, personal, material por modelo, insumos y cotización" 1 "$(cod -H "$MU" $MI/cirugias/$PC >/dev/null; grep -cE "^\{\"data\":\{\"id\":\"$PC\",\"folio\":\"$PCF\",\"estado\":\"PROGRAMADA\",\"procedimiento\":\"Colecistectomia\",\"doctor\":\"Dr. Semana\",\"fecha\":\"$FP\",\"entrega\":\"09:00\",\"inicio\":\"10:00\",\"fin\":\"11:00\",\"devolucion\":\"12:00\",\"hospital\":\{\"nombre\":\"Hospital Cirugias Pachuca\",\"direccion\":\"[^\"]+\",\"contacto\":\"Juan Perez\",\"telefono\":\"771 000 1111\"\},\"personal\":\[\{\"nombre\":\"Tecnico Dos\",\"puesto\":\"AYUDANTE\",\"telefono\":\"771 222 3333\",\"correo\":\"tecnico.dos@mail.com\"\}\],\"equipos\":\[\{\"nombre\":\"Monitor Semana\",\"marcaModelo\":\"Mindray\",\"cantidad\":1,\"estado\":\"CONFIRMADO\"\}\],\"insumos\":\[\{\"descripcion\":\"Gasa Portal\",\"unidad\":\"PIEZA\",\"piezas\":3,\"retornados\":null,\"cobrados\":null\}\],\"cotizacionInicial\":\{\"conceptos\":\[\{\"descripcion\":\"Monitor Semana\",\"cantidad\":3,\"unidad\":\"HORA\",\"importe\":300\},\{\"descripcion\":\"Gasa Portal\",\"cantidad\":3,\"unidad\":\"PIEZA\",\"importe\":15\}\],\"total\":315\},\"cotizacionFinal\":null\}\}$" $T/r)"
probar "PD4 sin costo por hora, precio unitario, claves ni la unidad $SCL-01" 0 "$(grep -c "precioUnitario\|costoHora\|\"precio\"\|\"clave\"\|unidadClave\|$SCL-01\|creadoPor" $T/r)"
probar "PD6 seguimiento de una programada: solo el primer paso, con hora y quién" 1 "$(cod -H "$MU" $MI/cirugias/$PC/seguimiento >/dev/null; grep -cE "^\{\"data\":\{\"folio\":\"$PCF\",\"estado\":\"PROGRAMADA\",\"pasos\":\[\{\"estado\":\"PROGRAMADA\",\"hecho\":true,\"en\":\"[^\"]+\",\"por\":\"[^\"]+\",\"detalle\":null\},\{\"estado\":\"EN_ENTREGA\",\"hecho\":false,\"en\":null,\"por\":null,\"detalle\":null\},\{\"estado\":\"EN_HOSPITAL\",\"hecho\":false[^}]*\},\{\"estado\":\"DEVUELTA\",\"hecho\":false[^}]*\},\{\"estado\":\"CERRADA\",\"hecho\":false[^}]*\}\],\"cancelada\":false\}\}$" $T/r)"
probar "PD5 cirugía de otro doctor → 404 (detalle y seguimiento)" "404 404" "$(cod -H "$MU" $MI/cirugias/$S2) $(cod -H "$MU" $MI/cirugias/$S2/seguimiento)"
probar "PD5 id inexistente o mal formado → 404" "404 404" "$(cod -H "$MU" $MI/cirugias/0193f1c2-0000-7000-8000-000000000000) $(cod -H "$MU" $MI/cirugias/abc)"
probar "su cirugía cancelada: cancelada y solo el primer paso hecho" 1 "$(cod -H "$MU" $MI/cirugias/$S3/seguimiento >/dev/null; grep -c '"estado":"CANCELADA","pasos":\[{"estado":"PROGRAMADA","hecho":true,[^}]*},{"estado":"EN_ENTREGA","hecho":false.*"cancelada":true' $T/r)"
probar "PD9 el Doctor no ve cirugías, la ficha interna, dashboard, agenda, catálogos ni usuarios" "403 403 403 403 403 403" "$(cod -H "$MU" $CI) $(cod -H "$MU" $CI/$PC) $(cod -H "$MU" $DB) $(cod -H "$MU" "$AGS") $(cod -H "$MU" $DC) $(cod -H "$MU" $US)"

cod -H "$AU" -H "$J" -d '{}' $CI/$PC/entrega/inicio >/dev/null
for i in $(grep -oE '"id":"[^"]+","tipo":"(EQUIPO|INSUMO|PERSONAL)"' $T/r | cut -d'"' -f4); do cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true}' $CI/$PC/revision/entrega/items/$i >/dev/null; done
probar "PD7 en camino: material En camino y paso En entrega hecho" "1 1" "$(cod -H "$MU" $MI/cirugias/$PC >/dev/null; grep -c '"cantidad":1,"estado":"EN_CAMINO"' $T/r) $(cod -H "$MU" $MI/cirugias/$PC/seguimiento >/dev/null; grep -c '{"estado":"EN_ENTREGA","hecho":true,"en":"[^"]\+","por":"[^"]\+","detalle":null}' $T/r)"
probar "confirmar la entrega → 200" 200 "$(cod -H "$AU" -H "$J" -d '{"recibe":"Juan Perez"}' $CI/$PC/entrega/confirmacion)"
probar "PD7 tras la entrega: material Entregado y recibió Juan Perez" "1 1" "$(cod -H "$MU" $MI/cirugias/$PC >/dev/null; grep -c '"cantidad":1,"estado":"ENTREGADO"' $T/r) $(cod -H "$MU" $MI/cirugias/$PC/seguimiento >/dev/null; grep -c '"estado":"EN_HOSPITAL","pasos":.*{"estado":"EN_HOSPITAL","hecho":true,"en":"[^"]\+","por":"[^"]\+","detalle":"Recibi[^"]* Juan Perez"}' $T/r)"
cod -H "$AU" -H "$J" -d '{}' $CI/$PC/devolucion/inicio >/dev/null
DV=$(grep -oE '"id":"[^"]+","tipo":"(EQUIPO|INSUMO)"' $T/r)
cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true}' $CI/$PC/revision/devolucion/items/$(echo "$DV" | grep EQUIPO | cut -d'"' -f4) >/dev/null
cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true,"retornados":1}' $CI/$PC/revision/devolucion/items/$(echo "$DV" | grep INSUMO | cut -d'"' -f4) >/dev/null
probar "confirmar la devolución → 200" 200 "$(cod -H "$AU" -H "$J" -d '{"entrega":"Luis Mora"}' $CI/$PC/devolucion/confirmacion)"
probar "PD8 tras la devolución: devuelto, 1 retornada y 2 cobradas, cotización final" 1 "$(cod -H "$MU" $MI/cirugias/$PC >/dev/null; grep -c '"estado":"DEVUELTO"}\],"insumos":\[{"descripcion":"Gasa Portal","unidad":"PIEZA","piezas":3,"retornados":1,"cobrados":2}\],"cotizacionInicial":{[^]]*\],"total":315},"cotizacionFinal":{"conceptos":\[{"descripcion":"Monitor Semana","cantidad":3,"unidad":"HORA","importe":300},{"descripcion":"Gasa Portal","cantidad":2,"unidad":"PIEZA","importe":10}\],"total":310}}}$' $T/r)"
probar "PD8 la final tampoco lleva precio unitario" 0 "$(grep -c precioUnitario $T/r)"
probar "PD8 seguimiento: Devuelta hecha, entregó Luis Mora" 1 "$(cod -H "$MU" $MI/cirugias/$PC/seguimiento >/dev/null; grep -c '{"estado":"DEVUELTA","hecho":true,"en":"[^"]\+","por":"[^"]\+","detalle":"Entreg[^"]* Luis Mora"},{"estado":"CERRADA","hecho":false' $T/r)"
probar "cerrar → 200; el seguimiento marca Cerrada" "200 1" "$(cod -H "$AU" -H "$J" -d '{}' $CI/$PC/cierre) $(cod -H "$MU" $MI/cirugias/$PC/seguimiento >/dev/null; grep -c '{"estado":"CERRADA","hecho":true,"en":"[^"]\+","por":"[^"]\+","detalle":null}\],"cancelada":false' $T/r)"

reiniciar_limites
echo "Proveedores (PV1–PV8)"
PR=$F/api/v1/proveedores
total() { grep -o '"total":[0-9]*' $T/r | cut -d: -f2; }
probar "PV2 alta sin nombre ni surte → 422 en los dos" 2 "$(cod -H "$AU" -H "$J" -d '{}' $PR >/dev/null; grep -oE '"field":"(nombre|surte)"' $T/r | wc -l | tr -d ' ')"
probar "alta → 201 sin espacios de más, correo en minúsculas y sin ligados" "201 1" "$(cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"  Médica   Hidalguense ","surte":"AMBOS","contacto":"Laura Gómez","telefono":"771 555 0101","correo":"Ventas@MedHgo.com"}')" $PR) $(grep -c '"nombre":"M[^"]*dica Hidalguense","surte":"AMBOS","contacto":"Laura G[^"]*mez","telefono":"771 555 0101","correo":"ventas@medhgo.com","equipos":0,"insumos":0' $T/r)"
PA=$(id1)
probar "PV3 mismo nombre sin acentos ni mayúsculas → 409 en nombre" "409 1" "$(cod -H "$AU" -H "$J" -d '{"nombre":"MEDICA hidalguense","surte":"INSUMO"}' $PR) $(grep -c '"field":"nombre"' $T/r)"
probar "PV4 teléfono y correo con formato inválido → 422 en cada uno" "1 1" "$(cod -H "$AU" -H "$J" -d '{"nombre":"Prov X","surte":"EQUIPO","telefono":"abc","correo":"no-es-correo"}' $PR >/dev/null; grep -c '"field":"telefono"' $T/r) $(grep -c '"field":"correo"' $T/r)"
probar "surte fuera de la lista y contacto con números → 422" "1 1" "$(cod -H "$AU" -H "$J" -d '{"nombre":"Prov X","surte":"TODO","contacto":"Ana 123"}' $PR >/dev/null; grep -c '"field":"surte"' $T/r) $(grep -c '"field":"contacto"' $T/r)"
cod -H "$AU" -H "$J" -d '{"nombre":"Equipos del Norte","surte":"EQUIPO"}' $PR >/dev/null; PE=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Insumos del Sur","surte":"INSUMO","contacto":"Pedro Ruiz"}' $PR >/dev/null; PI=$(id1)
probar "PV7 equipo con proveedor de equipo → 201 con el proveedor (id y nombre)" "201 1" "$(cod -H "$AU" -H "$J" -d "{\"nombre\":\"Arco en C\",\"marcaModelo\":\"Siemens\",\"cicloMax\":50,\"costoHora\":900,\"proveedorId\":\"$PE\"}" $EC) $(grep -c "\"proveedor\":{\"id\":\"$PE\",\"nombre\":\"Equipos del Norte\"}" $T/r)"
EP=$(id1)
probar "PV7 equipo con proveedor que solo surte insumos → 422 en proveedorId" 1 "$(cod -H "$AU" -H "$J" -d "{\"nombre\":\"Arco en C 2\",\"marcaModelo\":\"Siemens\",\"cicloMax\":50,\"costoHora\":900,\"proveedorId\":\"$PI\"}" $EC >/dev/null; grep -c '"field":"proveedorId","message":"Elige un proveedor activo que surta equipo"' $T/r)"
R1=$(cod -H "$AU" -H "$J" -d "{\"descripcion\":\"Gasa con proveedor\",\"unidad\":\"PIEZA\",\"precio\":5,\"stockActual\":0,\"stockMinimo\":0,\"proveedorId\":\"$PI\"}" $IC); R1P=$(grep -c "\"proveedor\":{\"id\":\"$PI\",\"nombre\":\"Insumos del Sur\"}" $T/r)
R2=$(cod -H "$AU" -H "$J" -d "{\"descripcion\":\"Venda con proveedor\",\"unidad\":\"PIEZA\",\"precio\":5,\"stockActual\":0,\"stockMinimo\":0,\"proveedorId\":\"$PA\"}" $IC)
probar "PV7 insumo con proveedor de insumos y otro con el de ambos → 201" "201 1 201" "$R1 $R1P $R2"
probar "PV7 insumo con proveedor de equipo → 422; con uno inexistente → 422" "1 1" "$(cod -H "$AU" -H "$J" -d "{\"descripcion\":\"X\",\"unidad\":\"PIEZA\",\"precio\":5,\"stockActual\":0,\"stockMinimo\":0,\"proveedorId\":\"$PE\"}" $IC >/dev/null; grep -c '"field":"proveedorId","message":"Elige un proveedor activo que surta insumos"' $T/r) $(cod -H "$AU" -H "$J" -d '{"descripcion":"X","unidad":"PIEZA","precio":5,"stockActual":0,"stockMinimo":0,"proveedorId":"0193f1c2-0000-7000-8000-000000000000"}' $IC >/dev/null; grep -c '"field":"proveedorId"' $T/r)"
probar "PV1 listado con ligados: el de ambos 1 insumo, el del norte 1 equipo" "1 1" "$(cod -H "$AU" "$PR?q=hidalguense" >/dev/null; grep -c '"equipos":0,"insumos":1' $T/r) $(cod -H "$AU" "$PR?q=norte" >/dev/null; grep -c '"equipos":1,"insumos":0' $T/r)"
probar "PV1 búsqueda por contacto (?q=laura) → 1" 1 "$(cod -H "$AU" "$PR?q=laura" >/dev/null; total)"
probar "PV7 filtro surte=EQUIPO: el del norte y el de ambos, no el del sur" "1 1 0" "$(cod -H "$AU" "$PR?surte=EQUIPO" >/dev/null; grep -c "\"id\":\"$PE\"" $T/r) $(grep -c "\"id\":\"$PA\"" $T/r) $(grep -c "\"id\":\"$PI\"" $T/r)"
probar "surte=OTRO → 422; sort=-nombre → 200; sort=correo → 422" "422 200 422" "$(cod -H "$AU" "$PR?surte=OTRO") $(cod -H "$AU" "$PR?sort=-nombre") $(cod -H "$AU" "$PR?sort=correo")"
reiniciar_limites
probar "PV5 editar → 200 con los datos nuevos" "200 1" "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Insumos del Sur","surte":"INSUMO","contacto":"Pedro Ruiz Lara","telefono":"771 000 2222"}' $PR/$PI) $(grep -c '"contacto":"Pedro Ruiz Lara","telefono":"771 000 2222","correo":"","equipos":0,"insumos":1' $T/r)"
probar "cambiar a surte=INSUMO el del norte (tiene equipo) → 422 en surte" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Equipos del Norte","surte":"INSUMO"}' $PR/$PE >/dev/null; grep -c '"field":"surte","message":"Est[^"]* ligado a 1 equipo: debe surtir equipo"' $T/r)"
probar "PV6 baja con equipo ligado → 204 (baja lógica)" 204 "$(cod -X DELETE -H "$AU" $PR/$PE)"
probar "PV6 el equipo conserva su proveedor con nombre; el proveedor se consulta (activo:false) pero no se lista por omisión" "1 200 0" "$(cod -H "$AU" $EC/$EP >/dev/null; grep -c "\"proveedor\":{\"id\":\"$PE\",\"nombre\":\"Equipos del Norte\"}" $T/r) $(cod -H "$AU" $PR/$PE) $(cod -H "$AU" "$PR?q=norte" >/dev/null; total)"
probar "PV6 editar el equipo conservando ese proveedor inactivo → 200" "200 1" "$(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Arco en C\",\"marcaModelo\":\"Siemens\",\"cicloMax\":50,\"costoHora\":900,\"proveedorId\":\"$PE\"}" $EC/$EP) $(grep -c "\"proveedor\":{\"id\":\"$PE\"" $T/r)"
probar "PV6 el inactivo no se elige en un alta → 422 en proveedorId" 1 "$(cod -H "$AU" -H "$J" -d "{\"nombre\":\"Arco en C 3\",\"marcaModelo\":\"Siemens\",\"cicloMax\":50,\"costoHora\":900,\"proveedorId\":\"$PE\"}" $EC >/dev/null; grep -c '"field":"proveedorId"' $T/r)"
probar "PV6 quitarlo (sin proveedorId) → null; volver a ligarlo → 422" "1 1" "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Arco en C","marcaModelo":"Siemens","cicloMax":50,"costoHora":900}' $EC/$EP >/dev/null; grep -c '"proveedor":null' $T/r) $(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Arco en C\",\"marcaModelo\":\"Siemens\",\"cicloMax\":50,\"costoHora\":900,\"proveedorId\":\"$PE\"}" $EC/$EP >/dev/null; grep -c '"field":"proveedorId"' $T/r)"
probar "PV8 el Doctor no entra a proveedores → 403" "403 403" "$(cod -H "$MU" $PR) $(cod -H "$MU" -H "$J" -d '{"nombre":"X","surte":"AMBOS"}' $PR)"

reiniciar_limites
echo "Movimientos de insumo (MV1–MV12)"
MO=$F/api/v1/movimientos-insumo; INV=$F/api/v1/inventario/resumen
movs() { cod -H "$AU" "$IC/$1/movimientos${2:-}" >/dev/null; }
folio() { grep -oE '"folio":"[^"]+"' $T/r | head -1 | cut -d'"' -f4; }
TM=$F/api/v1/tipos-material
cid() { cod -H "$AU" "$1?q=$2" >/dev/null; id1; }
TMS=$(cid $TM sondas); TMB=$(cid $TM bolsas); TMF=$(cid $TM fibras)
SONDA="\"descripcion\":\"Sonda Nelaton 12 fr\",\"unidad\":\"PIEZA\",\"precio\":50,\"stockMinimo\":5,\"tipoMaterialId\":\"$TMS\",\"notas\":\"Uso urologico\""
probar "MV1 alta con stock 8, tipo y notas → 201" 201 "$(cod -H "$AU" -H "$J" -d "{$SONDA,\"stockActual\":8}" $IC)"
MI1=$(id1); MCL=$(grep -oE '"clave":"INS-[0-9]+"' $T/r | cut -d'"' -f4)
probar "MV1 trae tipo, notas, proveedor nulo, entradas 8, usadas 0 y estado OK" 1 "$(grep -c "\"tipoMaterial\":{\"id\":\"$TMS\",\"nombre\":\"Sondas\"},\"notas\":\"Uso urologico\",\"proveedor\":null,\"entradas\":8,\"usadas\":0,\"estado\":\"OK\"" $T/r)"
probar "MV1 un movimiento: Entrada «Carga inicial», saldo 8, sin cirugía, con usuario" 1 "$(movs $MI1; grep -cE "^\{\"data\":\[\{\"id\":\"[^\"]+\",\"insumoId\":\"$MI1\",\"clave\":\"$MCL\",\"descripcion\":\"Sonda Nelaton 12 fr\",\"tipo\":\"ENTRADA\",\"cantidad\":8,\"saldo\":8,\"cirugiaId\":null,\"folio\":null,\"nota\":\"Carga inicial\",\"fecha\":\"[^\"]+\",\"usuario\":\"[^\"]+\",\"metodo\":null\}\],\"meta\":\{\"pageSize\":20,\"nextCursor\":null\}\}$" $T/r)"
probar "MV1 el usuario no es «Sistema» (eso es solo la carga de la migración)" 0 "$(grep -c '"usuario":"Sistema"' $T/r)"
probar "alta sin stockActual → 422 en stockActual" 1 "$(cod -H "$AU" -H "$J" -d '{"descripcion":"X","unidad":"PIEZA","precio":1,"stockMinimo":0}' $IC >/dev/null; grep -c '"field":"stockActual"' $T/r)"
cod -H "$AU" -H "$J" -d "{\"descripcion\":\"Bolsa colectora 2 l\",\"unidad\":\"PIEZA\",\"precio\":30,\"stockActual\":0,\"stockMinimo\":2,\"tipoMaterialId\":\"$TMB\"}" $IC >/dev/null; MB=$(id1); MBC=$(grep -oE '"clave":"INS-[0-9]+"' $T/r | cut -d'"' -f4)
probar "alta con stock 0: estado SIN y sin movimientos" "1 0" "$(grep -c '"estado":"SIN"' $T/r) $(movs $MB; grep -c '"tipo":' $T/r)"
NOTAS=$(printf 'a%.0s' $(seq 1 501))
probar "tipo de material inexistente y notas de 501 → 422 en cada uno" "1 1" "$(cod -H "$AU" -H "$J" -d "{\"descripcion\":\"X\",\"unidad\":\"PIEZA\",\"precio\":1,\"stockActual\":0,\"stockMinimo\":0,\"tipoMaterialId\":\"0193f1c2-0000-7000-8000-000000000000\"}" $IC >/dev/null; grep -c '"field":"tipoMaterialId"' $T/r) $(cod -H "$AU" -H "$J" -d "{\"descripcion\":\"X\",\"unidad\":\"PIEZA\",\"precio\":1,\"stockActual\":0,\"stockMinimo\":0,\"notas\":\"$NOTAS\"}" $IC >/dev/null; grep -c '"field":"notas"' $T/r)"
probar "MV2 editar con stockActual 99 → 200, el stock sigue en 8 y sin movimiento nuevo" "200 1 1" "$(cod -X PUT -H "$AU" -H "$J" -d "{$SONDA,\"stockActual\":99}" $IC/$MI1) $(grep -c '"stockActual":8,' $T/r) $(movs $MI1; grep -o '"tipo":' $T/r | wc -l | tr -d ' ')"
probar "MV3 entrada de 5 con nota → 201, stock 13 y entradas 13" "201 1" "$(cod -H "$AU" -H "$J" -d '{"cantidad":5,"nota":"Compra factura 123"}' $IC/$MI1/entradas) $(grep -c '"stockActual":13,.*"entradas":13,"usadas":0' $T/r)"
probar "MV3 el movimiento lleva cantidad, saldo, nota, fecha y usuario" 1 "$(movs $MI1; grep -cE '^\{"data":\[\{"id":"[^"]+","insumoId":"[^"]+","clave":"[^"]+","descripcion":"[^"]+","tipo":"ENTRADA","cantidad":5,"saldo":13,"cirugiaId":null,"folio":null,"nota":"Compra factura 123","fecha":"[^"]+","usuario":"[^"]+","metodo":"MANUAL"\}' $T/r)"
probar "entrada de 0, sin cantidad o con nota con < → 422" "1 1 1" "$(cod -H "$AU" -H "$J" -d '{"cantidad":0}' $IC/$MI1/entradas >/dev/null; grep -c '"field":"cantidad"' $T/r) $(cod -H "$AU" -H "$J" -d '{}' $IC/$MI1/entradas >/dev/null; grep -c '"field":"cantidad"' $T/r) $(cod -H "$AU" -H "$J" -d '{"cantidad":1,"nota":"<b>"}' $IC/$MI1/entradas >/dev/null; grep -c '"field":"nota"' $T/r)"
probar "MV4 ajuste −2 con motivo → 201 y stock 11" "201 1" "$(cod -H "$AU" -H "$J" -d '{"cantidad":-2,"motivo":"Merma por caducidad"}' $IC/$MI1/ajustes) $(grep -c '"stockActual":11,' $T/r)"
probar "MV4 ajuste +1 → 201 y stock 12" "201 1" "$(cod -H "$AU" -H "$J" -d '{"cantidad":1,"motivo":"Conteo fisico"}' $IC/$MI1/ajustes) $(grep -c '"stockActual":12,' $T/r)"
probar "MV4 ajuste sin motivo → 422 en motivo; con cantidad 0 → 422 en cantidad" "1 1" "$(cod -H "$AU" -H "$J" -d '{"cantidad":-1}' $IC/$MI1/ajustes >/dev/null; grep -c '"field":"motivo"' $T/r) $(cod -H "$AU" -H "$J" -d '{"cantidad":0,"motivo":"X"}' $IC/$MI1/ajustes >/dev/null; grep -c '"field":"cantidad"' $T/r)"
probar "entrada a un insumo inexistente → 404" 404 "$(cod -H "$AU" -H "$J" -d '{"cantidad":1}' $IC/0193f1c2-0000-7000-8000-000000000000/entradas)"
reiniciar_limites
probar "programar 10 sondas (apartado 10, disponible 2) → 201" 201 "$(cod -H "$AU" -H "$J" -d "$(cir $(dia 50) 09:00 10:00 11:00 12:00 "" "{\"insumoId\":\"$MI1\",\"piezas\":10}" "")" $CI)"
QX=$(id1); QXF=$(folio)
probar "MV5 ajuste −3 (12 en stock, 10 apartadas) → 409 con lo que hay y lo apartado" 1 "$(cod -H "$AU" -H "$J" -d '{"cantidad":-3,"motivo":"Merma"}' $IC/$MI1/ajustes >/dev/null; grep -c '"code":"STOCK_INSUFICIENTE","message":"No alcanza el stock de Sonda Nelaton 12 fr: hay 12 y 10 est[^"]*n apartadas en cirug[^"]*as programadas; se quieren restar 3","details":\[{"field":"cantidad","message":"No alcanza' $T/r)"
probar "MV5 ajuste −13 → 409 (quedaría negativo) y el stock sigue en 12" "409 1" "$(cod -H "$AU" -H "$J" -d '{"cantidad":-13,"motivo":"Merma"}' $IC/$MI1/ajustes) $(cod -H "$AU" $IC/$MI1 >/dev/null; grep -c '"stockActual":12,' $T/r)"
probar "MV6 iniciar la entrega → 200" 200 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$QX/entrega/inicio)"
QI=$(grep -oE '"id":"[^"]+","tipo":"INSUMO"' $T/r | cut -d'"' -f4)
probar "MV6 Salida −10 con la cirugía (folio) y saldo 2" 1 "$(movs $MI1; grep -cE "^\{\"data\":\[\{\"id\":\"[^\"]+\",\"insumoId\":\"$MI1\",[^}]*\"tipo\":\"SALIDA\",\"cantidad\":-10,\"saldo\":2,\"cirugiaId\":\"$QX\",\"folio\":\"$QXF\",\"nota\":null" $T/r)"
cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true}' $CI/$QX/revision/entrega/items/$QI >/dev/null
cod -H "$AU" -H "$J" -d '{"recibe":"Juan Perez"}' $CI/$QX/entrega/confirmacion >/dev/null
cod -H "$AU" -H "$J" -d '{}' $CI/$QX/devolucion/inicio >/dev/null
QD=$(grep -oE '"id":"[^"]+","tipo":"INSUMO"' $T/r | cut -d'"' -f4)
cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true,"retornados":4}' $CI/$QX/revision/devolucion/items/$QD >/dev/null
probar "MV7 confirmar la devolución con 4 retornadas → 200" 200 "$(cod -H "$AU" -H "$J" -d '{"entrega":"Luis Mora"}' $CI/$QX/devolucion/confirmacion)"
probar "MV7 Retorno +4 con la cirugía y saldo 6" 1 "$(movs $MI1; grep -cE "^\{\"data\":\[\{\"id\":\"[^\"]+\",\"insumoId\":\"$MI1\",[^}]*\"tipo\":\"RETORNO\",\"cantidad\":4,\"saldo\":6,\"cirugiaId\":\"$QX\",\"folio\":\"$QXF\"" $T/r)"
probar "MV8 la ficha: stock 6, entradas 13, usadas 6 (10 − 4), estado OK" 1 "$(cod -H "$AU" $IC/$MI1 >/dev/null; grep -c '"stockActual":6,"stockMinimo":5,.*"entradas":13,"usadas":6,"estado":"OK"' $T/r)"
movs $MI1 "?pageSize=2"; N1=$(grep -o '"tipo":' $T/r | wc -l | tr -d ' '); P1=$(grep -c '^{"data":\[{[^}]*"tipo":"RETORNO"' $T/r); C1=$(grep -oE '"nextCursor":"[^"]+"' $T/r | cut -d'"' -f4)
movs $MI1 "?pageSize=2&cursor=$C1"; N2=$(grep -o '"tipo":' $T/r | wc -l | tr -d ' '); C2=$(grep -oE '"nextCursor":"[^"]+"' $T/r | cut -d'"' -f4)
movs $MI1 "?pageSize=2&cursor=$C2"; N3=$(grep -o '"tipo":' $T/r | wc -l | tr -d ' ')
probar "MV8 paginado de 2 en 2: 6 movimientos (el retorno primero, la carga al final) y la última página sin cursor" "2 1 2 2 1 1" "$N1 $P1 $N2 $N3 $(grep -c '"nota":"Carga inicial","fecha":"[^"]*","usuario":"[^"]*","metodo":null}],"meta":{"pageSize":2,"nextCursor":null}' $T/r) $([ -n "$C1" ] && [ -n "$C2" ] && [ "$C1" != "$C2" ] && echo 1)"
probar "cursor inválido y pageSize 0 → 422 en cada uno" "1 1" "$(movs $MI1 "?cursor=xyz"; grep -c '"field":"cursor"' $T/r) $(movs $MI1 "?pageSize=0"; grep -c '"field":"pageSize"' $T/r)"
probar "movimientos de un insumo inexistente → 404" 404 "$(cod -H "$AU" $IC/0193f1c2-0000-7000-8000-000000000000/movimientos)"
reiniciar_limites
probar "MV11 últimos movimientos: el más reciente primero (el retorno)" 1 "$(cod -H "$AU" $MO >/dev/null; grep -c "^{\"data\":\[{\"id\":\"[^\"]*\",\"insumoId\":\"$MI1\",[^}]*\"tipo\":\"RETORNO\"" $T/r)"
probar "MV11 filtro tipo=SALIDA: la de la cirugía con clave, descripción, folio y usuario; solo salidas" "1 0" "$(cod -H "$AU" "$MO?tipo=SALIDA" >/dev/null; grep -c "\"insumoId\":\"$MI1\",\"clave\":\"$MCL\",\"descripcion\":\"Sonda Nelaton 12 fr\",\"tipo\":\"SALIDA\",\"cantidad\":-10,\"saldo\":2,\"cirugiaId\":\"$QX\",\"folio\":\"$QXF\",\"nota\":null,\"fecha\":\"[^\"]*\",\"usuario\":\"[^\"]\+\"" $T/r) $(grep -oE '"tipo":"[A-Z]+"' $T/r | grep -vc SALIDA)"
probar "MV11 desde y hasta hoy incluye las de hoy; desde mañana, ninguna" "1 0" "$(cod -H "$AU" "$MO?desde=$HOY&hasta=$HOY&pageSize=100" >/dev/null; grep -c "\"insumoId\":\"$MI1\"" $T/r) $(cod -H "$AU" "$MO?desde=$(dia 1)" >/dev/null; grep -c '"tipo":' $T/r)"
probar "MV11 tipo fuera de la lista y hasta antes de desde → 422" "422 422" "$(cod -H "$AU" "$MO?tipo=CONSUMO") $(cod -H "$AU" "$MO?desde=$HOY&hasta=$AYER")"
cod -H "$AU" -H "$J" -d "{\"descripcion\":\"Fibra laser 550\",\"unidad\":\"PIEZA\",\"precio\":900,\"stockActual\":1,\"stockMinimo\":3,\"tipoMaterialId\":\"$TMF\"}" $IC >/dev/null; MFC=$(grep -oE '"clave":"INS-[0-9]+"' $T/r | cut -d'"' -f4)
probar "MV10 SIN + BOLSAS trae la bolsa; SIN con q=Nelaton, ninguno" "1 0" "$(cod -H "$AU" "$IC?estado=SIN&tipoMaterialId=$TMB" >/dev/null; grep -c "\"id\":\"$MB\"" $T/r) $(cod -H "$AU" "$IC?estado=SIN&q=Nelaton" >/dev/null; total)"
probar "MV10 BAJO + FIBRAS: solo la fibra (estado BAJO); OK + SONDAS incluye la sonda" "1 1 1" "$(cod -H "$AU" "$IC?estado=BAJO&tipoMaterialId=$TMF" >/dev/null; total) $(grep -c '"estado":"BAJO"' $T/r) $(cod -H "$AU" "$IC?estado=OK&tipoMaterialId=$TMS" >/dev/null; grep -c "\"id\":\"$MI1\"" $T/r)"
probar "MV10 estado fuera de la lista o tipo mal formado → 422" "422 422" "$(cod -H "$AU" "$IC?estado=MEDIO") $(cod -H "$AU" "$IC?tipoMaterialId=abc")"
L_TOT=$(cod -H "$AU" $IC >/dev/null; total); L_BAJO=$(cod -H "$AU" "$IC?estado=BAJO" >/dev/null; total); L_SIN=$(cod -H "$AU" "$IC?estado=SIN" >/dev/null; total)
probar "MV9 resumen del inventario → 200" 200 "$(cod -H "$AU" $INV)"
probar "MV9 activos, bajo mínimo y sin stock cuadran con el listado" "$L_TOT $L_BAJO $L_SIN" "$(num '"insumos":[0-9]+') $(num '"bajoMinimo":\{"total":[0-9]+') $(num '"sinStock":\{"total":[0-9]+')"
probar "MV9 piezas = suma del stock de los activos" "$(sel "SELECT SUM(STOCK_ACTUAL) FROM INSUMO WHERE ACTIVO = TRUE;")" "$(num '"piezas":[0-9]+')"
probar "MV9 hasta 3 claves: la fibra entre las de bajo mínimo y la bolsa entre las sin stock" "1 1 1" "$(grep -oE '"bajoMinimo":\{[^}]*\}' $T/r | grep -c "\"$MFC\"") $(grep -oE '"sinStock":\{[^}]*\}' $T/r | grep -c "\"$MBC\"") $(N=$(grep -oE '"claves":\[[^]]*\]' $T/r | head -1 | grep -o '"INS-' | wc -l); [ "$N" -le 3 ] && echo 1)"
probar "MV9 retornadas y llevadas del mes (desde el día 1) cuadran con los movimientos" "$(date +%Y-%m)-01 $(sel "SELECT COALESCE(SUM(CANTIDAD), 0) FROM MOVIMIENTO_INSUMO WHERE TIPO = 'RETORNO';") $(sel "SELECT COALESCE(-SUM(CANTIDAD), 0) FROM MOVIMIENTO_INSUMO WHERE TIPO = 'SALIDA';")" "$(grep -oE '"desde":"[0-9-]+"' $T/r | cut -d'"' -f4) $(num '"retornadas":[0-9]+') $(num '"llevadas":[0-9]+')"
probar "el CHECK de la base rechaza una salida positiva" 1 "$(printf "INSERT INTO MOVIMIENTO_INSUMO (ID, INSUMO_ID, TIPO, CANTIDAD, SALDO, FECHA) SELECT FIRST 1 GEN_UUID(), ID, 'SALIDA', 1, 0, CURRENT_TIMESTAMP FROM INSUMO;\nROLLBACK;\n" | sql 2>&1 | grep -c CK_MOVIMIENTO_INSUMO_SIGNO)"
probar "el Doctor no ve movimientos ni el resumen ni registra entradas o ajustes → 403" "403 403 403 403 403" "$(cod -H "$MU" $IC/$MI1/movimientos) $(cod -H "$MU" $MO) $(cod -H "$MU" $INV) $(cod -H "$MU" -H "$J" -d '{"cantidad":1}' $IC/$MI1/entradas) $(cod -H "$MU" -H "$J" -d '{"cantidad":1,"motivo":"X"}' $IC/$MI1/ajustes)"

reiniciar_limites
echo "Gastos (GA1–GA12)"
GC=$F/api/v1/gastos; CG=$F/api/v1/categorias-gasto
CGT=$(cid $CG transporte); CGP=$(cid $CG personal); CGO=$(cid $CG otro)
FG=$(dia 45)
# gasto cirugía concepto categoríaId monto [extra]
gasto() { echo "{\"cirugiaId\":\"$1\",\"concepto\":\"$2\",\"categoriaId\":\"$3\",\"monto\":$4,\"fecha\":\"$FG\"${5:-}}"; }
probar "cirugía del doctor con 2 sondas (\$100) → 201 y acepta gastos" "201 1" "$(cod -H "$AU" -H "$J" -d "$(DOCTOR=$DS cir $FG 09:00 10:00 11:00 12:00 "" "{\"insumoId\":\"$MI1\",\"piezas\":2}" "")" $CI) $(grep -c '"aceptaGastos":true' $T/r)"
GX=$(id1); GXF=$(folio)
probar "GA1 gasto cobrable → 201 con folio, procedimiento, estado, categoría y quién lo registró" 1 "$(cod -H "$AU" -H "$J" -d "$(gasto $GX 'Traslado de equipo' $CGT 350.5 ',"cobrable":true')" $GC >/dev/null; grep -cE "^\{\"data\":\{\"id\":\"[^\"]+\",\"cirugiaId\":\"$GX\",\"folio\":\"$GXF\",\"procedimiento\":\"Colecistectomia\",\"estadoCirugia\":\"PROGRAMADA\",\"concepto\":\"Traslado de equipo\",\"categoria\":\{\"id\":\"$CGT\",\"nombre\":\"Transporte / log[^\"]*stica\"\},\"monto\":350.5,\"fecha\":\"$FG\",\"cobrable\":true,\"registradoPor\":\"[^\"]+\",\"creadoEn\":\"[^\"]+\",\"actualizadoEn\":\"[^\"]+\"\}\}$" $T/r)"
GG1=$(id1)
probar "GA1 gasto interno (cobrable false por defecto) → 201" "201 1" "$(cod -H "$AU" -H "$J" -d "$(gasto $GX 'Viaticos del tecnico' $CGP 200)" $GC) $(grep -c '"cobrable":false' $T/r)"
GG2=$(id1)
probar "GA2 monto 0, negativo o con 3 decimales → 422 en monto" "1 1 1" "$(cod -H "$AU" -H "$J" -d "$(gasto $GX X $CGO 0)" $GC >/dev/null; grep -c '"field":"monto"' $T/r) $(cod -H "$AU" -H "$J" -d "$(gasto $GX X $CGO -5)" $GC >/dev/null; grep -c '"field":"monto"' $T/r) $(cod -H "$AU" -H "$J" -d "$(gasto $GX X $CGO 1.005)" $GC >/dev/null; grep -c '"field":"monto"' $T/r)"
probar "sin cirugía o con una inexistente → 422 en cirugiaId" "1 1" "$(cod -H "$AU" -H "$J" -d "{\"concepto\":\"X\",\"categoriaId\":\"$CGO\",\"monto\":1,\"fecha\":\"2026-12-01\"}" $GC >/dev/null; grep -c '"field":"cirugiaId"' $T/r) $(cod -H "$AU" -H "$J" -d "$(gasto 0193f1c2-0000-7000-8000-000000000000 X $CGO 1)" $GC >/dev/null; grep -c '"field":"cirugiaId"' $T/r)"
probar "sin categoría, concepto vacío y fecha mala → 422 en cada uno; categoría inexistente → 422" "1 1 1 1" "$(cod -H "$AU" -H "$J" -d "{\"cirugiaId\":\"$GX\",\"concepto\":\"\",\"monto\":1,\"fecha\":\"01-12-2026\"}" $GC >/dev/null; grep -c '"field":"categoriaId"' $T/r) $(grep -c '"field":"concepto"' $T/r) $(grep -c '"field":"fecha"' $T/r) $(cod -H "$AU" -H "$J" -d "$(gasto $GX X 0193f1c2-0000-7000-8000-000000000000 1)" $GC >/dev/null; grep -c '"field":"categoriaId","message":"Elige una categor[^"]* de gasto activa"' $T/r)"
reiniciar_limites
probar "GA3 la ficha suma el cobrable como renglón GASTO a la inicial (100 + 350.5)" 1 "$(cod -H "$AU" $CI/$GX >/dev/null; grep -c '"cotizacionInicial":{"conceptos":\[{"tipo":"INSUMO",[^}]*"importe":100},{"tipo":"GASTO","equipoId":null,"insumoId":null,"descripcion":"Traslado de equipo","unidad":"SERVICIO","cantidad":1,"precioUnitario":350.5,"importe":350.5}\],"total":450.5}' $T/r)"
probar "GA4 el interno no es renglón; GA5 gastos ligados y ganancia estimada (450.5 − 550.5)" "1 1" "$(grep -o '"tipo":"GASTO"' $T/r | wc -l | tr -d ' ') $(grep -c '"aceptaGastos":true,"gastos":\[{.*},{.*}\],"economico":{"cotizacion":450.5,"gastos":550.5,"cobrables":350.5,"ganancia":-100,"tipo":"ESTIMADA"}}}$' $T/r)"
probar "el listado de cirugías suma el cobrable al total" 1 "$(cod -H "$AU" "$CI?q=$GXF" >/dev/null; grep -c '"total":450.5' $T/r)"
probar "GA10 el Doctor ve el cobrable como renglón de su cotización" 1 "$(cod -H "$MU" $MI/cirugias/$GX >/dev/null; grep -c '"cotizacionInicial":{"conceptos":\[{"descripcion":"Sonda Nelaton 12 fr","cantidad":2,"unidad":"PIEZA","importe":100},{"descripcion":"Traslado de equipo","cantidad":1,"unidad":"SERVICIO","importe":350.5}\],"total":450.5}' $T/r)"
probar "GA10 el Doctor no ve el gasto interno, los gastos ni la ganancia" 0 "$(grep -c 'Viaticos\|ganancia\|"gastos"\|economico\|"cobrable"' $T/r)"
probar "GA6 editar el interno a 100 → 200; ganancia 0" "200 1" "$(cod -X PUT -H "$AU" -H "$J" -d "$(gasto $GX 'Viaticos del tecnico' $CGP 100)" $GC/$GG2) $(cod -H "$AU" $CI/$GX >/dev/null; grep -c '"economico":{"cotizacion":450.5,"gastos":450.5,"cobrables":350.5,"ganancia":0,"tipo":"ESTIMADA"}' $T/r)"
probar "GA6 borrar el interno → 204; ganancia 100" "204 1" "$(cod -X DELETE -H "$AU" $GC/$GG2) $(cod -H "$AU" $CI/$GX >/dev/null; grep -c '"economico":{"cotizacion":450.5,"gastos":350.5,"cobrables":350.5,"ganancia":100,"tipo":"ESTIMADA"}' $T/r)"
probar "borrar otra vez o un id mal formado → 404" "404 404" "$(cod -X DELETE -H "$AU" $GC/$GG2) $(cod -X DELETE -H "$AU" $GC/abc)"
reiniciar_limites
cod -H "$AU" -H "$J" -d '{}' $CI/$GX/entrega/inicio >/dev/null
GE=$(grep -oE '"id":"[^"]+","tipo":"(EQUIPO|INSUMO|PERSONAL)"' $T/r | cut -d'"' -f4)
probar "GA1 En entrega todavía se registra un gasto → 201 y la ficha acepta gastos" "201 1" "$(cod -H "$AU" -H "$J" -d "$(gasto $GX 'Lavado de material' $CGO 10)" $GC) $(GG3=$(id1); cod -H "$AU" $CI/$GX >/dev/null; grep -c '"estado":"EN_ENTREGA".*"aceptaGastos":true' $T/r)"
GG3=$(cod -H "$AU" "$GC?q=lavado" >/dev/null; id1)
for i in $GE; do cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true}' $CI/$GX/revision/entrega/items/$i >/dev/null; done
cod -H "$AU" -H "$J" -d '{"recibe":"Juan Perez"}' $CI/$GX/entrega/confirmacion >/dev/null
probar "GA7 En hospital la cotización queda congelada: alta → 409 GASTOS_CERRADOS y la ficha ya no acepta gastos" "409 1 1" "$(cod -H "$AU" -H "$J" -d "$(gasto $GX X $CGO 1)" $GC) $(grep -c '"code":"GASTOS_CERRADOS","message":"La cirug[^"]* est[^"]* En hospital: sus gastos ya no se pueden cambiar (la cotizaci[^"]*n est[^"]* congelada)"' $T/r) $(cod -H "$AU" $CI/$GX >/dev/null; grep -c '"aceptaGastos":false' $T/r)"
cod -H "$AU" -H "$J" -d '{}' $CI/$GX/devolucion/inicio >/dev/null
GD=$(grep -oE '"id":"[^"]+","tipo":"INSUMO"' $T/r | cut -d'"' -f4)
cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true,"retornados":1}' $CI/$GX/revision/devolucion/items/$GD >/dev/null
probar "GA3 con la devolución, la final lleva el cobrable (50 + 350.5) y la ganancia es neta (400.5 − 360.5)" "1 1" "$(cod -H "$AU" -H "$J" -d '{"entrega":"Luis Mora"}' $CI/$GX/devolucion/confirmacion >/dev/null; grep -c '"cotizacionFinal":{"conceptos":\[{"tipo":"INSUMO",[^}]*"cantidad":1,[^}]*"importe":50},{"tipo":"GASTO",[^}]*"importe":350.5}\],"total":400.5}' $T/r) $(grep -c '"economico":{"cotizacion":400.5,"gastos":360.5,"cobrables":350.5,"ganancia":40,"tipo":"NETA"}' $T/r)"
probar "GA10 el Doctor también ve el cobrable en su final" 1 "$(cod -H "$MU" $MI/cirugias/$GX >/dev/null; grep -c '"cotizacionFinal":{"conceptos":\[{"descripcion":"Sonda Nelaton 12 fr","cantidad":1,"unidad":"PIEZA","importe":50},{"descripcion":"Traslado de equipo","cantidad":1,"unidad":"SERVICIO","importe":350.5}\],"total":400.5}' $T/r)"
probar "GA7 en Devuelta → 409; cerrar → 200" "409 200" "$(cod -H "$AU" -H "$J" -d "$(gasto $GX X $CGO 1)" $GC) $(cod -H "$AU" -H "$J" -d '{}' $CI/$GX/cierre)"
probar "GA7 en Cerrada: alta, edición y borrado → 409" "409 409 409" "$(cod -H "$AU" -H "$J" -d "$(gasto $GX X $CGO 1)" $GC) $(cod -X PUT -H "$AU" -H "$J" -d "$(gasto $GX X $CGO 1)" $GC/$GG1) $(cod -X DELETE -H "$AU" $GC/$GG1)"
cod -H "$AU" -H "$J" -d "$(cir $(dia 46) 09:00 10:00 11:00 12:00 "" "" "")" $CI >/dev/null; GK=$(id1)
probar "GA7 en Cancelada → 409" "200 409" "$(cod -H "$AU" -H "$J" -d '{}' $CI/$GK/cancelacion) $(cod -H "$AU" -H "$J" -d "$(gasto $GK X $CGO 1)" $GC)"
reiniciar_limites
probar "GA8 listado de la cirugía: 2 gastos, el más reciente primero" "2 1" "$(cod -H "$AU" "$GC?cirugiaId=$GX" >/dev/null; grep -o '"concepto":' $T/r | wc -l | tr -d ' ') $(grep -c "^{\"data\":\[{\"id\":\"$GG3\"" $T/r)"
probar "GA8 búsqueda por folio y por concepto" "2 1" "$(cod -H "$AU" "$GC?q=$GXF" >/dev/null; grep -o '"concepto":' $T/r | wc -l | tr -d ' ') $(cod -H "$AU" "$GC?q=lavado" >/dev/null; grep -o '"concepto":' $T/r | wc -l | tr -d ' ')"
probar "GA8 filtros por categoría y cobrable" "1 1" "$(cod -H "$AU" "$GC?cirugiaId=$GX&categoriaId=$CGT" >/dev/null; grep -o '"concepto":' $T/r | wc -l | tr -d ' ') $(cod -H "$AU" "$GC?cirugiaId=$GX&cobrable=true" >/dev/null; grep -o '"concepto":' $T/r | wc -l | tr -d ' ')"
probar "GA8 periodo: el día de los gastos trae 2; el siguiente, ninguno" "2 0" "$(cod -H "$AU" "$GC?desde=$FG&hasta=$FG" >/dev/null; grep -o '"concepto":' $T/r | wc -l | tr -d ' ') $(cod -H "$AU" "$GC?desde=$(dia 46)" >/dev/null; grep -o '"concepto":' $T/r | wc -l | tr -d ' ')"
cod -H "$AU" "$GC?cirugiaId=$GX&pageSize=1" >/dev/null; GCUR=$(grep -oE '"nextCursor":"[^"]+"' $T/r | cut -d'"' -f4)
probar "GA8 paginado de 1: con cursor y luego fin" "1 1" "$([ -n "$GCUR" ] && echo 1) $(cod -H "$AU" "$GC?cirugiaId=$GX&pageSize=1&cursor=$GCUR" >/dev/null; grep -c "^{\"data\":\[{\"id\":\"$GG1\".*\],\"meta\":{\"pageSize\":1,\"nextCursor\":null}}$" $T/r)"
probar "filtros mal escritos → 422 en cobrable, categoriaId, cirugiaId y desde" 4 "$(cod -H "$AU" "$GC?cobrable=si&categoriaId=X&cirugiaId=abc&desde=2026-13-01" >/dev/null; grep -oE '"field":"(cobrable|categoriaId|cirugiaId|desde)"' $T/r | wc -l | tr -d ' ')"
probar "GA8 resumen del día: total 360.5, 2 gastos y la cirugía con 100 %" 1 "$(cod -H "$AU" "$GC/resumen?desde=$FG&hasta=$FG" >/dev/null; grep -c "^{\"data\":{\"desde\":\"$FG\",\"hasta\":\"$FG\",\"total\":360.5,\"numero\":2,\"porCirugia\":\[{\"cirugiaId\":\"$GX\",\"folio\":\"$GXF\",\"procedimiento\":\"Colecistectomia\",\"total\":360.5,\"numero\":2,\"porcentaje\":100}\]}}$" $T/r)"
probar "GA8 resumen sin fechas: el mes en curso" "200 1" "$(cod -H "$AU" $GC/resumen) $(grep -c "\"desde\":\"$(date +%Y-%m)-01\"" $T/r)"
probar "resumen con hasta antes de desde → 422" 422 "$(cod -H "$AU" "$GC/resumen?desde=$FG&hasta=$HOY")"
probar "GA11 el Doctor no entra a gastos → 403" "403 403 403 403" "$(cod -H "$MU" $GC) $(cod -H "$MU" $GC/resumen) $(cod -H "$MU" -H "$J" -d "$(gasto $GX X $CGO 1)" $GC) $(cod -X DELETE -H "$MU" $GC/$GG3)"
probar "el CHECK de la base rechaza un monto 0" 1 "$(printf "UPDATE GASTO SET MONTO = 0;\nROLLBACK;\n" | sql 2>&1 | grep -c CK_GASTO_MONTO)"
probar "MV12 tras los flujos completos, el stock = suma de movimientos en cada insumo" 0 "$(sel "SELECT COUNT(*) FROM INSUMO I WHERE I.STOCK_ACTUAL <> (SELECT COALESCE(SUM(M.CANTIDAD), 0) FROM MOVIMIENTO_INSUMO M WHERE M.INSUMO_ID = I.ID);")"
probar "MV12 y el saldo del último movimiento = stock" 0 "$(sel "SELECT COUNT(*) FROM INSUMO I WHERE EXISTS (SELECT 1 FROM MOVIMIENTO_INSUMO M WHERE M.INSUMO_ID = I.ID) AND I.STOCK_ACTUAL <> (SELECT FIRST 1 M.SALDO FROM MOVIMIENTO_INSUMO M WHERE M.INSUMO_ID = I.ID ORDER BY M.FECHA DESC, M.ID DESC);")"

reiniciar_limites
echo "Tipos de material y categorías de gasto"
probar "los 5 tipos iniciales" "1 1 1 1 1" "$(cod -H "$AU" "$TM?pageSize=100" >/dev/null; for n in Sondas Bolsas 'Irrigaci[^"]*n' Fibras Otro; do grep -c "\"nombre\":\"$n\"" $T/r; done | tr '\n' ' ' | sed 's/ $//')"
probar "las 5 categorías iniciales" "1 1 1 1 1" "$(cod -H "$AU" "$CG?pageSize=100" >/dev/null; for n in 'Personal / honorarios' 'Transporte / log[^"]*stica' Infraestructura Mantenimiento Otro; do grep -c "\"nombre\":\"$n\"" $T/r; done | tr '\n' ' ' | sed 's/ $//')"
probar "ligados: Sondas tiene insumos; Transporte, gastos" "1 1" "$(cod -H "$AU" $TM/$TMS >/dev/null; grep -c '"ligados":[1-9]' $T/r) $(cod -H "$AU" $CG/$CGT >/dev/null; grep -c '"ligados":[1-9]' $T/r)"
probar "alta de tipo → 201; repetido sin mayúsculas → 409 en nombre; vacío o con < → 422" "201 409 1 422 422" "$(cod -H "$AU" -H "$J" -d '{"nombre":"Prueba Gasas"}' $TM) $(TP0=$(id1); cod -H "$AU" -H "$J" -d '{"nombre":"PRUEBA gasas"}' $TM) $(grep -c '"field":"nombre"' $T/r) $(cod -H "$AU" -H "$J" -d '{"nombre":""}' $TM) $(cod -H "$AU" -H "$J" -d '{"nombre":"<b>"}' $TM)"
TP=$(cod -H "$AU" "$TM?q=prueba" >/dev/null; id1)
probar "editar el tipo → 200 con el nombre nuevo" "200 1" "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Prueba Gasas esteriles"}' $TM/$TP) $(grep -c '"nombre":"Prueba Gasas esteriles","ligados":0' $T/r)"
XB="\"descripcion\":\"Gasa tipo prueba\",\"unidad\":\"PIEZA\",\"precio\":1,\"stockActual\":0,\"stockMinimo\":0"
cod -H "$AU" -H "$J" -d "{$XB,\"tipoMaterialId\":\"$TP\"}" $IC >/dev/null; XI=$(id1)
probar "baja del tipo con un insumo ligado → 204" 204 "$(cod -X DELETE -H "$AU" $TM/$TP)"
probar "el insumo lo conserva con su nombre; el tipo se consulta (activo:false) pero no se lista por omisión" "1 200 0" "$(cod -H "$AU" $IC/$XI >/dev/null; grep -c "\"tipoMaterial\":{\"id\":\"$TP\",\"nombre\":\"Prueba Gasas esteriles\"}" $T/r) $(cod -H "$AU" $TM/$TP) $(cod -H "$AU" "$TM?q=prueba" >/dev/null; total)"
probar "editar el insumo conservando el tipo inactivo → 200; un alta con él → 422 en tipoMaterialId" "200 1" "$(cod -X PUT -H "$AU" -H "$J" -d "{$XB,\"tipoMaterialId\":\"$TP\"}" $IC/$XI) $(cod -H "$AU" -H "$J" -d "{$XB,\"tipoMaterialId\":\"$TP\"}" $IC >/dev/null; grep -c '"field":"tipoMaterialId"' $T/r)"
cod -H "$AU" -H "$J" -d '{"nombre":"Prueba Comida"}' $CG >/dev/null; CPR=$(id1)
cod -H "$AU" -H "$J" -d "$(cir $(dia 47) 09:00 10:00 11:00 12:00 "" "" "")" $CI >/dev/null; GZ=$(id1)
cod -H "$AU" -H "$J" -d "$(gasto $GZ 'Comida del equipo' $CPR 80)" $GC >/dev/null; GZ1=$(id1)
probar "baja de la categoría con un gasto ligado → 204" 204 "$(cod -X DELETE -H "$AU" $CG/$CPR)"
probar "el gasto la conserva; editarlo con ella → 200; un gasto nuevo con ella → 422 en categoriaId" "200 1 1" "$(cod -X PUT -H "$AU" -H "$J" -d "$(gasto $GZ 'Comida del equipo' $CPR 90)" $GC/$GZ1) $(grep -c "\"categoria\":{\"id\":\"$CPR\",\"nombre\":\"Prueba Comida\"},\"monto\":90" $T/r) $(cod -H "$AU" -H "$J" -d "$(gasto $GZ 'Otra comida' $CPR 10)" $GC >/dev/null; grep -c '"field":"categoriaId"' $T/r)"
probar "orden no permitido → 422; orden por nombre desc → 200" "422 200" "$(cod -H "$AU" "$TM?sort=ligados") $(cod -H "$AU" "$CG?sort=-nombre")"
probar "el Doctor no entra a tipos de material ni a categorías → 403" "403 403 403 403" "$(cod -H "$MU" $TM) $(cod -H "$MU" $CG) $(cod -H "$MU" -H "$J" -d '{"nombre":"X"}' $TM) $(cod -H "$MU" -H "$J" -d '{"nombre":"X"}' $CG)"

reiniciar_limites
probar "PD12 baja del usuario Doctor → 204" 204 "$(cod -X DELETE -H "$AU" $US/$UD)"
probar "PD12 su token vigente ya no ve el portal y su refresh falla" "403 401" "$(cod -H "$MU" $MI/perfil) $(renovar dr.semana)"
probar "PD12 ya no entra" 401 "$(entrar dr.semana "$ND")"
probar "PD12 el doctor queda sin acceso al portal" 1 "$(cod -H "$AU" $DC/$DS >/dev/null; grep -c '"usuario":null' $T/r)"
probar "al doctor sin usuario activo se le puede dar otro → 201" 201 "$(cod -H "$AU" -H "$J" -d "{\"usuario\":\"dr.semana.nuevo\",\"nombre\":\"Dr Semana\",\"correo\":\"dr.semana.nuevo@mail.com\",\"rol\":\"DOCTOR\",\"doctorId\":\"$DS\"}" $US)"

reiniciar_limites
echo "Lector de códigos (ES1–ES6, ES10, EB1, EB2, EB5)"
# Modelo con 2 unidades (una con serie), insumo con código de barras y otro ajeno a la cirugía.
cod -H "$AU" -H "$J" -d '{"nombre":"Arco en C","marcaModelo":"Siemens","cicloMax":50,"costoHora":700,"unidades":[{"numSerie":"arc-77","fechaAlta":"2026-01-15","usosPrevios":0},{"fechaAlta":"2026-01-15","usosPrevios":0}]}' $EC >/dev/null; EQC=$(id1)
UCLAVE=$(sel "SELECT CLAVE FROM EQUIPO_UNIDAD WHERE EQUIPO_ID = CHAR_TO_UUID('$EQC') AND NUM_SERIE IS NULL;")
cod -H "$AU" -H "$J" -d '{"descripcion":"Gasa esteril","unidad":"PIEZA","precio":10,"codigoBarras":"7502222222222","stockActual":10,"stockMinimo":0}' $IC >/dev/null; GAS=$(id1); GCL=$(grep -oE '"clave":"INS-[0-9]+"' $T/r | cut -d'"' -f4)
cod -H "$AU" -H "$J" -d '{"descripcion":"Guante ajeno","unidad":"PIEZA","precio":5,"codigoBarras":"7509999999999","stockActual":3,"stockMinimo":0}' $IC >/dev/null; GAJ=$(id1)
probar "código de barras ya usado por otro insumo → 409 en codigoBarras" 1 "$(cod -H "$AU" -H "$J" -d '{"descripcion":"Otra gasa","unidad":"PIEZA","precio":1,"codigoBarras":"7502222222222","stockActual":0,"stockMinimo":0}' $IC >/dev/null; grep -c '"code":"CONFLICT".*"field":"codigoBarras"' $T/r)"
cod -H "$AU" -H "$J" -d '{"nombre":"Tecnico Lector","puesto":"AYUDANTE"}' $TC >/dev/null; TLE=$(id1)
cod -H "$AU" -H "$J" -d "$(cir $(dia 70) 09:00 10:00 11:00 12:00 "{\"equipoId\":\"$EQC\",\"cantidad\":2}" "{\"insumoId\":\"$GAS\",\"piezas\":2}" "\"$TLE\"")" $CI >/dev/null; LX=$(id1)
probar "iniciar la entrega → 200 con 4 elementos" 1 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$LX/entrega/inicio >/dev/null; grep -c '"revisados":0,"total":4' $T/r)"
LP=$(grep -oE '"id":"[^"]+","tipo":"PERSONAL"' $T/r | cut -d'"' -f4)
ESC=$CI/$LX/revision/entrega/escaneo
esc() { cod -H "$AU" -H "$J" -d "{\"codigo\":\"$1\"}" ${2:-$ESC}; }
probar "ES1 clave de la unidad (minúsculas y espacios) → 200, revisada por escaneo con hora" "200 1" "$(esc "  $(echo $UCLAVE | tr 'A-Z' 'a-z') ") $(grep -cE "^\{\"data\":\{\"item\":\{\"id\":\"[^\"]+\",\"tipo\":\"EQUIPO\",\"nombre\":\"Arco en C\",\"clave\":\"$UCLAVE\",\"detalle\":\"Siemens\",\"llevados\":null,\"retornados\":null,\"revisado\":true,\"revisadoEn\":\"[^\"]+\",\"metodo\":\"ESCANEO\"\},\"yaRevisado\":false\}\}$" $T/r)"
probar "ES2 serie de la otra unidad → 200, revisada por escaneo" "200 1" "$(esc ARC-77) $(grep -c '"tipo":"EQUIPO".*"revisado":true,"revisadoEn":"[^"]*","metodo":"ESCANEO"},"yaRevisado":false' $T/r)"
probar "ES3 código de barras del insumo → 200, revisado por escaneo" "200 1" "$(esc 7502222222222) $(grep -c "\"tipo\":\"INSUMO\",\"nombre\":\"Gasa esteril\",\"clave\":\"$GCL\",.*\"revisado\":true,\"revisadoEn\":\"[^\"]*\",\"metodo\":\"ESCANEO\"},\"yaRevisado\":false" $T/r)"
H1=$(grep -oE '"revisadoEn":"[^"]+"' $T/r)
probar "ES5 el mismo código otra vez → 200 yaRevisado sin cambiar la hora" "200 1 1" "$(esc 7502222222222) $(grep -c '"yaRevisado":true' $T/r) $(grep -c "$H1" $T/r)"
probar "ES5 la clave del insumo ya revisado → yaRevisado" 1 "$(esc $GCL >/dev/null; grep -c '"yaRevisado":true' $T/r)"
probar "ES4 código de otro insumo → 422 CODIGO_AJENO en codigo" 1 "$(esc 7509999999999 >/dev/null; grep -c '"code":"CODIGO_AJENO","message":"El c[^"]*digo 7509999999999 no pertenece a esta entrega","details":\[{"field":"codigo","message":"El c[^"]*digo 7509999999999 no pertenece a esta entrega"}\]' $T/r)"
probar "ES4 unidad de otra cirugía o código inexistente → 422" "422 422" "$(esc $(sel "SELECT FIRST 1 CLAVE FROM EQUIPO_UNIDAD WHERE EQUIPO_ID <> CHAR_TO_UUID('$EQC');")) $(esc 'NO-EXISTE')"
probar "ES10 el nombre del técnico no es un código → 422 CODIGO_AJENO" 1 "$(esc 'Tecnico Lector' >/dev/null; grep -c '"code":"CODIGO_AJENO"' $T/r)"
probar "ES4 nada cambió: 3 de 4 revisados" 1 "$(cod -H "$AU" $CI/$LX/revision/entrega >/dev/null; grep -c '"revisados":3,"total":4' $T/r)"
probar "código vacío o sin campo → 422 en codigo" "1 1" "$(esc '   ' >/dev/null; grep -c '"field":"codigo"' $T/r) $(cod -H "$AU" -H "$J" -d '{}' $ESC >/dev/null; grep -c '"field":"codigo"' $T/r)"
probar "ES10 el personal se marca a mano: método MANUAL" 1 "$(cod -X PUT -H "$AU" -H "$J" -d '{"revisado":true}' $CI/$LX/revision/entrega/items/$LP >/dev/null; grep -c '"tipo":"PERSONAL".*"revisado":true,"revisadoEn":"[^"]*","metodo":"MANUAL"}' $T/r)"
probar "la revisión expone el método: 3 por escaneo y 1 manual" "3 1" "$(cod -H "$AU" $CI/$LX/revision/entrega >/dev/null; grep -o '"metodo":"ESCANEO"' $T/r | wc -l | tr -d ' ') $(grep -o '"metodo":"MANUAL"' $T/r | wc -l | tr -d ' ')"
probar "escaneo en una devolución sin iniciar → 404" 404 "$(esc ARC-77 $CI/$LX/revision/devolucion/escaneo)"
reiniciar_limites
probar "confirmar la entrega → 200" 200 "$(cod -H "$AU" -H "$J" -d '{"recibe":"Ana Lopez"}' $CI/$LX/entrega/confirmacion)"
probar "ES6 escanear en la entrega ya confirmada → 409" 409 "$(esc ARC-77)"
cod -H "$AU" -H "$J" -d '{}' $CI/$LX/devolucion/inicio >/dev/null
probar "devolución: la serie marca la unidad por escaneo" 1 "$(esc arc-77 $CI/$LX/revision/devolucion/escaneo >/dev/null; grep -c '"tipo":"EQUIPO".*"metodo":"ESCANEO"},"yaRevisado":false' $T/r)"
probar "ES4 devolución: código ajeno dice «esta devolución»" 1 "$(esc 7509999999999 $CI/$LX/revision/devolucion/escaneo >/dev/null; grep -c 'no pertenece a esta devoluci' $T/r)"
probar "etapa inexistente → 404" 404 "$(esc ARC-77 $CI/$LX/revision/otra/escaneo)"
probar "EB1 insumo por código de barras → 200 con la forma de la ficha" 1 "$(cod -H "$AU" $IC/por-codigo/7502222222222 >/dev/null; grep -c "^{\"data\":{\"id\":\"$GAS\",\"clave\":\"$GCL\",\"descripcion\":\"Gasa esteril\".*\"codigoBarras\":\"7502222222222\"" $T/r)"
probar "EB1 por clave en minúsculas → el mismo insumo" 1 "$(cod -H "$AU" $IC/por-codigo/$(echo $GCL | tr 'A-Z' 'a-z') >/dev/null; grep -c "\"id\":\"$GAS\"" $T/r)"
probar "EB1 entrada por escaneo → 201 y stock 13 (10 − 2 + 5)" "201 1" "$(cod -H "$AU" -H "$J" -d '{"cantidad":5,"metodo":"ESCANEO"}' $IC/$GAS/entradas) $(grep -c '"stockActual":13,' $T/r)"
probar "EB5 el movimiento guarda el método ESCANEO" 1 "$(movs $GAS; grep -cE '^\{"data":\[\{[^}]*"tipo":"ENTRADA","cantidad":5,[^}]*"metodo":"ESCANEO"\}' $T/r)"
probar "EB5 la salida de la cirugía no lleva método" 1 "$(grep -cE '"tipo":"SALIDA",[^}]*"metodo":null\}' $T/r)"
probar "EB5 en los últimos movimientos también" 1 "$(cod -H "$AU" "$MO?tipo=ENTRADA" >/dev/null; grep -cE "^\{\"data\":\[\{[^}]*\"insumoId\":\"$GAS\",[^}]*\"metodo\":\"ESCANEO\"\}" $T/r)"
probar "entrada con método inválido → 422 en metodo" 1 "$(cod -H "$AU" -H "$J" -d '{"cantidad":1,"metodo":"OTRO"}' $IC/$GAS/entradas >/dev/null; grep -c '"field":"metodo"' $T/r)"
probar "EB2 código desconocido → 404" 404 "$(cod -H "$AU" $IC/por-codigo/0000000000000)"
cod -X DELETE -H "$AU" $IC/$GAJ >/dev/null
probar "EB2 código de un insumo dado de baja → 404" 404 "$(cod -H "$AU" $IC/por-codigo/7509999999999)"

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
probar "ES rol Doctor no escanea ni busca insumos por código → 403" "403 403" "$(cod -H "Authorization: Bearer $AD" -H "$J" -d '{"codigo":"X"}' $CI/$XID/revision/entrega/escaneo) $(cod -H "Authorization: Bearer $AD" $IC/por-codigo/X)"
probar "MT13 rol Doctor no ve la ficha de equipo → 403" 403 "$(cod -H "Authorization: Bearer $AD" $EC/$EQB/ficha)"
probar "MT13 rol Doctor no ve el historial de mantenimiento → 403" 403 "$(cod -H "Authorization: Bearer $AD" $UN/$B1/mantenimientos)"
probar "MT13 rol Doctor no registra mantenimientos → 403" 403 "$(cod -H "Authorization: Bearer $AD" -H "$J" -d "{\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\",\"responsable\":\"Taller Medico\"}" $UN/$B1/mantenimientos)"
probar "MT13 rol Doctor no envía a mantenimiento → 403" 403 "$(cod -H "Authorization: Bearer $AD" -H "$J" -d "{\"regresoEstimado\":\"$R5\"}" $UN/$B1/envio-mantenimiento)"
probar "DB rol Doctor no ve el dashboard → 403" 403 "$(cod -H "Authorization: Bearer $AD" $DB)"
probar "AG rol Doctor no ve la agenda → 403" 403 "$(cod -H "Authorization: Bearer $AD" "$AGS")"
probar "PD rol Doctor sin doctor vinculado en su portal → 403" 403 "$(cod -H "Authorization: Bearer $AD" $F/api/v1/mi/perfil)"
probar "ruta inexistente de la API sigue en 404" 404 "$(cod -H "$AU" $F/api/v1/no-existe)"
probar "refresh con la cookie (recarga de página)" 200 "$(curl -s -b $T/c -c $T/c -o $T/r -w '%{http_code}' -X POST $F/api/v1/auth/refresh)"
probar "logout → 204" 204 "$(curl -s -b $T/c -c $T/c -o /dev/null -w '%{http_code}' -X POST $F/api/v1/auth/logout)"
probar "refresh tras logout → 401" 401 "$(curl -s -b $T/c -o /dev/null -w '%{http_code}' -X POST $F/api/v1/auth/refresh)"

echo "Reportes y línea de tiempo (LT1–LT3, RP2–RP5)"
RPT=$F/api/v1/reportes/resumen; FR=2031-03-10
cod -H "$AU" -H "$J" -d "${CUERPO_H/Angeles/Reporte}" $HC >/dev/null; HR=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Dr. Reporte","correo":"reporte@mail.com"}' $DC >/dev/null; DR=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Monitor Reporte","marcaModelo":"Mindray","cicloMax":10,"requierePurga":false,"costoHora":100,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":0},{"fechaAlta":"2026-01-15","usosPrevios":0}]}' $EC >/dev/null; EQR=$(id1)
RCL=$(grep -oE '"clave":"EQ-[0-9]+"' $T/r | head -1 | cut -d'"' -f4); RU1=$(uid $RCL-01); RU2=$(uid $RCL-02)
cod -H "$AU" -H "$J" -d "$(cs $HR $DR $FR "{\"equipoId\":\"$EQR\",\"cantidad\":1}" "")" $CI >/dev/null; R1=$(id1); R1F=$(folio)
cod -H "$AU" -H "$J" -d "$(cs $HR $DR $FR "{\"equipoId\":\"$EQR\",\"cantidad\":1}" "")" $CI >/dev/null; R2=$(id1); R2F=$(folio)
probar "cancelar la segunda → 200" 200 "$(cod -H "$AU" -H "$J" -d '{}' $CI/$R2/cancelacion)"
cod -H "$AU" -H "$J" -d "{\"cirugiaId\":\"$R1\",\"concepto\":\"Traslado reporte\",\"categoriaId\":\"$CGT\",\"monto\":50,\"fecha\":\"$FR\",\"cobrable\":true}" $GC >/dev/null
cod -H "$AU" -H "$J" -d "{\"cirugiaId\":\"$R1\",\"concepto\":\"Viaticos reporte\",\"categoriaId\":\"$CGP\",\"monto\":30,\"fecha\":\"$FR\"}" $GC >/dev/null
LT="$EC/$EQR/linea-tiempo"
probar "LT1 línea de tiempo → 200: unidad 01 con su renta (folio, estado, ventana) y sin la cancelada" "200 1 0" "$(cod -H "$AU" "$LT?desde=2031-03-09&hasta=2031-03-15") $(grep -c "\"unidades\":\[{\"id\":\"$RU1\",\"clave\":\"$RCL-01\",\"servicio\":{\"estado\":\"ACTIVA\",\"desde\":null,\"regreso\":null,\"motivo\":null},\"rentas\":\[{\"cirugiaId\":\"$R1\",\"folio\":\"$R1F\",\"estado\":\"PROGRAMADA\",\"hospital\":\"Hospital Reporte Pachuca\",\"entrega\":\"${FR}T06:00\",\"devolucion\":\"${FR}T08:00\"}\],\"mantenimientos\":\[\]},{\"id\":\"$RU2\",\"clave\":\"$RCL-02\",[^]]*\"rentas\":\[\]" $T/r) $(grep -c "\"$R2F\"" $T/r)"
probar "LT3 otra semana: sin rentas" 0 "$(cod -H "$AU" "$LT?desde=2031-03-16&hasta=2031-03-22" >/dev/null; grep -c '"folio":' $T/r)"
cod -H "$AU" -H "$J" -d "{\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\",\"responsable\":\"Taller Medico\"}" $UN/$RU2/mantenimientos >/dev/null
cod -H "$AU" -H "$J" -d "{\"regresoEstimado\":\"$(date -d '+3 days' +%F)\"}" $UN/$RU2/envio-mantenimiento >/dev/null
probar "LT2 unidad 02 en mantenimiento y su preventivo de hoy en la línea" 1 "$(cod -H "$AU" "$LT?desde=$HOY&hasta=$(date -d '+6 days' +%F)" >/dev/null; grep -c "{\"id\":\"$RU2\",\"clave\":\"$RCL-02\",\"servicio\":{\"estado\":\"MANTENIMIENTO\",\"desde\":\"$HOY\",[^}]*},\"rentas\":\[\],\"mantenimientos\":\[{\"id\":\"[^\"]*\",\"tipo\":\"PREVENTIVO\",\"fecha\":\"$HOY\"}\]}" $T/r)"
probar "línea sin fechas → 422 en desde y hasta; 43 días → 422; equipo inexistente → 404" "2 1 404" "$(cod -H "$AU" "$LT" >/dev/null; grep -oE '"field":"(desde|hasta)"' $T/r | wc -l | tr -d ' ') $(cod -H "$AU" "$LT?desde=2031-03-01&hasta=2031-04-12" >/dev/null; grep -c '"field":"hasta"' $T/r) $(cod -H "$AU" "$EC/0193f1c2-0000-7000-8000-000000000000/linea-tiempo?desde=$FR&hasta=$FR")"
probar "RP1 reportes sin periodo → 200 con el mes en curso" 1 "$(cod -H "$AU" $RPT >/dev/null; grep -c "^{\"data\":{\"desde\":\"$(date +%Y-%m)-01\",\"hasta\":\"$(date -d "$(date +%Y-%m)-01 +1 month -1 day" +%F)\"" $T/r)"
cod -H "$AU" "$RPT?desde=2031-03-01&hasta=2031-03-31" >/dev/null
probar "RP2 uso por equipo: 1 cirugía, 1 uso, 2 h; unidad 01 con 1 uso y 2 h, 02 en cero" 1 "$(grep -c "{\"equipoId\":\"$EQR\",\"clave\":\"$RCL\",\"nombre\":\"Monitor Reporte\",\"cirugias\":1,\"usos\":1,\"horas\":2,\"unidades\":\[{\"unidadId\":\"$RU1\",\"clave\":\"$RCL-01\",\"usos\":1,\"horas\":2},{\"unidadId\":\"$RU2\",\"clave\":\"$RCL-02\",\"usos\":0,\"horas\":0}\]}" $T/r)"
probar "RP3 por hospital y por doctor: 1 programada, total 1, 1 cancelada aparte" "1 1" "$(grep -c "\"nombre\":\"Hospital Reporte Pachuca\",\"porEstado\":{\"CERRADA\":0,\"DEVUELTA\":0,\"EN_ENTREGA\":0,\"EN_HOSPITAL\":0,\"PROGRAMADA\":1},\"total\":1,\"canceladas\":1}" $T/r) $(grep -c "{\"id\":\"$DR\",\"nombre\":\"Dr. Reporte\",\"porEstado\":{[^}]*\"PROGRAMADA\":1},\"total\":1,\"canceladas\":1}" $T/r)"
probar "RP4 económico: inicial 200 + cobrable 50; gastos 80; ganancia estimada 170; sin la cancelada" "1 0" "$(grep -c "{\"cirugiaId\":\"$R1\",\"folio\":\"$R1F\",\"fecha\":\"$FR\",\"estado\":\"PROGRAMADA\",\"procedimiento\":\"Colecistectomia\",\"hospital\":\"Hospital Reporte Pachuca\",\"cotizacion\":250,\"gastos\":80,\"cobrables\":50,\"ganancia\":170,\"tipo\":\"ESTIMADA\"}" $T/r) $(grep -c "\"cirugiaId\":\"$R2\"" $T/r)"
probar "reportes: hasta antes de desde → 422; más de 366 días → 422" "1 1" "$(cod -H "$AU" "$RPT?desde=2031-03-10&hasta=2031-03-01" >/dev/null; grep -c '"field":"hasta"' $T/r) $(cod -H "$AU" "$RPT?desde=2030-01-01&hasta=2031-03-01" >/dev/null; grep -c '"field":"hasta"' $T/r)"
probar "RP5 rol Doctor no ve reportes ni la línea de tiempo → 403" "403 403" "$(cod -H "Authorization: Bearer $AD" $RPT) $(cod -H "Authorization: Bearer $AD" "$LT?desde=$FR&hasta=$FR")"
probar "reportes sin sesión → 401" 401 "$(cod $RPT)"

reiniciar_limites
echo "Historial de la cirugía (HC1–HC4)"
HI() { cod -H "$AU" "$CI/$1/historial${2:-}"; }
probar "HC1 historial → 200; el evento más antiguo es el alta con usuario y hora" "200 1" "$(HI $C1ID) $(grep -cE '\{"id":"[^"]+","tipo":"ALTA","detalle":"Cirug[^"]*a programada [^"]* cotizaci[^"]*n inicial \$[0-9,.]+","cambios":\[\],"usuario":"[^"]+","creadoEn":"[^"]+"\}\],"meta"' $T/r)"
probar "HC2 reprogramar deja antes → después de la ventana y la cotización" "1 1" "$(grep -c '"campo":"ventana","etiqueta":"[^"]*","antes":"9:20 [^"]* 14:20","despues":"6:00 [^"]* 9:00"' $T/r) $(grep -c '"tipo":"REPROGRAMACION","detalle":"Cirug[^"]*a reprogramada","cambios":\[[^]]*"campo":"cotizacion"' $T/r)"
probar "HC3 cancelar: Programada → Cancelada con usuario" 1 "$(HI $C4ID >/dev/null; grep -c '"tipo":"CANCELACION","detalle":"Cirug[^"]*a cancelada","cambios":\[{"campo":"estado","etiqueta":"Estado","antes":"Programada","despues":"Cancelada"}\],"usuario":"[^"]\+"' $T/r)"
probar "HC3 flujo completo: 5 pasos de estado y el cierre es lo más reciente" "5 1" "$(HI $GX >/dev/null; grep -o '"tipo":"ESTADO"' $T/r | wc -l | tr -d ' ') $(grep -c '^{"data":\[{"id":"[^"]*","tipo":"ESTADO","detalle":"Cirug[^"]*a cerrada","cambios":\[{"campo":"estado","etiqueta":"Estado","antes":"Devuelta","despues":"Cerrada"}\]' $T/r)"
probar "HC3 confirmar entrega dice quién recibió; la devolución, quién entregó" "1 1" "$(grep -c '"detalle":"Entrega confirmada [^"]* recibi[^"]* Juan Perez"' $T/r) $(grep -c '"detalle":"Devoluci[^"]*n confirmada [^"]* entreg[^"]* Luis Mora [^"]* final \$400.50"' $T/r)"
probar "HC4 gastos: 3 altas, 1 edición (monto antes → después) y 1 borrado" "3 1 1" "$(grep -o '"tipo":"GASTO_ALTA"' $T/r | wc -l | tr -d ' ') $(grep -c '"tipo":"GASTO_EDICION","detalle":"Gasto editado: Viaticos del tecnico","cambios":\[{"campo":"monto","etiqueta":"Monto","antes":"\$200.00","despues":"\$100.00"}\]' $T/r) $(grep -c '"tipo":"GASTO_BAJA","detalle":"Gasto borrado: Viaticos del tecnico [^"]* \$100.00"' $T/r)"
probar "historial por cursor: 4 + 4 + 3 eventos, sin cursor al final" "4 4 3 1" "$(HI $GX '?pageSize=4' >/dev/null; grep -o '"tipo":' $T/r | wc -l | tr -d ' ') $(K=$(grep -oE '"nextCursor":"[^"]+"' $T/r | cut -d'"' -f4); HI $GX "?pageSize=4&cursor=$K" >/dev/null; grep -o '"tipo":' $T/r | wc -l | tr -d ' ') $(K=$(grep -oE '"nextCursor":"[^"]+"' $T/r | cut -d'"' -f4); HI $GX "?pageSize=4&cursor=$K" >/dev/null; grep -o '"tipo":' $T/r | wc -l | tr -d ' ') $(grep -c '"nextCursor":null' $T/r)"
probar "historial: cirugía inexistente → 404; cursor inválido → 422; Doctor → 403" "404 422 403" "$(HI 0193f1c2-0000-7000-8000-000000000000) $(HI $GX '?cursor=xx') $(cod -H "Authorization: Bearer $AD" $CI/$GX/historial)"

reiniciar_limites
echo "Plantillas y kits (PK1–PK3, PK6)"
KT=$F/api/v1/kits
cod -H "$AU" -H "$J" -d '{"nombre":"Morcelador Plantilla","marcaModelo":"Wolf","cicloMax":50,"costoHora":500,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":0}]}' $EC >/dev/null; PEQ=$(id1)
cod -H "$AU" -H "$J" -d '{"descripcion":"Sonda plantilla","unidad":"PIEZA","precio":10,"stockActual":5,"stockMinimo":0}' $IC >/dev/null; PIN=$(id1)
EP="{\"equipoId\":\"$PEQ\",\"cantidad\":1}"; IP="{\"insumoId\":\"$PIN\",\"cantidad\":3}"
probar "PK1 alta de procedimiento con plantilla (equipo e insumo) → 201 con 2 elementos" "201 1 1 1" "$(cod -H "$AU" -H "$J" -d "{\"nombre\":\"Holep Plantilla\",\"descripcion\":\"Con laser\",\"plantilla\":[$EP,$IP]}" $P) $(grep -c '"numElementos":2' $T/r) $(grep -c "\"tipo\":\"EQUIPO\",\"equipoId\":\"$PEQ\",\"insumoId\":null,\"clave\":\"EQ-[0-9]*\",\"nombre\":\"Morcelador Plantilla\",\"cantidad\":1,\"activo\":true" $T/r) $(grep -c "\"tipo\":\"INSUMO\",\"equipoId\":null,\"insumoId\":\"$PIN\",[^}]*\"cantidad\":3,\"activo\":true" $T/r)"
PPL=$(id1)
probar "PK1 editar sin plantilla no la toca; el listado trae numElementos sin la lista" "1 1 0" "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Holep Plantilla"}' $P/$PPL >/dev/null; grep -c '"numElementos":2' $T/r) $(cod -H "$AU" "$P?q=Holep%20Plantilla" >/dev/null; grep -c '"numElementos":2' $T/r) $(grep -c '"plantilla"' $T/r)"
probar "PK1 guardar con plantilla vacía la quita" "200 1" "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Holep Plantilla","plantilla":[]}' $P/$PPL) $(grep -c '"numElementos":0,"plantilla":\[\]' $T/r)"
probar "PK2 elemento repetido → 422 en su renglón" "422 1" "$(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Holep Plantilla\",\"plantilla\":[$EP,$IP,$EP]}" $P/$PPL) $(grep -c '"field":"plantilla\[2\].equipoId"' $T/r)"
probar "PK1 cantidad 0, equipo con 21 y renglón sin elemento → 422 en el renglón" "1 1 1" "$(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Holep Plantilla\",\"plantilla\":[{\"insumoId\":\"$PIN\",\"cantidad\":0}]}" $P/$PPL >/dev/null; grep -c '"field":"plantilla\[0\].cantidad"' $T/r) $(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Holep Plantilla\",\"plantilla\":[{\"equipoId\":\"$PEQ\",\"cantidad\":21}]}" $P/$PPL >/dev/null; grep -c '"field":"plantilla\[0\].cantidad"' $T/r) $(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Holep Plantilla","plantilla":[{"cantidad":1}]}' $P/$PPL >/dev/null; grep -c '"field":"plantilla\[0\].equipoId"' $T/r)"
probar "PK1 la plantilla rechazada no cambió nada" 1 "$(cod -H "$AU" $P/$PPL >/dev/null; grep -c '"numElementos":0' $T/r)"
cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Holep Plantilla\",\"plantilla\":[$EP,$IP]}" $P/$PPL >/dev/null
probar "PK3 alta de kit → 201 con clave KIT-001 y sus elementos" "201 1 1" "$(cod -H "$AU" -H "$J" -d "{\"nombre\":\"Instrumental laparoscopia\",\"elementos\":[$EP,$IP]}" $KT) $(grep -c '"clave":"KIT-001","nombre":"Instrumental laparoscopia"' $T/r) $(grep -c '"numElementos":2,"elementos":\[{' $T/r)"
KID=$(id1)
probar "PK3 nombre repetido (sin importar mayúsculas) → 409 en nombre; sin elementos → 422" "409 1 422 1" "$(cod -H "$AU" -H "$J" -d "{\"nombre\":\"INSTRUMENTAL LAPAROSCOPIA\",\"elementos\":[$EP]}" $KT) $(grep -c '"field":"nombre"' $T/r) $(cod -H "$AU" -H "$J" -d '{"nombre":"Kit vacio","elementos":[]}' $KT) $(grep -c '"field":"elementos"' $T/r)"
probar "PK3 el siguiente kit es KIT-002; el listado busca por clave" "201 1" "$(cod -H "$AU" -H "$J" -d "{\"nombre\":\"Accesorios morcelador\",\"elementos\":[$EP]}" $KT) $(cod -H "$AU" "$KT?q=KIT-002" >/dev/null; grep -c '"clave":"KIT-002","nombre":"Accesorios morcelador",[^}]*"numElementos":1' $T/r)"
probar "PK3 editar el nombre conserva clave y elementos" "200 1" "$(cod -X PUT -H "$AU" -H "$J" -d '{"nombre":"Instrumental laparoscopico"}' $KT/$KID) $(grep -c '"clave":"KIT-001","nombre":"Instrumental laparoscopico",[^}]*"numElementos":2' $T/r)"
probar "PK6 baja del insumo: la plantilla y el kit lo marcan inactivo" "204 1 1" "$(cod -X DELETE -H "$AU" $IC/$PIN) $(cod -H "$AU" $P/$PPL >/dev/null; grep -c "\"insumoId\":\"$PIN\",[^}]*\"activo\":false" $T/r) $(cod -H "$AU" $KT/$KID >/dev/null; grep -c "\"insumoId\":\"$PIN\",[^}]*\"activo\":false" $T/r)"
probar "PK6 el que ya estaba se conserva al guardar; en otro procedimiento → 422" "200 422 1" "$(cod -X PUT -H "$AU" -H "$J" -d "{\"nombre\":\"Holep Plantilla\",\"plantilla\":[$EP,$IP]}" $P/$PPL) $(cod -H "$AU" -H "$J" -d "{\"nombre\":\"Otro Plantilla\",\"plantilla\":[$IP]}" $P) $(grep -c '"field":"plantilla\[0\].insumoId"' $T/r)"
probar "kits: baja → 204 y se consulta con activo:false; Doctor → 403; sin sesión → 401" "204 200 403 401" "$(cod -X DELETE -H "$AU" $KT/$KID) $(cod -H "$AU" $KT/$KID) $(cod -H "Authorization: Bearer $AD" $KT) $(cod $KT)"

reiniciar_limites
echo "Ficha de hospital (FH1–FH5)"
FC=2031-05-10
probar "FH2 latitud sin longitud → 422 en longitud; 7 decimales → 422 en latitud" "1 1" "$(cod -H "$AU" -H "$J" -d "${CUERPO_H/,\"longitud\":-98.7/}" $HC >/dev/null; grep -c '"field":"longitud"' $T/r) $(cod -H "$AU" -H "$J" -d "${CUERPO_H/20.1/20.1234567}" $HC >/dev/null; grep -c '"field":"latitud"' $T/r)"
cod -H "$AU" -H "$J" -d "${CUERPO_H/Angeles/Ficha}" $HC >/dev/null; HF=$(id1)
probar "FH2 alta con coordenadas y sin foto" 1 "$(grep -c '"latitud":20.1,"longitud":-98.7,"ligaMapa":"https://maps.google.com/?q=pachuca","foto":null' $T/r)"
cod -H "$AU" -H "$J" -d '{"nombre":"Dr. Ficha","correo":"ficha@mail.com"}' $DC >/dev/null; DF=$(id1)
cod -H "$AU" -H "$J" -d '{"nombre":"Monitor Ficha","marcaModelo":"Mindray","cicloMax":10,"requierePurga":false,"costoHora":100,"unidades":[{"fechaAlta":"2026-01-15","usosPrevios":0}]}' $EC >/dev/null; EQF=$(id1)
FCL=$(grep -oE '"clave":"EQ-[0-9]+"' $T/r | head -1 | cut -d'"' -f4)
FC1=$(cod -H "$AU" -H "$J" -d "$(cs $HF $DF $HOY "{\"equipoId\":\"$EQF\",\"cantidad\":1}" "")" $CI); F1=$(id1); F1F=$(folio)
FC2=$(cod -H "$AU" -H "$J" -d "$(cs $HF $DF $FC "" "")" $CI); F2=$(id1); F2F=$(folio)
probar "FH1 programar en el hospital hoy y en 2031 → 201" "201 201" "$FC1 $FC2"
echo "UPDATE CIRUGIA SET ESTADO = 'EN_HOSPITAL' WHERE ID = CHAR_TO_UUID('$F1'); COMMIT;" | sql >/dev/null
FH=$HC/$HF
probar "FH1 ficha → 200 con datos y contactos" "200 1" "$(cod -H "$AU" "$FH/ficha?pageSize=1") $(grep -c "^{\"data\":{\"hospital\":{\"id\":\"$HF\",[^]]*\"contactos\":\[{\"nombre\":\"Juan Perez\",\"puesto\":\"Quirofano\",\"telefono\":\"771 000 1111\"},{\"nombre\":\"Ana Lopez\"" $T/r)"
probar "FH1 cirugías del mes: solo la de hoy (la de 2031 no)" 1 "$(grep -c "\"cirugiasMes\":{\"mes\":\"$(date +%Y-%m)\",\"total\":1,\"folios\":\[{\"cirugiaId\":\"$F1\",\"folio\":\"$F1F\"}\]}" $T/r)"
probar "FH5 equipo aquí ahora: la unidad En hospital con su folio" 1 "$(grep -c "\"equipoAhora\":\[{\"unidadId\":\"[^\"]*\",\"clave\":\"$FCL-01\",\"equipoId\":\"$EQF\",\"equipoNombre\":\"Monitor Ficha\",\"cirugiaId\":\"$F1\",\"folio\":\"$F1F\"}\]" $T/r)"
probar "FH1 doctores que operan" 1 "$(grep -c "\"doctores\":\[{\"id\":\"$DF\",\"nombre\":\"Dr. Ficha\"}\]" $T/r)"
probar "FH1 cirugías por cursor: primero la próxima (2031) con cursor; luego la de hoy con su equipo y sin cursor" "1 1 1" "$(grep -c "\"cirugias\":{\"data\":\[{\"id\":\"$F2\",\"folio\":\"$F2F\",\"estado\":\"PROGRAMADA\",\"fecha\":\"$FC\",\"entrega\":\"06:00\"" $T/r) $(grep -c '"nextCursor":"' $T/r) $(K=$(grep -oE '"nextCursor":"[^"]+"' $T/r | cut -d'"' -f4); cod -H "$AU" "$FH/cirugias?pageSize=1&cursor=$K" >/dev/null; grep -c "^{\"data\":\[{\"id\":\"$F1\",[^]]*\"equipos\":\[\"Monitor Ficha\"\]}\],\"meta\":{\"pageSize\":1,\"nextCursor\":null}}" $T/r)"
probar "ficha: hospital inexistente → 404; cursor inválido → 422" "404 422" "$(cod -H "$AU" $HC/0193f1c2-0000-7000-8000-000000000000/ficha) $(cod -H "$AU" "$FH/cirugias?cursor=xx")"
# Imágenes de prueba: el tipo lo dicen los bytes, no la extensión ni el Content-Type.
# curl -F con ";type=" no entiende rutas /tmp de Git Bash: se pasa la ruta de Windows.
arch() { cygpath -w "$1" 2>/dev/null || echo "$1"; }
printf '\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00' > "$T/foto.png"
printf '<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>' > "$T/falsa.jpg"
{ printf '\xff\xd8\xff\xe0'; head -c 2200000 /dev/zero; } > "$T/grande.jpg"
probar "FH3 subir PNG → 200 con su tipo y tamaño" "200 1" "$(cod -X PUT -H "$AU" -F "foto=@$(arch $T/foto.png);type=image/png" $FH/foto) $(grep -c "\"foto\":{\"tipo\":\"image/png\",\"tamano\":$(wc -c < "$T/foto.png" | tr -d ' '),\"actualizadaEn\":\"[^\"]*\"}" $T/r)"
probar "FH3 GET foto: mismos bytes, image/png, nosniff y caché privada" "200 1 1 1 1" "$(curl -s -D $T/h -o $T/descarga -w '%{http_code}' -H "$AU" $FH/foto) $(cmp -s $T/descarga $T/foto.png && echo 1 || echo 0) $(grep -ci '^content-type: image/png' $T/h) $(grep -qi '^x-content-type-options: nosniff' $T/h && echo 1 || echo 0) $(grep -ci '^cache-control: private' $T/h)"
probar "FH4 SVG con extensión .jpg y tipo image/jpeg → 422 en foto" "422 1" "$(cod -X PUT -H "$AU" -F "foto=@$(arch $T/falsa.jpg);type=image/jpeg" $FH/foto) $(grep -c '"field":"foto","message":"La foto debe ser JPEG, PNG o WebP"' $T/r)"
probar "FH4 JPEG de 2.1 MB → 422 en foto (pasa nginx, lo frena la API)" "422 1" "$(cod -X PUT -H "$AU" -F "foto=@$(arch $T/grande.jpg);type=image/jpeg" $FH/foto) $(grep -c '"field":"foto","message":"La foto pesa m' $T/r)"
probar "FH4 la foto rechazada no cambió la guardada" 1 "$(cod -H "$AU" $FH >/dev/null; grep -c '"foto":{"tipo":"image/png"' $T/r)"
probar "foto: sin archivo → 422; como JSON → 415; JSON de más de 1 MB fuera de la foto → 413" "422 415 413" "$(cod -X PUT -H "$AU" -F 'otro=x' $FH/foto) $(cod -X PUT -H "$AU" -H "$J" -d '{}' $FH/foto) $(cod -X PUT -H "$AU" -H "$J" --data-binary @"$T/grande.jpg" $B/api/v1/hospitales/$HF)"
probar "foto: Doctor → 403 (ver, subir y ficha); sin sesión → 401" "403 403 403 401" "$(cod -H "Authorization: Bearer $AD" $FH/foto) $(cod -X PUT -H "Authorization: Bearer $AD" -F "foto=@$(arch $T/foto.png)" $FH/foto) $(cod -H "Authorization: Bearer $AD" $FH/ficha) $(cod $FH/foto)"
probar "quitar foto → 204; luego GET foto → 404 y el hospital sin foto" "204 404 1" "$(cod -X DELETE -H "$AU" $FH/foto) $(cod -H "$AU" $FH/foto) $(cod -H "$AU" $FH >/dev/null; grep -c '"foto":null' $T/r)"
cod -X PUT -H "$AU" -F "foto=@$(arch $T/foto.png)" $FH/foto >/dev/null
probar "hospital dado de baja: su foto y su ficha se siguen viendo; subir foto → 404" "204 200 200 404" "$(cod -X DELETE -H "$AU" $FH) $(cod -H "$AU" $FH/foto) $(cod -H "$AU" $FH/ficha) $(cod -X PUT -H "$AU" -F "foto=@$(arch $T/foto.png)" $FH/foto)"

reiniciar_limites
echo "Búsqueda sin acentos (BA1–BA4)"
# Datos con acentos y ñ (desde archivo); se buscan sin acentos, en mayúsculas o con el acento en la URL.
hay() { grep -c "\"id\":\"$1\"" $T/r; }
cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"Cirugía Bariátrica"}')" $P >/dev/null; PBA=$(id1)
cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"Dr. Martín Peña","correo":"pena.busqueda@mail.com"}')" $DC >/dev/null; DBA=$(id1)
cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"Joaquín Ibáñez","puesto":"AYUDANTE"}')" $TC >/dev/null; TBA=$(id1)
cod -H "$AU" -H "$J" --data-binary "$(cuerpo "${CUERPO_H/Hospital Angeles Pachuca/Clínica Médica Peñasco}")" $HC >/dev/null; HBA=$(id1)
cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"descripcion":"Catéter Uretral Ñandú","unidad":"PIEZA","precio":10,"stockActual":1,"stockMinimo":0}')" $IC >/dev/null; IBA=$(id1)
cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"Distribuidora Química Ávila","surte":"INSUMO"}')" $PR >/dev/null; PVBA=$(id1)
cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"usuario":"busqueda.prueba","nombre":"Sofía Núñez","correo":"busqueda.prueba@mail.com","rol":"ADMIN"}')" $US >/dev/null; UBA=$(grep -oE '"id":"[^"]+"' $T/r | head -1 | cut -d'"' -f4)
cod -H "$AU" -H "$J" -d "$(cs $HBA $DBA 2031-07-15 "" "")" $CI >/dev/null; CBA=$(id1)
probar "BA1 ?q=cirugia bariatrica y ?q=CIRUGIA encuentran \"Cirugía Bariátrica\"" "1 1" "$(cod -H "$AU" "$P?q=cirugia%20bariatrica" >/dev/null; hay $PBA) $(cod -H "$AU" "$P?q=CIRUGIA&pageSize=100" >/dev/null; hay $PBA)"
probar "BA2 ?q=pena, ?q=PE%C3%91A y ?q=martin encuentran \"Dr. Martín Peña\"" "1 1 1" "$(cod -H "$AU" "$DC?q=pena" >/dev/null; hay $DBA) $(cod -H "$AU" "$DC?q=PE%C3%91A" >/dev/null; hay $DBA) $(cod -H "$AU" "$DC?q=martin" >/dev/null; hay $DBA)"
probar "BA3 técnicos (ibanez), hospitales (clinica medica), insumos (cateter uretral nandu), proveedores (QUIMICA AVILA), usuarios (sofia nunez)" "1 1 1 1 1" "$(cod -H "$AU" "$TC?q=ibanez" >/dev/null; hay $TBA) $(cod -H "$AU" "$HC?q=clinica%20medica" >/dev/null; hay $HBA) $(cod -H "$AU" "$IC?q=cateter%20uretral%20nandu" >/dev/null; hay $IBA) $(cod -H "$AU" "$PR?q=QUIMICA%20AVILA" >/dev/null; hay $PVBA) $(cod -H "$AU" "$US?q=sofia%20nunez" >/dev/null; hay $UBA)"
probar "BA3 cirugías por hospital (penasco), doctor (PENA) y procedimiento (colecistectomia); un texto ajeno no la trae" "1 1 1 0" "$(cod -H "$AU" "$CI?q=penasco" >/dev/null; hay $CBA) $(cod -H "$AU" "$CI?q=PENA" >/dev/null; hay $CBA) $(cod -H "$AU" "$CI?q=colecistectomia&pageSize=100" >/dev/null; hay $CBA) $(cod -H "$AU" "$CI?q=zzzz" >/dev/null; hay $CBA)"
L100=$(printf 'a%.0s' $(seq 100))
probar "BA3 ?q de 100 caracteres (más largo que las claves cortas) → 200 en hospitales, kits, doctores, técnicos, insumos, equipos y cirugías" "200 200 200 200 200 200 200" "$(cod -H "$AU" "$HC?q=$L100") $(cod -H "$AU" "$KT?q=$L100") $(cod -H "$AU" "$DC?q=$L100") $(cod -H "$AU" "$TC?q=$L100") $(cod -H "$AU" "$IC?q=$L100") $(cod -H "$AU" "$EC?q=$L100") $(cod -H "$AU" "$CI?q=$L100")"
probar "BA4 \"Cirugia bariatrica\" y \"CIRUGÍA BARIÁTRICA\" chocan con \"Cirugía Bariátrica\" → 409 en nombre" "409 1 409" "$(cod -H "$AU" -H "$J" -d '{"nombre":"Cirugia bariatrica"}' $P) $(grep -c '"field":"nombre"' $T/r) $(cod -H "$AU" -H "$J" --data-binary "$(cuerpo '{"nombre":"CIRUGÍA BARIÁTRICA"}')" $P)"
probar "BA4 proveedor \"distribuidora quimica avila\" → 409; con el procedimiento dado de baja, \"Cirugia bariatrica\" se permite → 204 201" "409 204 201" "$(cod -H "$AU" -H "$J" -d '{"nombre":"distribuidora quimica avila","surte":"AMBOS"}' $PR) $(cod -X DELETE -H "$AU" $P/$PBA) $(cod -H "$AU" -H "$J" -d '{"nombre":"Cirugia bariatrica"}' $P)"

echo "Limpieza"
printf 'DELETE FROM CHECKLIST_ITEM;
DELETE FROM GASTO;
DELETE FROM MOVIMIENTO_INSUMO;
DELETE FROM COTIZACION_CONCEPTO;
DELETE FROM CIRUGIA_INSUMO;
DELETE FROM CIRUGIA_EQUIPO;
DELETE FROM CIRUGIA_PERSONAL;
DELETE FROM HISTORIAL_CIRUGIA;
DELETE FROM CIRUGIA;
DELETE FROM CONSECUTIVO;
DELETE FROM PLANTILLA_DETALLE;
DELETE FROM KIT;
DELETE FROM MANTENIMIENTO;
DELETE FROM EQUIPO_UNIDAD;
DELETE FROM TARIFA_EQUIPO;
DELETE FROM EQUIPO;
DELETE FROM INSUMO;
DELETE FROM PROVEEDOR;
DELETE FROM CLAVE_CATALOGO;
UPDATE USUARIO SET DOCTOR_ID = NULL WHERE ID NOT IN ('"$CONSERVAR"');
DELETE FROM HOSPITAL_FOTO;
DELETE FROM CONTACTO_HOSPITAL;\nDELETE FROM DOCTOR_HOSPITAL;\nDELETE FROM HOSPITAL;\nDELETE FROM DOCTOR;\nDELETE FROM TECNICO;\nDELETE FROM PROCEDIMIENTO;\nDELETE FROM AUDITORIA_ACCESO WHERE USUARIO_ID IS NULL OR USUARIO_ID NOT IN ('"$CONSERVAR"');\nDELETE FROM SESION WHERE USUARIO_ID NOT IN ('"$CONSERVAR"');\nDELETE FROM ACTIVACION WHERE USUARIO_ID NOT IN ('"$CONSERVAR"');\nDELETE FROM USUARIO WHERE ID NOT IN ('"$CONSERVAR"');\nCOMMIT;\n' | sql
echo "DELETE FROM TIPO_MATERIAL WHERE NOMBRE STARTING WITH 'Prueba'; DELETE FROM CATEGORIA_GASTO WHERE NOMBRE STARTING WITH 'Prueba'; COMMIT;" | sql >/dev/null
docker compose restart backend >/dev/null 2>&1
rm -rf "$T"
echo
echo "Resultado: $ok correctas, $mal fallidas"
[ "$mal" -eq 0 ]
