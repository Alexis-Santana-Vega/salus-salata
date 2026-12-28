# 11 · Pruebas en vista (matriz por paso)

Guía completa en este archivo. Antes de construir un paso se escribe su matriz; al terminar se recorre en el **entorno de pruebas** desde el navegador (web 1440 px y móvil 375 px) y se corrige lo que falle. Si un caso revela una regla de negocio no prevista, se pregunta al usuario antes de decidir.

- Se prueba con **`qa-admin`** (rol Admin): `bash scripts/usuarios-prueba.sh qa`. Nunca con la cuenta del admin.
- `bash scripts/usuarios-prueba.sh admin` restablece al admin con `INITIAL_ADMIN_PASSWORD` de `.env`.
- `entorno.sh pruebas probar` (integración por API) borra los usuarios al terminar: después hay que volver a correr `usuarios-prueba.sh qa`.
- Resultado: ✔ pasó · ✘ falló (con la corrección hecha) · — no aplica.

## Patrón CRUD (aplica a todos los catálogos)

| # | Caso | Esperado |
|---|---|---|
| G1 | Entrar al catálogo | Skeleton → listado ordenado por nombre |
| G2 | Guardar el formulario vacío | Error en cada campo obligatorio, sin petición |
| G3 | Cancelar en el formulario | Vuelve al listado sin guardar |
| G4 | Guardar válido | Botón "Cargando" deshabilitado, toast y vuelta al listado |
| G5 | Buscar sin acentos ni mayúsculas | Encuentra el registro |
| G6 | Buscar algo inexistente | "Sin coincidencias" con "Limpiar búsqueda" |
| G7 | Ordenar por cada columna ordenable (asc/desc) | Cambia el orden |
| G8 | Más de 10 registros | Paginación funciona; cambiar filas por página |
| G9 | Editar y recargar la página | Mantiene sesión y datos |
| G10 | Abrir `/…/<id inexistente>` | 404 dentro del layout |
| G11 | Eliminar desde la tabla (web) o desde la edición (móvil) | Diálogo rojo → toast → desaparece |
| G12 | Móvil | Tarjetas con chevron; formulario en una columna; acciones fijas abajo |
| G13 | Pestaña abierta antes de un despliegue nuevo: iniciar sesión (o navegar) | La app se recarga sola y llega a la pantalla destino; la contraseña no se borra si algo falla |

G1–G12 recorridos el 2026-11-14 en Procedimientos y Técnicos: ✔ (paginación móvil y web, orden asc/desc, recarga en edición, 404 con id inexistente o mal formado, Cancelar sin guardar).

## 1.1 Procedimientos

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| P1 | Nombre con espacios de más ("  Holep  ") | Se guarda "Holep" | ✔ |
| P2 | Nombre repetido con otras mayúsculas/acentos | Error en Nombre: ya existe | ✔ |
| P3 | Nombre con `<` o `>` | Error en el campo | ✔ |
| P4 | Eliminar y volver a dar de alta el mismo nombre | Se permite | ✔ |

## 1.2 Técnicos

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| T1 | Puesto | Solo las 5 opciones de la lista | ✔ |
| T2 | Teléfono con letras | Error en el campo | ✔ |
| T3 | Sin teléfono | Se guarda; listado muestra "—" | ✔ |
| T4 | Dos técnicos con el mismo nombre | Se permite | ✔ |
| T5 | Buscar por teléfono | Lo encuentra | ✔ |
| T6 | Editar y vaciar el teléfono | Queda vacío | ✔ |

## 1.3 Doctores

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| D1 | Vacío | Error en Nombre y Correo | ✔ |
| D2 | Correo inválido | Error en Correo | ✔ |
| D3 | Teléfonos inválidos | Error en cada teléfono | ✔ |
| D4 | C.P. con letras o distinto de 5 dígitos | Error en C.P. | ✔ |
| D5 | Alta mínima (nombre + correo) | Se guarda; listado muestra "—" en lo vacío | ✔ |
| D6 | Alta completa con dirección | Al reabrir aparecen calle, números, C.P., colonia, municipio y estado | ✔ |
| D7 | C.P. de Pachuca con varias colonias | Lista sus colonias; al elegir una se llenan Pachuca de Soto e Hidalgo | ✔ |
| D8 | Alta | Se asigna solo el número interno (DOC-0001…); en edición se ve de solo lectura | ✔ |
| D9 | Correo repetido con otras mayúsculas | Error en Correo | ✔ |
| D10 | Buscar por nombre sin acentos, por número y por correo | Lo encuentra | ✔ |
| D11 | Editar: quitar número y cambiar teléfono | Se guarda así | ✔ |
| D12 | Eliminar y dar de alta otro con el mismo correo | Se permite | ✔ |
| D13 | Número interno de uno dado de baja | No se reasigna (secuencia) | ✔ |
| D14 | C.P. con una sola colonia (42000) | Se elige sola "Centro" y se llenan municipio y estado | ✔ |
| D15 | C.P. fuera del catálogo (99999) | Aviso en el C.P.; no deja elegir colonia | ✔ |
| D16 | C.P. capturado sin elegir colonia | Error "Elige la colonia" | ✔ |
| D17 | Editar y cambiar el C.P. | Se limpia la colonia y se cargan las del nuevo C.P. | ✔ |
| D18 | Borrar el C.P. al editar | Se guarda sin dirección del catálogo | ✔ |

Primer recorrido 2026-11-14: D1–D13 ✔. Con el catálogo de C.P. (dirección normalizada) se rehicieron D4, D6, D7 y se agregaron D14–D18: todos ✔ (la lista de colonias también filtra al escribir).

## Formatos de texto (aplica a todos los formularios)

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| F1 | Escribir más del máximo | El campo no deja pasar del tope y el contador lo muestra | ✔ |
| F2 | Nombre de persona con números, `{ }`, `;`, `<` o emoji | Error de formato en el campo (y 422 en la API) | ✔ |
| F3 | Nombre con acentos, ñ, punto, apóstrofo o guion ("Dra. María-José O'Neil Peña") | Se acepta | ✔ |
| F4 | Clave o número con espacios o acentos | Error de formato | ✔ |

## 1.4 Hospitales y contactos

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| H1 | Guardar vacío | Error en Nombre, Calle y C.P./Colonia (la clave no se pide) | ✔ |
| H2 | Alta | La clave se genera con el estado de la colonia y su consecutivo (HGO-001, HGO-002…) | ✔ |
| H3 | Editar | La clave se ve de solo lectura y no cambia | ✔ |
| H4 | Alta rechazada (p. ej. contacto sin nombre) | No consume el consecutivo | ✔ (API) |
| H6 | Latitud 200 o longitud -500 | Error en el campo | ✔ |
| H7 | Liga del mapa sin https | Error en el campo | ✔ |
| H8 | Alta con 2 contactos | Se guardan los dos, en el mismo orden | ✔ |
| H9 | Contacto sin nombre | Error en el nombre de ese contacto | ✔ |
| H10 | Editar: quitar un contacto y agregar otro | Quedan exactamente los de la pantalla | ✔ |
| H11 | Listado | Clave, nombre, ciudad, teléfono y contacto principal | ✔ |
| H12 | Buscar por clave, nombre o municipio | Lo encuentra | ✔ |
| H13 | Eliminar | Diálogo, toast, sale del listado | ✔ |

