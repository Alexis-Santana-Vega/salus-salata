/**
 * Portal del Doctor (docs/09 › Usuarios y portal Doctor): `/mi/…` solo para
 * el rol Doctor y solo con sus cirugías (otra → 404). Sin costos internos ni
 * claves de unidad. Go puede mandar null en lugar de una lista vacía: se
 * normaliza aquí.
 */
import type { Estado } from './cirugias'
import { api } from './api'

export interface MiPerfil {
  usuario: string
  nombre: string
  correo: string
  doctor: {
    id: string
    numero: string
    nombre: string
    correo: string
    telPersonal: string
    telConsultorio: string
  } | null
}

export interface MiCirugiaAgenda {
  id: string
  folio: string
  estado: Estado
  procedimiento: string
  hospital: string
  fecha: string // AAAA-MM-DD
  entrega: string // HH:MM
  inicio: string
  fin: string
  devolucion: string
}

export type EstadoMaterial = 'CONFIRMADO' | 'EN_CAMINO' | 'ENTREGADO' | 'DEVUELTO'

export const ESTADOS_MATERIAL: { value: EstadoMaterial, title: string, color: string }[] = [
  { value: 'CONFIRMADO', title: 'Confirmado', color: 'primary' },
  { value: 'EN_CAMINO', title: 'En camino', color: 'transito' },
  { value: 'ENTREGADO', title: 'Entregado', color: 'info' },
  { value: 'DEVUELTO', title: 'Devuelto', color: 'success' },
]

export function estadoMaterial (e: string) {
  return ESTADOS_MATERIAL.find(x => x.value === e) ?? { value: e, title: e, color: 'surface-variant' }
}

export interface ConceptoDoctor {
  descripcion: string
  cantidad: number
  unidad: 'HORA' | 'PIEZA' | 'SERVICIO' // SERVICIO: gasto cobrable
  importe: number
}

export interface CotizacionDoctor {
  conceptos: ConceptoDoctor[]
  total: number
}

export interface MiCirugia {
  id: string
  folio: string
  estado: Estado
  procedimiento: string
  doctor?: string // su nombre (para la cotización impresa)
  fecha: string
  entrega: string
  inicio: string
  fin: string
  devolucion: string
  hospital: { nombre: string, direccion: string, contacto: string, telefono: string }
  personal: { nombre: string, puesto: string, telefono: string, correo: string }[]
  equipos: { nombre: string, marcaModelo: string, cantidad: number, estado: EstadoMaterial }[]
  insumos: { descripcion: string, unidad: string, piezas: number, retornados: number | null, cobrados: number | null }[]
  cotizacionInicial: CotizacionDoctor
  cotizacionFinal: CotizacionDoctor | null
}

export interface PasoSeguimiento {
  estado: Estado
  hecho: boolean
  en: string | null // instante ISO
  por: string | null
  detalle: string | null
}

export interface Seguimiento {
  folio: string
  estado: Estado
  cancelada: boolean
  pasos: PasoSeguimiento[]
}

const lista = <T>(x: T[] | null | undefined): T[] => x ?? []

function cotizacion (c: CotizacionDoctor | null | undefined): CotizacionDoctor | null {
  return c ? { ...c, conceptos: lista(c.conceptos) } : null
}

// La dirección o el contacto pueden llegar como texto o como objeto.
function textoDe (x: unknown): string {
  if (!x) {
    return ''
  }
  if (typeof x === 'string') {
    return x
  }
  if (typeof x === 'object') {
    return Object.values(x as Record<string, unknown>).filter(v => typeof v === 'string' && v !== '').join(', ')
  }
  return String(x)
}

export const portal = {
  perfil: () => api<MiPerfil>('/mi/perfil'),

  agenda: (desde: string, hasta: string) =>
    api<MiCirugiaAgenda[] | null>(`/mi/agenda?${new URLSearchParams({ desde, hasta })}`).then(r => lista(r)),

  cirugia: (id: string) => api<MiCirugia>(`/mi/cirugias/${encodeURIComponent(id)}`).then(c => ({
    ...c,
    hospital: {
      nombre: c.hospital?.nombre ?? '',
      direccion: textoDe(c.hospital?.direccion),
      contacto: textoDe(c.hospital?.contacto),
      telefono: c.hospital?.telefono ?? '',
    },
    personal: lista(c.personal),
    equipos: lista(c.equipos),
    insumos: lista(c.insumos),
    cotizacionInicial: cotizacion(c.cotizacionInicial) ?? { conceptos: [], total: 0 },
    cotizacionFinal: cotizacion(c.cotizacionFinal),
  })),

  seguimiento: (id: string) => api<Seguimiento>(`/mi/cirugias/${encodeURIComponent(id)}/seguimiento`)
    .then(s => ({ ...s, pasos: lista(s.pasos) })),
}
