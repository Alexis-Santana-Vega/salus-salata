# 06 · Plan de trabajo por fases

Cada fase entrega algo **que corre en `docker compose up` y se puede probar**. Lo esencial va primero (fases 0–4 = el sistema reemplaza al Excel en el día a día); lo demás son detalles y agregados encima de esa base.

Reglas para todas las fases:
- Stack: Vue 3 + Vuetify + TS (pnpm), Go Fiber v3, Firebird en Docker con alias. API documentada en Scalar.
- Diseño según `05-guia-diseno.md` (mobile first, Poppins, outlined, modo oscuro).
- Cada endpoint nuevo valida rol en el back. Cada fase cierra con migraciones, seed de prueba y Scalar actualizado.
- Lo que no entra en la fase se deja fuera aunque "ya que estamos" parezca fácil.

---

## Bloque A · Lo esencial

### Fase 0 · Cimientos (por pasos)
Cada paso se entrega y se revisa antes de seguir.

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **0.1 Inicializar** ✅ | `git init`, `.gitignore`, `README`, `backend/` (Go module + Fiber v3 con `/health`) y `frontend/` (`pnpm create vuetify`, TS + ESLint) | Ambos compilan y arrancan por separado |
| **0.2 Firebird** ✅ | Contenedor `firebirdsql/firebird` con alias (`databases.conf`), volumen persistente, credenciales en `.env` | Me conecto por el alias sin ver la ruta real |
| **0.3 Backend base** ✅ | Estructura idiomática de Go (`cmd/`, `internal/` con `model`, `repository`, `service`, `handler`, `router`, `config`, `middleware`), conexión a Firebird, migraciones versionadas, respuestas y errores uniformes, Scalar en `/docs` | `/health` reporta la BD conectada y `/docs` muestra la API |
| **0.4 Usuarios y seguridad** ✅ | Contraseñas con hash y sal (argon2id o bcrypt), límite de intentos por usuario y por IP en una ventana de tiempo, bloqueo temporal, roles en BD, validación de datos y de rol en el back, tokens de acceso cortos + refresh revocable, auditoría de accesos, límite estricto por IP en `/auth` y respuestas iguales para usuario inexistente o contraseña incorrecta (no revelar qué usuarios existen). Seed de un Sysadmin | Las pruebas de fuerza bruta se bloquean y cada rol solo accede a lo suyo |
| **0.5 Frontend base** ✅ | Tema, layout, login y componentes base según las instrucciones de diseño que se den en ese paso | Se ve el layout en móvil y web |
| **0.6 Integración** ✅ | Front ↔ back, guardas de ruta por rol, validación en el front, nginx con proxy de confianza (IP real), todo en `docker compose`. **Pruebas:** login/refresh/logout desde el navegador, cookie solo por mismo origen, roles en rutas y menú, cambio de contraseña obligatorio, bloqueo por IP real detrás de nginx, errores mostrados en lenguaje amigable | `docker compose up` → login → menú según rol → cerrar sesión |

**Convenciones de la API (todo el proyecto):** REST con recursos en plural (`/api/v1/hospitales`), verbos HTTP y códigos de estado correctos, JSON con `camelCase`, un solo formato de error, paginación/filtros/orden con los mismos parámetros en todos los listados, validación de entrada en cada endpoint, versión en la ruta.

### Fase 1 · Catálogos núcleo
**Entrega:** dar de alta todo lo que una cirugía necesita.
- **Equipo** (modelo maestro + unidades): clave, nombre, marca/modelo, costo por hora (tarifa con vigencia), ciclo máx., purga sí/no y cada cuántos. Unidades con clave `EQ-001-01`, serie, fecha de alta, usos previos.
- **Insumo**: clave, descripción, unidad, precio, código de barras, stock actual (entrada simple) y mínimo.
- **Hospital** (datos básicos + contactos), **Doctor**, **Técnico**, **Procedimiento** (solo nombre).
- Claves únicas entre equipo e insumo (RF-08).
- Mismo patrón CRUD en todos: listado con buscador, alta, edición, baja lógica.