Recorrido 2026-11-14 (web, qa-admin): F1–F4 y H1–H13 ✔ (H5 y H13 también por API). Hallazgos corregidos al probar: las reglas de formato validaban antes de quitar espacios de los extremos ("  Holep" se rechazaba) y el CHECK de clave de hospital necesitaba escapar el guion en `SIMILAR TO`.

## 1.5 Insumos

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| I1 | Guardar vacío | Error en Descripción y Precio (la clave no se pide; Unidad trae Pieza y existencias 0) | ✔ |
| I2 | Alta | Clave generada INS-0001, INS-0002… | ✔ |
| I3 | Alta rechazada (código de barras repetido) | No consume la clave | ✔ |
| I4 | Clave que ya usa un equipo (cuando exista el paso 1.6) | Error en Clave: ya la usa un equipo | — |
| I5 | Precio negativo, con 3 decimales o con letras | Error en Precio | ✔ |
| I6 | Stock negativo o con decimales | Error en el campo | ✔ |
| I7 | Código de barras repetido | Error en Código de barras | ✔ |
| I8 | Sin código de barras | Se guarda | ✔ |
| I9 | Stock menor al mínimo | Chip "Bajo mínimo" en el listado | ✔ |
| I10 | Editar | La clave se ve de solo lectura y no cambia | ✔ |
| I11 | Buscar por clave, descripción o código de barras | Lo encuentra | ✔ |
| I12 | Ordenar por clave, descripción, precio y stock | Cambia el orden | ✔ |

Recorrido 2026-11-14 (web, qa-admin): I1–I12 ✔ (I11 e I12 también por API). En la vista se comprobó la atomicidad: un alta rechazada por código de barras repetido no dejó reservada su clave. I4 se prueba al construir equipo (1.6).

Claves generadas (2026-11-14): el usuario ya no teclea claves de hospital ni de insumo; H2–H4 e I1–I3, I10 se rehicieron.

## 1.6 Equipo (modelo) y tarifas

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| E1 | Guardar vacío | Error en Nombre, Marca/modelo y Costo por hora (Ciclo trae 50) | ✔ |
| E2 | Alta | Clave generada EQ-001, EQ-002…; tarifa vigente desde hoy | ✔ |
| E3 | Clave de equipo frente a insumo (I4) | Nunca chocan: las dos se reservan en el mismo catálogo de claves | ✔ |
| E4 | Costo por hora negativo o con 3 decimales | Error en el campo | ✔ |
| E5 | Ciclo 0 o con letras | Error en el campo | ✔ |
| E6 | Activar "Requiere purga" | Aparece "Purga cada (usos)" y es obligatorio; al apagarlo desaparece y no se guarda | ✔ |
| E7 | Editar sin cambiar el costo | No se crea tarifa nueva | ✔ |
| E8 | Editar con otro costo | Se agrega una tarifa al historial (vigente desde hoy); el costo vigente cambia | ✔ |
| E9 | Cambiar el costo dos veces el mismo día | Queda una sola tarifa de hoy con el último costo | ✔ |
| E10 | Historial de tarifas en la edición | Fecha y costo, la más reciente primero | ✔ |
| E11 | Listado | Clave, nombre, marca/modelo, costo por hora vigente, ciclo y purga | ✔ |
| E12 | Buscar por clave, nombre o marca | Lo encuentra | ✔ |

Recorrido 2026-11-14 (web, qa-admin): E1–E12 ✔ (E3, E8, E10 con varias tarifas y E12 por API). Claves generadas verificadas en vista: el alta de hospital e insumo ya no pide clave y la edición la muestra de solo lectura.

## 1.7 Unidades de equipo

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| U1 | Alta de equipo con 3 unidades | Claves EQ-00N-01, -02, -03 generadas; el chip dice "3 unidades" | ✔ API |
| U2 | Alta sin unidades | Se guarda (las unidades se agregan después) | ✔ API |
| U3 | Agregar unidades a un equipo existente | Siguen el consecutivo del equipo (-04, -05…), nunca se repite una clave | ✔ API |
| U4 | Quitar una fila nueva antes de guardar | No se guarda ni consume clave | ✔ |
| U5 | Número de serie vacío | Se guarda sin serie | ✔ API |
| U6 | Serie repetida (en la misma captura o con otra unidad activa) | Error en la Serie de esa fila; no se guarda nada | ✔ API |
| U7 | Fecha de alta: hoy por defecto; una fecha futura | Error en la fecha | ✔ API |
| U8 | Usos previos negativos, con decimales o vacíos | Error en el campo | ✔ API |
| U9 | Editar la serie o los usos de una unidad guardada | Se actualiza; su clave no cambia | ✔ API |
| U10 | Quitar una unidad guardada y guardar | Baja lógica: deja de verse y su clave no se reutiliza | ✔ API |
| U11 | Listado de equipos | Columna Unidades con el número de unidades activas | ✔ API |
| U12 | Error en una unidad al guardar | Ni el modelo ni las demás unidades se guardan (atomicidad) | ✔ API |
| U13 | Móvil | Las filas de unidad se apilan sin scroll horizontal | ✔ |

Recorrido 2026-11-17 (API, `prueba-integracion.sh`, 142/142): U1–U3, U5–U12 ✔. U4 y U13 (vista y móvil) quedan para recorrer en el navegador con `qa-admin` al iniciar la siguiente sesión: en esta no se pudo iniciar sesión en el navegador.
Recorrido 2026-11-26 (vista, qa-admin): U4 ✔ (quitar una fila nueva antes de guardar no consumió clave: la siguiente fue EQ-001-03) y U13 ✔ (móvil 375 px, filas apiladas sin scroll horizontal).

## 2.2–2.3 Programar cirugía

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| C1 | Guardar vacío | Error en Procedimiento, Hospital, Doctor, Fecha y las 4 horas; sin petición | ✔ |
| C2 | Horas fuera de orden (devolución antes de la entrega, fin antes del inicio) | Error en el campo | ✔ |
| C3 | Alta válida | Folio `CIR-001-26` generado; toast y abre la ficha | ✔ |
| C4 | Segunda alta | Folio `CIR-002-26` | ✔ |
| C5 | Alta rechazada (p. ej. doctor dado de baja) | No consume folio | ✔ |
| C6 | Ventana 9:20 → 14:20 | 5 h; la devolución solo ofrece horas completas desde la entrega; por API 9:00 → 14:20 da 422 | ✔ |
| C7 | Cotización en vivo | Cambia al mover horas, equipo o piezas; total = equipo + insumos | ✔ |
| C8 | Modelo con unidad libre | Se asigna la primera libre por clave (chip "Libre") | ✔ |
| C9 | Modelo de 1 unidad ya reservado en una ventana traslapada | No se puede elegir: "Sin unidades libres · CIR-…"; por API 409 CHOQUE y no guarda | ✔ |
| C10 | Ventanas que solo se tocan (devolución 14:00 / entrega 14:00) | No hay choque | ✔ |
| C11 | Técnico ya asignado en una ventana traslapada | Su chip sale deshabilitado con el folio; por API 409 CHOQUE | ✔ |
| C12 | Cantidad 2 de un modelo con 2 unidades libres | Asigna las dos | ✔ |
| C13 | Insumo con 0 piezas o repetido | Error | ✔ |
| C14 | Doctor (rol) | 403 | ✔ |

