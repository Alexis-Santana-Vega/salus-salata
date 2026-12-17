# 12 · Contexto para continuar (corte 2026-11-30: Fase 9 construida)

Léelo completo al abrir una sesión nueva, junto con `CLAUDE.md`, `docs/06-plan-de-trabajo.md` y `docs/09-decisiones-tecnicas.md` (fuente de verdad técnica). La memoria de Claude de la otra máquina no viaja con el repo: todo lo importante está aquí.

## 1. Dónde vamos

- **Fase 0** completa (cimientos, usuarios y seguridad, front base, integración, entornos).
- **Fase 1 · Catálogos núcleo**, hechos y probados:
  - 1.0 IDs UUID v7 y transacciones
  - 1.1 Patrón CRUD + Procedimientos
  - 1.2 Técnicos
  - 1.3 Doctores (con dirección normalizada por catálogo SEPOMEX/INEGI)
  - 1.4 Hospitales + contactos
  - 1.5 Insumos + `CLAVE_CATALOGO`
  - 1.6 Equipo + tarifas con historial
  - Claves generadas por el sistema (hospital, insumo, equipo)
  - 1.7 Unidades de equipo (EQ-001-01) en el alta y la edición del equipo
  - 1.8 Cierre: catálogo real del Excel capturado en pruebas, integración 142/142
- **Fase 2 · Programar cirugías + disponibilidad** cerrada (2.0–2.7): programar, listado, ficha, reprogramar, cancelar, disponibilidad previa en el formulario (equipo y técnicos ocupados no se pueden elegir), ventana de horas completas, duración del procedimiento, hospitales del doctor y tablero de disponibilidad. Decisiones en `docs/09` §10. Provisional: Reservado = sale en los próximos 7 días.
- **Fase 3 · Entregas y devoluciones** cerrada (3.1–3.4): lista del día con atrasadas, revisión por elemento (check manual que se guarda al momento), stock que sale al iniciar la entrega y regresa con lo retornado, cotización final, ficha según el momento y usos por unidad al cerrar. Decisiones en `docs/09` §11.
- **Fase 4 · Mantenimiento y semáforo** cerrada (4.1–4.5): historial de mantenimiento, ciclo y semáforo proporcional, purga, servicio por unidad (mantenimiento con regreso estimado, fuera de servicio) que reasigna reservas, ficha de equipo, avisos al programar y **apartado de stock** de insumos (idea del usuario). Decisiones en `docs/09` §12. Con esto el sistema ya reemplaza al Excel en la operación diaria.
- **Fase 5 · Dashboard y agenda** cerrada (5.1–5.4): dashboard con equipos por estado, cirugías de la semana, ciclo, stock, próximas y alertas; agenda Día/Semana/Mes con filtros. Decisiones en `docs/09` §13.
- **Fase 6 · Usuarios y portal Doctor** cerrada (6.1–6.5): usuarios con contraseña temporal (sin SMTP), vínculo usuario → doctor, portal del doctor (agenda, detalle, seguimiento, perfil) sin costos internos ni claves de unidad, correo del técnico. Decisiones en `docs/09` §14. Diseño global: campos, cards y botones `rounded xl`, botones grandes, páginas en `v-container`.
- **Fases 7 y 8** cerradas (la 8 con la cámara real pendiente de probar en un celular por HTTPS). **Fase 9 · Detalles y pulido** construida (9.1–9.6): plantillas y kits, historial y cotización imprimible, ficha de hospital, línea de tiempo y reportes, búsqueda sin acentos, errores y estados vacíos. Decisiones en `docs/09` §16–§22. Migración siguiente: `0037` (la 0036 es el enlace de activación, `docs/09` §25). Con la Fase 9 termina el plan; lo que siga lo decide el usuario (producción, pendientes móviles). Para probar Usuarios hace falta un Sysadmin: subir `qa-admin` por SQL y regresarlo a Admin.
- El avance fecha por fecha está en la **§8 Bitácora** (al final). Actualízala al cerrar cada paso o fase.

## 2. Arranque en una máquina nueva

