/**
 * Cirugías (docs/09 › Cirugías). No usa crearRecurso: el listado va por
 * cursor y hay acciones propias (vista previa, cancelación).
 */
import type { Gasto } from './gastos'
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
  return ESTADOS.find(x => x.value === e) ?? { value: e, title: e, color: 'surface-variant' }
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
  tipo: 'EQUIPO' | 'INSUMO' | 'GASTO' // GASTO: gasto cobrable (cantidad 1, unidad SERVICIO)
  equipoId?: string | null
  insumoId?: string | null
  descripcion: string
  unidad: 'HORA' | 'PIEZA' | 'SERVICIO'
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
  equipos: {
    id: string
    equipoId: string
    clave: string
    nombre: string
    unidadId: string | null
    unidadClave: string | null
    entregadoEn?: string | null // ISO 8601
    devueltoEn?: string | null
  }[]
  insumos: {
    insumoId: string
    clave: string
    descripcion: string
    unidad: string
    piezas: number
    precio: number
    retornados?: number | null // null sin devolución confirmada
    consumidos?: number | null
  }[]
  cotizacionInicial: Cotizacion
  cotizacionFinal?: Cotizacion | null
  // Inicio y confirmación de cada etapa (los llena normalizarCirugia).
  momentoEntrega: MomentoEtapa | null
  momentoDevolucion: MomentoEtapa | null
  cerradaEn?: string | null
  creadoPor: RefCatalogo
  creadoEn: string
  actualizadoEn: string
  aceptaGastos: boolean // Programada o En entrega
  gastos: Gasto[]
  economico: Economico | null
}

// Resumen económico de la ficha: cotización (final si existe, si no inicial;
// ya con los cobrables), gastos y ganancia = cotización − todos los gastos.
export interface Economico {
  cotizacion: number
  gastos: number
  cobrables: number
  ganancia: number
  tipo: 'ESTIMADA' | 'NETA'
}

// Inicio y confirmación de una etapa (fechas-hora ISO 8601). `persona` es
// quien recibió (entrega) o entregó (devolución) en el hospital.
export interface MomentoEtapa {
  iniciadaEn: string | null
  iniciadaPor: RefCatalogo
  confirmadaEn: string | null
  confirmadaPor: RefCatalogo
  persona: string | null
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
    unidades: { unidadId: string, clave: string, semaforo?: string, cicloUsos?: number, cicloMax?: number, purgaPendiente?: boolean }[]
    avisos: string[] // ciclo en rojo o purga pendiente de las asignadas (no bloquean)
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

// Datos de una etapa. El contrato los manda en `entrega` / `devolucion`
// (objeto), pero esos nombres ya son las horas HH:MM del horario; si el back
// los manda aparte (`registroEntrega` / `registroDevolucion`, como hace el
// back) se leen de ahí.
function momento (x: unknown, persona: 'recibe' | 'entrega'): MomentoEtapa | null {
  if (!x || typeof x !== 'object') {
    return null
  }
  const o = x as Record<string, unknown>
  const texto = (v: unknown) => (typeof v === 'string' && v !== '' ? v : null)
  return {
    iniciadaEn: texto(o.iniciadaEn),
    iniciadaPor: o.iniciadaPor as RefCatalogo,
    confirmadaEn: texto(o.confirmadaEn),
    confirmadaPor: o.confirmadaPor as RefCatalogo,
    persona: texto(o[persona]),
  }
}

export function normalizarCirugia (c: Cirugia): Cirugia {
  const crudo = c as unknown as Record<string, unknown>
  const objeto = (v: unknown) => (v && typeof v === 'object' ? v : null)
  return {
    ...c,
    // Las horas del horario siempre como texto.
    entrega: typeof crudo.entrega === 'string' ? crudo.entrega : '',
    devolucion: typeof crudo.devolucion === 'string' ? crudo.devolucion : '',
    personal: lista(c.personal),
    equipos: lista(c.equipos),
    insumos: lista(c.insumos),
    cotizacionInicial: normalizarCotizacion(c.cotizacionInicial),
    cotizacionFinal: c.cotizacionFinal ? normalizarCotizacion(c.cotizacionFinal) : null,
    aceptaGastos: c.aceptaGastos === true,
    gastos: lista(c.gastos),
    economico: c.economico ?? null,
    momentoEntrega: momento(crudo.registroEntrega ?? objeto(crudo.entrega), 'recibe'),
    momentoDevolucion: momento(crudo.registroDevolucion ?? objeto(crudo.devolucion), 'entrega'),
  }
}

const normalizar = normalizarCirugia

function normalizarPrevia (p: Previsualizacion): Previsualizacion {
  return {
    ...p,
    equipos: lista(p.equipos).map(e => ({ ...e, unidades: lista(e.unidades), choques: lista(e.choques), avisos: lista(e.avisos) })),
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
  if (c.tipo === 'GASTO') {
    return 'Gasto cobrable'
  }
  if (c.unidad === 'HORA') {
    const n = horas > 0 ? c.cantidad / horas : 1
    const por = Number.isInteger(n) && n > 1 ? `${n} unidades × ${horas} h` : `${c.cantidad} h`
    return `${por} × ${moneda(c.precioUnitario)}/h`
  }
  return `${c.cantidad} ${c.cantidad === 1 ? 'pieza' : 'piezas'} × ${moneda(c.precioUnitario)}`
}
