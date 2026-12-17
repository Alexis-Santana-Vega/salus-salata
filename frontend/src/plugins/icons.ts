/**
 * Iconos Lucide (trazo suave) como set por defecto de Vuetify.
 *
 * En la app los iconos se usan SIEMPRE por alias: <v-icon icon="$equipo" />.
 * Para cambiar un icono en toda la app basta con cambiarlo aquí.
 * Solo se importan los iconos usados (tree-shaking).
 */
import type { IconAliases, IconSet } from 'vuetify'
import {
  AlertCircle, AlertTriangle, ArrowDown, ArrowLeft, ArrowRight, ArrowUp, ArrowUpDown, Ban, Banknote,
  BookOpen, Calendar, CalendarClock, CalendarDays, CalendarX, CameraOff, ChartColumn, Check, CheckCircle2, ChevronDown, ChevronLeft, ChevronRight,
  ChevronsLeft, ChevronsRight, ChevronUp, Circle, CircleCheckBig, CircleDot, ClipboardCheck, ClipboardList, ClipboardPlus, Clock,
  Command, Copy, CornerDownLeft, Delete, Droplets, Eye, EyeOff, File, Flashlight, FlashlightOff, Hospital, ImageIcon, ImageOff, Info, Keyboard, KeyRound, LayoutDashboard, Link, ListChecks, Loader2, LogOut, Mail, MapPin, Menu, Minus, Monitor,
  Moon, Package, PackagePlus, Pencil, Phone, Pipette, Plus, Printer, QrCode, RefreshCw, RotateCcw, RotateCw, ScanLine, ScanSearch, Search, SearchX, Share2, SlidersHorizontal, Square, SquareCheck, SquareMinus,
  Star, StarHalf, Store, Sun, Tag, Trash2, Truck, Undo2, Upload, User, UserPlus, Users,
  WifiOff, Wrench, X, XCircle,
} from 'lucide-vue-next'
import { type Component, defineComponent, h, mergeProps } from 'vue'

// Nombre → componente. Los nombres son los alias que usa la app.
const registro: Record<string, Component> = {
  // Propios de la app
  inicio: LayoutDashboard,
  usuarios: Users,
  usuarioAlta: UserPlus,
  usuario: User,
  buscar: Search,
  modoOscuro: Moon,
  modoClaro: Sun,
  salir: LogOut,
  ver: Eye,
  ocultar: EyeOff,
  catalogos: BookOpen,
  insumos: Package,
  equipo: Wrench,
  agregar: Plus,
  editar: Pencil,
  eliminar: Trash2,
  abrir: ChevronRight,
  limpiar: X,
  vacio: ClipboardList,
  sinResultados: SearchX,
  sinConexion: WifiOff,
  cirugias: CalendarDays,
  reprogramar: CalendarClock,
  cancelarCirugia: CalendarX,
  hospital: Hospital,
  ubicacion: MapPin,
  filtros: SlidersHorizontal,
  choque: AlertTriangle,
  disponibilidad: Monitor,
  entregas: Truck,
  devolucion: Undo2,
  volver: ChevronLeft,
  diaAnterior: ChevronLeft,
  diaSiguiente: ChevronRight,
  revisado: Check,
  revision: ClipboardCheck,
  cerrarCirugia: CircleCheckBig,
  atrasada: Clock,
  registrarMantenimiento: ClipboardPlus,
  enviarMantenimiento: Wrench,
  fueraServicio: Ban,
  regresarServicio: RotateCcw,
  purga: Droplets,
  copiar: Copy,
  compartir: Share2,
  enlace: Link,
  requisito: Circle,
  restablecer: KeyRound,
  telefono: Phone,
  correo: Mail,
  seguimiento: ListChecks,
  inspector: ScanSearch,
  reintentar: RefreshCw,
  gastos: Banknote,
  reportes: ChartColumn,
  entrada: PackagePlus,
  ajuste: ArrowUpDown,
  quitar: Minus,
  proveedores: Store,
  escanear: ScanLine,
  escribirCodigo: Keyboard,
  linterna: Flashlight,
  linternaApagada: FlashlightOff,
  sinCamara: CameraOff,
  qr: QrCode,
  imprimir: Printer,
  foto: ImageIcon,
  quitarFoto: ImageOff,
  girar: RotateCw,
  cerrar: X,
  mapa: MapPin,
  // Internos de Vuetify (botones de cerrar, checkboxes, paginación, etc.)
  collapse: ChevronUp, complete: Check, cancel: XCircle, close: X, delete: Trash2,
  clear: XCircle, success: CheckCircle2, info: Info, warning: AlertTriangle, error: AlertCircle,
  prev: ChevronLeft, next: ChevronRight, checkboxOn: SquareCheck, checkboxOff: Square,
  checkboxIndeterminate: SquareMinus, delimiter: Circle, sortAsc: ChevronUp, sortDesc: ChevronDown,
  expand: ChevronDown, menu: Menu, subgroup: ChevronDown, dropdown: ChevronDown,
  radioOn: CircleDot, radioOff: Circle, edit: Pencil, ratingEmpty: Star, ratingFull: Star,
  ratingHalf: StarHalf, loading: Loader2, first: ChevronsLeft, last: ChevronsRight,
  unfold: ArrowUpDown, file: File, plus: Plus, minus: Minus, calendar: Calendar, clock: Clock,
  treeviewCollapse: ChevronDown, treeviewExpand: ChevronRight, eyeDropper: Pipette, upload: Upload,
  color: Pipette, command: Command, ctrl: ChevronUp, space: Minus, shift: ArrowUp, alt: Command,
  enter: CornerDownLeft, arrowup: ArrowUp, arrowdown: ArrowDown, arrowleft: ArrowLeft,
  arrowright: ArrowRight, backspace: Delete, tag: Tag,
}

// Cada alias de Vuetify apunta al icono del mismo nombre: "$close" → registro.close.
export const aliases = Object.fromEntries(
  Object.keys(registro).map(k => [k, k]),
) as unknown as IconAliases

// Componente que Vuetify usa para pintar un icono del set "lucide".
const LucideIcon = defineComponent({
  name: 'LucideIcon',
  props: {
    icon: { type: [String, Object, Function], required: true },
    tag: { type: String, required: true },
  },
  setup (props, { attrs }) {
    return () => {
      const comp = typeof props.icon === 'string' ? registro[props.icon] : props.icon as Component
      return h(props.tag, mergeProps(attrs, { style: null }), [
        comp ? h(comp, { 'size': '1em', 'stroke-width': 1.75, 'aria-hidden': 'true' }) : null,
      ])
    }
  },
})

export const lucide: IconSet = { component: LucideIcon as IconSet['component'] }