**Listo cuando:** puedo capturar el catálogo real del Excel a mano y consultarlo desde el celular.

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **1.0 IDs UUID y transacciones** ✅ | Esquema de Fase 0 rehecho con UUID v7; escrituras de varios pasos (login, refresh, logout, cambio de contraseña, Sysadmin inicial) en una sola transacción | Login, refresh, integración y seguridad pasan igual que antes |
| **1.1 Patrón CRUD + Procedimientos** ✅ | Piezas reutilizables en back (listado con `q`/`sort`, baja lógica, 409 por duplicado) y front (listado tabla/tarjetas, formulario por secciones, acciones, diálogo de baja, estado vacío, toast). Primer catálogo: Procedimientos | Alta, edición, baja, búsqueda y orden en móvil y web; Doctor recibe 403 |
| **1.2 Técnicos** ✅ | Puesto como lista cerrada (CHECK + oneof + select), teléfono opcional validado igual en back y front | Se hace copiando el patrón |
| **1.3 Doctores** ✅ | Número opcional y único para siempre, correo único entre activos, dirección normalizada con catálogo de C.P. (SEPOMEX/INEGI) | Matriz D1–D18 en `docs/11` |
| **1.4 Hospitales + contactos** ✅ | Clave con prefijo del estado de su colonia, dirección obligatoria del catálogo, coordenadas y liga https, contactos en la misma transacción | Matriz H1–H13 en `docs/11` |
| **1.5 Insumos + `CLAVE_CATALOGO`** ✅ | Clave reservada en `CLAVE_CATALOGO` (se corrige en cascada, no se reusa tras la baja), código de barras único, precio con 2 decimales, stock ≥ 0, chip "Bajo mínimo" | Matriz I1–I12 en `docs/11` |
| **1.6 Equipo + tarifa** ✅ | Modelo con clave generada (EQ-001), purga opcional, tarifa con vigencia e historial; claves de hospital e insumo también generadas | Matriz E1–E12 en `docs/11` |
| **1.7 Unidades de equipo** ✅ | Unidades en el alta y en la edición del equipo (misma transacción), clave `EQ-001-01` automática, serie opcional y única entre activas, fecha de alta no futura, usos previos ≥ 0 | Matriz U1–U13 en `docs/11` |
| **1.8 Cierre** ✅ | Catálogo real del Excel capturado en pruebas (3 procedimientos, 6 equipos con su unidad, 8 insumos), integración 142/142, docs al día | Criterio de la fase; pendiente: recorrido en vista de U4/U13 y revisión móvil con sesión iniciada |

**Deuda técnica (campos del mock que no entran en la Fase 1):**

| Campo del mock | Dónde | Entra en |
|---|---|---|
| Duración típica (horas) | Procedimiento | Fase 2 (precarga el horario al programar) |
| Plantilla base | Procedimiento | Fase 9 (plantillas y kits) |
| Descripción | Procedimiento | Fase 9 (junto con la plantilla) |
| Correo | Técnico | Fase 6 (contacto del personal en el seguimiento del doctor) |
| Hospitales donde opera | Doctor | Fase 2 (sugerir hospital al programar) |
| Acceso al portal | Doctor | Fase 6 (usuarios y portal Doctor) |
| Foto | Hospital | Fase 9 (ficha de hospital completa) |
| Proveedor | Equipo e insumo | Fase 7 (CRUD de proveedores) |
| Accesorios | Equipo | Fase 9 (kits) |
| Notas | Equipo | Fase 4 (ficha de equipo) |
| Tipo de material y notas | Insumo | Fase 7 (ficha de insumo e inventario) |
| Escanear series | Unidades de equipo | Fase 8 (lector de códigos) |

### Fase 2 · Programar cirugías + disponibilidad
**Entrega:** el dolor principal resuelto — saber qué está libre y apartarlo.
- Alta de cirugía: folio `CIR-###-AA`, procedimiento, hospital, doctor, personal, fecha/horas, **entrega y devolución**.
- Material: se eligen modelos de equipo e insumos con cantidad; el sistema **asigna una unidad libre** en la ventana.
- **Aviso de choque** (sin unidad libre o técnico ocupado) que pide confirmación.
- **Cotización inicial** en vivo (horas × costo por hora + insumos × precio), guardada al programar.
- Listado de cirugías con filtros + **ficha de cirugía** (datos, material, cotización inicial, estado).
- Reprogramar (recalcula cotización) y cancelar (libera unidades).
- **Tablero de disponibilidad**: cada unidad con su estado (Disponible, Reservado, En tránsito, En hospital ‹cuál›, Mantenimiento, Fuera) y su próxima reserva; consulta "¿qué está libre de A a B?".

