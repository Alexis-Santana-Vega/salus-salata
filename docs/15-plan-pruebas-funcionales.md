# 15 · Plan de pruebas funcionales y de integración en vista

Objetivo: encontrar defectos en formularios, flujos, navegación, permisos y datos, recorriendo la app **solo desde el navegador** (nunca SQL ni API directa para crear o cambiar datos), desde la primera entrada del admin hasta cerrar cirugías completas. Complementa la matriz de `docs/11` (casos ya probados) con volumen (al menos 20 altas por catálogo), ediciones, bajas y flujos cruzados.

## Entorno

- **Entorno aislado `salus-funcional`**: base nueva, sin datos ni usuarios de prueba, para no tocar `pruebas` ni `produccion`. Mismo `docker-compose.yml` con su propio archivo de variables (fuera del repositorio), sus puertos (BD 13050, API 18080, front **18081**) y su red.
  ```bash
  export COMPOSE_PROJECT_NAME=salus-funcional COMPOSE_FILE=docker-compose.yml COMPOSE_ENV_FILES="$PWD/pruebas-funcionales/.env.funcional"
  docker compose up -d --build   # al terminar: docker compose stop (nunca down -v: los datos se conservan)
  ```
- **Un host por agente** para que cada uno tenga su propia sesión (las cookies van por host, no por puerto): `http://<letra>.localhost:18081` (el navegador resuelve `*.localhost` a la máquina local). Cada agente abre **su propia pestaña** y siempre pasa su `tabId`.
- Las contraseñas de prueba viven en `pruebas-funcionales/credenciales.md` (ignorada por git, junto con los `datos-*.md` y `hallazgos-*.md` de cada agente); nunca en el repositorio ni en los reportes.
- Fotos de prueba en la misma carpeta (`fotos/`): dos PNG, un WebP, un `.txt` y un PNG de 9 MB (pasa el límite de 2 MB).

## Reglas para los agentes

1. Solo navegador (herramientas del navegador integrado). Prohibido SQL, `curl`, scripts, editar código o tocar otros entornos.
2. Datos realistas en español (hospitales, doctores, insumos médicos); cada agente anota lo que creó en `datos-<agente>.md`.
3. Por cada pantalla: probar primero los errores (vacío, formatos inválidos, límites, duplicados) y después el alta válida; revisar el toast, la vuelta al listado y que el dato aparezca bien en listado y ficha.
4. Cada defecto se anota en `hallazgos-<agente>.md` con este formato:
   `| ID | Severidad (Alta/Media/Baja) | Pantalla | Pasos | Esperado | Obtenido |`
   Alta: bloquea un flujo, pierde o corrompe datos, o deja ver/hacer algo sin permiso. Media: el flujo sigue con rodeo, mensaje técnico o confuso, dato mal mostrado. Baja: visual o de texto.
5. Si algo bloquea, anotarlo y seguir con lo demás. No repetir 20 veces lo mismo: con las 20 altas se busca volumen y variedad (campos opcionales vacíos y llenos, nombres con acentos, ñ, mayúsculas, espacios de más).
6. Revisar la consola del navegador en cada pantalla: un error rojo es hallazgo.

## Oleadas

Las oleadas van en orden porque cada una usa los datos de la anterior. Dentro de una oleada los agentes corren en paralelo, cada uno con su host.

### Oleada 1 · Cuentas (agente A, `a.localhost`)
- **A1 Primera entrada**: entrar con el admin inicial; la app obliga a cambiar la contraseña. Probar la nueva contraseña vacía, corta, sin cumplir los requisitos en vivo, igual a la anterior y con confirmación distinta; luego una válida.
- **A2 Sesión**: salir, entrar con la contraseña vieja (falla con mensaje amable) y con la nueva; recargar en varias pantallas (la sesión se mantiene); usuario inexistente.
- **A3 Usuarios (20 altas)**: Admins y algún Sysadmin; errores (usuario repetido, con mayúsculas o espacios, correo inválido o repetido, rol vacío). Cada alta da un **enlace de activación**: abrirlo en otro host (`a2.localhost`), probar el enlace ya usado y uno alterado, y activar con contraseña.
- **A4 Ediciones y bajas**: editar nombre, correo y rol de varios; generar un nuevo enlace; dar de baja (deja de entrar) y reactivar; intentar darse de baja a sí mismo y quitarse el rol de Sysadmin (no se permite).
- **A5 Cuentas para las demás oleadas**: `agente-j` Sysadmin y `agente-b` … `agente-k` (salvo j) Admin, todos activados y anotados en `credenciales.md`.

### Oleada 2 · Catálogos base (en paralelo)
- **B · `b.localhost`**: Procedimientos (20, con y sin duración; duración 0, 25 o con decimales es error), Técnicos (20, con los 5 puestos, con y sin teléfono y correo), Tipos de material (20) y Categorías de gasto (20). Ediciones, búsqueda sin acentos, orden por columna, paginación y cambio de filas por página, baja y reactivación, duplicados entre activos.
- **C · `c.localhost`**: Hospitales (20; con contactos agregados y quitados con `RenglonLista`, dirección con C.P. y colonias, foto: arrastrar o elegir, archivo que no es imagen, foto de 9 MB, quitar foto, ver la foto a pantalla completa y girarla) y Doctores (20; con 1 y 2 hospitales, dirección completa, teléfonos y correos inválidos, correo repetido). Editar, quitar un hospital a un doctor, bajas y reactivaciones.
- **D · `d.localhost`**: Proveedores (20; surte equipo, insumos o ambos; formatos inválidos; desactivar uno) e Insumos (20; con stock inicial, mínimo, precio, tipo de material, proveedor, código de barras). Registrar entradas y ajustes (sumar y restar, motivo obligatorio, dejar en negativo no se permite), ficha con movimientos, mosaicos y filtros del inventario.