```bash
git clone <repo salus-salata> && cd salus-salata
bash scripts/preparar.sh            # crea .env, .env.produccion y certificados (nuevos secretos)
bash scripts/entorno.sh pruebas up  # la 1.ª vez carga el catálogo de direcciones (~11 s)
bash scripts/entorno.sh pruebas probar   # integración: debe dar 142 correctas, 0 fallidas
bash scripts/usuarios-prueba.sh qa  # crea qa-admin para probar vistas (genera QA_ADMIN_PASSWORD en .env)
```

- Requisitos: Git, Go 1.27+, Node 24+ con pnpm 12, Docker Desktop encendido.
- App de pruebas: http://localhost:8081. API: :8080. Scalar: http://localhost:8080/docs.
- Usuario `admin`: contraseña = `INITIAL_ADMIN_PASSWORD` de `.env`; pide cambiarla al entrar. Si se olvida, `bash scripts/usuarios-prueba.sh admin`.
- DBeaver: `127.0.0.1:3050`, base `salus`, usuario `SALUS_APP`, contraseña `FIREBIRD_PASSWORD`. Los ID son `BINARY(16)`: leerlos con `UUID_TO_CHAR(ID)` o mostrar los binarios en hexadecimal.
- **Producción** recreada el 2026-12-01 con el esquema actual (0001–0035), vacía salvo el `admin` inicial (contraseña de `.env.produccion`, pide cambiarla). Respaldo de la base vieja: `respaldos/salus-produccion-20261201-000758.fbk`. Para actualizarla: `respaldar` → `up` → `probar`.

## 3. Forma de trabajo acordada con el usuario

- Responder en **español**, **conciso**. Pasos cortos: cada paso se entrega funcionando, probado, con commit y push, y se revisa antes del siguiente.
- **Matriz de pruebas en vista ANTES de construir** cada paso, en `docs/11-pruebas-vista.md`. Al terminar se recorre en el navegador del entorno de pruebas con **`qa-admin`** (nunca con la cuenta del admin), en web 1440 px y en móvil 375 px. Si un caso cambia la lógica prevista, se le pregunta al usuario.
  - Leer resultados con `get_page_text`/JS en vez de muchas capturas (ahorra tokens). Una captura móvil por pantalla basta.
- **No inventar** reglas de negocio, estados ni contenido. Preguntar solo lo que sale de los docs. Si deduces una regla, dilo.
- **Claves e identificadores los genera el sistema**: el usuario nunca teclea claves, folios ni números internos. No pedir datos sensibles (p. ej. cédula profesional, que el usuario descartó).
- **Transacciones**: si una operación escribe en más de un paso o lee para escribir, va completa en `service.enTx`. Llaves foráneas siempre declaradas; nada de datos a medias ni huérfanos.
- **IDs**: UUID v7 (`model.ID`, `BINARY(16)`); nunca `BIGINT IDENTITY`. En desarrollo se puede rehacer el esquema si el usuario lo autoriza; si no, migraciones nuevas sin reiniciar la base.
- **Diseño**:
  - Mobile first y Vuetify first. Nada de `ga-*`, paddings dobles ni contenedores extra para separar: usar el espaciado propio de los componentes (`v-card-text`, `v-card-actions`, `v-row`). El usuario siente que me excedo con los espacios. Quiere rediseñar el patrón CRUD más adelante; por ahora lo dio por bueno.
  - Leer el artboard del mock antes de cada pantalla: https://claude.ai/artifact/3VR1enc7SDGVFu464sF8xg (`project/<Pantalla>.dc.html`).
  - Hay un MCP de Vuetify disponible para consultar la documentación de Vuetify 4.
- **Seguridad de campos**:
  - Todo campo lleva `:rules` y `maxlength`; hay `counter` global en los defaults.
  - Formatos de texto como **listas blancas** iguales en back (`handler/reglas.go`) y front (`utils/rules.ts`).
- Errores siempre amigables. pnpm siempre (npm prohibido). Scalar, nunca Swagger. Archivos UTF-8 sin BOM y LF; nunca escribir archivos con PowerShell 5.1.

