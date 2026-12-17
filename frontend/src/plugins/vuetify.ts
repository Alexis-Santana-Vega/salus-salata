/**
 * Configuración global de Vuetify: ÚNICO lugar para colores, tema, estilos
 * por defecto de componentes (defaults) y componentes virtuales (aliases).
 *
 * Regla del proyecto: nada de colores ni estilos sueltos en los archivos .vue.
 * Si un componente se ve distinto en toda la app, se cambia aquí.
 */
import { createVuetify } from 'vuetify'
import { VAlert, VAvatar, VBtn, VCard, VSheet, VTextField } from 'vuetify/components'
import { es } from 'vuetify/locale'
import { aliases, lucide } from './icons'
import 'vuetify/styles'

// Paleta SALUS (docs/05-guia-diseno.md). Los nombres de color se usan con
// la prop `color` o las clases text-* / bg-* de Vuetify.
const claro = {
  'background': '#FFFFFF', // sin color de fondo en modo claro
  'surface': '#FFFFFF',
  'surface-bright': '#F7F8FA',
  'surface-light': '#F3F4F6',
  'surface-variant': '#4A5160',
  'on-surface-variant': '#F3F4F6',
  'on-background': '#1A1D23',
  'on-surface': '#1A1D23',
  'primary': '#017A96', // primary-strong: botones y enlaces (contraste AA)
  'primary-darken-1': '#015F75',
  'brand': '#0195B7', // primary de marca: gráficas, rellenos
  'secondary': '#4FB5AB',
  'secondary-darken-1': '#1F6F67',
  'info': '#015F75',
  'success': '#1F6F67',
  'warning': '#9A5A00',
  'error': '#B42323',
  'transito': '#4A2885',
  'text-secondary': '#4A5160',
  'text-muted': '#6B7280',
  'muted': '#6B7280', // alias para color="text-muted": Vuetify quita el prefijo text- de la prop color
}

const oscuro = {
  'background': '#0F1417',
  'surface': '#171D21',
  'surface-bright': '#1E262B',
  'surface-light': '#1E262B',
  'surface-variant': '#B3BEC5',
  'on-surface-variant': '#1E262B',
  'on-background': '#E8EDF0',
  'on-surface': '#E8EDF0',
  'primary': '#4CC3DD',
  'on-primary': '#06232B',
  'primary-darken-1': '#7FD6EA',
  'brand': '#0195B7',
  'secondary': '#6CCBC1',
  'on-secondary': '#06232B',
  'secondary-darken-1': '#8EDDD4',
  'info': '#7FD6EA',
  'success': '#8EDDD4',
  'warning': '#F2C27A',
  'error': '#F4A3A3',
  'transito': '#C9B2F2',
  'text-secondary': '#B3BEC5',
  'text-muted': '#8A979F',
  'muted': '#8A979F',
}