## 2.4 Listado y ficha de cirugías

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| L1 | Entrar al listado | Skeleton → cirugías, la entrega más reciente primero | ✔ |
| L2 | Filtrar por estado, hospital, doctor y rango de fechas | Solo las que cumplen | ✔ |
| L3 | Buscar por folio | La encuentra | ✔ |
| L4 | Más de 20 cirugías | "Cargar más" trae la siguiente página por cursor, sin repetir | ✔ |
| L5 | Abrir la ficha | Información, hospital, personal, equipo con unidad, insumos, cotización inicial y estado | ✔ |
| L6 | Ficha de un id inexistente | 404 dentro del layout | ✔ |
| L7 | Móvil | Tarjetas; la ficha en una columna sin scroll horizontal | ✔ |
| L8 | Recargar en la ficha | Mantiene sesión y datos | ✔ |

## 2.5 Reprogramar y cancelar

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| R1 | Reprogramar a otra hora | Folio igual; unidades y cotización recalculadas | ✔ |
| R2 | Reprogramar sin cambiar la ventana | Conserva sus unidades (no choca consigo misma) | ✔ |
| R3 | Reprogramar a una ventana ocupada | Aviso de choque | ✔ |
| R4 | Cancelar | Diálogo de confirmación; estado Cancelada | ✔ |
| R5 | Tras cancelar, programar otra en la misma ventana | La unidad sale libre | ✔ |
| R6 | Reprogramar o cancelar una cancelada | No se permite (409) | ✔ |
| R7 | Dar de baja un equipo con una reserva vigente | 409 con el folio | ✔ |
| R8 | Quitar una unidad reservada en la edición del equipo | 409 con el folio; no se guarda nada | ✔ |

Recorrido 2026-11-26: por API (`prueba-integracion.sh`, 199/199) C3–C14, L1–L6 y R1–R8; en vista con `qa-admin` (web 1440 px y móvil 375 px) C1, C3, C6–C9, L1, L5–L8, R1, R3 y R4. Ajuste al probar: en web la fecha va en su propia fila y las 4 horas debajo (en una sola fila se cortaban las etiquetas).

Cambio del usuario (2026-11-26): ventana de horas completas y sin "programar de todos modos". C6, C9 y C11 se rehacen.

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| C15 | Agregar equipo sin fecha y horario | El botón pide primero la fecha y el horario | ✔ |
| C16 | Modelo con 2 unidades y 1 libre | La lista dice "1 libre de 2"; la cantidad no pasa de 1 | ✔ |
| C17 | Cambiar el horario y que un equipo ya elegido deje de estar libre | Error en su renglón; no deja guardar | ✔ |
| C18 | Reprogramar sin cambiar el horario | Sus propias unidades cuentan como libres | ✔ |

## 2.1 Duración del procedimiento y hospitales del doctor

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| P5 | Duración 0, 25 o con decimales | Error en el campo; vacía se permite | ✔ |
| P6 | Programar: elegir un procedimiento de 2 h con inicio 11:00 | Fin queda en 13:00 | ✔ |
| D19 | Doctor con 2 hospitales | Se guardan y al reabrir aparecen | ✔ |
| D20 | Quitar un hospital al editar | Quedan exactamente los de la pantalla | ✔ |
| D21 | Programar: doctor con un solo hospital | Se propone su hospital | ✔ |

## 2.6 Disponibilidad

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| T1 | Entrar al tablero | Resumen por estado y una fila por unidad activa | ✔ |
| T2 | Unidad con cirugía programada que sale en los próximos 7 días | Reservado, con su próxima reserva | ✔ |
| T3 | Unidad sin reservas cercanas | Disponible, "Ahora", en almacén | ✔ |
| T4 | Filtrar por estado | Solo esas unidades; los contadores cuadran | ✔ |
| T5 | "¿Qué está libre?" de A a B | Modelos con sus unidades libres y las ocupadas con folio | ✔ |
| T6 | Cirugía cancelada | No reserva la unidad | ✔ |
| T7 | Móvil | Tarjetas sin scroll horizontal | ✔ |
| T8 | Doctor (rol) | 403 | ✔ |

Recorrido 2026-11-26 (cambio de horas completas, 2.1 y 2.6): por API (`prueba-integracion.sh`, 248/248) C6, C9, C11, C18, P5, D19, D20, T1–T6 y T8; en vista con `qa-admin` C6 (la devolución ofrece 13:20 · 4 h, 14:20 · 5 h…), C9 (Morcelador deshabilitado "Sin unidades libres · ocupadas en CIR-001-26"), C11 (técnico deshabilitado con el folio), C15, P6 (fin 13:00), D21, T1–T3, T5 y T7 (móvil). Pendientes en vista: el tope de cantidad (C16) y el aviso cuando un equipo ya elegido deja de estar libre (C17).

Recorrido completo de flujos 2026-11-26 (navegador integrado, `qa-admin`): C2, C16 (tope en las unidades libres, "+" deshabilitado), C17 (al cambiar la fecha: "Solo queda 1 unidad libre en este horario" y no guarda), C18/R2 (reprogramar sin cambios conserva su unidad), R4/T6 (cancelar libera la unidad en el tablero), filtro por estado, R6 por URL ("Esta cirugía ya no se puede reprogramar"), R7 en vista (toast con el folio), P5, D19, hospitales del doctor primero con "Opera aquí" y tablero en modo oscuro: ✔. Corrección: en la tabla de cirugías el folio, la fecha, el horario, el estado y el total ya no se parten en dos líneas (`nowrap`).

## 3.1–3.3 Entregas y devoluciones

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| ED1 | Lista de hoy | Entregas y devoluciones del día por hora, con su tipo, folio, procedimiento, hospital y situación | ✔ |
| ED2 | Cambiar de día | Muestra las de ese día | ✔ |
| ED3 | Entrega de un día anterior sin confirmar | Sale en hoy como atrasada | ✔ |
| ED4 | Iniciar entrega | Estado En entrega; stock baja en las piezas llevadas; la unidad sale En tránsito en el tablero | ✔ |
| ED5 | Iniciar entrega sin stock suficiente | Aviso con el insumo y las piezas; no cambia nada | ✔ |
| ED6 | Marcar y desmarcar elementos | El avance "N de M" cambia y se guarda (al recargar sigue igual) | ✔ |
| ED7 | Confirmar con elementos sin revisar | Botón deshabilitado; por API 409 | ✔ |
| ED8 | Confirmar sin quién recibe | Error en el campo | ✔ |
| ED9 | Confirmar entrega | Estado En hospital; la unidad sale En hospital ‹hospital›; vuelve a la lista con la entrega confirmada | ✔ |
| ED10 | Iniciar devolución | Revisión con unidades e insumos (sin personal), retornó 0 de N | ✔ |
| ED11 | Retornadas más que llevadas o negativas | No deja (tope en llevadas); por API 422 | ✔ |
| ED12 | Confirmar devolución con 1 de 3 retornadas | Estado Devuelta; stock sube 1; cotización final cobra 2 piezas | ✔ |
| ED13 | Cotización final | Equipo igual que la inicial; insumos solo consumidas; total correcto | ✔ |
| ED14 | Tablero tras devolver | La unidad vuelve a Disponible (almacén) | ✔ |
| ED15 | Cerrar cirugía | Estado Cerrada; los usos de la unidad suben 1 | ✔ |
| ED16 | Saltos no permitidos (confirmar sin iniciar, cerrar una programada, reprogramar en entrega) | 409 | ✔ |
| ED17 | Cancelar o reprogramar una En entrega | No se ofrece; por API 409 | ✔ |
| ED18 | Doctor (rol) | 403 | ✔ |
| ED19 | Volver a la lista desde la revisión | Regresa sin perder lo marcado | ✔ |
| ED20 | Móvil 375 px | Lista y revisión sin scroll horizontal; checks grandes; acción fija abajo | ✔ |

