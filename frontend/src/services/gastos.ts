/**
 * Gastos por cirugía (docs/09 › §16). Listado por cursor, resumen del
 * periodo y alta / edición / baja. Solo Sysadmin y Admin.
 */
import type { Estado, PaginaCursor } from './cirugias'
import { api } from './api'

export interface Gasto {
  id: string
  cirugiaId: string
  folio: string
  procedimiento: string
  estadoCirugia: Estado
  concepto: string
  categoria: { id: string, nombre: string }
  monto: number
  fecha: string // AAAA-MM-DD
  cobrable: boolean
  registradoPor: string
  creadoEn: string
  actualizadoEn: string
}

export interface DatosGasto {
  cirugiaId: string // solo cuenta en el alta
  concepto: string
  categoriaId: string
  monto: number
  fecha: string
  cobrable: boolean
}

export interface GastoCirugia {
  cirugiaId: string
  folio: string
  procedimiento: string
  total: number
  numero: number
  porcentaje: number // del total del periodo, 1 decimal
}

export interface ResumenGastos {
  desde: string
  hasta: string
  total: number
  numero: number
  porCirugia: GastoCirugia[]
}

export interface FiltrosGastos {
  q?: string
  desde?: string
  hasta?: string
  categoriaId?: string | null
  cobrable?: boolean | null
  cirugiaId?: string
}

// Categoría de gasto del catálogo (solo lo que pide el diálogo).
export interface CategoriaGasto { id: string, nombre: string }

// Solo se capturan mientras la cirugía está Programada o En entrega.
export const ESTADOS_CON_GASTOS: readonly Estado[] = ['PROGRAMADA', 'EN_ENTREGA']
export const aceptaGastos = (e: string) => (ESTADOS_CON_GASTOS as readonly string[]).includes(e)

const lista = <T>(x: T[] | null | undefined): T[] => x ?? []
const ruta = '/gastos'
const enc = encodeURIComponent

export const gastos = {
  listar (f: FiltrosGastos, cursor: string | null, pageSize = 20) {
    const qs = new URLSearchParams({ pageSize: String(pageSize) })
    if (cursor) {
      qs.set('cursor', cursor)
    }
    for (const [k, v] of Object.entries(f)) {
      if (typeof v === 'boolean') {
        qs.set(k, String(v))
      } else if (typeof v === 'string' && v.trim() !== '') {
        qs.set(k, v.trim())
      }
    }
    return api<PaginaCursor<Gasto>>(`${ruta}?${qs}`, { completa: true })
      .then(r => ({ ...r, data: lista(r.data) }))
  },
  resumen (desde?: string, hasta?: string) {
    const qs = new URLSearchParams()
    if (desde) {
      qs.set('desde', desde)
    }
    if (hasta) {
      qs.set('hasta', hasta)
    }
    return api<ResumenGastos>(`${ruta}/resumen?${qs}`).then(r => ({ ...r, porCirugia: lista(r.porCirugia) }))
  },
  crear: (d: DatosGasto) => api<Gasto>(ruta, { metodo: 'POST', cuerpo: d }),
  actualizar: (id: string, d: DatosGasto) => api<Gasto>(`${ruta}/${enc(id)}`, { metodo: 'PUT', cuerpo: d }),
  eliminar: (id: string) => api<void>(`${ruta}/${enc(id)}`, { metodo: 'DELETE' }),
  // Categorías activas para el select (llamada mínima; el CRUD vive en Catálogos).
  categorias: () => api<CategoriaGasto[]>('/categorias-gasto?page=1&pageSize=100&sort=nombre').then(r => lista(r)),
}