## 4. Lo construido (resumen técnico)

### Backend (Go + Fiber v3)
- Patrón por catálogo:
  - migración
  - `model`
  - `repository`: lista blanca de orden con `orderBy(orden, cols, defecto, colId)`, índices únicos → campo con `integridad()`
  - `service`: `enTx` para escrituras de varios pasos
  - `handler`: `consulta()`, `idParam()`, `errorCatalogo()`
  - una línea `crud(v1, "/ruta", admin, handler)` en el router
- Roles: Sysadmin y Admin tienen acceso completo a catálogos; Doctor recibe 403.
- Baja lógica (`ACTIVO`); `DELETE` responde 204.
- **Claves generadas**:
  - Tabla `CONSECUTIVO` con `repository.Siguiente(ctx, tx, nombre)` (`UPDATE … RETURNING` dentro de la transacción; sin huecos). Nombres: `HOSPITAL:<ABR>`, `INSUMO`, `EQUIPO` y `UNIDAD:<clave equipo>`.
  - El número interno del doctor usa la secuencia `SEQ_DOCTOR_NUMERO` (`DOC-0001`; puede tener huecos).
- **`CLAVE_CATALOGO (CLAVE, TIPO)`**: equipo e insumo reservan ahí su clave (`EQUIPO`/`INSUMO`). No se libera con la baja.
- **Direcciones**:
  - Tablas `ESTADO` (32), `MUNICIPIO` y `ASENTAMIENTO` (colonia + C.P.).
  - Catálogo de Hidalgo y sus 6 vecinos (México, Querétaro, San Luis Potosí, Veracruz, Puebla, Tlaxcala) en `internal/database/catalogos/direcciones.csv.gz`, cargado al arrancar por `database.CargarDirecciones` (un estado por transacción, solo los que falten).
  - Se regenera con `go run ./cmd/catalogo-direcciones -inegi <AGEEML_utf8.csv> -sepomex <hojas.csv>`. Las hojas de SEPOMEX se exportan a CSV UTF-8 desde Excel. Los archivos fuente de INEGI y SEPOMEX **no** están en el repo.
  - Una dirección guarda calle, números y `ASENTAMIENTO_ID`. `GET /api/v1/codigos-postales/{cp}` devuelve las colonias.
- **Tarifas de equipo**: nunca se sobrescriben. Un cambio de costo agrega fila vigente desde hoy; el mismo día corrige la de hoy. "Hoy" = `model.Hoy()` (America/Mexico_City).
- **Unidades de equipo** (`EQUIPO_UNIDAD`): el `POST`/`PUT` de equipos manda la lista completa `unidades` (sin `id` = nueva, con `id` = se actualiza; las guardadas que falten se dan de baja; si el `PUT` omite `unidades`, no se tocan). Serie opcional, en mayúsculas, única entre activas. Fecha de alta no futura. La baja del equipo da de baja sus unidades. Todo en la transacción del equipo. Sin estado ni hospital actual todavía (Fase 2).
- Migraciones aplicadas: 0001–0023 hasta la Fase 6 (las de la Fase 7 están en la bitácora). **Una migración aplicada no se edita**: se crea otra. Lección: los índices únicos parciales de Firebird van con `WHERE ACTIVO IS TRUE` (0021), y los datos iniciales de una tabla nueva van en la migración siguiente.
- Módulos de las Fases 2–6 (cirugías, entregas, mantenimiento, dashboard, agenda, usuarios, portal `mi/…`): sus decisiones están en `docs/09` §10–§14.

### Frontend (Vue 3 + Vuetify 4)
- Piezas del patrón CRUD:
  - componentes: `ListadoCrud`, `FormularioCrud`, `SeccionFormulario`, `FormActions`, `DialogoEliminar`, `AppAvisos`, `CamposDireccion`, `CampoGenerado`
  - composables: `useListado`, `useFormulario` (con opción `enviar` para convertir texto → número), `useBaja`
  - servicio genérico: `crearRecurso`