| # | Ficha según el momento | Esperado | Resultado |
|---|---|---|---|
| F1 | Programada | Botón "Iniciar entrega" (además de Reprogramar y Cancelar) | ✔ |
| F2 | En entrega | "Continuar entrega" | ✔ |
| F3 | En hospital | Resumen de la entrega (hora, quién recibió) y "Iniciar devolución" | ✔ |
| F4 | Devuelta | Resumen de entrega y devolución, insumos con retornadas y consumidas, cotización inicial y final, "Cerrar cirugía" | ✔ |
| F5 | Cerrada | Solo resumen, sin acciones | ✔ |
| F6 | Móvil | Una columna, acción principal fija abajo | ✔ |

Recorrido 2026-11-26 (Fase 3): por API (`prueba-integracion.sh`, 323/323) ED1–ED18; en vista con `qa-admin` el flujo completo de una cirugía de hoy: lista del día → Iniciar entrega (stock 10→7 y 10→8, unidades En tránsito) → marcar y recargar (se conserva) → confirmar sin quién recibe (error) → contacto sugerido → confirmada (En hospital) → ficha F3 → Iniciar devolución → retornó con tope en las llevadas → confirmar (stock +1, cotización final $6,900 contra $7,250 inicial, unidades Disponibles) → ficha F4 → Cerrar (F5, usos +1); en móvil la lista, la revisión y el aviso de stock insuficiente (ED5, ED20). Corrección: ya no se puede programar más piezas de las que hay en stock (el campo se recorta al stock y el back responde 422 en `insumos[N].piezas`); al iniciar la entrega se vuelve a validar por si otra salida lo consumió.

## 4.1–4.4 Mantenimiento y semáforo

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| MT1 | Unidad con 41 usos (ciclo 50) | Semáforo rojo · 41/50 | ✔ |
| MT2 | 20 / 21 / 40 usos | Verde / amarillo / amarillo | ✔ |
| MT3 | Registrar preventivo | Uso n.º = usos totales; el ciclo vuelve a 0 y el semáforo a verde | ✔ |
| MT4 | Fecha futura, costo negativo o tipo inválido | Error en el campo (422) | ✔ |
| MT5 | Equipo con purga cada 5, unidad con 5 usos desde la última purga | "Purga pendiente"; "Purgar ahora" la registra y el contador vuelve a 0 | ✔ |
| MT6 | Enviar a mantenimiento con regreso estimado | Estado Mantenimiento; no se ofrece al programar en ventanas antes del regreso | ✔ |
| MT7 | Enviar a mantenimiento una unidad con reserva programada y otra unidad libre | La reserva pasa a la otra unidad; se informa el folio | ✔ |
| MT8 | Igual pero sin otra unidad libre | 409 con el folio; nada cambia | ✔ |
| MT9 | Enviar a mantenimiento una unidad en hospital | 409 | ✔ |
| MT10 | Registrar el preventivo de una unidad en mantenimiento | Vuelve a Disponible | ✔ |
| MT11 | Fuera de servicio y regresar | No se asigna mientras está fuera; al regresar sí | ✔ |
| MT12 | Tablero | Muestra Mantenimiento (libre a partir del regreso) y Fuera de servicio | ✔ |
| MT13 | Doctor (rol) | 403 | ✔ |
| MT14 | Historial de mantenimiento | Más reciente primero, con tipo, fecha, uso n.º, responsable y costo | ✔ |

| # | Ficha de equipo | Esperado | Resultado |
|---|---|---|---|
| FE1 | Abrir desde el listado | Resumen por estado, unidades con estado, ciclo, usos y próxima reserva | ✔ |
| FE2 | Elegir una unidad | Su ciclo, dónde está, último mantenimiento e historiales | ✔ |
| FE3 | Historial de uso | Cirugías con folio, fecha, hospital, doctor y horas | ✔ |
| FE4 | Notas del modelo | Se editan en el formulario y se ven en la ficha | ✔ |
| FE5 | "Editar modelo" | Abre el formulario y vuelve a la ficha | ✔ |
| FE6 | Móvil | Una columna, unidades en tarjetas, sin scroll horizontal | ✔ |

| # | Avisos al programar | Esperado | Resultado |
|---|---|---|---|
| AV1 | Modelo con una unidad en rojo y otra en verde | Se asigna la verde | ✔ |
| AV2 | Única unidad libre en rojo | Se asigna con aviso "Ciclo en rojo · N/M" | ✔ |
| AV3 | Única unidad libre con purga pendiente | Aviso "Purga pendiente" | ✔ |
| AV4 | Unidad en mantenimiento | La lista dice "en mantenimiento hasta …" y no la asigna | ✔ |

Recorrido 2026-11-26 (Fase 4 y apartado de stock): por API (`prueba-integracion.sh`, 400/400) MT1–MT14, AV1–AV4, FE1–FE4 y el apartado. En vista con `qa-admin`: ficha de la Torre (41/50 en rojo, 10/50 en verde), enviar EQ-001-02 a mantenimiento con reserva (CIR-001-26 pasó a EQ-001-01 y se avisó), enviar la única libre (409 con el folio, sin cambios), preventivo (ciclo 41 → 0, uso n.º 41 puesto por el sistema, historial), tablero con Mantenimiento y su "libre a partir", al programar la Torre sin libres "ocupadas en CIR-001-26 · EQ-001-02 en mantenimiento hasta 1 dic" y el Morcelador con "Purga pendiente", purgar ahora (5/5 → 0/5), fuera de servicio y regreso, notas del modelo, correctivo que regresa la unidad a Disponible, ficha en móvil, y el apartado: con 8 de 10 sondas apartadas el formulario dice "stock 10 · disponibles 2" y recorta a 2; el listado de insumos muestra Apartadas y Disponibles.

## 5.1–5.3 Dashboard y agenda

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| DB1 | Abrir el inicio | Skeleton → cuatro indicadores, próximas cirugías y alertas | ✔ |
| DB2 | Equipos por estado | Cuadra con el tablero de disponibilidad | ✔ |
| DB3 | Cirugías de la semana | Total y barra por día de lunes a domingo; canceladas no cuentan | ✔ |
| DB4 | Ciclo de mantenimiento | Cuenta las unidades en amarillo o rojo y lista las peores con su barra | ✔ |
| DB5 | Purga pendiente | Sale en alertas | ✔ |
| DB6 | Insumo bajo mínimo | Cuenta y sale en alertas con su stock | ✔ |
| DB7 | Indicadores y "Ver agenda" | Llevan a tablero, agenda, equipo e inventario | ✔ |
| DB8 | Móvil | Una columna sin scroll horizontal | ✔ |
| AG1 | Abrir la agenda | Semana actual por hora, bloques entrega → devolución | ✔ |
| AG2 | Semana anterior / siguiente / hoy | Cambia el periodo | ✔ |
| AG3 | Vista Día | Solo ese día por hora | ✔ |
| AG4 | Vista Mes | Cuadrícula del mes con las cirugías de cada día | ✔ |
| AG5 | Filtro por hospital | Solo las de ese hospital | ✔ |
| AG6 | Filtro por doctor | Solo las de ese doctor | ✔ |
| AG7 | Filtro por equipo | Solo las que llevan ese modelo | ✔ |
| AG8 | Clic en una cirugía | Abre su ficha | ✔ |
| AG9 | Cancelada | No aparece | ✔ |
| AG10 | Móvil | Lista por día con hora, folio, procedimiento y hospital | ✔ |

