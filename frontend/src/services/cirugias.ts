/**
 * Cirugías (docs/09 › Cirugías). No usa crearRecurso: el listado va por
 * cursor y hay acciones propias (vista previa, cancelación).
 */
import { api } from './api'

// Solo los 5 estados del negocio + Cancelada (colores del tema).
export const ESTADOS = [
  { value: 'PROGRAMADA', title: 'Programada', color: 'primary' },
  { value: 'EN_ENTREGA', title: 'En entrega', color: 'transito' },
  { value: 'EN_HOSPITAL', title: 'En hospital', color: 'info' },
  { value: 'DEVUELTA', title: 'Devuelta', color: 'warning' },
  { value: 'CERRADA', title: 'Cerrada', color: 'success' },
  { value: 'CANCELADA', title: 'Cancelada', color: 'error' },
] as const

export type Estado = typeof ESTADOS[number]['value']

export function estado (e: string) {
  return ESTADOS.find(x => x.value === e) ?? { value: e, title: e, color: 'text-secondary' }
}

// Referencia a un catálogo: la API puede mandar el objeto o solo el nombre.
export type RefCatalogo = string | { id?: string, nombre: string } | null | undefined

export function nombreDe (r: RefCatalogo) {
  if (!r) {
    return ''
  }
  return typeof r === 'string' ? r : r.nombre
}

export interface Concepto {
  tipo: 'EQUIPO' | 'INSUMO'
  equipoId?: string | null
  insumoId?: string | null
  descripcion: string
  unidad: 'HORA' | 'PIEZA'
  cantidad: number
  precioUnitario: number
  importe: number
}

export interface Cotizacion {
  conceptos: Concepto[]
  total: number
}

export interface CirugiaResumen {
  id: string
  folio: string
  estado: Estado
  fecha: string // AAAA-MM-DD
  entrega: string // HH:MM
  devolucion: string
  procedimiento: RefCatalogo
  hospital: RefCatalogo
  doctor: RefCatalogo
  total: number
}

export interface Cirugia {
  id: string
  folio: string
  estado: Estado
  fecha: string
  entrega: string
  inicio: string
  fin: string
  devolucion: string
  minutosRenta: number
  horasCobro: number
  procedimiento: { id: string, nombre: string }
  hospital: { id: string, clave: string, nombre: string, direccion: unknown, contacto: unknown }
  doctor: { id: string, numero: string, nombre: string }
  personal: { tecnicoId: string, nombre: string, puesto: string }[]
  equipos: { id: string, equipoId: string, clave: string, nombre: string, unidadId: string | null, unidadClave: string | null }[]
  insumos: { insumoId: string, clave: string, descripcion: string, unidad: string, piezas: number, precio: number }[]
  cotizacionInicial: Cotizacion
  creadoPor: RefCatalogo
  creadoEn: string
  actualizadoEn: string
}

// Cuerpo del alta, la reprogramación y la vista previa.
export interface DatosCirugia {
  procedimientoId?: string | null
  hospitalId?: string | null
  doctorId?: string | null
  fecha: string
  entrega: string
  inicio: string
  fin: string
  devolucion: string
  personal: string[]
  equipos: { equipoId: string, cantidad: number }[]
  insumos: { insumoId: string, piezas: number }[]
  confirmarChoques?: boolean
  cirugiaId?: string // solo en la vista previa al reprogramar
}

export interface Previsualizacion {
  minutosRenta: number
  horasCobro: number
  equipos: {
    equipoId: string
    clave: string
    nombre: string
    cantidad: number
    costoHora: number
    numUnidades: number
    unidades: { unidadId: string, clave: string }[]
    sinUnidad: number
    choques: string[] // folios
  }[]
  personal: { tecnicoId: string, nombre: string, puesto: string, choques: string[] }[]
  choques: { field: string, message: string }[]
  cotizacion: Cotizacion
}

export interface FiltrosCirugias {
  estado?: string | null
  hospitalId?: string | null
  doctorId?: string | null
  desde?: string
  hasta?: string
  q?: string
}

export interface PaginaCursor<T> {
  data: T[]
  meta: { pageSize: number, nextCursor: string | null }
}

// Go puede mandar null en lugar de una lista vacía: se normaliza aquí.
const lista = <T>(x: T[] | null | undefined): T[] => x ?? []

function normalizarCotizacion (c: Cotizacion | null | undefined): Cotizacion {
  return { conceptos: lista(c?.conceptos), total: c?.total ?? 0 }
}

function normalizar (c: Cirugia): Cirugia {
  return {
    ...c,
    personal: lista(c.personal),
    equipos: lista(c.equipos),
    insumos: lista(c.insumos),
    cotizacionInicial: normalizarCotizacion(c.cotizacionInicial),
  }
}

function normalizarPrevia (p: Previsualizacion): Previsualizacion {
  return {
    ...p,
    equipos: lista(p.equipos).map(e => ({ ...e, unidades: lista(e.unidades), choques: lista(e.choques) })),
    personal: lista(p.personal).map(t => ({ ...t, choques: lista(t.choques) })),
    choques: lista(p.choques),
    cotizacion: normalizarCotizacion(p.cotizacion),
  }
}

const ruta = '/cirugias'
const enc = encodeURIComponent

export const cirugias = {
  listar (f: FiltrosCirugias, cursor: string | null, pageSize = 20) {
    const qs = new URLSearchParams({ pageSize: String(pageSize) })
    if (cursor) {
      qs.set('cursor', cursor)
    }
    for (const [k, v] of Object.entries(f)) {
      if (typeof v === 'string' && v.trim() !== '') {
        qs.set(k, v.trim())
      }
    }
    return api<PaginaCursor<CirugiaResumen>>(`${ruta}?${qs}`, { completa: true })
      .then(r => ({ ...r, data: lista(r.data) }))
  },
  obtener: (id: string) => api<Cirugia>(`${ruta}/${enc(id)}`).then(c => normalizar(c)),
  crear: (d: DatosCirugia) => api<Cirugia>(ruta, { metodo: 'POST', cuerpo: d }).then(c => normalizar(c)),
  actualizar: (id: string, d: DatosCirugia) => api<Cirugia>(`${ruta}/${enc(id)}`, { metodo: 'PUT', cuerpo: d }).then(c => normalizar(c)),
  previsualizar: (d: DatosCirugia) => api<Previsualizacion>(`${ruta}/previsualizacion`, { metodo: 'POST', cuerpo: d }).then(p => normalizarPrevia(p)),
  cancelar: (id: string) => api<Cirugia>(`${ruta}/${enc(id)}/cancelacion`, { metodo: 'POST', cuerpo: {} }).then(c => normalizar(c)),
}

// Equipo: cantidad = horas de cobro × unidades. "6 h × $800.00/h" o
// "2 unidades × 6 h × $800.00/h"; insumo: "2 piezas × $350.00".
export function calculo (c: Concepto, moneda: (n: number) => string, horas: number) {
  if (c.unidad === 'HORA') {
    const n = horas > 0 ? c.cantidad / horas : 1
    const por = Number.isInteger(n) && n > 1 ? `${n} unidades × ${horas} h` : `${c.cantidad} h`
    return `${por} × ${moneda(c.precioUnitario)}/h`
  }
  return `${c.cantidad} ${c.cantidad === 1 ? 'pieza' : 'piezas'} × ${moneda(c.precioUnitario)}`
}
