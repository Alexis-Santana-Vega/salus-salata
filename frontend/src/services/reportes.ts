/**
 * Línea de tiempo por equipo y reportes por periodo (docs/09 › Línea de
 * tiempo y reportes). Go puede mandar null en lugar de una lista vacía: se
 * normaliza aquí.
 */
import type { Estado } from './cirugias'
import { api } from './api'

const lista = <T>(x: T[] | null | undefined): T[] => x ?? []

// --- Línea de tiempo ---

export interface RentaLinea {
  cirugiaId: string
  folio: string
  estado: Estado
  hospital: string
  entrega: string // AAAA-MM-DDTHH:MM (México)
  devolucion: string
}

export interface UnidadLinea {
  id: string
  clave: string
  servicio: { estado: 'ACTIVA' | 'MANTENIMIENTO' | 'FUERA', desde: string | null, regreso: string | null, motivo: string | null }
  rentas: RentaLinea[]
  mantenimientos: { id: string, tipo: string, fecha: string }[]
}

export interface LineaTiempo {
  desde: string
  hasta: string
  equipo: { id: string, clave: string, nombre: string }
  unidades: UnidadLinea[]
}

// --- Reportes ---

export interface UsoUnidad { unidadId: string, clave: string, usos: number, horas: number }

export interface UsoModelo {
  equipoId: string
  clave: string
  nombre: string
  cirugias: number
  usos: number
  horas: number
  unidades: UsoUnidad[]
}

export interface Conteo { porEstado: Record<string, number>, total: number, canceladas: number }

export interface ConteoGrupo extends Conteo { id: string, nombre: string }

export interface EconomicoCirugia {
  cirugiaId: string
  folio: string
  fecha: string
  estado: Estado
  procedimiento: string
  hospital: string
  cotizacion: number
  gastos: number
  cobrables: number
  ganancia: number
  tipo: 'ESTIMADA' | 'NETA'
}

export interface Reporte {
  desde: string
  hasta: string
  usoEquipo: UsoModelo[]
  cirugias: Conteo
  porHospital: ConteoGrupo[]
  porDoctor: ConteoGrupo[]
  economico: {
    cotizacion: number
    gastos: number
    cobrables: number
    ganancia: number
    estimadas: number
    netas: number
    porCirugia: EconomicoCirugia[]
  }
}

export const reportes = {
  lineaTiempo (equipoId: string, desde: string, hasta: string) {
    return api<LineaTiempo>(`/equipos/${equipoId}/linea-tiempo?desde=${desde}&hasta=${hasta}`)
      .then(r => ({
        ...r,
        unidades: lista(r.unidades).map(u => ({ ...u, rentas: lista(u.rentas), mantenimientos: lista(u.mantenimientos) })),
      }))
  },

  resumen (desde: string, hasta: string) {
    return api<Reporte>(`/reportes/resumen?desde=${desde}&hasta=${hasta}`)
      .then(r => ({
        ...r,
        usoEquipo: lista(r.usoEquipo).map(m => ({ ...m, unidades: lista(m.unidades) })),
        porHospital: lista(r.porHospital),
        porDoctor: lista(r.porDoctor),
        economico: { ...r.economico, porCirugia: lista(r.economico.porCirugia) },
      }))
  },
}