**Listo cuando:** programo dos cirugías que se traslapan y el sistema me avisa; el tablero muestra qué unidad está reservada para cuál.

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **2.0 Pendiente 1.7** ✅ | Recorrido U4, U13 y móvil de catálogos con `qa-admin` | U4 y U13 ✔ en `docs/11` |
| **2.1 Deuda de catálogos** ✅ | Duración típica del procedimiento (precarga el horario) y hospitales donde opera el doctor (sugiere hospital) | Matriz P5–P6, D19–D21 |
| **2.2 Programar (back)** ✅ | Tablas de cirugía, folio `CIR-###-AA` automático, asignación de unidad libre, choque de unidad o técnico con confirmación, cotización inicial guardada, vista previa para el cálculo en vivo | Matriz C1–C14 en `docs/11` (API) |
| **2.3 Programar (front)** ✅ | Pantalla del mock en 3 bloques, equipo con su unidad asignada, insumos con cantidad, cotización en vivo y diálogo de choque | Matriz C1–C14 en vista |
| **2.4 Listado + ficha** ✅ | Cirugías con filtros (estado, fechas, hospital, doctor, folio) paginadas por cursor; ficha con información, hospital, personal, equipo, insumos, cotización inicial y estado | Matriz L1–L8 |
| **2.5 Reprogramar y cancelar** ✅ | Reprogramar recalcula unidades y cotización; cancelar libera unidades; no se da de baja una unidad o equipo con reservas vigentes | Matriz R1–R8 |
| **2.6 Disponibilidad** ✅ | Tablero por unidad (resumen por estado, filtros, dónde está, próxima reserva) y "¿qué está libre de A a B?" | Matriz T1–T8 |
| **2.7 Cierre** ✅ | Criterio de la fase comprobado: dos cirugías traslapadas → el formulario no deja elegir el equipo ocupado y lo dice con su folio; el tablero muestra la unidad reservada y para cuál. Integración 248/248, docs al día | Criterio de la fase |

### Fase 3 · Entregas y devoluciones
**Entrega:** el flujo completo de la cirugía con sus 5 estados.
- Vista **Entregas y devoluciones**: lista del día → al elegir una, su revisión a pantalla completa → regreso a la lista.
- Check por elemento (unidad, insumo, persona) **manual** en esta fase; se captura quién recibe/entrega.
- Devolución: piezas retornadas por insumo (consumido calculado) y cada unidad regresada; no confirma sin revisar todo.
- Estados Programada → En entrega → En hospital → Devuelta → Cerrada; la ubicación de cada unidad cambia con ellos.
- Retornados vuelven al stock; **cotización final** = inicial − retornados.
- La ficha de cirugía muestra el botón según el momento ("Iniciar entrega" / "Iniciar devolución" / resumen).
- Cada cirugía cerrada registra un **uso** por unidad.

**Listo cuando:** llevo una cirugía de Programada a Cerrada desde el celular y veo la cotización final y el stock ajustado.

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **3.1 Flujo en el back** ✅ | Migración 0019 (revisión por elemento, datos de entrega, devolución y cierre), estados Programada → En entrega → En hospital → Devuelta → Cerrada, stock (sale al iniciar la entrega, regresa lo retornado), cotización final, lista del día y usos por unidad | Matriz ED1–ED20 por API |
| **3.2 Vista Entregas y devoluciones** ✅ | Lista del día (con atrasadas) → revisión a pantalla completa por elemento con check manual, piezas retornadas, quién recibe o entrega → regreso a la lista | Matriz ED en vista, web y móvil |
| **3.3 Ficha según el momento** ✅ | Botón principal según el estado (Iniciar entrega, Continuar entrega, Iniciar devolución, Cerrar cirugía), resumen confirmado (hora, quién, cantidades), insumos con retornados, cotización inicial y final | Matriz F1–F6 |
| **3.4 Cierre** ✅ | Criterio de la fase: de Programada a Cerrada desde el celular, cotización final y stock ajustado; integración y docs | Criterio de la fase |

### Fase 4 · Mantenimiento y semáforo
**Entrega:** el equipo se cuida solo con avisos.
- Ficha de equipo/unidad: ubicación, reservas, historial de uso, historial de mantenimiento.
- Registrar mantenimiento (preventivo, correctivo, purga) con fecha, uso n.º, responsable, costo y notas.
- Usos totales, usos del ciclo y **semáforo** (verde/amarillo/rojo según `ciclo_max`); contador de **purga** con "Purgar ahora".
- Aviso al asignar una unidad en rojo o con purga pendiente.
- Mandar una unidad a mantenimiento la saca de la disponibilidad.