export default createVuetify({
  locale: { locale: 'es', messages: { es } },

  icons: { defaultSet: 'lucide', aliases, sets: { lucide } },

  theme: {
    defaultTheme: 'salus',
    themes: {
      salus: {
        dark: false,
        colors: claro,
        variables: { 'border-color': '#1A1D23', 'border-opacity': 0.1 },
      },
      salusOscuro: {
        dark: true,
        colors: oscuro,
        variables: { 'border-color': '#E8EDF0', 'border-opacity': 0.12 },
      },
    },
  },

  // Componentes virtuales: variantes que se repiten en toda la app.
  aliases: {
    BtnPrimario: VBtn, // acción principal: sólido sin sombra
    BtnSecundario: VBtn, // acción secundaria (Cancelar, Registrar entrada, Agregar…): con contorno
    BtnIcono: VBtn, // solo icono, sin borde ni fondo
    BtnEnlace: VBtn, // enlace dentro de una tabla, tarjeta o calendario (folio, clave, día): solo texto
    CampoBusqueda: VTextField, // buscador junto a tablas y en el header
    AlertaFormulario: VAlert, // alerta arriba de los campos de un formulario
    AlertaConexion: VAlert, // conexión perdida: franja arriba del contenido (AvisoConexion)
    AvatarUsuario: VAvatar, // iniciales del usuario: circular, tono primario
    BtnPeligro: VBtn, // única excepción al primario: confirmar una baja (rojo sólido)
    BtnCheck: VBtn, // check grande de la revisión (entregas y devoluciones)
    BloqueAgenda: VCard, // cirugía en la cuadrícula de la agenda (Día / Semana)
    CeldaMes: VSheet, // día en la vista Mes de la agenda
    CampoEscaneo: VTextField, // código leído con el lector USB o tecleado (Enter lo registra)
    BtnEscanear: VBtn, // abre el lector con la cámara (móvil)
    BarraRenta: VCard, // ventana de renta de una unidad en la línea de tiempo del equipo
    FranjaServicio: VCard, // mantenimiento o fuera de servicio en la línea de tiempo
  },

  // Estilo por defecto de cada componente. Aquí viven las decisiones de diseño.
  defaults: {
    // Densidad comfortable en todos los componentes que la admiten.
    global: { ripple: true, density: 'comfortable' },

    // Solo los botones sólidos y con contorno llevan el color del tema; los de texto
    // (los internos de Vuetify: calendario, reloj, paginación…) quedan neutros.
    VBtn: { variant: 'text', rounded: 'xl', size: 'x-large' },
    BtnSecundario: { variant: 'outlined', color: 'primary', rounded: 'xl', size: 'x-large' },
    BtnEnlace: { variant: 'text', rounded: 'xl', size: 'x-large' },
    BtnPrimario: { variant: 'elevated', color: 'primary', elevation: 0, rounded: 'xl', size: 'x-large' },
    // Solo icono: siempre redondo (nunca aplastado). Los de las tablas y los de quitar renglón son más chicos (BtnAccion).
    BtnIcono: { variant: 'text', icon: true, color: 'surface-variant', rounded: 'circle', size: 'large' },
    BtnEscanear: { variant: 'tonal', color: 'primary', rounded: 'xl', size: 'x-large', block: true, prependIcon: '$escanear' },
    BtnPeligro: { variant: 'elevated', color: 'error', elevation: 2, rounded: 'xl', size: 'x-large' },
    // Check de revisión: contorno sin marcar; la página pone variant 'flat' al marcarlo.
    BtnCheck: { variant: 'outlined', icon: '$revisado', color: 'secondary', size: 'large', rounded: 'xl' },
    // Avance (revisado N de M).
    VProgressLinear: { color: 'brand', height: 8, rounded: true },
    // Avance de una cirugía (seguimiento del Doctor).
    VTimeline: { density: 'compact', side: 'end', align: 'start', truncateLine: 'both', lineColor: 'surface-light' },

    // Agenda: bloque compacto por cirugía (color por estado lo pone la página),
    // celda del mes y selector Día / Semana / Mes.
    BloqueAgenda: { variant: 'tonal', rounded: 'xl', border: false, VCardText: { class: 'pa-2 text-body-small' } },
    CeldaMes: { minHeight: 112, class: 'd-flex flex-column ga-1 pa-2 border-e border-b' },
    // Línea de tiempo del equipo: barra por cirugía (color por estado lo pone
    // el componente) y franja de servicio detrás de las barras.
    BarraRenta: { variant: 'tonal', rounded: 'lg', border: false, VCardText: { class: 'pa-1 text-label-small text-truncate' } },
    FranjaServicio: { variant: 'tonal', rounded: 0, border: false, VCardText: { class: 'pa-1 text-label-small text-truncate' } },
    VBtnToggle: { color: 'primary', variant: 'outlined', divided: true, rounded: 'xl', mandatory: true },

    // Campos: siempre outlined con la etiqueta en el borde.
    VTextField: { variant: 'outlined', color: 'primary', rounded: 'xl', counter: true },
    // Las listas desplegables (select, autocomplete, combobox) también con esquinas redondeadas.
    // Las opciones llevan espacio a los lados (no tocan el borde del menú).
    VSelect: { variant: 'outlined', color: 'primary', rounded: 'xl', counter: false, menuProps: { contentClass: 'rounded-xl' }, listProps: { class: 'px-2' } },
    VAutocomplete: { variant: 'outlined', color: 'primary', rounded: 'xl', counter: false, menuProps: { contentClass: 'rounded-xl' }, listProps: { class: 'px-2' } },
    VCombobox: { variant: 'outlined', color: 'primary', rounded: 'xl', counter: false, menuProps: { contentClass: 'rounded-xl' }, listProps: { class: 'px-2' } },
    // Fecha y hora con el calendario y el reloj de Vuetify (CampoFecha, CampoHora): nunca los nativos.
    VDateInput: { variant: 'outlined', color: 'primary', rounded: 'xl', prependIcon: '', prependInnerIcon: '$calendar' },
    VDatePicker: { color: 'primary', rounded: 'xl' },
    VTimePicker: { color: 'primary', rounded: 'xl', elevation: 8 },
    // Cantidades con botones − / + a los lados (piezas, unidades).
    VNumberInput: { variant: 'outlined', color: 'primary', rounded: 'xl', controlVariant: 'split', inset: true },
    // Contador de caracteres en todo campo de texto: el tope lo da `maxlength` de
    // cada campo (que además impide escribir de más). Se ve al enfocar.
    VTextarea: { variant: 'outlined', color: 'primary', rounded: 'xl', counter: true },
    CampoEscaneo: { variant: 'outlined', color: 'primary', rounded: 'xl', prependInnerIcon: '$escanear', autocomplete: 'off', spellcheck: false },
    CampoBusqueda: {
      variant: 'outlined', rounded: 'xl', hideDetails: true, singleLine: true,
      prependInnerIcon: '$buscar', placeholder: 'Buscar', color: 'primary', counter: false,
    },

    // Grid: los espacios entre bloques salen de aquí (ver docs/09 › Espaciado).
    VRow: { density: 'comfortable' },

    VCard: { elevation: 0, border: true, rounded: 'xl' },
    // Alertas siempre con contorno; el icono de cada tipo sale de los alias
    // $info, $success, $warning y $error (plugins/icons.ts).
    VAlert: { variant: 'outlined', color: 'info', rounded: 'xl', border: false },
    // Margen inferior = espacio de mensajes que reservan los campos, para que
    // la alerta no quede pegada al primer campo (regla de formularios, docs/09).
    AlertaFormulario: { variant: 'outlined', color: 'error', icon: '$error', rounded: 'xl', class: 'mb-5' },
    // Conexión perdida (mock Estados): pastel de advertencia con el texto en el mismo tono.
    AlertaConexion: { variant: 'tonal', color: 'warning', icon: '$sinConexion', rounded: 'xl', border: false, density: 'compact' },
    AvatarUsuario: { color: 'primary', variant: 'tonal', rounded: 'circle', size: 40 },
    VChip: { variant: 'tonal', rounded: 'xl', size: 'small' },
    // Elección con chips (procedimiento, ayudantes): el elegido en primario.
    VChipGroup: { color: 'primary', column: true, VChip: { size: 'default', filter: true } },
    VSnackbar: { variant: 'flat', elevation: 0, rounded: 'lg', location: 'top right', timeout: 4000 },
    // Persistente: solo se sale con cerrar o Cancelar (el buscador lo desactiva).
    VDialog: { maxWidth: 560, persistent: true },

    // Catálogos: tabla, estados vacíos, migas y paginación móvil.
    // Tablas con filas y encabezado de tamaño estándar (52 y 56 px), no los compactos del density global.
    // En móvil (debajo de md) cada fila se muestra como lista: el diseño móvil propio de v-data-table.
    VDataTable: { density: 'default', hover: true, mobileBreakpoint: 'md' },
    VTable: { density: 'default' },
    VDataTableServer: { density: 'default', hover: true, mobileBreakpoint: 'md', itemsPerPageOptions: [10, 20, 50, 100], itemsPerPageText: 'Filas por página', firstIcon: '$first', lastIcon: '$last', showCurrentPage: false },
    VEmptyState: { color: 'brand', size: 72, textWidth: 360 },
    VBreadcrumbs: { density: 'compact', color: 'primary', class: 'px-0' },
    VPagination: { density: 'comfortable', rounded: 'lg', activeColor: 'primary' },
    VFooter: { color: 'surface' },
    VSwitch: { color: 'primary', inset: true },
    VSnackbarQueue: { variant: 'flat', elevation: 0, rounded: 'lg', location: 'top right', timeout: 4000 },
    // Atajos de teclado (buscador): suaves, sin sombra.
    VHotkey: { variant: 'tonal', color: 'primary', elevation: 0 },
    VAvatar: { rounded: 'xl' },
    VMenu: { offset: 8, contentClass: 'rounded-xl' },
    // Tooltips: en primario por defecto; la baja los pide en error (BtnAccion). Forma y texto en styles/tipografia.scss.
    VTooltip: { color: 'primary', location: 'top' },

    // Navegación: drawer blanco con borde, lista anidada.
    VNavigationDrawer: { elevation: 0, border: 'e', width: 256, railWidth: 72 },
    VAppBar: { flat: true, border: 'b', color: 'surface', density: 'comfortable', class: 'px-4' },
    VList: { slim: true, color: 'primary', density: 'comfortable' },
    VListItem: { rounded: 'xl' },
    VListSubheader: { class: 'text-label-medium text-uppercase text-text-muted' },
  },
})
