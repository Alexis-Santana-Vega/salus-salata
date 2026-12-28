# 16 · Reporte de pruebas funcionales y de integración en vista

Resultado del plan de `docs/15`, ejecutado del 20 al 22 dic 2026 por agentes (Sonnet, esfuerzo bajo) solo desde el navegador, en el entorno aislado `salus-funcional` (http://localhost:18081). Los datos creados se conservan en ese entorno para seguir probando.

## Qué se cubrió

| Oleada | Alcance | Altas hechas |
|---|---|---|
| 1 · Cuentas | Primer acceso, cambio de contraseña, usuarios, activación, roles | 31 usuarios |
| 2 · Catálogos | Procedimientos, técnicos, tipos, categorías, hospitales (con fotos), doctores, proveedores, insumos | 20+ de cada uno |
| 3 · Equipo | Modelos, unidades, tarifas, mantenimiento; bajas cruzadas y robustez | 20 modelos, 48 unidades |
| 4 · Kits y programación | 20 kits, plantillas por procedimiento, 10 cirugías, choques, reprogramar, cancelar, listado, agenda, disponibilidad | 20 kits, 10 cirugías |
| 5 · Ciclo completo y portal | 5 cirugías de Programada a Cerrada (entrega, devolución, gastos, cierre, semáforo, stock) y portal del Doctor | 7 cirugías, 3 usuarios Doctor |
| 6 · Navegación | Menú en web, tablet y móvil, claro y oscuro; atrás, recarga, 404, permisos, buscador; bloqueo por intentos | — |

**Lo que funciona bien** (sin defectos): ciclo de vida completo de la cirugía con sus 5 estados y saltos bloqueados (también por URL); cotización inicial y final (incluye gastos cobrables e internos); stock = suma de movimientos; apartado de insumos y de unidades; choques de equipo y de técnico (las ventanas que solo se tocan se permiten); reuso de la unidad de una cancelada; historial de reprogramación antes → después; usos de la unidad y semáforo al cerrar; permisos del Doctor (403/404 sin filtrar datos); portal del Doctor sin costos ni claves de unidad; doble clic en Guardar no duplica; topes de caracteres; inactivos fuera de los selectores; sin scroll horizontal en ninguna pantalla; tablas en lista en móvil; 404 dentro del layout; bloqueo por intentos a los 5 fallos con cuenta regresiva real, que no cede con la contraseña correcta.

## Defectos consolidados

Se juntaron los duplicados (entre paréntesis, los IDs originales en `hallazgos-*.md` del entorno funcional). Severidad revisada al consolidar.

### Alta

| # | Defecto | Dónde | Detalle |
|---|---|---|---|
| A1 | ~~La sesión se cae y lo capturado se pierde sin aviso~~ **Corregido** (27 dic) (B-01, B-02, C-03, D-01) | Todas las pantallas | `stores/auth.ts › renovar()` limpia la sesión ante **cualquier** error del refresh, también un 429 o un corte de red, y manda al login. Al guardar con la sesión caída el formulario no muestra nada. En las pruebas lo disparó el límite por IP compartido entre agentes; en producción pasa igual con varios usuarios detrás de la misma IP (red del hospital) o un corte momentáneo. |
| A2 | ~~Editar un doctor con su hospital dado de baja borra el vínculo en silencio~~ **Corregido** (27 dic) (F-01) | Doctores › Editar | El selector sale vacío; al guardar se pierde el hospital y no vuelve al reactivarlo. |
| A3 | ~~Campos de hora en blanco~~ **Corregido** (G-01, H-01, H-05 en parte) | Programar y reprogramar | Regex de `hora12` sin `\d`. Corregido en `9e3e240` y subido a producción el 22 dic. |

### Media

| # | Defecto | Dónde |
|---|---|---|
| M1 | Salir de un formulario con cambios no avisa y se pierde lo capturado, también al recargar (F-06, B-06) | Todas las altas y ediciones |
| M2 | Búsquedas que distinguen acentos: autocompletar de hospital ("angeles" no encuentra "Ángeles") y buscador de Disponibilidad ("electrobisturi" da 0) (C-12, H3-01, I-08, H3-10) | Doctores, Programar, filtro de cirugías, Disponibilidad |
| M3 | Números corregidos en silencio: 0 pasa a 1 y más que el stock pasa al máximo, sin mensaje. En **Registrar entrada** de insumos esto registró un movimiento de +1 no deseado (D-06, G-03, H-08, I-09) | Inventario, kits, Programar |
| M4 | "Eliminar" / "… eliminado" en bajas que solo desactivan; otros catálogos dicen "Desactivar". La baja de hospital no avisa de sus doctores ligados (A-03, D-08, F-02, F-03, G-08, J-02, B-09) | Usuarios, hospitales, doctores, insumos, kits, procedimientos, técnicos |
| M5 | Reactivar un modelo de equipo lo deja sin unidades (E-08) | Equipos |
| M6 | Reactivar un doctor no le devuelve el acceso a su usuario y el aviso no lo dice (J-03) | Doctores / Usuarios |
| M7 | Costo de renta por hora en $0 se acepta (E-01) | Alta de equipo |
| M8 | Hospital idéntico duplicado (nombre, calle y C.P.) se acepta (C-04) | Hospitales |
| M9 | Al activar la cuenta se pierden las primeras teclas (4 de 10 veces) (A-04) | /activar |
| M10 | Reprogramar: al cambiar la entrega se borra la devolución, y la vieja se conserva aunque quede antes del nuevo fin; se muestra en 24 h ("13:00") (H-05, H-09) | Reprogramar |
| M11 | Listado y agenda muestran entrega → devolución y la ficha la hora de cirugía, sin etiqueta que lo aclare (H3-04) | Cirugías, Agenda |
| M12 | Listado de cirugías en móvil corta procedimiento, hora y total con "…" (H3-11) | Cirugías (375 px) |
| M13 | Devolución: si falta un campo fuera de pantalla, "Confirmar devolución" no hace nada visible (I-02) | Devolución (móvil) |
| M14 | El Admin no tiene cómo cambiar su contraseña ni ver su perfil desde el menú de la cuenta (K-01) | Header |
| M15 | Fechas "desde" un día adelante (posible desfase de zona horaria) (E-06) | Ficha de equipo, mantenimiento |
| M16 | **Enumeración de usuarios por el bloqueo**: un usuario existente se bloquea a los 5 fallos ("Demasiados intentos fallidos. Reintente en 15 minutos."); uno inexistente nunca se bloquea y siempre recibe el mensaje genérico, así que se distingue cuál existe (K2-01) | Login |

### Baja (agrupadas por tema)

- **Punto medio "·" como separador**, contra la regla del proyecto: ficha de hospital, combos de hospital, ficha e inventario de insumos, ficha de equipo, ficha, listado, agenda y hoja de cotización de cirugías, chips de disponibilidad, buscador global, portal del Doctor, entrega en móvil y pie de la página de error (C-01, C-13, D-03, D-09, E-03, F-08, H-02, H-06, H3-03, H3-16, I-10, J-01, K-07, K-09).
- **Celdas vacías sin texto tenue** en la vista de lista móvil: usuarios, hospitales, doctores, proveedores (A-02, C-07, C-14, D-02, F-07, J-05).
- **Tuteo**: "No puedes darte de baja…", "No puedes cambiar tu propio rol", "Demasiadas peticiones. Espera un momento." (este último viene del backend) (A-01, C-02, D-01, K2-02).
- **Mensajes poco claros o inconsistentes**: "Importe inválido (máx. 2 decimales)" para un negativo (D-05, E-02, E-05); dos textos para serie repetida (E-04); toasts genéricos "Registro reactivado" y "Ya existe un registro con esos datos" (B-04, B-10); "registros nuevos" vs "altas nuevas" (F-04); "Sin resultados" vs "Sin coincidencias" (D-04); mensaje de foto inválida duplicado (C-10).
- **Errores que se quedan pegados** tras corregir el campo (A-05, G-06, H-07, H3-14).
- **Notas rechazan ":", ";", "%" y "!"** (D-07, E-07).
- **Orden solo por nombre** en catálogos y sin control de orden en cirugías (B-03, B-11, C-16, H3-05).
- **Dashboard**: tarjetas cuyo número no coincide con la lista (ciclo de mantenimiento, stock bajo mínimo) (I-03, I-07); el aviso de ciclo en rojo solo sale al programar, no en entrega ni ficha (I-06).
- **Agenda y disponibilidad**: bloques ilegibles con 3 cirugías el mismo día (H3-07); columnas desiguales en el mes (H3-08); título distinto en móvil y escritorio (H3-09); "salen esta semana" cuenta la siguiente (H3-12); resultados de "¿Qué está libre?" pegados al botón (H3-13).
- **Ficha de cirugía**: cancelada muestra "Ganancia estimada" (H3-06); título partido en 3 líneas (H3-15); chip de filtro con icono de basura (H3-02); reprogramar sin cambios agrega "Cirugía reprogramada" sin detalle (H-04).
- **Programar**: dos ayudantes con el mismo nombre sin distinguirlos (G-05, H-03); "Sin equipo agregado" visible junto a "Equipo 1" (J-04); se puede programar una entrega ya pasada sin aviso (I-01); pregunta reemplazar material aunque sea el mismo (G-10).
- **Autocompletar**: menú que se queda abierto tras elegir (G-02); selección con teclado que se pierde si se escribe rápido (G-07); texto junto al chip (F-10); casos no reproducibles (I-04, I-11).
- **Formularios**: Enter no envía (F-05); contador "0 / 2" en duración (B-07); stock inicial admite "0Prueba" (F-11); el alta de usuario no se limpia tras crear (A-06); esqueleto con "Eliminar" antes del 404 (B-05); guardar mientras carga el C.P. (C-06); la alta rechazada consume folio DOC (C-11); tooltip "Quitar" suelto (G-09).
- **Hospitales**: C.P. de CDMX fuera del catálogo (C-05); "Abrir mapa" sin coordenadas (C-08); iniciales del contacto toman el título "Dra." (C-09).
- **Varios**: "Estado" dos veces en inventario (F-09); ficha de insumo sin marcar proveedor o tipo inactivo (F-12); pestaña de catálogos cortada en móvil (B-08); destello blanco al recargar en oscuro (K-02); filtros del listado no sobreviven a atrás o recarga (K-03); buscador global sin foco al abrir (K-04), con placeholder cortado y chip "Escape" en móvil (K-05) y sin grupos de hospitales ni doctores (K-06); placeholder cortado en Proveedores móvil (K-08); Mi perfil del Doctor muestra el correo del catálogo (J-06).

### No verificado

- Impresión del QR (E-09) y del diálogo de mantenimiento en un viewport muy alto (E-10): el navegador integrado no abre la hoja de impresión.
- "Cargar más" en cirugías: hay menos de 21.
- Que el bloqueo por intentos se libere solo a los 15 min (la cuenta regresiva sí es correcta).
- Teclado y lector de pantalla.

## Segunda vuelta (27 dic 2026)

Después de corregir A1 y A2 y subirlas a producción, se repitió el recorrido completo sobre los mismos datos, sin borrar nada: la mitad del volumen (10 altas por catálogo) o con registros ya existentes. Un agente a la vez (el navegador integrado ya solo admite una pestaña). Detalle por agente en `pruebas-funcionales/r2-hallazgos-*.md`.

**Altas de la vuelta 2**:
- 10 usuarios, de los que se activaron 3.
- 10 de cada catálogo: procedimientos, técnicos, tipos, categorías, hospitales y doctores.
- 10 proveedores, 10 insumos y 10 modelos de equipo.
- 10 kits y 4 cirugías.
- 3 cirugías llevadas a Cerrada.

**Correcciones confirmadas**:
- **A1:** ninguna caída de sesión ni 429 en ~1.5 h de uso, también con dos sesiones a la vez.
- **A2:** doctor con 2 hospitales; se dio de baja uno, se guardó el doctor y se reactivó el hospital: conserva los 2.
- **A3:** horas en AM/PM en los campos y en la devolución.

**Ya no se reproducen** (sin cambio de código, así que pudieron ser intermitentes o depender de los datos):
- A-04: pérdida de teclas al activar.
- A-06.
- H-07: error de hora pegado.
- H3-12 y H3-13.
- K-04 y K-08.
- El mensaje duplicado de foto.
- Proveedores ya dicen "Desactivar" y nombran el recurso al reactivar.
- M16 tampoco se reprodujo, pero no es concluyente: el usuario inexistente llegó al bloqueo **por IP**, después de los intentos con el existente.

**Persisten**:
- Medias: M1 a M14.
- Casi todas las Bajas (el "·", las celdas vacías, los mensajes, las notas con ":", el orden, el Dashboard y la agenda).
- M11 mejoró en parte: la ficha y el tooltip de la agenda ya rotulan Cirugía, Entrega y Devolución.

**Defectos nuevos**:

| Severidad | Defecto | Dónde |
|---|---|---|
| Media | Entrada de inventario con −5 registra +1 (variante de M3) (R2C-01) | Insumos › Registrar entrada |
| Media | Horas en 24 h fuera de los campos: ficha, listado, tablero de entregas, Dashboard, agenda, cotización y portal del Doctor; Disponibilidad y el historial ya usan a. m./p. m. (R2D-03, R2E-04, R2F-03) | Varias |
| Media | El tablero de Entregas ofrece "Iniciar devolución" con la entrega pendiente (por confirmar si es la regla) (R2E-01) | Entregas |
| Baja | El selector de hospitales del doctor no muestra el hospital inactivo ligado (el vínculo sí se conserva) (R2B-01) | Doctores › Editar |
| Baja | Columna Ciudad de hospitales con el código del estado ("HGO", "MEX") (R2B-02) | Hospitales |
| Baja | Vista previa de la foto del hospital más alta que la pantalla (R2B-03) | Hospitales › Alta y edición |
| Baja | Ajuste de stock reabierto reusa el motivo anterior (R2C-02); botón "Eliminar" en el formulario de equipo (R2C-03) | Insumos, Equipos |
| Baja | Reprogramar con choque: el aviso queda abajo y "Cancelar" sale sin confirmar (R2D-01); la devolución queda vacía y obligatoria al cambiar la entrega (R2D-02) | Reprogramar |
| Baja | "Quién recibe" rechaza dígitos y solo avisa al confirmar; su "obligatorio" queda pegado (R2E-02, R2E-03) | Entrega |
| Baja | "Semana del 21 al 27" no cuenta las cirugías del 28 y 29 (R2E-05) | Dashboard |
| Baja | Bloques de 27 px en la semana de la agenda, ahora con tooltip (R2F-01); chips del mes con hora de entrega y "·" sin etiqueta (R2F-02) | Agenda |
| Baja | Error de "usuario repetido" que queda pegado (R2A-01) | Usuarios |

**No verificado en la vuelta 2**:
- A-05: los usuarios nuevos fijan su contraseña con el enlace, así que no pasan por el cambio obligatorio.
- El semáforo amarillo o rojo.
- I-06.
- El seguimiento del Doctor en En entrega y En hospital.
- H3-06, H3-14 y H3-15.
- K-02.

## Siguiente paso sugerido

A1, A2 y A3 ya están corregidos y en producción. Sigue corregir las Medias (M1–M15 y las tres nuevas), en `pruebas`, y volver a probar cada una en este mismo entorno funcional.
