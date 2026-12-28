# 09 · Decisiones técnicas y buenas prácticas

Registro de lo que **ya está decidido y validado**. Antes de proponer algo, revisar aquí: no se reinventa ni se cambia sin una razón nueva y el visto bueno del usuario. Cada decisión nueva se agrega a este archivo.

## 1. Proyecto y forma de trabajo
| Decisión | Detalle |
|---|---|
| Avance | Pasos cortos del plan (`06`), cada uno funcionando, probado y revisado antes del siguiente. |
| Alcance | No inventar reglas de negocio, estados ni contenido. Preguntar solo lo que sale de los docs. |
| Codificación | UTF-8 sin BOM y LF en todo. Nunca escribir archivos con PowerShell 5.1. |
| Paquetes JS | Solo pnpm. npm prohibido. |
| Git | Repo `salus-salata` en GitHub; commits pequeños por paso con mensaje en español. |

## 2. Arquitectura
| Decisión | Detalle |
|---|---|
| Contenedores | `frontend` (nginx + Vue), `backend` (Go), `db` (Firebird 5.0.4), orquestados con docker compose. Ver `08`. |
| Puerta única | Solo nginx se publica; reenvía `/api` al backend. Mismo origen → sin CORS en producción. |
| Base de datos | Firebird con **alias** `salus` en `databases.conf`; nunca la ruta real. `DatabaseAccess = Restrict` al volumen. |
| Usuario de BD | La API usa `SALUS_APP` (dueño de la base). SYSDBA solo para mantenimiento; la API se niega a arrancar con él. |
| Imagen backend | Multi-etapa, distroless, usuario no root, solo lectura, sin capacidades. Healthcheck con el propio binario. |

## 3. Backend (Go + Fiber v3)
| Decisión | Detalle |
|---|---|
| Estructura | `cmd/api` + `internal/{config, database, model, repository, service, handler, router, middleware, response, security, docs}`. Sin capas ni interfaces que no se usen. |
| Capas | `handler` (HTTP: leer, validar, responder) → `service` (reglas, sin HTTP) → `repository` (único lugar con SQL). |
| Configuración | Variables de entorno validadas al arrancar; si algo falta, no arranca y dice qué. |
| Validación | `go-playground/validator` con etiquetas `validate` y mensajes en español por campo. |
| Logs | `log/slog` (librería estándar). Texto en desarrollo, JSON en producción. Nunca contraseñas, tokens, cookies ni cuerpos. |
| Gorutinas | Solo si hacen falta, con forma clara de terminar. Hoy la única es la del servidor HTTP. Nada de procesos en segundo plano para limpiezas: se hacen en el flujo (p. ej. sesiones vencidas al iniciar sesión). |
| Zonas horarias | Fechas como `TIMESTAMP WITH TIME ZONE`, se guardan en UTC desde Go. `time/tzdata` va dentro del binario. |
| Servicios externos | Un paquete por servicio en `internal/client/`, `http.Client` con timeout y `context`, credenciales en `.env`. |

## 4. Base de datos y consultas
| Decisión | Detalle |
|---|---|
| Migraciones | `internal/database/migrations/NNNN_descripcion.sql`, embebidas, en orden, una transacción cada una, con checksum: **una aplicada no se edita**. |
| Firebird + transacciones | Firebird no permite usar en la misma transacción una tabla creada en ella: los datos iniciales de una tabla nueva van en la **siguiente** migración. |
| SQL | Siempre parametrizado (`?`). |
| Transacciones | **Atomicidad e integridad**: toda operación que escribe en más de un paso, o que lee para luego escribir, va en una transacción con `service.enTx` (todo o nada). Padre e hijos (hospital + contactos, equipo + tarifa + unidades) se guardan juntos. Llaves foráneas siempre declaradas y con nombre; nada de datos a medias ni huérfanos. Lo lento (argon2) se calcula antes de abrir la transacción. Única excepción: la auditoría de intentos fallidos se guarda aunque la operación falle. |
| N+1 | Prohibido. Relaciones con `JOIN` o `IN` por lote. |
| Paginación | `OFFSET … ROWS FETCH NEXT … ROWS ONLY` solo en tablas pequeñas (usuarios, catálogos). Tablas que crecen (cirugías, movimientos, auditoría) → paginación por cursor (keyset). |
| Identificadores | **UUID v7** en todas las tablas (también `ROL`), generado en Go (`model.ID`) y guardado como `BINARY(16)`. En JSON viaja como texto (`"0193…-…"`). v7 lleva el tiempo al inicio: los índices crecen en orden y no se fragmentan. En DBeaver se lee con `UUID_TO_CHAR(ID)`. En desarrollo el esquema de Fase 0 se rehízo directamente con UUID (sin migraciones de conversión). Usuario y correo en minúsculas con `UNIQUE`. |
| Roles en código | El código se refiere a un rol por su `CLAVE` (`SYSADMIN`, `ADMIN`, `DOCTOR`), nunca por su id. |
| Textos que se comparan | Nombres y búsquedas en columnas `COLLATE UNICODE_CI_AI`: "holep" = "Holep" y "cirugia" = "Cirugía" al validar duplicados y al buscar. Se usa desde la Fase 1 en las columnas nuevas; los índices de texto completo siguen para la Fase 9 si hacen falta. |
| Listas cerradas | Si los valores son fijos y conocidos (p. ej. puesto del técnico, estado de la república), no se crea tabla: columna `VARCHAR` con `CHECK (… IN (…))`, la misma lista en Go (`validate:"oneof=…"`) y un `v-select` en el front. Agregar un valor = migración nueva que cambia el `CHECK`. |
| Duplicados y baja lógica | Las **claves** (equipo, insumo, hospital) son únicas para siempre, aunque el registro se dé de baja: las referencias históricas no cambian de dueño. Los **nombres** solo se validan entre registros activos (índice único parcial `WHERE ACTIVO`, Firebird 5). |
| Claves entre equipo e insumo | Tabla `CLAVE_CATALOGO (CLAVE PK, TIPO)`: equipo e insumo registran ahí su clave en la misma transacción, así la BD impide que se repita entre los dos (RF-08). |
| Tarifas | Nunca se sobrescriben: cambiar el costo por hora crea una fila nueva en `TARIFA_EQUIPO` con su `VIGENTE_DESDE`. Da el historial de precios y la cotización usa la vigente en la fecha de la cirugía. | Un cambio el mismo día corrige la tarifa de ese día. "Hoy" es la fecha de México (`model.Hoy()`, zona America/Mexico_City). |
| Unidades de equipo | El alta y la edición del equipo mandan la lista completa de `unidades`: sin `id` se crea (clave `EQ-001-NN` del consecutivo `UNIDAD:<clave>`), con `id` se actualiza y las guardadas que falten se dan de baja lógica, todo en la transacción del equipo. Si la edición omite `unidades`, no se tocan. La serie se guarda en mayúsculas y es única entre unidades activas. La baja del equipo da de baja sus unidades. | Sustituye a los endpoints `/equipos/{id}/unidades` propuestos: un solo guardado atómico, igual que hospital + contactos. En la Fase 2 la baja de una unidad rentada se bloqueará. |
| Stock | Nunca negativo: `CHECK (STOCK_ACTUAL >= 0)` en la BD y validación en el back. Desde la Fase 7 solo cambia con un movimiento (§16): uno que lo deje negativo se rechaza (409 `STOCK_INSUFICIENTE`). |
| Purga | La decide el usuario por equipo (`REQUIERE_PURGA`). `PURGA_CADA` solo es obligatorio si requiere purga (`CHECK`). |
| Direcciones (México) | **Normalizadas con catálogo**: `ESTADO` (32 entidades, clave INEGI y abreviatura), `MUNICIPIO` (INEGI) y `ASENTAMIENTO` (colonias con C.P., SEPOMEX). Una dirección guarda calle, números y `ASENTAMIENTO_ID`; C.P., colonia, municipio y estado salen del catálogo con JOIN. En el formulario el C.P. carga sus colonias (`GET /api/v1/codigos-postales/{cp}`) y llena municipio y estado. Catálogo cargado: Hidalgo y sus 6 vecinos (México, Querétaro, San Luis Potosí, Veracruz, Puebla, Tlaxcala). Se genera con `cmd/catalogo-direcciones` (CSV de INEGI y hojas de SEPOMEX exportadas a CSV) en `internal/database/catalogos/direcciones.csv.gz`, embebido en el binario; la API carga al arrancar los estados que falten (uno por transacción, ~11 s la primera vez). Para sumar un estado: regenerar el archivo con su hoja. |

## 5. API
| Decisión | Detalle |
|---|---|
| Rutas | REST, `/api/v1/...`, recursos en plural y en español. Lo que rompa compatibilidad va a `/api/v2`. |
| Formato | JSON `camelCase`. Éxito `{data}`; listados `{data, meta:{page,pageSize,total}}`; nunca un arreglo suelto. |
| Errores | `{error:{code, message, details?, requestId}}`. `code` estable para el front; `message` en lenguaje del usuario. Un 500 nunca expone detalles. |
| Extensibilidad | Peticiones y respuestas como objeto; campos desconocidos se ignoran; los cambios son aditivos. |
| Paginación | `?page=1&pageSize=20`, máximo 100; fuera de rango → 422. |
| Búsqueda y orden | `?q=texto` (contiene, sin acentos ni mayúsculas) y `?sort=campo` o `?sort=-campo` (descendente). Cada recurso declara qué campos se pueden ordenar; otro valor → 422. |
| CRUD de catálogos | `GET /recurso?estado=activos\|inactivos\|todos` (listado; `activos` por omisión, otro valor → 422 en `estado`; respeta búsqueda, orden, paginación y `total`), `GET /recurso/{id}` (también devuelve los dados de baja), `POST` → 201, `PUT /recurso/{id}` → 200, `DELETE /recurso/{id}` → 204 = **baja lógica** (`ACTIVO = false`), `POST /recurso/{id}/reactivar` → 200 con el registro. Cada registro trae `activo`. Los desactivados siguen visibles y se pueden reactivar (§24). Un id inexistente → 404; editar o dar de baja uno dado de baja → 404; un duplicado → 409 con el campo en `details`. |
| Documentación | OpenAPI 3.1 escrito a mano en `internal/docs/openapi.yaml`, servido con Scalar en `/docs` solo en desarrollo. Se actualiza con cada endpoint. |

