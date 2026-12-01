/**
 * Historial de la cirugía (docs/09 › §19): un evento por operación con su
 * texto, lo que cambió (antes → después, ya en texto), quién y cuándo. Lo más
 * reciente primero, por cursor. Solo Sysadmin y Admin.
 */
import type { PaginaCursor } from './cirugias'
import { api } from './api'

export type TipoHistorial = 'ALTA' | 'REPROGRAMACION' | 'ESTADO' | 'CANCELACION' | 'GASTO_ALTA' | 'GASTO_EDICION' | 'GASTO_BAJA'

export interface CambioHistorial {
  campo: string
  etiqueta: string
  antes: string | null
  despues: string | null
}

export interface EventoHistorial {
  id: string
  tipo: TipoHistorial
  detalle: string
  cambios: CambioHistorial[]
  usuario: string
  creadoEn: string // instante ISO
}

export const historial = {
  listar (cirugiaId: string, cursor: string | null, pageSize = 20) {
    const qs = new URLSearchParams({ pageSize: String(pageSize) })
    if (cursor) {
      qs.set('cursor', cursor)
    }
    return api<PaginaCursor<EventoHistorial>>(`/cirugias/${encodeURIComponent(cirugiaId)}/historial?${qs}`, { completa: true })
      .then(r => ({ ...r, data: (r.data ?? []).map(e => ({ ...e, cambios: e.cambios ?? [] })) }))
  },
}
