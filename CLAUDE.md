# CLAUDE.md · Reglas del proyecto SALUS

SALUS renta equipo médico y surte insumos a varios hospitales para cirugías. El contexto completo está en `docs/` (01 análisis, 02 requerimientos, 03 modelo de datos, 04 pendientes, 05 guía de diseño, 06 plan de trabajo, 07 alias de Firebird, 08 arquitectura, 09 decisiones técnicas, 10 entornos, 11 pruebas en vista, 12 contexto para continuar). Consúltalos antes de implementar algo del negocio.

**`docs/09-decisiones-tecnicas.md` es la fuente de verdad técnica**: léelo antes de diseñar o escribir código. No contradigas ni reinventes lo que ahí está decidido; si algo debe cambiar, propónlo al usuario. Cada decisión nueva que se valide se agrega ahí.

## Arranque de cada sesión (seguir en orden, sin adivinar)
1. **Dónde vamos**: leer primero `docs/12-contexto-sesion.md` (estado, forma de trabajo y cómo seguir), luego `docs/06-plan-de-trabajo.md` (los pasos con ✅ están hechos) y `docs/09-decisiones-tecnicas.md`. Siguiente trabajo: el primer paso sin ✅ (hoy: **Fase 2 · Programar cirugías**, empezando por dividirla en pasos).
2. **Máquina nueva o recién clonada**: `bash scripts/preparar.sh` (crea `.env`, `.env.produccion` y certificados de prueba solo si faltan; instala dependencias del front). Requisitos: Git, Go 1.27+, Node 24+ con pnpm 12, Docker Desktop encendido.
3. **Levantar el entorno de trabajo** (siempre pruebas): `bash scripts/entorno.sh pruebas up`. Comprobar con `bash scripts/entorno.sh pruebas probar`.
4. **Desarrollar**: front con recarga en `cd frontend && pnpm dev` (http://localhost:3000, usa el backend de pruebas en :8080). Backend: editar y volver a correr `entorno.sh pruebas up` (recompila la imagen), o `docker compose stop backend` + `cd backend && go run ./cmd/api`.
5. **Antes de dar un paso por terminado**: matriz de pruebas en vista del paso (`docs/11`, escrita antes de construir) recorrida en el navegador con `qa-admin` (`bash scripts/usuarios-prueba.sh qa`; `usuarios-prueba.sh admin` restablece al admin), `go vet ./... && go test ./...`, `pnpm lint && pnpm build`, `entorno.sh pruebas probar` y, si se tocó seguridad, `bash scripts/prueba-seguridad.sh` (~5 min). Commit y push.
6. **Producción solo cuando el usuario lo pida**: `entorno.sh produccion respaldar` → `entorno.sh produccion up` → `entorno.sh produccion probar`. Nunca se desarrolla ni se prueba en producción.
7. **Al cerrar la sesión**: `entorno.sh pruebas down` (y `produccion down` si se levantó), detener `pnpm dev`, commit y push.

Cliente de base de datos del usuario: **DBeaver** (pruebas: `127.0.0.1:3050`, base `salus`, usuario `SALUS_APP`, contraseña `FIREBIRD_PASSWORD` de `.env`). Los ID son `BINARY(16)`: DBeaver los pinta como caracteres raros; para leerlos usar `UUID_TO_CHAR(ID)` en la consulta o mostrar los binarios en hexadecimal (Preferencias › Editores › Editor de datos › Formato binario).

## Forma de trabajo
- Avanzar por **pasos cortos** del plan (`docs/06-plan-de-trabajo.md`). Cada paso se entrega funcionando y se revisa antes del siguiente.
- No adelantar trabajo de otros pasos aunque parezca fácil.
- No inventar reglas de negocio, estados ni contenido (p. ej. plantillas). Si falta información, preguntar **solo lo que se desprende de los docs**, sin preguntas especulativas.
- Al terminar un paso: compila, pasa lint y se probó. Decir claramente qué quedó y qué falta.
- Responder en español.

## Codificación de archivos (obligatorio)
- Todo archivo de texto en **UTF-8 sin BOM** y fin de línea **LF** (`.editorconfig` y `.gitattributes` lo fijan).
- Crear y editar archivos con las herramientas de edición, **nunca con PowerShell 5.1** (`Set-Content`, `Out-File`, `>`): lee como ANSI, agrega BOM y rompe la ñ y los acentos.
- Si hay que transformar un archivo por consola, usar Bash (sed, heredoc).
- Después de escribir texto en español, verificar que no aparezcan `Ã`, `Â` ni BOM.

## Stack (no proponer alternativas)
- `frontend/`: Vue 3 + Vuetify + TypeScript + Pinia + Vue Router + ESLint.
- `backend/`: Go + Fiber v3.
- BD: Firebird 5 en Docker (`firebirdsql/firebird`) con **alias** en `databases.conf`. La ruta real del `.fdb` nunca va en la cadena de conexión.
- Todo se levanta con `docker compose`; cada servicio (BD, back, front) en su propio contenedor.
- **pnpm siempre; npm prohibido** (comandos, scripts, Dockerfiles, README).
- Documentación de la API con **Scalar**, nunca Swagger UI.

## Backend (Go)
- Estructura idiomática y simple: `cmd/api` + `internal/` con `config`, `database`, `model`, `repository`, `service`, `handler`, `router`, `middleware`. **Sin sobreingeniería**: nada de capas o interfaces que no se usen.
- Secretos y configuración por variables de entorno; `.env` nunca se sube (solo `.env.example`).
- SQL parametrizado siempre.
- **Transacciones**: si una operación escribe en más de un paso o lee para escribir, va completa en `service.enTx` (todo o nada). Llaves foráneas siempre declaradas; nada de datos a medias ni huérfanos.
- **IDs**: UUID v7 (`model.ID`, `BINARY(16)`) en todas las tablas; nunca `BIGINT IDENTITY`.
- Respuestas solo con `internal/response` (`OK`, `Created`, `List`, `NoContent` y los errores `*response.Error`); nunca `c.JSON` con formas propias.
- Migraciones en `internal/database/migrations/NNNN_descripcion.sql`; una migración aplicada **no se edita**, se crea otra.
- Logs con `slog`; nunca registrar contraseñas, tokens, cookies ni cuerpos de petición.
- La API se conecta a Firebird con `SALUS_APP`, nunca con SYSDBA.
- **Gorutinas con cuidado**: solo si hacen falta, cada una con forma clara de terminar (context) y sin fugas ni carreras. Consultar la documentación de Go antes de un patrón concurrente nuevo.
- Comentarios internos en las funciones: directos y concisos, lo justo para seguir el hilo.
- Consultas: sin N+1 (JOIN o `IN` por lote) y sin OFFSET grande; cuando un listado crezca, paginar por cursor (keyset).
- Llamadas a servicios externos: un paquete por servicio en `internal/client/`, con `http.Client` con timeout y `context`; credenciales por variables de entorno.

## API (consistente en todo el proyecto)
- REST, versión en la ruta: `/api/v1/...`; recursos en plural y en español (`/api/v1/hospitales`).
- Verbos y códigos HTTP correctos (200, 201, 204, 400, 401, 403, 404, 409, 422, 429, 500).
- JSON en `camelCase`. Un **solo formato de error** para toda la API.
- Listados con los mismos parámetros de paginación, búsqueda, filtros y orden.
- Validación de entrada en cada endpoint y autorización por rol en el back.
- **Extensible sin romper**: respuestas siempre como objeto (`data`/`meta`, nunca un arreglo suelto) y peticiones como objeto JSON, para poder agregar campos después. Los cambios son aditivos; lo que rompa compatibilidad va a `/api/v2`.
- CORS solo con orígenes explícitos (nunca `*`); en producción el front va por el mismo origen y CORS queda vacío.

## Seguridad de usuarios
- Contraseñas con hash y sal (argon2id o bcrypt); nunca en texto plano ni en logs.
- Límite de intentos por usuario y por IP en una ventana de tiempo, con bloqueo temporal (anti fuerza bruta).
- Roles guardados en BD (Sysadmin, Admin, Doctor). Validación de rol y de datos en **back y front**; el back es la autoridad.
- Tokens de acceso de vida corta + refresh revocable. Auditoría de accesos.

## Frontend y diseño
- **Regla de oro: mobile first y Vuetify first.** Componentes propios solo en casos especiales (cards de métricas).
- Tema, colores, defaults de componentes y aliases **solo** en `src/plugins/vuetify.ts`. Sin colores, CSS ni clases sueltas en los `.vue`; sin props repetidas que deberían ir en `defaults`.
- Iconos Lucide solo por alias (`$nombre`) registrados en `src/plugins/icons.ts`.
- **Todo campo de formulario lleva `:rules`** de `src/utils/rules.ts` (sin librerías externas). Los campos reservan su espacio de mensajes (sin `hide-details`) para no saltar al mostrar errores; solo los buscadores (`campo-busqueda`) llevan `hide-details`.
- **Skeletons** (`v-skeleton-loader`) solo en el contenido de la página, nunca en sidebar ni header; un solo skeleton por página si se puede, y skeletons propios solo para partes con peticiones independientes. También al paginar listas y tablas.
- **Transiciones de Vuetify** (`v-fade-transition`, `v-expand-transition`, etc.) cuando algo aparece o desaparece; sin animaciones CSS propias.
- Fuentes: Poppins para títulos, Inter para texto.
- **Antes de construir o ajustar una pantalla, leer su artboard del mock** (https://claude.ai/artifact/3VR1enc7SDGVFu464sF8xg, `project/<Pantalla>.dc.html`, y `Componentes.dc.html` para elementos de UI) y seguirlo: estructura, textos y jerarquía. No inventar diseño.
- Componentes ya hechos: `PageHeader` (título + subtítulo + acciones), `AppMarca` (solo el logo, cambia con el tema; sin el nombre al lado), `ErrorPagina` (404/403/500/503), `CampoContrasena` (con ojo), `AnimacionLottie`, `AuthLayout` (login y cambio de contraseña), y el patrón CRUD: `ListadoCrud`, `FormularioCrud`, `SeccionFormulario`, `FormActions`, `DialogoEliminar`, `AppAvisos` con los composables `useListado`, `useFormulario`, `useBaja` (ver `docs/09` › Patrón CRUD). Reusarlos, no repetir su diseño a mano.
- **Formularios**: la alerta de error arriba de los campos es `alerta-formulario` (alias con `mb-5`): es la **única excepción a la regla de márgenes**, porque los campos reservan abajo el espacio de sus mensajes y sin ese margen la alerta queda pegada al primer campo.
- **Espaciado estandarizado** (detalle en `docs/09` › Espaciado): grid primero (`v-row` density comfortable / `v-col`); en `d-flex` solo `ga-2` (relacionados) o `ga-4` (grupos); `pa-4` solo en contenedores sin padding propio; **nunca márgenes** (`ma-*`, `mt-*`…). Densidad `comfortable` global; `v-list` con `slim` y sin `nav`.
- Tipografía con las clases MD3 de Vuetify 4 (`text-headline-small`, `text-title-large`, `text-body-medium`, `text-label-large`…), no `text-h*`.
- **Dos fuentes**: Poppins bold (700) para títulos de página, títulos de sección de card y botones; Inter para subtítulos y texto. Familia y peso viven en `src/styles/settings.scss` (escala `$typography`) y `src/styles/tipografia.scss`. **Prohibido `font-weight-*` y clases de texto sueltas** en los `.vue`: se elige la clase `text-*` que ya trae su fuente y peso; si hace falta otro estilo, se cambia en esos dos archivos.
- **Migas (breadcrumbs)**: solo si dan valor (jerarquía real de 3 niveles o más). Nunca en altas/ediciones ni en fichas donde la miga solo repite el título. Semibold y separador con chevron.
- **No repetir** la misma palabra o frase en una pantalla (título, miga, subtítulo, botón).
- **Punto medio (·) prohibido como separador de datos** (regla universal): no juntar varios datos en una línea con `·`; van en columnas, chips o líneas aparte. Solo en casos puntuales y mínimos. Las tablas usan el diseño propio de `v-data-table`; debajo de `md` cada fila pasa a lista con su propio diseño móvil (`mobileBreakpoint` en los defaults), nunca listas armadas a mano. Encabezados con el estilo original de Vuetify.
- **Prop `color` de Vuetify**: Vuetify le quita el prefijo `text-`; nunca usar `color="text-secondary"` ni `text-muted` (se leen como `secondary`). Para gris neutro: `surface-variant`.
- **Tooltips** de color (`primary`; `error` en bajas) y botones de icono neutros; filas de tabla sin negritas.
- **Prosa de dashboard**: directa y concisa; prohibidos los textos explicativos, los que traten al usuario como novato y las explicaciones técnicas. Sin tuteo y neutra: "* campos obligatorios", "Insumos" (no "Tus insumos"), "Reintente" (no "Intenta de nuevo"), "No se pudo cargar…" (no "No pudimos…"). Sin subtítulos ni ayudas de sección que repitan lo que ya dice el título.
- **Celdas y fichas sin dato**: nunca un guion; usar `<dato :valor="…" vacio="Sin teléfono" />` (texto tenue). **Estado vacío**: siempre `EstadoVacio` (`sin-padding` en espacios apretados, `pagina` si reemplaza la vista); galería en `/dev/estados-vacios`. Icono solo y tenue (sin fondo), botones con contorno (`btn-secundario`); si solo hay título, va con el diseño del subtítulo. Acciones de tabla en una sola fila (`d-flex justify-end ga-2`).
- **Botones**: el tamaño vive en los defaults (VBtn, BtnPrimario, BtnIcono; `BtnAccion`, el de las tablas y el de quitar renglón o foto, es más chico); no repetir `size`.
- **Fechas y horas**: siempre `CampoFecha` y `CampoHora` (calendario y reloj de Vuetify), nunca `type="date"`, `time` ni `datetime-local`.
- **Renglones de lista** (elementos que se agregan): cada uno en `RenglonLista` (bloque con título y su botón de quitar). **Fotos**: `CargaFotos` (arrastrar y soltar) y `VisorFotos` (pantalla completa, girar, carrusel).
- **Alerts**: variante `outlined` (default); el icono de cada tipo sale de los alias `$info/$success/$warning/$error` en `src/plugins/icons.ts`.
- **Inspector de espacios** (`DevInspector.vue`, solo desarrollo): interruptor en el menú de la cuenta; pinta contenido, padding, borde y margen de todos los elementos. Usarlo para verificar los espacios antes de dar una pantalla por terminada.
- **Usuarios de pruebas**: nunca borrar ni restablecer usuarios existentes. `prueba-integracion.sh` usa su propio `sysadmin-prueba` y solo borra lo que crea.
- Páginas de error dentro del dashboard se pintan en el área de contenido, centradas (nunca reemplazan sidebar ni header).
- Seguir `docs/05-guia-diseno.md`. Resumen: mobile first, Poppins, primario #0195B7 / secundario #4FB5AB, campos outlined, modo oscuro requerido, sin fondos negros, en pasteles el texto lleva el mismo tono más fuerte.
- Botón primario sólido (`btn-primario`); secundario con contorno (`btn-secundario`); solo esos dos llevan el color del tema (texto e internos de Vuetify neutros); de icono sin borde ni fondo, siempre redondo (nunca aplastado); los de quitar un renglón o una foto, del tamaño de los de las tablas (`btn-accion`). Si dispara una carga: se deshabilita, muestra spinner y dice "Cargando".
- El usuario da instrucciones de diseño al llegar al paso del front; no adelantarse.
- **Errores al usuario siempre amigables** (toast o alerta según el caso): nunca mostrar códigos, enums, stack, `requestId` crudo ni mensajes técnicos. El front traduce cada `code` de la API a lenguaje del usuario; lo técnico queda en los logs.

## Negocio (lo que más se confunde)
- **Equipo** (reutilizable, modelo maestro + unidades, se cobra **solo por hora**) ≠ **Insumo** (desechable, por stock, los no usados regresan).
- La cirugía tiene **solo 5 estados**: Programada → En entrega → En hospital → Devuelta → Cerrada (+ Cancelada). Sin estados intermedios.
- Cotización inicial al programar; la final solo descuenta lo retornado y suma gastos cobrables.
- **Fuera de alcance**: facturación, pagos y contabilidad. Roles User SALUS y User Doc en espera.

## Comandos
```bash
# Backend
cd backend && go run ./cmd/api
cd backend && go vet ./... && go test ./...

# Frontend
cd frontend && pnpm dev
cd frontend && pnpm lint && pnpm build

# Todo
docker compose up -d
```

## Entornos (detalle en `docs/10-entornos.md`)
- Dos entornos independientes: **pruebas** (`.env`, http://localhost:8081, API :8080) y **producción** (`.env.produccion`, https://localhost:8443), cada uno con su base.
- Todo con `bash scripts/entorno.sh <pruebas|produccion> <up|down|ps|logs|probar|respaldar>`.
- Todo se desarrolla y prueba en **pruebas**; a producción solo lo que pasó las pruebas, y siempre con `respaldar` antes de `up`.
- `prueba-integracion.sh` y `prueba-seguridad.sh` son destructivas: solo en pruebas (se niegan en producción).