## 6. Seguridad
| Decisión | Detalle |
|---|---|
| Contraseñas | **argon2id** (19 MiB, t=2, p=1, OWASP) con sal aleatoria, formato PHC. Rehash automático si cambian los parámetros. |
| Política | 12–128 caracteres; no contener usuario ni correo (NIST 800-63B: largo antes que reglas de complejidad). |
| Token de acceso | JWT HS256, 15 min, en `Authorization: Bearer`. Solo se acepta HS256 (rechaza `none`). Secreto `JWT_SECRET` ≥ 32 caracteres. |
| Refresh | Aleatorio de 256 bits en cookie `salus_refresh` (`httpOnly`, `SameSite=Strict`, `Secure` en producción, ruta `/api/v1/auth`). En BD solo su SHA-256. 7 días. |
| Rotación | Cada refresh revoca el anterior y emite otro de la misma familia. Si llega uno ya usado → se revoca la familia completa (posible robo). |
| Fuerza bruta | 10 logins/min por IP (limiter) + máx. 5 fallidos por cuenta y 20 por IP en 15 min (contados en `AUDITORIA_ACCESO`) → 429. |
| Anti-enumeración | Mismo mensaje y mismo tiempo para usuario inexistente, contraseña incorrecta o cuenta inactiva (se verifica contra un hash falso). |
| Primer acceso | El Sysadmin inicial se crea desde `INITIAL_ADMIN_*` solo si no hay ninguno, y debe cambiar la contraseña: hasta entonces la API responde `PASSWORD_CHANGE_REQUIRED` en todo salvo `me`, `contrasena` y `logout`. |
| Cambio de contraseña | Cierra todas las sesiones del usuario y abre una nueva. |
| Roles | En BD (`ROL`). El token lleva el rol; `RequireRole` autoriza en cada ruta. El back es la autoridad; el front solo oculta. |
| Auditoría | `AUDITORIA_ACCESO`: login correcto, fallido, bloqueado, logout, reuso de refresh y cambio de contraseña, con IP y User-Agent. |
| Protección general | Límite por IP con ventana deslizante (120/min general, 30/min escrituras; `POST /auth/refresh` no cuenta como escritura para que los demás usuarios de la misma IP no tiren la sesión), `User-Agent` obligatorio en `/api`, escrituras solo JSON, helmet, 1 MB por petición, timeouts y tope de conexiones. |
| CORS | Solo orígenes exactos; sin `*`; https obligatorio en producción. En producción no se usa. |
| IP real | nginx manda `X-Real-IP`; el backend solo la lee si la petición viene de `TRUSTED_PROXIES` (la IP fija de nginx, `172.28.0.10` en la red `salus`). Directo al backend se ignora. |