Recorrido 2026-11-27 (Fase 5): por API (`prueba-integracion.sh`, 434/434) DB1–DB6 y AG1–AG9; en vista con `qa-admin`: dashboard con la semana del 23 al 29 de nov (2 cirugías vie y sáb, la cancelada no cuenta), equipos por estado, ciclo con la unidad en rojo 45/50 y la purga pendiente, insumo bajo mínimo, próximas cirugías y alertas; indicadores enlazados; agenda semanal con bloques entrega → devolución, filtro por equipo, vista Día, Mes (diciembre con CIR-004-26), clic a la ficha y móvil (lista por día y dashboard en una columna). Correcciones al probar: el bloque de la agenda pintaba un título grande cortado (`title` del `v-card`), la tabla de próximas cirugías partía doctor y hospital, la alerta de insumos decía solo la clave (ahora descripción, stock y mínimo) y el inicio del Doctor ya no menciona fases.

## 6.1–6.4 Usuarios y portal Doctor

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| US1 | Listado (Sysadmin) | Usuario, nombre, rol, doctor, estado y último acceso; búsqueda y orden | ✔ |
| US2 | Admin o Doctor entran a Usuarios | 403 | ✔ |
| US3 | Alta Admin | Se muestra la contraseña temporal una vez; al entrar pide cambiarla | ✔ |
| US4 | Alta Doctor sin elegir doctor | Error en Doctor | ✔ |
| US5 | Alta Doctor con un doctor que ya tiene usuario | Error en Doctor (409) | ✔ |
| US6 | Usuario o correo repetido | Error en su campo | ✔ |
| US7 | Usuario con mayúsculas o espacios | Se guarda en minúsculas / error de formato | ✔ |
| US8 | Editar nombre, correo y rol | Se guarda; quitar el doctor al cambiar a Admin | ✔ |
| US9 | Restablecer contraseña | Nueva temporal visible una vez; sus sesiones se cierran | ✔ |
| US10 | Baja | Diálogo; deja de entrar; su historial (cirugías programadas por él) se conserva | ✔ |
| US11 | Darse de baja a sí mismo o quitarse el rol | 409 | ✔ |
| US12 | Dejar sin Sysadmin activo | 409 | ✔ |
| US13 | Correo del técnico | Opcional, formato válido, único entre activos | ✔ |
| US14 | Doctor del catálogo | Muestra si tiene acceso al portal y con qué usuario | ✔ |
| PD1 | Doctor entra | Su agenda de la semana con solo sus cirugías | ✔ |
| PD2 | Semana / mes, anterior / siguiente | Cambia el periodo | ✔ |
| PD3 | Abrir su cirugía | Hospital, horario, personal, material por modelo con cantidad, insumos y cotización | ✔ |
| PD4 | Sin costos internos ni claves de unidad | No aparecen costo por hora ni EQ-001-01 | ✔ |
| PD5 | Cirugía de otro doctor por URL o API | 404 | ✔ |
| PD6 | "Ver seguimiento completo" | Avance con hora y quién; estado del material; contacto del personal | ✔ |
| PD7 | Tras la entrega | Material "Entregado", recibió ‹nombre› | ✔ |
| PD8 | Tras la devolución | Insumos retornados y cobrados; cotización final | ✔ |
| PD9 | Doctor intenta catálogos, cirugías o dashboard | 403 / sin opción en el menú | ✔ |
| PD10 | Perfil | Sus datos de solo lectura y cambio de contraseña | ✔ |
| PD11 | Móvil | Agenda en lista por día, detalle y seguimiento en una columna | ✔ |
| PD12 | Usuario Doctor dado de baja | No entra | ✔ |

Recorrido 2026-11-27 (Fase 6): por API (`prueba-integracion.sh` 530/530 del subagente; `prueba-seguridad.sh` 42/42) US1–US14 y PD1–PD12. En vista: `qa-admin` subido a Sysadmin solo para la prueba (por SQL, y regresado a Admin al terminar): alta de usuario Doctor (usuario en minúsculas, doctor obligatorio, contraseña temporal mostrada una vez), listado, restablecer (temporal nueva, `no-store`), entrada del Doctor con cambio obligatorio, su agenda con solo su cirugía, menú "Mi agenda" y "Mi perfil", detalle sin claves de unidad ni costo por hora, seguimiento antes y después de la entrega y la devolución (recibió/entregó, material Devuelto, retornadas, cotización final), perfil, 403 en cirugías y dashboard, 404 en cirugía ajena, móvil, correo del técnico (inválido marca error), acceso al portal en Doctores, y la baja del doctor que da de baja su usuario (ya no entra). Agregado al probar: la baja de un doctor del catálogo también da de baja su usuario del portal y cierra sus sesiones (misma transacción); el diálogo lo avisa.

## 7.1–7.5 Inventario, gastos y proveedores

Reglas confirmadas por el usuario (2026-11-27): el consumo no es un movimiento aparte, se calcula (salida − retorno); tipos de material y categorías de gasto son catálogos con CRUD (arrancan con las opciones del mock); proveedores, tipos y categorías nunca se borran: se desactivan aunque tengan registros ligados (los conservan, pero ya no se eligen en registros nuevos); los gastos solo se capturan o corrigen con la cirugía Programada o En entrega: al confirmar la entrega en el hospital la cotización queda congelada.

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| PV1 | Listado de proveedores | Nombre, surte, contacto, teléfono y registros ligados; búsqueda | ✔ |
| PV2 | Alta sin nombre o sin "surte" | Error en su campo | ✔ |
| PV3 | Nombre repetido entre activos | Error en Nombre (409) | ✔ API |
| PV4 | Teléfono o correo con formato inválido | Error en su campo | ✔ |
| PV5 | Editar | Se guarda; el diálogo se cierra con aviso | ✔ |
| PV6 | Desactivar con equipo o insumos ligados | Se desactiva; los ligados lo conservan y ya no se elige en altas nuevas | ✔ |
| PV7 | Proveedor en alta de equipo e insumo | Opcional; solo lista los que surten ese tipo (o ambos) | ✔ |
| PV8 | Doctor entra a proveedores | 403 / sin opción en el menú | ✔ API |
| MV1 | Alta de insumo con stock inicial | Movimiento "Entrada · carga inicial" con saldo | ✔ |
| MV2 | Editar insumo | El stock es de solo lectura; se cambia con entrada o ajuste | ✔ |
| MV3 | Registrar entrada (cantidad ≥ 1, nota opcional) | Stock sube; movimiento con fecha y usuario | ✔ |
| MV4 | Ajuste con motivo | Suma o resta; motivo obligatorio | ✔ |
| MV5 | Ajuste que deja el stock negativo o debajo de lo apartado | 409 con lo que hay y lo apartado | ✔ |
| MV6 | Iniciar entrega | Movimiento "Salida a hospital" por insumo con la cirugía | ✔ |
| MV7 | Confirmar devolución con retornadas | Movimiento "Retorno" (si retornó ≥ 1) | ✔ |
| MV8 | Ficha de insumo | Datos, stock contra mínimo con barra, movimientos con saldo, paginados | ✔ |
| MV9 | Mosaicos del inventario | Activos y piezas, bajo mínimo, sin stock, retornados del mes | ✔ |
| MV10 | Filtros por estado y tipo de material | Filtra; chips de filtro activos | ✔ API |
| MV11 | Últimos movimientos | Los más recientes de todos los insumos, con cirugía y usuario | ✔ |
| MV12 | Stock = suma de movimientos | Coincide para cada insumo tras un flujo completo | ✔ |
| GA1 | Registrar gasto desde la ficha de la cirugía | Concepto, categoría, monto > 0, fecha, cobrable | ✔ |
| GA2 | Monto 0, negativo o con más de 2 decimales | Error en Monto | ✔ |
| GA3 | Gasto cobrable | Se suma a la cotización inicial y a la final como renglón | ✔ |
| GA4 | Gasto interno | No cambia la cotización; resta en la ganancia | ✔ |
| GA5 | Resumen económico | Cotización, gastos ligados y ganancia (estimada antes de la devolución, neta después) | ✔ |
| GA6 | Editar o borrar gasto | Recalcula cotización y ganancia | ✔ API |
| GA7 | Gasto en cirugía En hospital, Devuelta, Cerrada o Cancelada | 409; sin botones | ✔ |
| GA8 | Pantalla Gastos | Total del periodo, por cirugía, listado con búsqueda y filtros (periodo, categoría, cobrable) | ✔ |
| GA9 | Registrar gasto desde la pantalla Gastos | Elegir cirugía (solo Programadas o En entrega) | ✔ |
| GA10 | Doctor | Ve el cobrable como renglón de su cotización; no ve gastos internos ni ganancia | ✔ API |
| GA11 | Admin y Sysadmin | Acceso completo; Doctor 403 en `/gastos` | ✔ API |
| GA12 | Móvil | Gastos y resumen en una columna, diálogo a pantalla completa | ✔ |
| CT1 | Catálogos Tipos de material y Categorías de gasto | Alta, edición, búsqueda; nombre repetido entre activos → error | ✔ |
| CT2 | Desactivar tipo o categoría con ligados | Se desactiva; los ligados lo conservan; ya no se elige en registros nuevos | ✔ API |

