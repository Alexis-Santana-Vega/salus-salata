/**
 * Agenda de cirugías (docs/09 › Dashboard y agenda): cirugías no canceladas
 * cuya fecha cae en el rango (máximo 42 días), con filtros opcionales.
 * Go puede mandar null en lugar de una lista vacía: se normaliza aquí.
 */
import type { Estado } from './cirugias'
import { api } from './api'

export interface CirugiaAgenda {
  id: string
  folio: string
  estado: Estado
  procedimiento: string
  doctor: string
  hospital: string
  fecha: string // AAAA-MM-DD
  entrega: string // HH:MM
  inicio: string
  fin: string
  devolucion: string
  equipos: { clave: string, nombre: string }[]
  personal: string[]
}

export interface FiltrosAgenda {
  desde: string
  hasta: string
  hospitalId?: string | null
  doctorId?: string | null
  equipoId?: string | null
}

const lista = <T>(x: T[] | null | undefined): T[] => x ?? []

export const agenda = {
  listar (f: FiltrosAgenda) {
    const qs = new URLSearchParams()
    for (const [k, v] of Object.entries(f)) {
      if (typeof v === 'string' && v !== '') {
        qs.set(k, v)
      }
    }
    return api<CirugiaAgenda[] | null>(`/agenda?${qs}`)
      .then(r => lista(r).map(c => ({ ...c, equipos: lista(c.equipos), personal: lista(c.personal) })))
  },
}