- Menú:
  - Inventario › Equipo (Equipos y mantenimiento, Alta de equipo)
  - Inventario › Insumos (Inventario, Alta de insumo)
  - Administración › Catálogos, con pestañas Hospitales, Doctores, Técnicos y Procedimientos más sus altas
- `router.onError` recarga la app si una pestaña vieja pide archivos de un build anterior (corrige el login atorado tras un despliegue).

### Pruebas
- `scripts/prueba-integracion.sh` (530 casos al cierre de la Fase 6):
  - restablece al admin al empezar y parte de catálogos vacíos
  - reinicia el backend entre bloques para no chocar con el límite de 30 escrituras/min por IP
  - al terminar **borra todos los usuarios** (admin vuelve a la contraseña inicial y hay que recrear `qa-admin`)
- `scripts/prueba-seguridad.sh` (43 casos, ~5 min): correrla si se toca seguridad. Después, reiniciar el backend antes de otra prueba (deja el límite por IP lleno).
- En Git Bash el `curl` de Windows altera los acentos de la línea de comandos: los cuerpos con acentos van con `--data-binary @archivo` (función `cuerpo()` del script).

## 5. Deuda técnica (campos del mock que entran después)
Está en `docs/06-plan-de-trabajo.md` › Deuda técnica:
- **Fase 2**: duración típica del procedimiento; hospitales donde opera el doctor.
- **Fase 4**: notas de equipo; estado, ciclo y mantenimiento por unidad.
- **Fase 6**: correo del técnico; acceso del doctor al portal.
- **Fase 7**: proveedor; tipo de material y notas del insumo; mosaicos, filtros, "Registrar entrada" y movimientos de Inventario.
- **Fase 8**: escanear series.
- **Fase 9**: plantillas y kits; foto y ficha completa del hospital; accesorios de equipo.

Opcional: el usuario podría querer conservar los códigos del Excel de insumos (SON-3-18) como un campo aparte, no como clave.

## 6. Fase 2 (cerrada el 2026-11-26) · notas de cómo se empezó

Alcance y criterio en `docs/06-plan-de-trabajo.md` › Fase 2. Antes de construir:

1. **Recorrido pendiente de la 1.7** (U4, U13 y móvil), con el usuario conectado en el panel del navegador.
2. **Dividir la Fase 2 en pasos cortos** (2.1, 2.2…) en `docs/06`, como se hizo con la Fase 1, y presentárselos al usuario con las tablas, el flujo y los roles. Esperar su visto bueno.
3. Preguntas abiertas que salen de los docs (confírmalas con el usuario, no las inventes):
   - Regla de redondeo de horas en la cotización (fracciones de hora).
   - Folio `CIR-###-AA`: consecutivo por año (sugerencia: `CONSECUTIVO` con nombre `CIRUGIA:<AA>`).
   - Deuda técnica de la Fase 2: duración típica del procedimiento (precarga el horario) y hospitales donde opera el doctor.
   - La baja de una unidad o de un equipo con reservas futuras debe bloquearse (decisión en `docs/09` › Unidades de equipo).
4. Cada paso: matriz en `docs/11` antes de construir, migración nueva (la siguiente es `0017`), transacciones con `enTx`, integración y recorrido en vista.

### Datos capturados del Excel en pruebas (1.8)
Desde `docs/Registro_Cirugias_Semaforo_Completo_V4_V2.xlsx`, por la API como `qa-admin`:
- Procedimientos: Cirugía General, Artroscopia / Morcelación, Traumatología.
- Equipos EQ-001 a EQ-006 (Torre de Laparoscopia Gimmi, Electrocirugía Geniux, Electrocirugía Erbe VIO3, Morcelador Quirúrgico Simai, Láser Lumenis 120W, Láser Quanta 100W), cada uno con una unidad y sus usos previos del Excel. **Costo por hora en 0**: el Excel no trae precios.
- Insumos INS-0001 a INS-0008 con el stock del Excel. **Precio en 0** por la misma razón.
- No capturado: instrumental, varillas y fibra como accesorios (Fase 9, kits); doctores (la hoja viene vacía); el hospital de ejemplo (Hospital Ángeles, León, Gto.) porque Guanajuato no está en el catálogo de direcciones (solo Hidalgo y vecinos). Pregunta al usuario si hay que agregar Guanajuato.
- `prueba-integracion.sh` borra los catálogos al terminar: si se corre, la captura se pierde (se repite con la API o a mano).