**Listo cuando:** una unidad que llega a 41 usos sale en rojo y el sistema avisa al querer asignarla.

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **4.1 Back de mantenimiento** ✅ | Migración 0022: historial de mantenimiento (preventivo, correctivo, purga), estado de servicio por unidad (activa, en mantenimiento con regreso estimado, fuera de servicio) y notas del equipo; ciclo, semáforo y purga calculados; la unidad en mantenimiento o fuera no se asigna y sus reservas se pasan a otra unidad libre | Matriz MT1–MT14 por API |
| **4.2 Ficha de equipo** ✅ | Ficha del modelo según el mock: resumen, tabla de unidades con estado, ciclo, usos y próxima reserva; unidad seleccionada con historial de uso y de mantenimiento; datos del modelo con notas | Matriz FE1–FE6 |
| **4.3 Acciones de mantenimiento** ✅ | Desde la ficha: enviar a mantenimiento, registrar mantenimiento, purgar ahora, fuera de servicio y regresar a servicio | Matriz MT en vista |
| **4.4 Avisos y tablero** ✅ | Al programar, la unidad asignada avisa si su ciclo está en rojo o le toca purga (se prefieren las que no); tablero con Mantenimiento y Fuera de servicio | Matriz AV1–AV4 |
| **4.5 Cierre** ✅ | Criterio de la fase, integración y docs | Criterio de la fase |

> **Al terminar la Fase 4 el sistema ya reemplaza al Excel en la operación diaria.**

---

## Bloque B · Visibilidad y usuarios

### Fase 5 · Dashboard y agenda
- Dashboard: equipo por estado, cirugías de la semana, semáforos amarillo/rojo, purgas pendientes, insumos bajo mínimo.
- Agenda semanal por hora, más día y mes; filtros por hospital, doctor y equipo.

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **5.1 Back de dashboard y agenda** ✅ | `GET /dashboard` (equipo por estado, cirugías de la semana por día, unidades en amarillo o rojo, purgas pendientes, insumos bajo mínimo, próximas cirugías) y `GET /agenda` (cirugías de un rango con filtros por hospital, doctor y equipo), sin N+1 | Matriz DB1–DB8 y AG1–AG10 por API |
| **5.2 Dashboard** ✅ | Pantalla de inicio según el mock: cuatro indicadores (equipos por estado, cirugías de la semana, ciclo de mantenimiento, stock de insumos), próximas cirugías y alertas; cada indicador lleva a su módulo | Matriz DB en vista |
| **5.3 Agenda** ✅ | Vistas Día, Semana (por hora, según el mock) y Mes, navegación entre periodos, filtros por hospital, doctor y equipo; cada cirugía abre su ficha | Matriz AG en vista |
| **5.4 Cierre** ✅ | Recorrido completo, integración y docs | Criterio de la fase |

### Fase 6 · Usuarios y portal Doctor
- Sysadmin: listado de usuarios, alta con rol, vinculación a doctor, baja que conserva historial.
- Doctor: su agenda (semana/mes), detalle de su cirugía con material y cotización, y **"Ver seguimiento completo"** (equipo e insumos con estado, avance con hora y quién, contacto del personal, cotización final). Sin costos internos ni unidades.
- Invitación por correo: requiere un servidor SMTP; mientras no exista, el Sysadmin da una contraseña temporal.

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **6.1 Back de usuarios** ✅ | Migración 0023 (vínculo usuario → doctor, correo del técnico). Sysadmin: listado, alta con rol y contraseña temporal generada por el sistema, edición, restablecer contraseña, baja que conserva historial y cierra sesiones; un doctor solo tiene un usuario | Matriz US1–US14 por API y `prueba-seguridad.sh` |
| **6.2 Pantallas de usuarios** ✅ | Listado y alta/edición según el mock, contraseña temporal que se muestra una sola vez, acceso al portal visible en el doctor y correo del técnico | Matriz US en vista |
| **6.3 Back del portal Doctor** ✅ | `/api/v1/mi/…`: agenda, detalle y seguimiento de **sus** cirugías (sin costos internos ni claves de unidad), y su perfil | Matriz PD1–PD12 por API |
| **6.4 Portal Doctor** ✅ | Inicio del doctor con su agenda (semana y mes), detalle de su cirugía, "Ver seguimiento completo" y perfil, según los mocks | Matriz PD en vista |
| **6.5 Cierre** ✅ | Recorrido completo con un usuario Doctor, integración, seguridad y docs | Criterio de la fase |