## 8.1–8.4 Lector de códigos y QR

La cámara del celular requiere HTTPS (o `localhost`): en pruebas desde otro dispositivo se usa producción local (`https://…:8443`) o un túnel; en la PC, `localhost`. El lector USB funciona como teclado (escribe el código y Enter).

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| ES1 | Escanear el QR o la clave de una unidad de la revisión | Se marca revisada "por escaneo" con la hora | ✔ |
| ES2 | Escanear la serie de una unidad de la revisión | Igual que ES1 | ✔ API |
| ES3 | Escanear el código de barras o la clave de un insumo de la revisión | Se marca revisado por escaneo | ✔ |
| ES4 | Código que no pertenece a la revisión | Aviso "no pertenece a esta entrega/devolución"; nada cambia | ✔ |
| ES5 | Código ya revisado | Aviso "ya estaba revisado"; nada cambia | ✔ |
| ES6 | Revisión ya confirmada | 409; el lector no se ofrece | ✔ API |
| ES7 | Lector USB en web | Escribe y Enter marcan; el campo queda listo para el siguiente | ✔ |
| ES8 | Cámara en móvil | Pantalla completa, aviso del resultado en hoja inferior, "Seguir escaneando" | Pendiente (celular) |
| ES9 | Sin permiso de cámara o sin cámara | Aviso amigable y opción de escribir el código | ✔ |
| ES10 | Personal | Solo check manual (no tiene código) | ✔ API |
| EB1 | Registrar entrada con código de barras conocido | Muestra el insumo y su stock; piezas +/−; registra la entrada (método escaneo) | ✔ |
| EB2 | Código de barras desconocido | Aviso; opción de escribirlo o elegir el insumo | ✔ API |
| EB3 | Leer la serie de una unidad nueva en el formulario de equipo | Llena el campo serie | ✔ celular 2026-12-01 (POCO X8 Pro, Chrome, `localhost:8081`): leyó `7502223705760` en "Número de serie" |
| EB4 | Serie leída repetida | Error en el campo (como al teclearla) | Pendiente |
| EB5 | Movimientos | La entrada guardada muestra si fue por escaneo | ✔ |
| QR1 | Imprimir QR de una unidad | Etiqueta con QR, clave, nombre del modelo y serie | ✔ API |
| QR2 | Imprimir QR de todas las unidades | Hoja con una etiqueta por unidad activa | ✔ |
| QR3 | El QR impreso, escaneado en la revisión | Marca la unidad (ES1) | Pendiente (celular) |
| QR4 | Modo oscuro | La hoja de impresión sale en blanco y negro | Pendiente |

Recorrido 2026-11-28 (Fases 7 y 8) con `qa-admin`, web y móvil: entrada por código (clave del insumo con Enter) que queda "por escaneo", ajuste que rechaza dejar el stock negativo y ajuste con motivo, ficha con saldo, proveedor con validaciones y "surte" de ambos, tipo de material y proveedor en la edición del insumo (el stock no cambia), proveedor desactivado que el insumo conserva y se puede seguir guardando, tipo de material repetido sin importar mayúsculas; cirugía CIR-001-26 con gasto cobrable ($800, renglón "Gasto cobrable" en la cotización) e interno desde la pantalla Gastos (resumen del periodo y cirugías con más gasto), entrega revisada con el campo del lector (correcto, repetido, ajeno), salida de stock con folio, gastos congelados tras confirmar la entrega (409 y sin botones), devolución con 2 retornadas: cotización final $5,300 y ganancia neta $2,000; inventario con retornadas 2 de 6 y stock = suma de movimientos; QR de todas las unidades (una etiqueta por unidad). Corregido al probar: Enter en el campo del lector USB no registraba (ahora `@keydown.enter`); textos que tuteaban (reglas de formato, "Revise los campos marcados", estados vacíos). Pendiente: cámara real en un celular por HTTPS (ES8, EB3, QR3), impresión en modo oscuro (QR4), serie repetida leída (EB4) y revisión móvil de Gastos (GA12).

## 9.1–9.6 Detalles y pulido