## 7. Al cerrar cada sesión
`bash scripts/entorno.sh pruebas down`, detener `pnpm dev` si se usó, actualizar este archivo si cambió el estado, commit y push.

## 8. Bitácora

Una entrada por paso o fase cerrada (fecha, qué quedó, pruebas, commit) y por decisión del usuario. Lo más reciente al final.

| Fecha | Qué | Pruebas / commit |
|---|---|---|
| 2026-11-13 | Fase 0: monorepo, API base con Firebird y Scalar, CORS y límites, usuarios/roles/sesiones (0.4), front base (0.5) | — |
| 2026-11-14 | Fase 0: integración con nginx (0.6), entornos pruebas/producción, PWA. Fase 1: UUID v7 y transacciones, patrón CRUD, procedimientos, técnicos, doctores, direcciones SEPOMEX/INEGI, hospitales, insumos, equipos con tarifas | — |
| 2026-11-17 | 1.7 unidades de equipo y cierre de la Fase 1 (1.8: catálogo del Excel capturado) | Integración 142/142 |
| 2026-11-26 | Fase 2 cerrada: programar, listado, ficha, reprogramar, cancelar, disponibilidad previa, horas completas, tablero. **Usuario:** folios los genera el sistema; horas completas; no dejar elegir equipo ocupado y avisar antes de guardar | 248/248 · `03ffaf6`, `d53e16b` |
| 2026-11-26 | Fase 3 cerrada: entregas y devoluciones por elemento, stock, cotización final, cierre | `e65557f` |
| 2026-11-26 | Fase 4 cerrada: mantenimiento, semáforo, ficha de equipo. **Usuario:** apartado de stock (lo de una cirugía programada queda congelado) | `d7fd3fa` |
| 2026-11-27 | Fase 5 cerrada: dashboard y agenda Día/Semana/Mes | `db9c3c0` |
| 2026-11-27 | **Usuario:** lottie nuevo; campos, cards y botones `rounded xl`; botones grandes; páginas en `v-container`; solo se cobran las horas entrega → devolución en el hospital (el traslado no) | `88401ad` |
| 2026-11-27 | Fase 6 cerrada: usuarios con contraseña temporal, portal del doctor, baja del doctor da de baja su usuario | 530/530 · `017ffa7` |
| 2026-11-27 | Fase 7 iniciada: plan 7.1–7.6 en `docs/06`, matriz PV/MV/GA en `docs/11`. **Usuario:** el consumo se calcula (salida − retorno, opción A); tipos de material y categorías de gasto como catálogos con CRUD; proveedores, tipos y categorías nunca se borran, se desactivan aunque tengan ligados; gastos solo con la cirugía Programada o En entrega (al confirmar la entrega la cotización queda congelada). Pendiente heredado: caso de tiempos de `prueba-seguridad.sh` intermitente | — |
| 2026-11-27 | Fase 7 construida: proveedores, catálogos de tipos de material y categorías de gasto, movimientos de insumo con saldo (migraciones 0024–0029), gastos con cobrables en la cotización y resumen económico; inventario, ficha de insumo, proveedores y gastos en pantalla. Pendiente: recorrido en vista | 638/638 · `0a01187` |
| 2026-11-28 | Fase 8 iniciada en paralelo al recorrido de la 7 (pedido del usuario): plan 8.1–8.5 en `docs/06`, matriz ES/EB/QR en `docs/11`; QR = clave de la unidad | — |
| 2026-11-28 | Fase 7 cerrada tras su recorrido en vista (ver `docs/11`). Fase 8 construida: escaneo en la revisión (`.../escaneo`, `CODIGO_AJENO`), insumo por código, entradas con método (migración 0030), lector con cámara (`@zxing/browser`, carga perezosa) y lector USB, serie por cámara, QR imprimible. Corregido al probar: Enter del lector USB, textos que tuteaban. Pendiente: cámara real en celular por HTTPS | 668/668 · seguridad 43/43 |
| 2026-11-28 | Fase 9 iniciada: plan 9.1–9.7 en `docs/06`, matriz PK/HC/FH/LT/RP/BA/EV en `docs/11`. Primera tanda en paralelo: plantillas y kits (0031), historial y cotización imprimible (0032), ficha de hospital con foto y ubicación (0033), línea de tiempo y reportes. Después: búsqueda sin acentos (9.5) y errores/estados vacíos (9.6). Deducido: un kit sumado al programar acumula cantidades; cambiar de procedimiento pregunta antes de reemplazar el material | — |
| 2026-11-30 | Fase 9 construida (9.1–9.6) con 6 subagentes en dos tandas: plantillas y kits (0031, 0034), historial y cotización imprimible (0032), ficha de hospital con foto (0033; cuerpo de 3 MB solo en esa ruta), línea de tiempo y reportes, búsqueda sin acentos (0035, `CONTAINING` con `UNICODE_CI_AI` y `CAST` del parámetro, que además corrigió un 500 con búsquedas largas), páginas de error y aviso de conexión. Recorrido en vista (ver `docs/11`). Pendiente: revisión móvil de las pantallas nuevas | 726/726 · seguridad 43/43 |
| 2026-12-01 | Revisión móvil de las pantallas de la Fase 9 y Gastos: enlaces con el color del tema, títulos cortos, línea de tiempo más compacta, importes sin partirse | — |
| 2026-12-01 | **Usuario:** subir a producción. Respaldo de la base vieja (esquema 0003, solo el admin), volumen borrado con su confirmación y producción levantada con 0001–0035 | `produccion probar` 14/14 |
| 2026-12-16 | **Usuario:** acceso más amable sin dependencias. La contraseña temporal se reemplaza por un enlace de activación de un solo uso (24 h, token en el `#`, solo su SHA-256 en `ACTIVACION`, migración 0036; `docs/09` §25); cambio de contraseña sin "Confirmar" y con requisitos en vivo (`CampoContrasenaNueva`); login con aviso de Bloq Mayús, último usuario recordado y minutos reales del bloqueo. Probado en un entorno aislado (`salus-acceso`, puertos 18080/18081) para no chocar con otra sesión en pruebas: `usuarios-prueba.sh` y `prueba-integracion.sh` ahora respetan `COMPOSE_PROJECT_NAME`/`BACKEND_PORT` (nunca producción). Ataque al enlace: carrera de 8 activaciones (gana una), fuerza bruta (429 tras 10/min), vencido, alterado, baja/reactivación, escalada de rol, fugas en logs: todo bloqueado. Corregido al probar: un `ref` del login con el mismo nombre que el componente rompía el campo; pegar otro enlace en la misma pestaña no recargaba | 739/739 · seguridad 43/43 · ataque 18/18 |
| 2026-12-16 | **Usuario:** ajustes de interfaz (`docs/09` §26). Sidebar visible en lg (el `v-model` en falso lo escondía aunque fuera `permanent`); fechas y horas con `CampoFecha` (`v-date-input`) y `CampoHora` (reloj de Vuetify en AM / PM), sin selectores nativos; campos de horario a media fila (ya no se aplastan); listas de selects con padding a los lados; `PageHeader` con acciones que bajan de línea (ya no se esconde el segundo botón); `btn-secundario` con contorno y `VBtn` por defecto de texto neutro (solo sólidos y outlined llevan el color del tema); botones de icono redondos del tamaño de las tablas; `RenglonLista` para equipo, insumos, plantilla, contactos y unidades; `CargaFotos` (arrastrar y soltar, miniaturas en data: por la CSP) y `VisorFotos` (pantalla completa, girar, `v-window` con flechas en web y deslizar en móvil, miniaturas). Probado en Chrome y en 375 px y modo oscuro | lint y build limpios |
