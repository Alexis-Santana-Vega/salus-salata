/**
 * Entregas y devoluciones (docs/09 › Entregas y devoluciones): lista del día,
 * revisión por elemento (check manual o por escaneo), confirmaciones y cierre.
 */
import { api } from './api'
import { type Cirugia, normalizarCirugia } from './cirugias'

export type Etapa = 'entrega' | 'devolucion'
export type Situacion = 'PENDIENTE' | 'EN_CURSO' | 'CONFIRMADA'
export type MetodoRevision = 'MANUAL' | 'ESCANEO'

export interface MovimientoDia {
  tipo: 'ENTREGA' | 'DEVOLUCION'
  cirugiaId: string
  folio: string
  procedimiento: string
  hospital: string
  hora: string // HH:MM
  fecha: string // AAAA-MM-DD
  estado: string
  situacion: Situacion
  atrasada: boolean
  revisados: number
  total: number
}

export interface ItemRevision {
  id: string
  tipo: 'EQUIPO' | 'INSUMO' | 'PERSONAL'
  nombre: string
  clave: string | null
  detalle: string | null
  llevados: number
  retornados: number | null
  revisado: boolean
  revisadoEn: string | null
  metodo: MetodoRevision | null
}

export interface Revision {
  cirugiaId: string
  folio: string
  etapa: 'ENTREGA' | 'DEVOLUCION'
  estado: string
  procedimiento: string
  hospital: { id: string, nombre: string, contactos: string[] }
  hora: string
  fecha: string
  iniciadaEn: string | null
  confirmadaEn: string | null
  persona: string | null
  confirmable: boolean
  revisados: number
  total: number
  items: ItemRevision[]
}

// Go puede mandar null en lugar de una lista vacía: se normaliza aquí.
const lista = <T>(x: T[] | null | undefined): T[] => x ?? []

// Los contactos pueden llegar como texto o como { nombre, telefono }: para
// sugerir quién recibe solo interesa el nombre.
type ContactoCrudo = string | { nombre?: string | null } | null

const normalizarItem = (i: ItemRevision): ItemRevision => ({ ...i, llevados: i.llevados ?? 0, metodo: i.metodo ?? null })

// Lectura de un código en la revisión: el elemento marcado y si ya lo estaba.
export interface Escaneo { item: ItemRevision, yaRevisado: boolean }

function normalizarRevision (r: Revision): Revision {
  const contactos = lista(r.hospital?.contactos as ContactoCrudo[] | null)
    .map(k => (typeof k === 'string' ? k : k?.nombre ?? ''))
    .filter(Boolean)
  return {
    ...r,
    hospital: { ...r.hospital, contactos: [...new Set(contactos)] },
    items: lista(r.items).map(i => normalizarItem(i)),
  }
}

const enc = encodeURIComponent
const cir = (id: string) => `/cirugias/${enc(id)}`

export const entregas = {
  delDia: (fecha: string) =>
    api<MovimientoDia[] | null>(`/entregas-devoluciones?fecha=${enc(fecha)}`).then(x => lista(x)),
  iniciar: (id: string, etapa: Etapa) =>
    api<Revision>(`${cir(id)}/${etapa}/inicio`, { metodo: 'POST', cuerpo: {} }).then(r => normalizarRevision(r)),
  revision: (id: string, etapa: Etapa) =>
    api<Revision>(`${cir(id)}/revision/${etapa}`).then(r => normalizarRevision(r)),
  marcar: (id: string, etapa: Etapa, itemId: string, cambios: { revisado: boolean, retornados?: number }) =>
    api<ItemRevision>(`${cir(id)}/revision/${etapa}/items/${enc(itemId)}`, { metodo: 'PUT', cuerpo: cambios })
      .then(i => (i ? normalizarItem(i) : i)),
  // Clave, serie o QR de una unidad; clave o código de barras de un insumo.
  escanear: (id: string, etapa: Etapa, codigo: string) =>
    api<Escaneo>(`${cir(id)}/revision/${etapa}/escaneo`, { metodo: 'POST', cuerpo: { codigo } })
      .then(r => ({ item: normalizarItem(r.item), yaRevisado: !!r.yaRevisado })),
  confirmar: (id: string, etapa: Etapa, persona: string) =>
    api<Cirugia>(`${cir(id)}/${etapa}/confirmacion`, {
      metodo: 'POST',
      cuerpo: etapa === 'entrega' ? { recibe: persona } : { entrega: persona },
    }).then(c => normalizarCirugia(c)),
  cerrar: (id: string) =>
    api<Cirugia>(`${cir(id)}/cierre`, { metodo: 'POST', cuerpo: {} }).then(c => normalizarCirugia(c)),
}

export function etapaDe (tipo: MovimientoDia['tipo'] | Revision['etapa']): Etapa {
  return tipo === 'ENTREGA' ? 'entrega' : 'devolucion'
}

// Nombre y color del tipo (colores del tema).
export const TIPOS = {
  ENTREGA: { title: 'Entrega', color: 'info' },
  DEVOLUCION: { title: 'Devolución', color: 'transito' },
} as const

export const SITUACIONES: Record<Situacion, string> = {
  PENDIENTE: 'Pendiente',
  EN_CURSO: 'En curso',
  CONFIRMADA: 'Confirmada',
}