| # | Caso | Esperado | Resultado |
|---|---|---|---|
| PK1 | Plantilla en el procedimiento | Agregar equipo (modelo) e insumos con cantidad ≥ 1; quitar; guardar sin plantilla | ✔ |
| PK2 | Elemento repetido en la plantilla | Error en su renglón | ✔ API |
| PK3 | Alta de kit | Clave `KIT-001` generada, nombre, elementos; nombre repetido → error | ✔ |
| PK4 | Programar con un procedimiento con plantilla | Equipo e insumos precargados, ajustables; respeta disponibilidad y stock | ✔ |
| PK5 | "Agregar kit" al programar | Suma sus elementos (si ya estaba, suma cantidades) | ✔ |
| PK6 | Elemento de plantilla dado de baja | No se precarga; aviso discreto | ✔ API |
| PK7 | Cambiar de procedimiento con material ya capturado | Pregunta antes de reemplazar | ✔ |
| PK8 | Kits y plantillas en móvil | Una columna; renglones en lista | ✔ |
| HC1 | Alta de cirugía | Historial: "Programada" con usuario y hora | ✔ |
| HC2 | Reprogramar | Historial con antes → después (fecha, horario, hospital, material) | ✔ |
| HC3 | Cambios de estado y cancelación | Cada uno con usuario y hora | ✔ API |
| HC4 | Gasto registrado, editado o borrado | Queda en el historial | ✔ API |
| HC5 | Imprimir cotización | Hoja con logo, folio, hospital, doctor, fecha, renglones y total; inicial o final; blanco y negro | ✔ |
| HC6 | Doctor imprime su cotización | Igual, sin costos internos | ✔ API |
| FH1 | Ficha desde Hospitales | Mosaicos, datos, contactos y cirugías del hospital | ✔ |
| FH2 | Ubicación | Latitud/longitud validadas; "Abrir mapa" abre el mapa | ✔ API |
| FH3 | Subir foto | JPEG/PNG/WebP hasta el tope; se ve en la ficha | ✔ API |
| FH4 | Foto con otro formato o muy grande | Error amigable | ✔ API |
| FH5 | Equipo ahí ahora | Unidades En hospital en ese hospital | ✔ API |
| FH6 | "Programar cirugía aquí" | Abre Programar con el hospital elegido | ✔ |
| FH7 | Móvil | Foto arriba, mosaicos en 3 columnas, botón fijo abajo | ✔ |
| LT1 | Línea de tiempo del equipo | Una fila por unidad, días del periodo, barras de renta con folio | ✔ |
| LT2 | Mantenimiento o fuera de servicio | Se distingue en la línea | ✔ API |
| LT3 | Navegar periodo | Semana / mes anterior y siguiente | ✔ |
| LT4 | Clic en una barra | Abre la ficha de la cirugía | Pendiente |
| RP1 | Reportes: elegir periodo | Mes en curso por defecto | ✔ |
| RP2 | Uso por equipo | Usos y horas rentadas por modelo y unidad | ✔ |
| RP3 | Cirugías por hospital y por doctor | Conteo por estado (sin canceladas en el total) | ✔ |
| RP4 | Cotización, gastos y ganancia | Totales del periodo (final si existe, si no inicial) | ✔ |
| RP5 | Doctor | 403 / sin opción en el menú | ✔ API |
| RP6 | Móvil | Tablas con scroll o en lista | ✔ |
| BA1 | Buscar `cirugia` en procedimientos | Encuentra "Cirugía General" | ✔ |
| BA2 | Buscar `pena` en doctores | Encuentra "Peña" | ✔ API |
| BA3 | Buscar en insumos, hospitales, técnicos, proveedores y cirugías | Sin importar acentos ni mayúsculas | ✔ |
| BA4 | Nombres repetidos | "Cirugia general" choca con "Cirugía General" | ✔ API |
| EV1 | 404 y 403 dentro del panel | Centrados en el contenido, con acciones | ✔ |
| EV2 | Error del servidor (500) o mantenimiento (503) | Página amigable con Reintentar | ✔ API |
| EV3 | Conexión perdida | Aviso arriba sin bloquear; Reintentar | ✔ |
| EV4 | Listados vacíos | `EstadoVacio` con prosa neutra | ✔ |

Recorrido 2026-11-30 (Fase 9) con `qa-admin`: plantilla de "Cirugía General" que se precarga al programar, "Agregar kit" que suma piezas (3 + 2), diálogo "¿Reemplazar el material?" al volver a un procedimiento con plantilla (sin plantilla no pregunta); cirugía programada y reprogramada con su historial (fecha, ventana y cotización antes → después) y hoja de cotización imprimible; ficha del hospital con mosaicos, datos, contactos y cirugías, y "Programar cirugía aquí" que preelige el hospital; línea de tiempo del equipo con la renta en su día; reportes de diciembre (uso 1 cirugía / 5 h, por estado, económico estimado); búsqueda sin acentos (`CIRUGIA`, `angeles`, `aguayo` en cirugías, `camara`); 404 dentro del panel y aviso "Sin conexión" que se quita al volver la red. Corregido al probar: la ventana en el historial se lee "8:00 – 12:00 → 8:00 – 13:00"; el buscador de cirugías dice qué busca; el buscador global ignora acentos. Pendiente: revisión móvil de kits, ficha de hospital, línea de tiempo y reportes; subir foto desde la pantalla.

Revisión móvil 2026-12-01 (375 px), sin desbordes horizontales: formulario de kit, ficha de hospital, línea de tiempo, reportes y Gastos (diálogo a pantalla completa). Corregido: teléfono con el azul del navegador (los enlaces de texto del contenido toman el color primario, en `styles/tipografia.scss`), título "Cirugías en este hospital" cortado (en móvil "Cirugías"), línea de tiempo con solo dos días visibles (52 px por día en móvil), importes partidos en las tarjetas de métricas (en móvil bajan a `text-headline-small` sin cortar) y el mes repetido en el total de Gastos.

## Ajustes visuales del login (2026-12-01)
| # | Prueba | Esperado | Estado |
|---|---|---|---|
| LG1 | Login en móvil (375 px) | Card centrada: mismo espacio arriba y abajo | ✔ 86 / 86 px |
| LG2 | Subtítulo | "Ingrese sus datos para continuar." (sin "Nos alegra verle") | ✔ |
| LG3 | Web 1440 px: ancho de la card | Más ancha que antes (886 → 1171 px) | ✔ |
| LG4 | Web: animación del panel azul | Más grande (alto 55vh, ancho de toda la columna) | ✔ |
| LG5 | Cambio de contraseña (mismo layout) | Mismo centrado y ancho | Pendiente |

## Rediseño de shell y componentes compartidos (2026-12-01)
| # | Prueba | Esperado | Estado |
|---|---|---|---|
| SH1 | Sidebar en lg o más | Fijo; el botón del header lo colapsa a iconos centrados con tooltip; las secciones con hijos llevan a su página base | Pendiente |
| SH2 | Sidebar en tablet y móvil | Oculto; el botón lo muestra flotante | Pendiente |
| SH3 | Header | Avatar de 40 px con iniciales más grandes; menú y buscador neutros | Pendiente |
| SH4 | Menú de cuenta | Avatar a la izquierda; nombre y rol a la derecha | Pendiente |
| SH5 | Buscador (Ctrl K) | Atajos suaves sin sombra; opciones de lista a 14 px; vacío "Sin resultados" | Pendiente |
| DG1 | Diálogo de proveedor en web | Cerrar a la derecha; etiqueta del primer campo sin recortar; botones normales a la derecha | Pendiente |
| DG2 | Diálogo de proveedor en móvil | Pantalla completa sin esquinas redondeadas; chevron de regreso; botones normales | Pendiente |
| DG3 | Formulario de proveedor | Secciones Proveedor y Contacto; Surte como selector múltiple | Pendiente |
| TB1 | Tabla de proveedores | Acciones con icono pequeño y tooltip; orden con chevrons; encabezados semibold | Pendiente |
| TB2 | Pie de tabla | Filas por página a la izquierda; rango y paginación a la derecha | Pendiente |
| EV5 | Listados sin datos o sin resultados | "Sin {plural}" / "Sin resultados" con su acción | Pendiente |
| TS1 | Toast de éxito y de error | Fondo sólido por tipo, sombra suave | Pendiente |