### Oleada 3 · Equipo y mantenimiento (en paralelo)
- **E · `e.localhost`**: Equipos (20 modelos con costo por hora, ciclo, purga y proveedor; unidades: agregar varias, clave y serie, quitar una antes de guardar, serie repetida). Ficha del equipo: resumen, unidad elegida, QR imprimible, notas. Mantenimiento: preventivo, correctivo, enviar a mantenimiento con regreso estimado, fuera de servicio y regreso, purga. Editar modelo y tarifa; baja y reactivación.
- **F · `f.localhost`**: Ediciones y bajas cruzadas sobre los catálogos de la oleada 2, **solo sobre registros que F cree para eso** (nombre con "Prueba baja"): dar de baja un proveedor o tipo de material ligado a insumos o equipo (se conserva en lo ligado y ya no se ofrece en altas nuevas), baja de doctor y de hospital, reactivar y comprobar que vuelve a ofrecerse. Botón atrás del navegador después de guardar, doble clic en Guardar (no duplica), salir del formulario con cambios.

### Oleada 4 · Kits y programación (en paralelo)
- **G · `g.localhost`**: Kits o plantillas (20: con equipo e insumos, por procedimiento; quitar renglones; cantidades 0 o vacías). Programar 10 cirugías **la próxima semana** usando kits (reemplazar lo cargado, agregar kit encima), con varios equipos e insumos, técnicos y ayudantes; validar la cotización en vivo (equipo = horas × costo, insumos = piezas × precio).
- **H · `h.localhost`**: Programar 10 cirugías **en dos semanas**: errores (vacío, horas fuera de orden, insumo repetido o en 0, más piezas que el stock), choques de equipo y de técnico con ventanas traslapadas, ventanas que solo se tocan, folio consecutivo. Reprogramar (misma ventana, otra hora, ventana ocupada), cancelar y volver a usar la unidad liberada. Listado de cirugías (filtros, búsqueda por folio, "Cargar más"), Agenda (semana y mes) y Disponibilidad ("¿Qué está libre?").

### Oleada 5 · Ciclo de vida completo y portal (en paralelo)
- **I · `i.localhost`**: Al menos 5 cirugías de punta a punta, programadas con entrega **hoy o mañana**: Programada → Iniciar entrega (stock baja, unidad En tránsito) → marcar elementos, recargar a media revisión → confirmar sin quién recibe (error) → En hospital → Iniciar devolución → retornadas con tope → Devuelta (stock sube, cotización final solo cobra lo consumido) → gastos cobrables e internos (solo en Programada o En entrega) → Cerrar (usos de la unidad +1, semáforo). Revisar después Dashboard, Reportes, Gastos, la ficha del insumo (stock = suma de movimientos), la del equipo (historial de uso) y la del hospital. Intentar saltos no permitidos (cancelar o reprogramar una En entrega).
- **J · `j.localhost`** (Sysadmin): crear usuarios Doctor para 3 doctores del catálogo (doctor obligatorio, doctor que ya tiene usuario), activar en `j2.localhost`, y con el Doctor: su agenda, su cirugía (sin costos internos ni claves de unidad), seguimiento antes y después de entrega y devolución (programar y llevar una cirugía propia de ese doctor), perfil y cambio de contraseña, y permisos (catálogos, cirugías, dashboard y URLs de cirugías ajenas: sin permiso o 404). Dar de baja al doctor del catálogo: su usuario ya no entra.

### Oleada 6 · Navegación, móvil y robustez (agente K, `k.localhost`)
- Recorrer todas las opciones del menú en web (1440 px), móvil (375 px) y tablet (768 px), en claro y oscuro: sin scroll horizontal, sidebar abre y colapsa, diálogos a pantalla completa en móvil, tablas en modo lista.
- Atrás y adelante del navegador, recargar en cada pantalla, URLs inexistentes y con id mal formado (404 en el layout), pantallas sin permiso (Admin en Usuarios), enlaces del buscador global y del menú de la cuenta.
- Al final y solo él: bloqueo por intentos fallidos con un usuario de prueba propio (el bloqueo por IP afecta a todos los agentes, por eso va al último).

## Cierre

1. Cada agente entrega `hallazgos-<agente>.md` y `datos-<agente>.md`.
2. Se consolidan en un solo reporte, sin duplicados y ordenado por severidad, con la pantalla y los pasos para reproducir.
3. Las correcciones se hacen después, en `pruebas`, y cada una se vuelve a probar.
4. **Los datos del entorno funcional se conservan** para seguir probando: al terminar solo se detiene (`docker compose stop` o `down` **sin** `-v`); nunca `down -v` ni borrar su volumen. Los `datos-*.md` y `credenciales.md` también se guardan.