---

## Bloque C · Agregados

### Fase 7 · Inventario, gastos y proveedores
- Movimientos de insumo completos (entrada, salida, consumo, retorno, ajuste) y stock calculado desde ellos; ficha de insumo.
- Gastos por cirugía con categoría y switch **cobrable** (suma a la cotización final); ganancia por cirugía.
- CRUD de proveedores (opcional en altas de equipo e insumo).

**Listo cuando:** registro una entrada de insumo y una cirugía completa, y la ficha del insumo muestra cada movimiento con su saldo; un gasto cobrable aparece en la cotización y la ficha de la cirugía muestra la ganancia.

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **7.1 Back de proveedores e insumo** ✅ | Migraciones 0024–0025: `PROVEEDOR` (nombre, surte equipo/insumos/ambos, contacto, teléfono, correo), proveedor opcional en equipo e insumo, catálogos de tipos de material y categorías de gasto, tipo y notas del insumo; CRUD `/proveedores`, `/tipos-material` y `/categorias-gasto` con registros ligados | Matriz PV1–PV8 y CT1–CT2 por API |
| **7.2 Back de movimientos** ✅ | Migraciones 0026–0027: `MOVIMIENTO_INSUMO` (entrada, salida, retorno, ajuste) con fecha, usuario, cirugía y saldo; carga inicial de lo que ya hay; el stock solo cambia con un movimiento (alta, entrada, ajuste, iniciar entrega, confirmar devolución) en la misma transacción; listado por cursor, ficha y resumen del inventario | Matriz MV1–MV12 por API |
| **7.3 Back de gastos** ✅ | Migraciones 0028–0029: `GASTO` por cirugía (concepto, categoría, monto, fecha, cobrable); se capturan con la cirugía Programada o En entrega (al confirmar la entrega quedan congelados); los cobrables se suman a la cotización inicial y final (y los ve el doctor como renglón); ganancia = cotización − gastos; listado `/gastos` con resumen del periodo | Matriz GA1–GA12 por API |
| **7.4 Pantallas de inventario y proveedores** ✅ | Inventario según el mock (mosaicos, filtros, registrar entrada, últimos movimientos), ficha de insumo con movimientos y saldo, alta/edición con tipo, notas y proveedor (stock de solo lectura al editar), proveedor en el alta de equipo, pantalla de proveedores, pestañas Tipos de material y Categorías de gasto en Catálogos | Matriz PV, MV en vista |
| **7.5 Pantallas de gastos** ✅ | Pantalla Gastos (resumen del periodo, listado, registrar/editar), gastos ligados y resumen económico en la ficha de la cirugía, cotización con los cobrables | Matriz GA en vista |
| **7.6 Cierre** ✅ | Criterio de la fase, integración, seguridad y docs | Criterio de la fase |

### Fase 8 · Lector de códigos y QR
- Escaneo con cámara (móvil) y lector USB (web) en el checklist; rechaza códigos ajenos y avisa repetidos; guarda manual vs. escaneo.
- Entradas de insumo por código de barras; alta de unidades leyendo la serie.
- QR imprimible por unidad.

**Listo cuando:** en el celular escaneo el QR de una unidad y el código de barras de un insumo en la entrega y quedan revisados "por escaneo"; un código ajeno se rechaza y uno repetido avisa; registro una entrada de insumo leyendo su código de barras e imprimo el QR de una unidad.

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **8.1 Back de escaneo** ✅ | Migración 0030 (método de la entrada). `POST /cirugias/{id}/revision/{etapa}/escaneo` `{codigo}`: busca el elemento de esa revisión por clave de unidad, serie o QR, y por clave o código de barras del insumo; lo marca con método `ESCANEO`; código ajeno → 422, ya revisado → aviso; `GET /insumos/por-codigo/{codigo}`; entradas con método manual/escaneo; contenido del QR = clave de la unidad | Matriz ES1–ES10 por API |
| **8.2 Lector en la revisión** ✅ | Componente lector: cámara a pantalla completa (móvil, según el mock) y campo para lector USB o teclado (web); en la revisión marca el elemento, avisa ajeno o repetido y muestra "escaneado h:mm" | Matriz ES en vista, web y móvil |
| **8.3 Entradas y series por código** ✅ | Registrar entrada leyendo el código de barras (con piezas +/−); en el alta o edición de equipo, leer la serie de una unidad nueva | Matriz EB1–EB5 |
| **8.4 QR imprimible** ✅ | Desde la ficha de equipo: etiqueta con QR, clave, nombre y serie, de una unidad o de todas, lista para imprimir | Matriz QR1–QR4 |
| **8.5 Cierre** | Criterio de la fase, integración y docs | Criterio de la fase |