## 7. Frontend
| Decisión | Detalle |
|---|---|
| Regla de oro | **Mobile first y Vuetify first.** Componentes propios solo en casos especiales (p. ej. cards de métricas). |
| Configuración global | `src/plugins/vuetify.ts` es el único lugar para tema, colores, defaults y aliases. Sin colores, CSS ni clases sueltas en los `.vue` salvo casos especiales justificados. |
| Tema | `salus` (claro) y `salusOscuro`, con la paleta de `05`. Colores propios: `brand`, `transito`, `text-secondary`, `text-muted`. Se usan por nombre (`color="..."`, `text-text-muted`). |
| Defaults | Cada componente se predefine en `defaults` (campos outlined, botón texto, cards con borde, alertas tonales, drawer con borde, etc.). En los `.vue` solo van las props propias del caso. |
| Aliases | Componentes virtuales para variantes repetidas: `btn-primario`, `btn-icono`, `campo-busqueda`. |
| Iconos | Lucide (trazo suave) como set por defecto, registrados en `src/plugins/icons.ts` y usados **solo por alias** (`$usuarios`); se importan uno por uno (tree-shaking). |
| Tipografía | Poppins 400/500/600/700 desde `@fontsource/poppins` (sin CDN). |
| SASS | `src/styles/settings.scss`: fuente, botones sin mayúsculas y `$color-pack: false` (quita la paleta Material). |
| Tree-shaking | `vite-plugin-vuetify` con `autoImport`: solo se empaqueta lo que se usa. Páginas cargadas bajo demanda en el router. |
| Espaciado | 1) **Grid primero**: bloques de la página en `v-row` (density `comfortable` global) / `v-col`; el gutter es el espacio estándar. 2) Dentro de un `d-flex`, solo `ga-*` con la escala **2 (8 px)** entre elementos relacionados (botones, icono+texto) y **4 (16 px)** entre grupos. 3) `pa-4` solo en contenedores que no traen padding propio (p. ej. el prepend del drawer). 4) **Nunca márgenes** (`ma-*`, `mt-*`, `mb-*`…) ni valores fuera de la escala. 5) Si un espaciado debe cambiar en toda la app, se cambia en `defaults` o en SASS, no en cada archivo. 6) **Separar bloques dentro de un `v-row`** (p. ej. título ↔ formulario, formulario ↔ pie legal): padding de la propia `v-col` (`pb-6` o `pt-6`, 24 px), nunca margen; así queda en las pantallas de acceso. |
| Validación | **Todo campo lleva `:rules`** con las reglas de `src/utils/rules.ts` (sin librerías). Mismos límites que el back. |
| Identificadores y claves | **El usuario nunca teclea claves ni números internos.** Doctor: secuencia de Firebird (`DOC-0001`; puede tener huecos). Hospital (`HGO-001`, por estado de la colonia), insumo (`INS-0001`), equipo (`EQ-001`) y unidad (`EQ-001-01`): tabla `CONSECUTIVO` incrementada con `UPDATE … RETURNING` dentro de la transacción del alta (sin huecos: si el alta falla, el número no se consume). Las claves no cambian al editar; en la edición se muestran con `CampoGenerado` (solo lectura). |
| Formatos de texto | Listas BLANCAS iguales en back (`handler/reglas.go`) y front (`utils/rules.ts`): `nombre` (personas: letras, espacios, . ' -), `textogeneral` (letras, números, espacios y . , # / ( ) ' & + - °), `numdomicilio`, `codigo`, `clavehospital`, `telefono`, `cp`. Se valida sin los espacios de los extremos. Todo lo demás (< > { } [ ]  ` $ | ^ ~ = * % " ; control, emojis) se rechaza. |
| Tope de caracteres | `counter` global en `VTextField`/`VTextarea` (defaults) y `maxlength` en cada campo: no deja escribir de más y el contador lo muestra al enfocar. Mismos máximos que el back. |
| Carga (skeletons) | `v-skeleton-loader` solo en el **contenido de la página**, nunca en sidebar ni header. Preferible un solo skeleton para toda la página (una animación de un jalón); si partes de la UI dependen de peticiones distintas, cada una lleva su propio skeleton para no bloquear el resto. También en listas y tablas al paginar (`loading` de `v-data-table` con skeleton de filas). |
| Transiciones | Usar las transiciones de Vuetify (`v-fade-transition`, `v-expand-transition`, `v-slide-y-transition`, prop `transition`) cuando algo aparece o desaparece, para evitar saltos. Sin animaciones CSS propias. |
| Fuentes | Títulos con **Poppins** (600/700) y texto con **Inter** (400/500), vía `$heading-font-family` y `$body-font-family`. |
| Menú | `src/config/menu.ts`: secciones, opción sola u opción con hijos (módulo + altas), filtrado por rol. |
| Diseño | `05-guia-diseno.md` y los mocks; el usuario da instrucciones al llegar a cada pantalla. |
| Errores | Siempre amigables (toast o alerta). Nunca códigos, enums, stack ni `requestId` crudo. El front traduce cada `code` de la API. |
| Patrón CRUD (front) | Un catálogo nuevo = servicio con `crearRecurso<T, D>(ruta)` + página de listado (`ListadoCrud` + `useListado` + `useBaja` + `DialogoEliminar`) + página de formulario (`FormularioCrud` + `SeccionFormulario` + `useFormulario`) + rutas, pestaña en `config/catalogos.ts` y menú. Todo el diseño del listado, formulario, acciones, baja y estados vacíos vive en esos componentes: cambiarlo ahí cambia todos los catálogos. Toasts con `useAvisosStore().exito()/error()` (`v-snackbar-queue`). Estados vacíos con `v-empty-state`. En móvil la lista abre la edición y la baja se hace desde el formulario. |
| Patrón CRUD (back) | Por catálogo: migración, `model`, `repository` (lista blanca de orden e índices únicos → campo), `service` (escrituras de varios pasos en `enTx`), `handler` con `consulta()`, `idParam()` y `errorCatalogo()`, y una línea `crud(...)` en el router. |
| Token de acceso | Solo en memoria (Pinia), nunca en `localStorage`. Al recargar la página se pide uno nuevo con `/auth/refresh`. |
| Refresh | Una sola renovación a la vez: si varias peticiones reciben 401 juntas, esperan la misma promesa (dos renovaciones simultáneas parecen robo y cierran la sesión). |
| Roles | Guardas de ruta y menús por rol, solo para la experiencia; la seguridad real está en el back. |
| Validación | Las mismas reglas que el back (largos, obligatorios) para avisar antes de enviar. |

## 8. Integración (paso 0.6)
| Decisión | Detalle |
|---|---|
| Puerta única | Contenedor `frontend`: `nginxinc/nginx-unprivileged` (sin root, solo lectura) sirve `dist/` y reenvía `/api/` a `backend:8080`. `/docs` no se expone por nginx. Cabeceras de seguridad y CSP en `frontend/nginx.conf`. |
| Build del front | Node 24 + corepack (instala el pnpm fijado en `package.json`); `pnpm install --frozen-lockfile`. |
| Desarrollo | Vite reenvía `/api` a `localhost:8080`: mismo origen que producción, sin CORS. |
| Cliente HTTP | `src/services/api.ts`: único punto de llamadas; normaliza errores a `ApiError` con mensaje amigable; ante 401 renueva una sola vez (promesa compartida) y reintenta. |
| Sesión en el front | `src/stores/auth.ts`: token en memoria; al abrir la app se recupera con `/auth/refresh`; si la sesión se pierde trabajando, vuelve al login con `?volver=` (solo rutas internas). Solo un refresh rechazado (401/403) cierra la sesión; si falla por algo pasajero (429, red, 5xx) se lanza el error sin cerrarla y la pantalla lo muestra conservando lo capturado (`esPasajero` en `api.ts`). |
| Guardas | `meta.publica` y `meta.roles` en las rutas; primer acceso obliga a `/cambiar-contrasena`; rol sin permiso → página 403 dentro del layout. |
| Pruebas | `scripts/prueba-integracion.sh`: SPA, CSP, IP real detrás de nginx, cookie, sesión completa y limpieza de datos de prueba. |

## 9. Ajustes posteriores
| Decisión | Detalle |
|---|---|
| Mensajes de campos | Sin `hideDetails: 'auto'`: cada campo reserva el espacio del mensaje y no salta al validar. Solo `campo-busqueda` usa `hide-details`. |
| Pantallas de acceso | `AuthLayout`: panel de marca (color primario, frase sin nombre de usuario y animación Lottie `public/hospital-lottie.json`) + formulario con la marca centrada y pie legal. En móvil solo el formulario. Lo usan login y cambio de contraseña. |
| Pestañas viejas | Tras un despliegue, una pestaña abierta pide archivos de pantallas que ya cambiaron de nombre (404). `router.onError` detecta el error de carga y recarga la app en la pantalla destino (una vez por destino cada 10 s). El login no borra la contraseña antes de confirmar la navegación. |
| Lottie | `lottie-web` build *light* (sin `eval`, compatible con la CSP), en el componente `AnimacionLottie`; respeta "reducir movimiento". |
| Producción | `docker-compose.prod.yml` encima del base: solo nginx publica puertos, HTTPS obligatorio con HSTS, `APP_ENV=production`, sin `/docs`, sin CORS, cookies `Secure`, logs JSON. Certificados en `infra/certs/` (no se suben). |
| Pruebas | `scripts/prueba-integracion.sh`, `scripts/prueba-seguridad.sh` (ataques) y `scripts/prueba-produccion.sh`. `backend/cmd/hash` genera hashes para usuarios temporales de prueba. |
| PWA | Instalable (manifest + iconos + theme-color), **sin service worker ni modo sin conexión**. Logos claro/oscuro en `src/assets`, `AppMarca` cambia según el tema. |
| Contraseñas | Componente `CampoContrasena` (ojo para mostrar/ocultar) en todos los campos de contraseña. |
| Alertas de formulario | Alias `AlertaFormulario` con `mb-5`: única excepción a "sin márgenes"; compensa el espacio de mensajes que reservan los campos. |
| Marca | `AppMarca` muestra solo el logo (sin el nombre). |
| Cambio de contraseña | Comparte el bloqueo del login: cada contraseña actual incorrecta cuenta como intento fallido de la cuenta y de la IP; además, límite de 10/min. |
| Entornos | Pruebas y producción como proyectos compose separados (`salus-pruebas` / `salus-prod`) con su propio volumen, red, puertos y secretos; `scripts/entorno.sh`; respaldos con `gbak` y copia de producción a pruebas. Ver `10-entornos.md`. |
| Sesión | Token de acceso 15 min; sesión renovable 7 días desde el último uso (`REFRESH_TOKEN_TTL`). |

## 10. Cirugías (Fase 2)
Decisiones tomadas el 2026-11-26 mientras el usuario no estaba; las marcadas **(provisional)** se confirman con él al revisar.

| Decisión | Detalle |
|---|---|
| Folio | `CIR-###-AA` lo genera el sistema (el usuario nunca lo teclea): consecutivo `CIRUGIA:<AA>` en `CONSECUTIVO`, con `AA` = año (México) en que se programa; 3 dígitos mínimo (`CIR-001-26`), crece solo si pasa de 999. No cambia al reprogramar. |
| Horario | Una fecha y cuatro horas del mismo día: entrega ≤ inicio < fin ≤ devolución. Se guardan como `TIMESTAMP WITH TIME ZONE` en UTC, convertidas desde la zona de México. La API recibe y devuelve `fecha` (AAAA-MM-DD) y horas `HH:MM`. |
| Horas completas | Decidido por el usuario (2026-11-26): la ventana entrega → devolución siempre es de **horas completas** (la hora de entrega puede ser cualquiera, p. ej. 9:20 → 14:20). El back responde 422 en `devolucion` si no lo es; en el front la devolución se elige de una lista de horas completas desde la entrega. `horasCobro = minutos / 60`. |
| Tarifa | La vigente en la fecha de la cirugía (`VIGENTE_DESDE <= fecha`, la más reciente); si la cirugía es anterior a la primera tarifa, se usa la primera. |
| Importes | Se calculan en centavos (enteros) y se guardan `NUMERIC(14,2)`. Equipo = horasCobro × costo por hora; insumo = piezas llevadas × precio. Los gastos cobrables se suman como renglones `GASTO` al leer la cotización (§16). |
| Equipo en la cirugía | Se pide por **modelo** con cantidad; el back asigna unidades libres (una fila de `CIRUGIA_EQUIPO` por unidad, orden por clave). Una unidad está ocupada si tiene otra cirugía no cancelada cuya ventana entrega → devolución se traslapa (`a.entrega < b.devolucion AND a.devolucion > b.entrega`). |
| Choque | Decidido por el usuario (2026-11-26): **no se programa con equipo o personal no disponible**, ni con confirmación. El formulario consulta la disponibilidad de la ventana antes de guardar: los modelos sin unidades libres y los técnicos ocupados no se pueden elegir (se dice por qué y con qué folio), y la cantidad no pasa de las unidades libres. El back es la autoridad: si al guardar falta una unidad o un técnico está ocupado, responde `409` `CHOQUE` con un `details` por elemento y no guarda. `confirmarChoques` ya no existe (se ignora). Las filas "Sin unidad" guardadas antes se respetan, pero reprogramar exige unidades para todo. |
| Concurrencia | La asignación bloquea las filas de `EQUIPO` de los modelos pedidos (`SELECT … WITH LOCK`) dentro de la transacción: dos altas simultáneas no toman la misma unidad; si chocan, la segunda responde 409 (`CONFLICT`) y se reintenta. |
| Insumos | Al programar no se descuenta stock (se mueve en la entrega, Fase 3); solo se muestra. Un insumo por renglón, piezas ≥ 1. |
| Cotización inicial | Se guarda al programar en `COTIZACION_CONCEPTO` (etapa `INICIAL`, un renglón por modelo de equipo y uno por insumo, con FK a `EQUIPO` o `INSUMO`). Reprogramar la recalcula (se reemplazan los renglones `INICIAL`). |
| Vista previa | `POST /api/v1/cirugias/previsualizacion` recibe el mismo cuerpo que el alta (más `cirugiaId` opcional al reprogramar, para no chocar consigo misma) y devuelve horas, unidades asignadas, choques y cotización sin guardar nada. El front la llama en vivo. |
| Estados | Solo los 5 + Cancelada (`CHECK`). En la Fase 2: se crea `PROGRAMADA`; reprogramar y cancelar solo desde `PROGRAMADA`. |
| Cancelar | `POST /api/v1/cirugias/{id}/cancelacion` → `CANCELADA`. La unidad queda registrada, pero una cirugía cancelada no ocupa unidades. No hay `DELETE`. |
| Listado | `GET /api/v1/cirugias` con paginación por **cursor** (tabla que crece): `?pageSize=20&cursor=…`, filtros `estado`, `desde`, `hasta` (fecha), `hospitalId`, `doctorId`, `q` (folio). Orden: entrega más reciente primero. Respuesta `{data, meta:{pageSize, nextCursor}}` (`nextCursor` nulo al final). |
| Baja de equipo con reservas | No se da de baja un equipo ni se quita una unidad con reservas vigentes (cirugía `PROGRAMADA`, `EN_ENTREGA` o `EN_HOSPITAL`): `409` con el folio. |
| Roles | Sysadmin y Admin. Doctor recibe 403 (su portal es Fase 6). |
| Historial de cambios | Fase 9, como dice el plan. Se guarda quién programó (`CREADO_POR`). |
| Disponibilidad | `GET /api/v1/disponibilidad/equipos?desde=AAAA-MM-DDTHH:MM&hasta=…&cirugiaId=` (hora de México; `cirugiaId` excluye a esa cirugía al reprogramar): cada modelo activo con `numUnidades`, `libres`, `unidadesLibres` y `ocupadas` (unidad + folio). `GET /api/v1/disponibilidad/tecnicos?desde&hasta&cirugiaId`: cada técnico activo con `libre` y `folios`. Los usa el formulario de cirugía y la consulta "¿qué está libre de A a B?" del tablero. |
| Tablero de unidades | `GET /api/v1/disponibilidad/unidades`: cada unidad activa con su estado derivado de sus cirugías: **En tránsito** (cirugía `EN_ENTREGA`), **En hospital** (`EN_HOSPITAL`, con el hospital), **Reservado** (tiene una cirugía `PROGRAMADA` cuya entrega cae en los próximos 7 días, "sale esta semana", como dice el mock) y **Disponible** (lo demás, en almacén). Con "libre a partir de" y "próxima reserva". Mantenimiento y Fuera de servicio llegan en la Fase 4. **(provisional: la ventana de 7 días de Reservado)** |
| Duración típica (2.1) | `PROCEDIMIENTO.DURACION_HORAS` opcional, entero 1–24. Al programar, elegir el procedimiento con inicio capturado llena el fin = inicio + duración. |
| Hospitales del doctor (2.1) | Tabla `DOCTOR_HOSPITAL` (doctor, hospital, único por par). El alta y la edición del doctor mandan la lista completa `hospitales` (ids), en la misma transacción. La edición solo reemplaza los vínculos con hospitales **activos**: los de un hospital dado de baja se conservan (no se ven ni se pueden mandar) y vuelven al reactivarlo. Al programar, elegir un doctor con un solo hospital lo propone; con varios, los suyos salen primero en la lista. |

## 11. Entregas y devoluciones (Fase 3)
Decisiones tomadas el 2026-11-26 sin el usuario (se marcan **(provisional)** las que conviene confirmar).

| Decisión | Detalle |
|---|---|
| Momentos y estados | **Iniciar entrega** (Programada → En entrega: el material sale del almacén) · **Confirmar entrega** en el hospital con todo revisado y quién recibe (En entrega → En hospital) · **Iniciar devolución** (crea su revisión; sigue En hospital) · **Confirmar devolución** con todo revisado, piezas retornadas y quién entrega (En hospital → Devuelta) · **Cerrar cirugía** desde la ficha (Devuelta → Cerrada; los gastos se capturan antes, mientras está Programada o En entrega, §16). Ningún otro salto; cada uno valida el estado de origen (409 si no). Reprogramar y cancelar siguen solo desde Programada. |
| Stock **(provisional)** | Al programar o reprogramar no se pueden pedir más piezas de las que hay en stock (422 en `insumos[N].piezas`; el campo se recorta al stock). Las piezas llevadas se descuentan al **iniciar la entrega** (salida del almacén) y las retornadas se suman al **confirmar la devolución**, en la misma transacción. Si no alcanza el stock al iniciar, 409 con el insumo, lo que hay y lo que se lleva. Desde la Fase 7 cada salida y cada retorno es un movimiento de insumo con la cirugía (§16). |
| Revisión por elemento | Tabla `CHECKLIST_ITEM` (etapa ENTREGA/DEVOLUCION; tipo EQUIPO/INSUMO/PERSONAL con FK a su renglón de `CIRUGIA_EQUIPO`, `CIRUGIA_INSUMO` o `CIRUGIA_PERSONAL`; revisado, método MANUAL, fecha y usuario). Se crea al iniciar cada etapa; cada check se guarda al momento (se puede retomar en otro dispositivo). Entrega: unidades, insumos y personal. Devolución: unidades e insumos (con piezas retornadas 0…llevadas). El escaneo es Fase 8. |
| Confirmar | No se confirma si falta algún elemento por revisar (409 `FALTAN_REVISAR` con cuántos). Quién recibe / quién entrega en el hospital: nombre de persona obligatorio (regla `nombre`, 120 máx.). Se guarda la hora y el usuario de cada inicio y confirmación en `CIRUGIA`. Una cirugía con equipo "Sin unidad" no puede iniciar la entrega (409). |
| Cotización final | Al confirmar la devolución se guardan los renglones `FINAL`: equipo igual que la inicial (horas de la ventana × costo por hora), insumos por piezas **consumidas** (llevadas − retornadas) al precio de la inicial. Los gastos cobrables se suman al leerla (§16). |
| Usos | Un uso = una cirugía **cerrada** en la que estuvo la unidad. `usos` de la unidad = usos previos + cirugías cerradas (calculado). El semáforo es Fase 4. |
| Lista del día | `GET /api/v1/entregas-devoluciones?fecha=AAAA-MM-DD`: entregas cuya entrega cae ese día y devoluciones cuya devolución cae ese día (pendientes, en curso o confirmadas), por hora; si la fecha es hoy, también las **atrasadas** (entregas sin confirmar o devoluciones sin confirmar de días anteriores). |

## 12. Mantenimiento y semáforo (Fase 4)
Decisiones tomadas el 2026-11-26 sin el usuario (las **(provisional)** conviene confirmarlas).

| Decisión | Detalle |
|---|---|
| Usos | Usos totales de la unidad = usos previos + cirugías **cerradas** en que estuvo. Todo lo demás se calcula con ese número (no se guardan contadores). |
| Mantenimiento | Tabla `MANTENIMIENTO` (unidad, tipo PREVENTIVO/CORRECTIVO/PURGA, fecha no futura, uso n.º, responsable, costo ≥ 0 opcional, notas opcionales, quién y cuándo). El **uso n.º lo pone el sistema** (usos totales al registrar). |
| Ciclo y semáforo **(provisional)** | Usos del ciclo = usos totales − uso n.º del último preventivo o correctivo (o los totales si no hay). Semáforo proporcional al ciclo máximo del equipo: verde hasta 40 %, amarillo hasta 80 %, rojo arriba (con 50: 0–20, 21–40, ≥ 41, como RF-52). |
| Purga | Solo si el equipo requiere purga: usos desde la última purga = usos totales − uso n.º de la última purga (o los totales). Pendiente cuando llega a "purga cada". "Purgar ahora" registra un mantenimiento tipo PURGA. |
| Servicio de la unidad | `EQUIPO_UNIDAD.SERVICIO` ACTIVA / MANTENIMIENTO / FUERA, con desde, regreso estimado (solo mantenimiento, fecha ≥ hoy) y motivo. **Enviar a mantenimiento** y **fuera de servicio** no se permiten si la unidad está en una cirugía en entrega o en hospital (409). **Registrar un preventivo o correctivo** de una unidad en mantenimiento la regresa a ACTIVA; "Regresar a servicio" también (sin registrar). |
| Disponibilidad | Una unidad FUERA no está disponible en ninguna ventana; una en MANTENIMIENTO no lo está en ventanas que empiezan antes del fin de su regreso estimado (o de hoy, si ya pasó). Aplica a programar, reprogramar, `disponibilidad/equipos` y el tablero (estados Mantenimiento y Fuera de servicio, con "libre a partir de"). |
| Reservas al sacar una unidad | Al enviarla a mantenimiento o fuera de servicio, cada cirugía Programada que la tenía y queda dentro del periodo pasa a otra unidad libre del mismo modelo, en la misma transacción; si alguna no tiene unidad libre, 409 `CHOQUE` con los folios y no cambia nada. La respuesta dice qué folios se reasignaron. |
| Avisos al asignar | Al asignar se prefieren unidades que no están en rojo ni con purga pendiente. Si la asignada lo está, la vista previa y el formulario avisan (no bloquea, RF-54). |
| Notas del equipo | `EQUIPO.NOTAS` opcional (texto general, 500). |
| Apartado de stock | Propuesto por el usuario (2026-11-26). Las piezas de una cirugía **Programada** quedan apartadas: `apartado` = suma de piezas de las cirugías Programadas; `disponible` = stock actual − apartado. Al programar o reprogramar solo se pueden pedir piezas disponibles (la propia cirugía se excluye al reprogramar), bloqueando las filas del insumo en la transacción. Al iniciar la entrega el stock baja y el apartado se libera (el disponible no cambia); cancelar libera el apartado. Un ajuste de stock no puede dejarlo por debajo de lo apartado (§16; el stock ya no se edita). Iniciar la entrega sigue validando el stock real como red de seguridad. |

## 13. Dashboard y agenda (Fase 5)
Decisiones tomadas el 2026-11-27 sin el usuario.

| Decisión | Detalle |
|---|---|
| Semana | De lunes a domingo, fechas de México. El dashboard muestra la semana actual. |
| Dashboard | `GET /api/v1/dashboard`: equipo por estado (mismos estados del tablero), cirugías no canceladas de la semana con conteo por día, unidades activas en amarillo o rojo (peores primero), purgas pendientes, insumos bajo mínimo (la misma regla del inventario) y las próximas 5 cirugías Programadas o En entrega por entrega. Todo calculado con las funciones existentes (estado de unidad, ciclo, purga), sin N+1. Solo Sysadmin y Admin; el Doctor sigue viendo su inicio actual (su agenda llega en la Fase 6). |
| Agenda | `GET /api/v1/agenda?desde&hasta` (fechas; rango máximo 42 días) con filtros `hospitalId`, `doctorId`, `equipoId`; cirugías no canceladas cuya fecha cae en el rango, con horario, estado, equipos y personal. Cada bloque abarca la ventana entrega → devolución (como en el mock) y marca el horario de la cirugía. Vistas Día, Semana y Mes en el front; en móvil, lista por día. |
| Horario de cobro | Aclarado por el usuario (2026-11-27): **entrega** y **devolución** son las horas en el hospital; se cobran solo esas horas y el traslado no se cobra. El formulario lo dice así ("Entrega en hospital", "Devolución en hospital"). |

## 14. Usuarios y portal Doctor (Fase 6)
Decisiones tomadas el 2026-11-27 sin el usuario.

| Decisión | Detalle |
|---|---|
| Vínculo con el doctor | `USUARIO.DOCTOR_ID` (FK) obligatorio si el rol es Doctor y prohibido en otro rol; un doctor tiene a lo más un usuario activo (índice único parcial). |
| Contraseña temporal | **Reemplazada por el enlace de activación (§25, 2026-12-16).** Antes: no hay SMTP: al dar de alta o al **restablecer**, el sistema genera una contraseña temporal aleatoria que se muestra **una sola vez** al Sysadmin para que la comparta; se guarda solo su hash y el usuario debe cambiarla al entrar (mecanismo existente). Restablecer cierra sus sesiones. |
| Usuarios | Sysadmin: listado (usuario, nombre, correo, rol, doctor, estado, último acceso) con búsqueda y orden, alta, edición (nombre, correo, rol, doctor) y baja lógica que conserva historial y cierra sesiones. Usuario en minúsculas y único para siempre; correo único. Nadie se da de baja ni se cambia el rol a sí mismo, y siempre queda al menos un Sysadmin activo (409). |
| Portal Doctor | Rutas `/api/v1/mi/…` solo para el rol Doctor; solo ve las cirugías donde es el doctor encargado (otra → 404). Sin costos internos (costo por hora, gastos) ni claves de unidad: el material va por modelo con cantidad y estado. Sí ve su cotización (inicial y, al cerrar la devolución, final). |
| Seguimiento | Avance con los 5 estados y, en cada uno, hora y quién (usuario de SALUS y quién recibió/entregó en el hospital); estado del material: Confirmado (programada), En camino (en entrega), Entregado (en hospital), Devuelto; insumos con llevados, retornados y cobrados tras la devolución; contacto del personal (nombre, puesto, teléfono, correo). |
| Inicio del Doctor | Su agenda (semana / mes) en `/`; su perfil con sus datos de solo lectura y el cambio de contraseña. |
| Correo del técnico | `TECNICO.CORREO` opcional, único entre activos, para el contacto en el seguimiento. |
| Baja del doctor | Dar de baja a un doctor del catálogo da de baja también a su usuario del portal y cierra sus sesiones, en la misma transacción. |
| Usuario (formato) | `^[A-Za-z0-9][A-Za-z0-9._-]*$`, 3–50 caracteres, guardado en minúsculas, igual en back y front. Cambiar el rol o el doctor de un usuario cierra sus sesiones (el token lleva el rol). |

## 15. Ajustes de interfaz (2026-11-27)

- **Tipografía**: Poppins 700 en títulos de página, de sección de card y botones; Inter en subtítulos y texto. Se define en `styles/settings.scss` (`$typography`) y `styles/tipografia.scss`; los `.vue` solo usan clases `text-*` (sin `font-weight-*`). Se reinician los márgenes de `h1–h6` y `p`.
- **Sidebar**: marca con nombre (Poppins), opciones de 14 px semibold sin cortar texto (se ajustan a varias líneas), subtítulos de sección en `label-medium` semibold.
- **Cuenta**: avatar circular (`AvatarUsuario`) que abre un menú: avatar grande, nombre, rol en chip primary, modo oscuro, cerrar sesión (con separador). En desarrollo suma el interruptor del inspector.
- **Inspector de espacios** (`DevInspector.vue`): solo `import.meta.env.DEV`; capa fija con cajas de contenido, padding, borde y margen de todos los elementos, y etiqueta al pasar el cursor.
- **Migas**: solo donde aportan (Seguimiento del Doctor). Se quitaron de altas, ediciones y fichas.
- **Prosa**: estilo dashboard, neutra y sin tuteo; sin subtítulos ni ayudas explicativas.
- **Botones** `size large` por defecto (incluye `BtnIcono`); **alerts** `outlined`.
- **Pruebas**: `prueba-integracion.sh` usa `sysadmin-prueba` y solo borra los usuarios que crea; los usuarios existentes y sus contraseñas no se tocan.

## 16. Inventario, gastos y proveedores (Fase 7)
Decisiones tomadas el 2026-11-27; las de baja con ligados, catálogos y gastos congelados las dio el usuario ese día.

| Decisión | Detalle |
|---|---|
| Proveedores | `PROVEEDOR` (nombre único entre activos, surte `EQUIPO` / `INSUMO` / `AMBOS`, contacto, teléfono y correo opcionales con las listas blancas). CRUD `/api/v1/proveedores` (patrón `crud`), búsqueda por nombre o contacto, filtro `surte` (EQUIPO o INSUMO incluyen AMBOS) y conteo de equipos e insumos activos ligados (subconsultas, sin N+1). Cambiar `surte` de modo que deje fuera a sus ligados → 422 en `surte`. |
| Baja con ligados | Decidido por el usuario: un proveedor, tipo de material o categoría de gasto con registros ligados **sí** se da de baja (lógica). Los ligados lo conservan y se sigue mostrando su nombre; ya no sale en los listados ni se elige en registros nuevos (422 en `proveedorId` / `tipoMaterialId` / `categoriaId`), salvo que sea el que ya tenía ese registro al editarlo. |
| Proveedor en equipo e insumo | `PROVEEDOR_ID` opcional con FK. Debe estar activo y surtir ese tipo o AMBOS; se valida con candado del proveedor dentro de la transacción. Respuestas con `proveedor: {id, nombre}` o `null`. El PUT es completo: sin `proveedorId` se quita. |
| Catálogos simples | Decidido por el usuario: tipo de material y categoría de gasto son catálogos (`TIPO_MATERIAL`, `CATEGORIA_GASTO`: nombre único entre activos con índice parcial `IS TRUE`, baja lógica), CRUD `/api/v1/tipos-material` y `/api/v1/categorias-gasto` con búsqueda, orden (`nombre`, `creadoEn`) y `ligados` (insumos o gastos activos). Datos iniciales del mock en la migración siguiente (0025 y 0029). Una sola implementación genérica (`repository.Catalogos` con la tabla fija en código). |
| Insumo | `TIPO_MATERIAL_ID` opcional (FK) y `NOTAS` (texto general, 500). Respuesta con `tipoMaterial: {id, nombre}`, `entradas` (suma de entradas), `usadas` (salidas − retornos) y `estado` (`SIN` stock 0, `BAJO` menor al mínimo, `OK`; misma regla del dashboard). Filtros `estado` y `tipoMaterialId`. |
| Stock y movimientos | `MOVIMIENTO_INSUMO` (ENTRADA, SALIDA, RETORNO, AJUSTE; cantidad con signo, saldo ≥ 0, cirugía opcional, nota, fecha, usuario). `STOCK_ACTUAL` sigue como saldo guardado, pero **solo** cambia en `repository.Insumos.Mover`: bloquea la fila (`WITH LOCK`), calcula y valida el saldo, actualiza el stock e inserta el movimiento, en la transacción de quien llama. Lo usan el alta (ENTRADA "Carga inicial"), entradas, ajustes, iniciar entrega (SALIDA por insumo) y confirmar devolución (RETORNO si retornó ≥ 1). El PUT del insumo ignora `stockActual`. |
| Consumo | Confirmado por el usuario: no es un movimiento; se calcula (salidas − retornos). |
| Ajustes | `POST /insumos/{id}/ajustes` con motivo obligatorio. Uno negativo que deje el stock < 0 o por debajo de lo apartado → 409 `STOCK_INSUFICIENTE` con lo que hay y lo apartado (mensaje y `details` en `cantidad`). Entradas y ajustes de un insumo dado de baja → 404; salidas y retornos de una cirugía sí proceden. |
| Carga inicial | Migración 0027: una ENTRADA "Carga inicial" por insumo con stock, saldo = stock, usuario nulo ("Sistema" en la API). En SQL no hay UUID v7: esas filas (y los datos iniciales de los catálogos) usan `GEN_UUID()` (v4); el id solo identifica o desempata. |
| Listados de movimientos | Por insumo y globales (`/movimientos-insumo`) por cursor (fecha desc + id), filtros `tipo`, `desde`, `hasta` (fechas de México, hasta incluido), con clave y descripción del insumo, folio de la cirugía y usuario, en una consulta con JOIN. |
| Resumen del inventario | `GET /inventario/resumen`: activos y piezas, bajo mínimo (0 < stock < mínimo) y sin stock (0), cada uno con hasta 3 claves (los más faltos primero), y retornadas y llevadas desde el día 1 del mes en curso (México). |
| Gastos | `GASTO` (cirugía, concepto, categoría, monto `NUMERIC(14,2)` > 0 con 2 decimales, fecha, cobrable, quién, baja lógica). Decidido por el usuario: solo se crean, editan o borran mientras la cirugía está **Programada o En entrega**; desde En hospital (y Devuelta, Cerrada, Cancelada) → 409 `GASTOS_CERRADOS`: la cotización queda congelada. Se bloquea la fila de la cirugía en la transacción. La ficha trae `aceptaGastos`. |
| Gastos en la cotización | Los cobrables se suman al **leer** la cotización inicial y la final como renglones `tipo: GASTO` (cantidad 1, unidad `SERVICIO`, importe = monto); no se guardan en `COTIZACION_CONCEPTO`. Igual en la ficha, el total del listado de cirugías, la vista previa al reprogramar y el portal del Doctor (que solo ve los cobrables como renglón, nunca los internos, los gastos ni la ganancia). |
| Resumen económico | La ficha trae `gastos` (activos) y `economico`: cotización (final si existe, si no inicial; ya con cobrables), gastos totales, cobrables, ganancia = cotización − todos los gastos, y `tipo` `ESTIMADA` (sin final) o `NETA`. |
| Listado de gastos | `GET /gastos` por cursor (fecha desc + id), filtros `q` (folio o concepto), `desde`, `hasta`, `categoriaId`, `cobrable`, `cirugiaId`, con folio, procedimiento y estado de la cirugía. `GET /gastos/resumen?desde&hasta` (por defecto el mes en curso): total, número y total por cirugía con porcentaje (1 decimal). |
| Migraciones de la fase | 0024–0029 se reescribieron antes de salir del entorno de pruebas (nunca llegaron a producción ni a git) al cambiar las reglas del usuario; la base de pruebas se regresó a 0023 a mano. |

## 17. Lector de códigos y QR (Fase 8)
Decisiones del paso 8.1 (2026-11-28).

| Decisión | Detalle |
|---|---|
| Contenido del QR | El QR de cada unidad lleva **su clave en texto** (`EQ-001-01`), sin URL ni JSON: lo lee igual la cámara, un lector USB o una persona que la teclea, y no cambia si cambia el dominio. |
| Normalización | Todo código leído se recorta (espacios alrededor) y se pasa a mayúsculas antes de buscarlo (`service.NormalizarCodigo`). Claves, series y códigos de barras ya se guardan en mayúsculas. |
| Escaneo en la revisión | `POST /cirugias/{id}/revision/{etapa}/escaneo {codigo}` (mismos roles que el check manual). Busca **solo entre los elementos de esa revisión**, en una consulta: unidad por clave (= QR) o serie, insumo por clave o código de barras; el personal no tiene código. Si no estaba revisado lo marca con `METODO = 'ESCANEO'`, hora y usuario, con el mismo candado y las mismas reglas de etapa abierta que el check manual (409 si ya se confirmó o el estado no corresponde, 404 si la etapa no se inició). Respuesta `{item, yaRevisado}`; si ya estaba revisado no cambia nada (`yaRevisado: true`). Código ajeno → 422 `CODIGO_AJENO` con `details` en `codigo` ("El código X no pertenece a esta entrega/devolución"). En la devolución el escaneo no cambia las piezas retornadas. |
| Método del check | Los ítems de la revisión exponen `metodo` (`MANUAL`, `ESCANEO` o `null` sin revisar) junto a `revisadoEn`. El check manual (PUT) siempre guarda `MANUAL`: volver a marcar a mano un elemento escaneado lo deja como manual. |
| Insumo por código | `GET /insumos/por-codigo/{codigo}`: insumo **activo** por código de barras o clave (si coincidieran, gana el código de barras), con la forma de `GET /insumos/{id}`; 404 si no hay. Se registra antes del `crud` de insumos. |
| Entradas por escaneo | `POST /insumos/{id}/entradas` acepta `metodo` (`MANUAL` por defecto, `ESCANEO`). Migración 0030: `MOVIMIENTO_INSUMO.METODO` con CHECK (solo en `ENTRADA`); nulo en las entradas anteriores, en la carga inicial del alta y en los demás tipos. Los listados de movimientos lo exponen como `metodo`. |
| Unicidad | El código de barras del insumo ya era único en toda la tabla (`UQ_INSUMO_CODIGO_BARRAS`, también contra insumos dados de baja) → 409 en `codigoBarras`; se deja así. La serie de unidad es única entre activas (0021). |
| Cámara | El navegador solo da la cámara en contexto seguro: **HTTPS o `localhost`**. Desde otro dispositivo se prueba con producción local (`https://…:8443`) o un túnel; nginx permite `camera=(self)`. El lector USB funciona como teclado (código + Enter). |

## 18. Plantillas y kits (Fase 9)
Decisiones del paso 9.1 (2026-11-30) sin el usuario; las **(provisional)** conviene confirmarlas.

| Decisión | Detalle |
|---|---|
| Tablas | Migración 0031. `KIT` (clave `KIT-001` del consecutivo `KIT`, única para siempre; nombre único entre activos con índice parcial `IS TRUE`; baja lógica). `PLANTILLA_DETALLE`: dueño `PROCEDIMIENTO_ID` **o** `KIT_ID` y elemento `EQUIPO_ID` (modelo) **o** `INSUMO_ID` (CHECK exactamente uno de cada par), `CANTIDAD ≥ 1`, `ORDEN` de captura y un índice único **parcial** por dueño + elemento (`WHERE PROCEDIMIENTO_ID IS NOT NULL AND EQUIPO_ID IS NOT NULL`, etc.; migración 0034). Los `UNIQUE` compuestos de la 0031 se quitaron: en Firebird **sí chocan** las llaves con NULL (dos kits con el mismo equipo daban `(NULL, X)` repetido). También `PROCEDIMIENTO.DESCRIPCION` (opcional, texto general, 500), la deuda del mock que iba "junto con la plantilla". |
| Guardado | El alta y la edición del procedimiento mandan `plantilla: [{equipoId \| insumoId, cantidad}]` y las del kit `elementos` con la misma forma: **lista completa** que reemplaza la anterior en la transacción del registro (`service.guardarPlantilla`); omitida en la edición = no se toca. Un kit necesita al menos un elemento (422 en `elementos`); el procedimiento puede ir sin plantilla. |
| Validación | Por renglón (`plantilla[N].equipoId` / `insumoId` / `cantidad`): uno de los dos, sin repetir ("Este elemento ya está en la lista"), cantidad entera de 1 a 20 en equipo (como en la cirugía) y de 1 a 9 999 en insumo, máximo 100 renglones. El equipo o insumo debe existir y estar activo; uno dado de baja que **ya estaba** se conserva al guardar (como el proveedor, §16). |
| Respuestas | Listados con `numElementos` (subconsulta, sin la lista). El detalle trae la lista (`plantilla` o `elementos`, siempre presente) con `tipo`, `equipoId`, `insumoId`, `clave`, `nombre` (descripción si es insumo), `cantidad` y `activo`, en una consulta con JOIN. |
| API | CRUD `/api/v1/kits` (patrón `crud`, Sysadmin y Admin), búsqueda por clave o nombre, orden `clave`, `nombre`, `creadoEn`. Pestaña "Kits" en Catálogos y "Nuevo kit" en el menú. |
| Al programar | Elegir el procedimiento precarga su plantilla (solo elementos activos; los dados de baja se nombran en un aviso discreto bajo el procedimiento). Si ya hay material capturado, pregunta "¿Reemplazar el material?" (Conservar / Reemplazar); un procedimiento sin plantilla no toca el material. "Agregar kit" suma sus elementos: si el equipo o insumo ya está, suma la cantidad. Al reprogramar, cargar la cirugía no precarga nada. Todo queda ajustable y pasa por la disponibilidad y el tope de stock/apartado de siempre (no se recorta: el renglón marca el error). El back de cirugías no cambia. **(provisional)** |
| Front | `EditorPlantilla.vue` (renglones con chip de tipo en web, autocomplete y cantidad; en móvil una columna) lo usan el formulario del procedimiento y el del kit; tipos y conversión en `services/plantillas.ts`. |
| Pruebas | `service/plantillas_test.go` (validación por renglón, `ClaveKit`), `handler/procedimientos_test.go` (cantidad y plantilla omitida ≠ vacía) y el bloque "Plantillas y kits" de `prueba-integracion.sh` (PK1–PK3, PK6). |

## 19. Historial y cotización imprimible (Fase 9)
Decisiones del paso 9.2 (2026-11-30, sin el usuario).

| Decisión | Detalle |
|---|---|
| Tabla | Migración 0032: `HISTORIAL_CIRUGIA` (cirugía, `TIPO` con CHECK, `DETALLE` texto legible ≤ 300, `CAMBIOS` JSON ≤ 8000 con `[{campo, etiqueta, antes, despues}]`, usuario con FK, fecha). Solo se inserta: no se edita ni se borra. Índice descendente (cirugía, fecha, id) para el keyset. Las cirugías anteriores a 0032 no tienen eventos (Firebird no deja insertar en la tabla en la misma migración que la crea). |
| Tipos | `ALTA`, `REPROGRAMACION`, `ESTADO` (iniciar entrega, confirmar entrega, iniciar devolución, confirmar devolución, cerrar), `CANCELACION`, `GASTO_ALTA`, `GASTO_EDICION`, `GASTO_BAJA`. Los checks de la revisión no se registran (ya guardan quién y cuándo en `CHECKLIST_ITEM`). |
| Misma transacción | Cada operación escribe su evento con `service.registrar` dentro de su `enTx`: si el evento falla, la operación no se guarda. Reprogramar, cancelar y editar o borrar un gasto ahora reciben el usuario. |
| Texto congelado | Detalle y cambios se guardan ya en texto (fecha "3 dic 2026", horas "9:00 – 12:00", dinero "$16,400.00", estado "En entrega"): el historial dice lo que pasó aunque luego cambien los catálogos. Alta: "Cirugía programada · cotización inicial $X". Confirmar entrega: quién recibió; confirmar devolución: quién entregó y total de la final (con cobrables). |
| Antes → después | Reprogramar compara la ficha leída en la transacción antes y después (`CambiosReprogramacion`) y guarda solo lo que cambió: fecha, horario, entrega → devolución, procedimiento, hospital, doctor, personal, equipo por modelo con cantidad, unidades asignadas, insumos con piezas y cotización inicial. Editar un gasto: concepto, categoría, monto, fecha y cobrable. Sin valor → `null`. |
| API | `GET /api/v1/cirugias/{id}/historial?pageSize&cursor` (Sysadmin y Admin; Doctor 403; cirugía inexistente 404). Lo más reciente primero, por cursor (fecha + id), `{data: [{id, tipo, detalle, cambios, usuario, creadoEn}], meta: {pageSize, nextCursor}}`. |
| Tarjeta | `components/cirugia/HistorialCirugia.vue` al final de la ficha (mock: Ficha › Historial de cambios): `v-timeline` compacta, punto primario en el más reciente, detalle, cambios "Etiqueta: antes → después", usuario y hora; skeleton propio, "Ver más" por cursor y `EstadoVacio`. Se recarga en silencio cada vez que la ficha se vuelve a pedir. El Doctor no lo ve. |
| Cotización imprimible | `components/cirugia/ImprimirCotizacion.vue`: botón "Imprimir cotización" (ficha: al pie de la tarjeta Cotización; portal del Doctor: en la cabecera de su detalle). Arma la hoja con `teleport` al `body`, espera el logo, `window.print()` y la quita en `afterprint` (mismo patrón que `EtiquetasQr.vue`). El navegador ofrece "Guardar como PDF": sin librerías de PDF. |
| Contenido | Logo claro (`logo-claro.webp` en escala de grises), "Cotización inicial" o "Cotización final" (la final si ya existe), folio, fecha de emisión, hospital con dirección, doctor, procedimiento, fecha, horario y entrega → devolución, renglones (equipo, insumos, gastos cobrables como "Servicio") y total MXN, con una nota de una línea. En la ficha cada renglón lleva su cálculo; el Doctor solo cantidad e importe (sin costo por hora ni gastos internos), como ya ve en su portal. `MiCirugia` suma `doctor` (su nombre). |
| Estilos | `src/styles/cotizacion.scss` (importado en `main.ts`): la hoja solo se ve al imprimir, siempre en blanco y negro aunque la app esté en modo oscuro, y la app se oculta mientras tanto. |
| Pruebas | `service/historial_test.go` (dinero, antes → después de reprogramar, estado, gasto) y el bloque "Historial de la cirugía" de `prueba-integracion.sh` (HC1–HC4 por API, paginación, 403/404/422); la limpieza borra `HISTORIAL_CIRUGIA` antes de `CIRUGIA`. HC5–HC6 se prueban en la vista. |

## 20. Ficha de hospital (Fase 9)
Decisiones del paso 9.3 (2026-11-30).

| Decisión | Detalle |
|---|---|
| Ubicación | `LATITUD`/`LONGITUD` ya existían (0008, `NUMERIC(9,6)` con rango). Migración 0033: van **las dos o ninguna** (`CK_HOSPITAL_COORDENADAS`; antes limpia filas con una sola). Back: `required_with` + `seisdecimales` (`handler/reglas.go`); front: `coordenada()` y `juntoCon()` en `utils/rules.ts`. |
| Foto | Tabla `HOSPITAL_FOTO` 1:1 (PK = `HOSPITAL_ID`, FK al hospital y a `USUARIO` que la subió), `TIPO`, `TAMANO` (1–2 MB, `CHECK`) y `CONTENIDO` BLOB. Aparte para que listados y ficha no carguen el BLOB; el hospital expone `foto: {tipo, tamano, actualizadaEn}` o `null` con un `LEFT JOIN`. |
| Tipo de la foto | Solo JPEG, PNG o WebP según sus **bytes mágicos** (`service.TipoImagen`); se ignoran el `Content-Type` y la extensión del cliente. Se guarda el tipo detectado y con él se responde. 422 en `foto` si no es imagen permitida, pasa de 2 MB o no viene. |
| Endpoints | `PUT /hospitales/{id}/foto` (multipart, campo `foto`; hospital bloqueado en la transacción), `DELETE` (204, idempotente), `GET` con el tipo guardado, `Cache-Control: private, max-age=86400`, `X-Content-Type-Options: nosniff` y la CSP `default-src 'none'` de la API. Hospital dado de baja → 404 al subir o quitar; el `GET` sí la entrega (su ficha se puede ver, §24). |
| Límite de cuerpo | Única excepción al "1 MB y solo JSON": `BodyLimit` de Fiber sube a 3 MB y `middleware.LimiteCuerpo` regresa a 1 MB (413) todo lo que no sea `PUT /api/v1/hospitales/{id}/foto`; `RequireJSON` exige `multipart/form-data` en esa ruta (415 si no). nginx: `location` propia con `client_max_body_size 3m` (en `nginx.conf` y `nginx.prod.conf`). |
| Imagen en el front | Se pide con el token (`api(..., { binario: true })`) y se pinta como **`data:` URL** (FileReader): la CSP de nginx permite `img-src 'self' data:` y no `blob:`, así que **la CSP no cambió**. `?v=<actualizadaEn>` evita la copia vieja de la caché. La vista previa del formulario también es `data:`. |
| Ficha | `GET /hospitales/{id}/ficha?pageSize=` (Sysadmin y Admin): hospital con contactos y foto; `cirugiasMes` (no canceladas con fecha en el mes en curso de México, total y folios); `equipoAhora` (unidades En hospital ahí, con `service.Disponibilidad.Unidades` = misma regla del tablero); `doctores` (activos ligados en `DOCTOR_HOSPITAL` **o** con alguna cirugía no cancelada ahí); `cirugias` (primera página por cursor, entrega más reciente primero: las próximas arriba, con modelos de equipo en un IN por lote). Siguientes páginas: `GET /hospitales/{id}/cirugias?pageSize&cursor` (mismo cursor del listado de cirugías). |
| Rutas del front | Ficha en `/catalogos/hospitales/:id` y edición en `/catalogos/hospitales/:id/editar` (como equipos e insumos). El listado abre la ficha (`abrible`); el lápiz edita. Guardar el formulario sube o quita la foto y lleva a la ficha. "Programar cirugía aquí" abre `/cirugias/programar?hospital=<id>`, que preelige el hospital. "Abrir mapa": Google Maps por coordenadas; si no hay, la liga capturada o la dirección. |
| Móvil | Foto arriba, mosaicos en 3 columnas (etiqueta corta, sin contexto), teléfonos con `tel:` y "Programar cirugía aquí" fijo abajo (`v-footer app`). |

## 21. Línea de tiempo y reportes (Fase 9)
Decisiones del paso 9.4 (2026-11-30) sin el usuario; las **(provisional)** conviene confirmarlas.

| Decisión | Detalle |
|---|---|
| Línea de tiempo | `GET /equipos/{id}/linea-tiempo?desde&hasta` (fechas obligatorias, máx. 42 días; 404 si el modelo no existe o está dado de baja). Unidades activas por clave, cada una con `servicio` actual (estado, desde, regreso, motivo), `rentas` (cirugías no canceladas cuya ventana entrega → devolución traslapa el periodo, misma regla de traslape que la disponibilidad; `entrega`/`devolucion` en hora de México `AAAA-MM-DDTHH:MM`) y `mantenimientos` con fecha en el periodo. Cuatro consultas, sin N+1. Las filas "Sin unidad" no salen (no tienen unidad). |
| Línea en el front | `LineaTiempoEquipo.vue` (componente propio permitido: no hay equivalente en Vuetify) en la ficha de equipo: Semana (lunes a domingo) o Mes (solo los días del mes) con anterior / hoy / siguiente en la query (`usePeriodo`). Barra `BarraRenta` por renta con el folio y el color del estado (clic → ficha de la cirugía, ancho mínimo 24 px); franja `FranjaServicio` detrás: mantenimiento (warning) desde el envío hasta el fin del regreso estimado o de hoy si ya pasó, fuera de servicio (error) desde el envío sin fin; mantenimiento registrado como icono en su día. Solo el servicio **actual** se pinta (no hay historial de periodos de servicio). En móvil la cuadrícula se desplaza a lo ancho. |
| Periodo del reporte | `GET /reportes/resumen?desde&hasta`: por defecto el mes en curso; si solo viene una fecha, su mes; máx. 366 días. Una cirugía entra en el periodo por su **fecha** (como la agenda). |
| Uso por equipo **(provisional)** | Cuenta las cirugías **no canceladas** del periodo (también Programadas: el reporte del mes en curso incluye lo reservado). `usos` = renglones unidad × cirugía; `horas` rentadas = suma de las ventanas entrega → devolución (las horas que se cobran, §13; el traslado no cuenta), con 1 decimal; `cirugias` = cirugías distintas del modelo. Salen todos los modelos y unidades activos (en cero si no se usaron) y los dados de baja que tengan usos. Los renglones "Sin unidad" suman en el modelo. Distinto de `usos` de la unidad del semáforo (§12), que solo cuenta cirugías cerradas. |
| Cirugías por hospital y doctor | Conteo por estado (los 5); `total` sin canceladas y `canceladas` aparte; más cirugías primero. También el total del periodo (`cirugias`). |
| Cotización, gastos y ganancia | Por cirugía no cancelada del periodo, igual que la ficha (§16): cotización final si ya se devolvió (`NETA`, Devuelta o Cerrada), si no inicial (`ESTIMADA`), más los cobrables; gastos = todos los gastos activos de la cirugía (sin importar su fecha); ganancia = cotización − gastos. Totales del periodo y cuántas son estimadas y netas. Una consulta con subconsultas. |
| Pantalla Reportes | `/reportes` (menú "Reportes", Sysadmin y Admin; Doctor 403 en la API). Mes anterior / siguiente, "Mes en curso" y "Rango" (desde/hasta). Un solo GET y un solo skeleton: 4 métricas (cirugías, cotización, gastos, ganancia), uso por equipo (modelo y sus unidades), cirugías por estado (pestañas Por hospital / Por doctor) y tabla económica por cirugía con total. Tablas `v-table` con scroll horizontal en móvil. |
| Dónde vive | Back en `Tableros` (repository/service/handler `reportes.go`), sin servicio nuevo. Pruebas: `service/reportes_test.go` y el bloque "Reportes y línea de tiempo" de `prueba-integracion.sh`. |

## 22. Búsqueda sin acentos (Fase 9)
Decisiones del paso 9.5 (2026-11-30).

| Decisión | Detalle |
|---|---|
| Una sola forma | Todo `?q=` se arma con `repository.buscar(q, columnas…)`: `CONTAINING CAST(? AS VARCHAR(100) CHARACTER SET UTF8)` por columna unidas con `OR`, el texto siempre como parámetro y las columnas fijas en el código. El `CAST` corrige un error que ya existía: Firebird le daba al parámetro el largo de la columna y un `?q` más largo que una clave corta (`HOSPITAL.CLAVE` 10, `KIT.CLAVE` 12, folio 20…) daba 500 ("string right truncation"). `CONTAINING` no distingue mayúsculas en ninguna columna y, en las `COLLATE UNICODE_CI_AI`, tampoco acentos ni ñ (`pena` = "Peña", `cirugia` = "Cirugía"). |
| Columnas | Los nombres y textos que se buscan ya eran `UNICODE_CI_AI` desde la Fase 1 (procedimiento, técnico, doctor, hospital, municipio, insumo, equipo y marca/modelo, proveedor y contacto, tipo de material, categoría de gasto, concepto del gasto, kit). Faltaba `USUARIO.NOMBRE`: migración 0035. Claves, folios, correos, teléfonos, número de doctor y código de barras se quedan en `UTF8`: no llevan acentos y `CONTAINING` ya ignora mayúsculas. |
| Cambiar la colación | Firebird 5 no acepta `COLLATE` en `ALTER COLUMN … TYPE` (error de sintaxis). Se hace pasando la columna a un dominio que la trae (`CREATE DOMAIN TEXTO_CI_120 … COLLATE UNICODE_CI_AI` + `ALTER COLUMN NOMBRE TYPE TEXTO_CI_120`), en la misma transacción: conserva `NOT NULL` y datos. Si la columna tuviera índices, restricciones o dependencias habría que revisarlos antes; `USUARIO.NOMBRE` no tiene. Ojo: un `ALTER COLUMN … TYPE` posterior sin dominio **conserva** la colación que ya tenía. |
| Contiene, no prefijo | Se mantiene "contiene" en todos los listados (`pena` debe encontrar "Dr. Martín Peña", no solo lo que empieza con "pena"; el folio se busca por su número, L3). `STARTING WITH` usaría índice, pero cambiaría lo que el usuario encuentra; los catálogos son chicos y las cirugías se paginan por cursor. Si un catálogo crece mucho, evaluar texto completo. No se agregan índices que `CONTAINING` no usaría; los de nombre que existen sirven al orden y a los únicos. |
| Únicos | Los índices únicos parciales (`WHERE ACTIVO IS TRUE`) sobre columnas `UNICODE_CI_AI` comparan con la colación: "Cirugia bariatrica" choca con "Cirugía Bariátrica" (409 en `nombre`) y, dado de baja el original, el nombre se libera. No hizo falta tocarlos. |
| Cirugías | `?q=` busca en folio, procedimiento, hospital y doctor (antes solo folio; cambio aditivo, mismo JOIN del listado). El buscador del listado del front todavía dice "Buscar por folio". |
| Pruebas | `TestBuscar` (`repository/consulta_test.go`) y el bloque "Búsqueda sin acentos (BA1–BA4)" de `prueba-integracion.sh`: datos con acentos y ñ buscados sin acentos, en mayúsculas o con el acento en la URL, en procedimientos, doctores, técnicos, hospitales, insumos, proveedores, usuarios y cirugías. |


## 23. Rediseño de shell y componentes compartidos (2026-12-01)
- **Sidebar**: en `lg` o más es fijo y el botón del header lo **colapsa a rail** de solo iconos (un tooltip por opción; las secciones con hijos llevan a su página base; se recuerda en `localStorage`); en menos de `lg` (tablet y móvil) está **oculto** y flota al abrirlo. Padding interno estándar `pa-2` vía lista; marca + "Salus Salata" en `#prepend`.
- **Texto**: `text-body-medium` en vez de `text-body-large`; el título de todo `v-list-item` es de 14 px (global, en `styles/tipografia.scss`).
- **Diálogos de formulario**: `DialogoBase` es el único encabezado y pie (cerrar a la derecha en web, chevron de regreso a la izquierda en móvil, pie con botones de tamaño normal a la derecha). A pantalla completa no hay esquinas redondeadas (regla en `tipografia.scss`).
- **Tablas**: acciones por fila con `BtnAccion` (icono pequeño + tooltip); orden con chevrons (`sortAsc`/`sortDesc`); encabezados con el estilo original de Vuetify (sin CSS propio); debajo de `md` cada fila se muestra como lista (`mobileBreakpoint: 'md'`, diseño móvil de `v-data-table`); pie con las filas por página a la izquierda (sin etiqueta, angosto), "1 - 10 de 40" y paginación a la derecha (`ListadoCrud`).
- **Estados vacíos**: `Sin {plural}` / `Sin resultados` (docs/14); `ListadoCrud` recibe `vacio`. Icono solo y tenue (`opacity .4`, sin avatar), acciones siempre con contorno (`btn-secundario`); con solo título, se pinta como subtítulo.
- **Toasts**: fondo sólido por tipo (`success`, `error`) y sombra suave (`styles/tipografia.scss`); atajos de teclado (`VHotkey`) en `tonal` sin elevación.
- **Contenedor de página** (`AppLayout`): un solo `v-container` (flex en columna) con el aviso de conexión y el `router-view`; sin CSS propio.

## 24. Desactivados visibles y reactivación (2026-12-01)
Decidido por el usuario: un registro dado de baja no debe perderse de vista; sigue visible y se puede reactivar. Aplica a los catálogos y maestros con baja lógica: proveedores, equipos (modelo), insumos, hospitales, doctores, técnicos, procedimientos, kits, usuarios, tipos de material y categorías de gasto. **No** aplica a gastos ni a registros transaccionales (cirugías, movimientos).

| Decisión | Detalle |
|---|---|
| Listado | `?estado=activos\|inactivos\|todos` (`activos` por omisión: sin el parámetro nada cambia). Otro valor → 422 en `estado`. Se lee una sola vez en `handler.consulta` (`Consulta.Estado`) y cada repositorio abre su `WHERE` con `repository.filtroActivo`, así búsqueda, orden, paginación y `total` respetan el filtro. |
| Insumos | Su `?estado` ya era el del stock (`SIN`, `BAJO`, `OK`) y se respeta: esos valores siguen filtrando el stock (con los activos). Nuevo `?stock=SIN\|BAJO\|OK` para combinarlo con `?estado` (p. ej. `?estado=todos&stock=BAJO`). |
| `activo` | Cada registro de listados y del `GET /{id}` trae `activo` (boolean). El `GET /{id}` y las fichas (hospital con su foto y sus cirugías, equipo) también devuelven los dados de baja; `PUT`, `DELETE`, entradas y ajustes, foto y línea de tiempo siguen pidiendo un registro activo (404). |
| Reactivar | `POST /{recurso}/{id}/reactivar` → 200 con el registro (mismo cuerpo que el `GET /{id}`), misma autorización que el `DELETE`, en `service.enTx` con candado de la fila (`repository.reactivar`). Inexistente → 404; ya activo → 409 `YA_ACTIVO` (no es idempotente: así el front distingue un doble clic o un dato viejo). Nombres y correos son únicos solo entre activos (índices parciales): si otro activo ya lo usa → 409 con el campo en `details`, como en las altas. Las claves son únicas para siempre y no cambian. |
| Usuarios | Solo vuelve `ACTIVO = true`: las sesiones siguen revocadas (inicia sesión de nuevo) y la contraseña no se toca. Con rol Doctor, su doctor debe estar activo (409) y sin otro usuario activo (409 en `doctorId`). Se audita en `AUDITORIA_ACCESO` como `USUARIO_REACTIVADO` (afectado en `USUARIO_ID`, Sysadmin en `IDENTIFICADOR`), igual que la baja. Los demás catálogos no auditan su baja y tampoco su reactivación. |
| Doctores | Se reactiva solo el doctor; su usuario del portal (dado de baja con él) sigue dado de baja y se reactiva aparte en Usuarios, para no abrir un acceso sin que el Sysadmin lo decida. |
| Equipos | Se reactiva solo el modelo: sus unidades (dadas de baja con él) siguen fuera y se agregan de nuevo en la edición. Los docs no dan una regla para devolverlas solas (pendiente si el usuario lo pide). |
| Procedimientos, kits, insumos, hospitales | Vuelven con lo que conservaron en la baja: plantilla o elementos (los dados de baja dentro siguen marcados con `activo = false`), stock, contactos y foto. |
| Sin migración | La columna `ACTIVO` y los índices parciales ya existían; no hizo falta la 0036. |
| Pruebas | `TestFiltroActivo` (`repository/consulta_test.go`), `TestEstadoActivo` (`handler/request_test.go`) y RA1–RA4 en `prueba-integracion.sh` (estado, reactivar con nombre ocupado, 404, `YA_ACTIVO`, usuario con sesiones cerradas y auditoría); se ajustaron las pruebas que esperaban 404 al consultar uno dado de baja. |

## 25. Acceso amable: enlace de activación (2026-12-16)
Decidido por el usuario: la contraseña temporal se reemplaza por un enlace de un solo uso; se quita "Confirmar contraseña"; requisitos en vivo; mejoras del login. Sin dependencias nuevas.

| Decisión | Detalle |
|---|---|
| Enlace de activación | Al dar de alta o restablecer, el back genera un token aleatorio de 256 bits que se entrega **una sola vez** al Sysadmin (`activacion: {token, expiraEn}`); el front arma `https://<origen>/activar#<token>` para compartirlo (copiar o compartir del sistema). Reemplaza a `contrasenaTemporal` (cambio no aditivo aceptado: el único cliente es el front propio). |
| Almacenamiento | Tabla `ACTIVACION` (migración 0036): solo el SHA-256 del token, vigencia **24 h**, `USADA_EN`. Al generar otro enlace, o al dar de baja al usuario, se borran sus enlaces pendientes. |
| Token fuera de la URL del servidor | Va en el **fragmento** (`#`): el navegador no lo envía al servidor ni en el `Referer`, así no queda en logs de nginx ni del back. El front lo lee, lo quita de la barra con `history.replaceState` y lo envía en el cuerpo JSON. |
| Endpoints públicos | `POST /api/v1/auth/activacion/consulta {token}` → `{usuario, nombre, correo, primerAcceso, expiraEn}`; `POST /api/v1/auth/activacion {token, contrasena}` → misma respuesta que el login (sesión + cookie). Ambos con `LoginLimiter` (10/min por IP). Token inexistente, vencido, ya usado o de un usuario inactivo → **410 `ENLACE_INVALIDO`**, mismo mensaje para todos (sin oráculo). |
| Uso único y atómico | Marcar usado (`UPDATE … WHERE USADA_EN IS NULL AND EXPIRA_EN > ahora`, una fila o 410), guardar el hash, quitar "debe cambiar", cerrar sesiones previas, abrir sesión nueva y auditar `CUENTA_ACTIVADA`: todo en `service.enTx`. Dos envíos simultáneos: solo uno gana. |
| Contraseña al restablecer | Se reemplaza por un hash de un valor aleatorio que nadie conoce: la contraseña anterior deja de servir en el acto. Igual en el alta (el usuario no puede entrar hasta activar). |
| Admin inicial | Sin cambios: entra con `INITIAL_ADMIN_PASSWORD` y debe cambiarla (`PASSWORD_CHANGE_REQUIRED`). |
| Formularios de contraseña | Sin "Confirmar contraseña" (el ojo basta). `CampoContrasenaNueva`: el campo y su lista de requisitos en vivo (12 caracteres, sin usuario ni correo y, al cambiarla, distinta de la actual). |
| Login | Aviso de Bloq Mayús; el último usuario se recuerda en `localStorage` (`salus.ultimoUsuario`, nunca la contraseña); el bloqueo por intentos dice cuántos minutos faltan (calculado sobre la ventana deslizante de `AUDITORIA_ACCESO`). |

## 26. Ajustes de interfaz (2026-12-16, pedido del usuario)

| Tema | Decisión |
|---|---|
| Fechas y horas | Nunca el selector nativo (`type="date"`, `time`, `datetime-local`). Fecha: `CampoFecha` (envuelve `v-date-input`, modelo `AAAA-MM-DD`). Hora: `CampoHora` (campo de solo lectura que abre `v-time-picker` en AM / PM y muestra "9:30 a. m."; modelo `HH:MM` en 24 h). Los dos llevan `:rules` como cualquier campo. |
| Botones | Primario sólido (`btn-primario`); **secundario con contorno** (`btn-secundario`: Cancelar, Registrar entrada, Agregar…); de icono sin borde ni fondo; enlace en tablas y calendario `btn-enlace` (texto). **Solo los sólidos y los de contorno llevan el color del tema**: `VBtn` por defecto es de texto y neutro, así los internos de Vuetify (calendario, reloj, paginación) no salen en primario. `v-btn` suelto solo dentro de `v-btn-toggle`. |
| Botones de icono | Siempre redondos (`rounded: 'circle'`), nunca aplastados: no van en columnas angostas donde `max-width: 100%` del `v-btn` los encoge. `BtnIcono` es `large`; los de quitar un renglón o una foto usan `BtnAccion`, del tamaño de los de las tablas (`small`). |
| Listas de selects | Las opciones llevan espacio a los lados (`listProps` en los defaults de `VSelect`, `VAutocomplete` y `VCombobox`). |
| Encabezados | `PageHeader` acomoda sus acciones con `ga-2` y `flex-wrap`: bajan de línea antes de esconderse. Las páginas no envuelven sus botones en otro `div`. |
| Renglones de lista | Cada renglón repetible (equipo e insumo al programar, plantilla y kits, contactos, unidades) va en `RenglonLista`: bloque con borde, título ("Equipo 1") y su botón de quitar arriba a la derecha. |
| Fotos | `CargaFotos`: arrastrar y soltar (o tocar para elegir) con `v-file-upload`; una o varias (`multiple`), vista previa, validación de tipo y tamaño con mensaje claro. `VisorFotos`: pantalla completa con `v-window`, botón de girar, flechas solo en web (en móvil se desliza) y tira de miniaturas cuando hay varias. |
| Sidebar | En `lg+` el drawer se muestra siempre (`permanent`, modelo forzado a visible); el botón solo alterna el rail. Antes arrancaba oculto porque el modelo empezaba en `false`. |