## Tablas y diálogos, segunda ronda (2026-12-01)
| # | Prueba | Esperado | Estado |
|---|---|---|---|
| TB3 | Tabla en móvil | Diseño propio de `v-data-table` (fila apilada con título de columna), sin lista a mano ni `·` | Pendiente |
| TB4 | Encabezados ordenables | Espacio pequeño entre título y chevron; filas sin negritas | Pendiente |
| TB5 | Lista de "Filas por página" | Esquinas redondeadas (también selects y autocompletes) | Pendiente |
| DG4 | Encabezado de diálogo | Botón de cerrar o regresar compacto, sin círculo gris de foco, espacio parejo a los lados | Pendiente |
| TT1 | Tooltips | De color (error en bajas); botones de icono neutros | Pendiente |

## Desactivados visibles y reactivación (2026-12-01)
| # | Prueba | Esperado | Estado |
|---|---|---|---|
| IN1 | Desactivar un proveedor | Sigue en el listado con chip "Inactivo" y su fila tenue | Pendiente (backend en curso) |
| IN2 | Filtro de estado | Todos (por omisión), Activos, Inactivos; la paginación respeta el filtro | Pendiente |
| IN3 | Acciones de un inactivo | Solo "Reactivar" (sin Editar ni Eliminar) | Pendiente |
| IN4 | Reactivar | Toast "Proveedor reactivado"; vuelve a Activo y se puede elegir en altas | Pendiente |
| IN5 | Reactivar con nombre repetido entre activos | Error amigable (409), el registro sigue inactivo | Pendiente |
| IN6 | Móvil | El chip Estado y la acción aparecen en la fila apilada de la tabla | Pendiente |
| IN7 | Todos los catálogos | Mismo comportamiento en equipos, insumos, hospitales, doctores, técnicos, procedimientos, kits, usuarios y catálogos simples | Pendiente |

## Acceso amable: enlace de activación, requisitos en vivo y login (2026-12-16)
| # | Prueba | Esperado | Estado |
|---|---|---|---|
| AC1 | Alta de usuario (Sysadmin) | Diálogo "Usuario creado" con el enlace de acceso, botón Copiar (y Compartir en celular) y su vencimiento; ya no hay contraseña temporal | ✔ (Compartir solo donde el navegador lo ofrece) |
| AC2 | Restablecer contraseña | Diálogo de confirmación; luego el enlace nuevo. La contraseña anterior y el enlace anterior dejan de servir; sus sesiones se cierran | ✔ |
| AC3 | Abrir el enlace (sin sesión) | Pantalla "Active su cuenta" (primer acceso) o "Nueva contraseña", con su usuario a la vista y un solo campo de contraseña | ✔ |
| AC4 | Requisitos en vivo | Lista bajo el campo: "Mínimo 12 caracteres" y "Sin su usuario ni correo" pasan a verde al cumplirse | ✔ |
| AC5 | Guardar en el enlace | Entra directo a la app (sin volver a escribir usuario ni contraseña); la barra de direcciones ya no muestra el token | ✔ |
| AC6 | Reusar el mismo enlace | "Enlace no válido" con botón a Iniciar sesión | ✔ |
| AC7 | Enlace vencido, alterado o de un usuario dado de baja | El mismo "Enlace no válido" (sin decir cuál de los casos) | ✔ |
| AC8 | Cambiar contraseña (perfil y primer acceso del admin inicial) | Sin campo "Confirmar"; requisitos en vivo, incluido "Distinta de la actual" | ✔ |
| AC9 | Login con Bloq Mayús activado | Aviso "Bloq Mayús activado" bajo el campo de contraseña | ✔ |
| AC10 | Login tras 5 intentos fallidos | "Demasiados intentos. Reintente en N minutos." con los minutos reales | ✔ |
| AC11 | Recordar usuario | Tras entrar y salir, el login trae el último usuario escrito y el foco en la contraseña | ✔ |
| AC12 | Móvil 375 px | Login, activación y diálogo del enlace sin desbordes | ✔ |

## Ajustes de interfaz: sidebar, fechas, encabezados, botones, renglones y fotos (2026-12-16)

| # | Prueba | Esperado | Estado |
|---|---|---|---|
| UI1 | Sidebar en pantalla grande (≥ 1280 px) | Visible al entrar; el botón de menú lo colapsa a iconos (con tooltip) y lo vuelve a abrir | ✔ |
| UI2 | Sidebar en tablet y móvil | Oculto; el botón de menú lo abre flotante y se cierra al tocar fuera | ✔ |
| UI3 | Programar cirugía › Fecha y horario | Fecha con el calendario de Vuetify y horas con el reloj de Vuetify (AM / PM); ningún selector nativo; en md y lg los campos no se aplastan (etiquetas completas) | ✔ |
| UI4 | Demás fechas y horas (unidades de equipo, gastos, filtros de cirugías, gastos y reportes, entregas, disponibilidad) | Mismo calendario y reloj de Vuetify; sin selectores nativos | ✔ |
| UI5 | Listas de selects y autocompletes | Las opciones tienen espacio a los lados (no tocan el borde del menú) | ✔ |
| UI6 | Encabezados con dos acciones (Inventario de insumos y demás) | Ambos botones visibles, separados; bajan de línea antes de esconderse | ✔ |
| UI7 | Acciones secundarias (Registrar entrada, Cancelar, Agregar…) | Botón con contorno (outlined); el primario sigue sólido; solo esos dos llevan el color del tema (botones de texto y los del calendario, reloj y paginación quedan neutros) | ✔ |
| UI8 | Renglones de lista (equipo e insumos al programar, plantilla y kits, contactos del hospital, unidades del equipo) | Cada renglón en su propio bloque con título ("Equipo 1"…) y su botón de quitar; se distingue qué campos son de cuál | ✔ |
| UI9 | Botones de icono (quitar renglón y los de tablas) | Redondos, nunca aplastados; mismo tamaño que los de las tablas | ✔ |
| UI10 | Foto del hospital (alta y edición) | Zona de arrastrar y soltar (o tocar para elegir), vista previa, tipo y tamaño validados con mensaje claro, quitar foto | ✔ |
| UI11 | Visor de fotos (ficha del hospital) | Al tocar la foto se abre a pantalla completa con botón de girar; con varias fotos: flechas en web, deslizar en móvil y tira de miniaturas abajo | ✔ con una foto (girar, cabe completa también de lado). Varias fotos: el componente las soporta, ninguna pantalla las usa todavía |
| UI12 | Móvil 375 px y modo oscuro | Todo lo anterior sin desbordes y legible | ✔ |

## Correcciones de las pruebas funcionales (2026-12-27, docs/16 A1 y A2)

| # | Caso | Esperado | Estado |
|---|---|---|---|
| PF1 | Guardar un formulario cuando la renovación de sesión responde 429 (simulado) | Sigue en el formulario con la alerta "Demasiadas peticiones. Espere un momento.", sin ir al login y con lo capturado intacto; al volver a guardar se renueva y guarda | ✔ |
| PF2 | Renovación rechazada (401) | Cierra la sesión y va al login con `?volver=` | ✔ |
| PF3 | 30+ escrituras por minuto desde la misma IP | Las escrituras dan 429, pero `POST /auth/refresh` sigue renovando | ✔ |
| PF4 | Editar y guardar un doctor cuyo hospital está dado de baja | El vínculo se conserva; al reactivar el hospital el doctor lo vuelve a tener | ✔ |
| PF5 | Quitar un hospital activo del doctor | Se quita normalmente | ✔ |

Recorrido 2026-12-27 en el entorno funcional (`i.localhost:18081`): PF1 y PF2 simulando la respuesta del refresh en el navegador; PF3 con 35 POST inválidos seguidos; PF4 y PF5 con DOC-0022 y HGO-018.
