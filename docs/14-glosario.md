# 14 · Glosario y prosa de la interfaz

Reglas de redacción de botones, búsquedas, estados vacíos y encabezados. Es la referencia: lo que no esté aquí se decide con el usuario y se agrega.

## Botones
| Tipo | Regla | Ejemplos |
|---|---|---|
| Acción principal de página o alta | `Nuevo {singular}` | Nuevo proveedor, Nuevo equipo |
| Edición | `Editar {singular}` | Editar proveedor |
| Baja | `Eliminar {singular}` (o `Desactivar` si la baja es lógica) | Eliminar kit, Desactivar proveedor |
| Abrir ficha | `Ver {singular}` | Ver cirugía |
| Fila de tabla | Solo icono con tooltip (`BtnAccion`): Editar, Eliminar/Desactivar, Ver | |
| Pie de diálogo/formulario | `Cancelar` + acción principal (Guardar, Registrar…) | |

- Botones de pie: tamaño normal, a la derecha; nunca `block` ni a lo ancho.
- Estado de carga: "Cargando" (ya definido).

## Búsquedas
- Placeholder: `Buscar {singular}` (Buscar proveedor, Buscar cirugía, equipo, insumo o página).
- El buscador global (Ctrl K) consulta al servidor cirugías, equipos e insumos (≥ 2 letras, con 300 ms de espera) y filtra en el navegador las páginas del menú.

## Estados vacíos
- Sin datos: título `Sin {plural}` y, si procede, la acción `Nuevo {singular}`. Sin subtítulo explicativo.
- Sin resultados de búsqueda o filtros: título `Sin resultados` y la acción `Limpiar búsqueda` o `Limpiar filtros`.
- Error al cargar: `No se pudo cargar la información` con `Reintentar`.
- Todos salen de `EstadoVacio` (listados: `ListadoCrud` con la prop `vacio="plural"`).

## Encabezado de página (`PageHeader`)
- **Título**, **subtítulo** y **acciones** (botón).
- Páginas principales (menú): subtítulo obligatorio, corto y conciso ("Gestión de proveedores de equipo médico e insumos").
- Páginas secundarias (altas, ediciones, fichas): subtítulo opcional.
- Sin punto final en subtítulos.

## Diálogos de formulario (`DialogoBase`)
- Encabezado: título (+ subtítulo opcional). Web: cerrar (X) a la derecha. Móvil: pantalla completa sin esquinas redondeadas y chevron de regreso a la izquierda.
- Pie: `Cancelar` y la acción principal; acciones de baja a la izquierda por el slot `izquierda`.
- Formularios largos se dividen en secciones con título (`text-title-medium`) y divisor.

## Proveedor (secciones)
- **Proveedor**: nombre, qué surte (selector múltiple: Equipo médico, Insumos).
- **Contacto**: nombre del contacto, teléfono y correo (de la persona de contacto).

## Punto medio (·)
- **Regla universal**: no usar `·` para separar varios datos en una línea (subtítulos, celdas, tarjetas). Cada dato va en su columna, chip o línea.
- Las tablas usan el diseño propio de `v-data-table` en web y móvil (en móvil, fila apilada con el título de cada columna); no se arman listas a mano.
- Pendiente: barrer los usos existentes fuera de los listados (fichas, cabeceras, tarjetas); se corrigen al revisar cada pantalla.

## Registros desactivados
- La baja es lógica: el registro sigue en el listado con el chip `Inactivo` (y `Activo` los demás), fila tenue y filtro **Estado** (Todos, Activos, Inactivos; por omisión Todos).
- Un registro inactivo solo ofrece `Reactivar` (sin confirmación, con toast "X reactivado"). Editar y Eliminar solo aplican a los activos.
- Los desactivados no se pueden elegir en altas nuevas (selects de otros formularios).