### Fase 9 · Detalles y pulido
- Cotización a PDF con formato de la ficha (logo, folio, hospital).
- Línea de tiempo (Gantt) por equipo.
- Plantillas por procedimiento y kits (precargan material al programar).
- Historial de cambios de la cirugía y auditoría (RNF-07).
- Ficha de hospital completa (ubicación, foto, equipo presente).
- Reportes por periodo: uso por equipo, cirugías por hospital/doctor, cotización, gastos y ganancia.
- **Búsqueda eficiente sin importar acentos ni mayúsculas** (`cirugia` encuentra "Cirugía", `pena` encuentra "Peña"): columnas de búsqueda con colación `UNICODE_CI_AI` de Firebird, índices sobre ellas y búsqueda por prefijo; si un catálogo crece mucho, evaluar el índice de texto completo.
- Páginas de error (404/403/500/503) y revisión final de estados vacíos.

**Listo cuando:** al programar, el procedimiento precarga su plantilla y puedo sumar un kit; la ficha de la cirugía muestra su historial y se imprime la cotización como PDF; el hospital tiene su ficha con foto y mapa; veo la línea de tiempo de un equipo y los reportes del periodo; buscar `cirugia` encuentra "Cirugía".

| Paso | Qué entrega | Listo cuando |
|---|---|---|
| **9.1 Plantillas y kits** ✅ | Migración 0031: `KIT` (clave `KIT-001` generada, nombre) y `PLANTILLA_DETALLE` (de procedimiento o de kit: modelo de equipo o insumo con cantidad); plantilla en el alta/edición del procedimiento (mock AltaProcedimiento), catálogo de kits (accesorios e instrumental del Excel); al programar, el procedimiento precarga su plantilla y "Agregar kit" suma sus elementos, todo ajustable | Matriz PK1–PK8 |
| **9.2 Historial y cotización en PDF** ✅ | Migración 0032: historial de la cirugía (alta, reprogramación con antes → después, cambios de estado, cancelación, gastos) con quién y cuándo; tarjeta "Historial de cambios" en la ficha; cotización imprimible / PDF con logo, folio, hospital y renglones (ficha y portal del doctor) | Matriz HC1–HC6 |
| **9.3 Ficha de hospital** ✅ | Migración 0033 (y 0034 para la plantilla, 0035 para la búsqueda): ubicación (latitud/longitud) y foto del hospital (JPEG/PNG/WebP, tope de tamaño); ficha según el mock: mosaicos (cirugías del mes, equipo ahí ahora, doctores que operan), datos con "Abrir mapa", contactos, cirugías del hospital y "Programar cirugía aquí" | Matriz FH1–FH7 |
| **9.4 Línea de tiempo y reportes** ✅ | Línea de tiempo por equipo (unidades × días con sus ventanas de renta y mantenimiento) en la ficha de equipo; pantalla Reportes por periodo: uso por equipo, cirugías por hospital y por doctor, cotización, gastos y ganancia | Matriz LT1–LT4, RP1–RP6 |
| **9.5 Búsqueda sin acentos** ✅ | Columnas de búsqueda con colación `UNICODE_CI_AI`, índices y búsqueda por prefijo en catálogos, cirugías e insumos | Matriz BA1–BA4 |
| **9.6 Errores y estados vacíos** ✅ | Revisión de 404/403/500/503 según el mock, aviso de conexión perdida sin bloquear la pantalla, estados vacíos con `EstadoVacio` y prosa neutra | Matriz EV1–EV4 |
| **9.7 Cierre** | Recorrido completo, integración, seguridad y docs | Criterio de la fase |

---

## Notas
- RF-82 lista "material preparado" como paso del seguimiento del doctor, pero RF-40a prohíbe ese estado. En la Fase 6 se usan solo los 5 estados.
- La regla de redondeo de horas (fracciones) se fija en la Fase 2, al implementar la cotización.
