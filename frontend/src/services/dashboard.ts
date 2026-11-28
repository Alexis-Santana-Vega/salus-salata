/**
 * Dashboard de Sysadmin y Admin (docs/09 › Dashboard y agenda). Un solo
 * GET con los cuatro indicadores, las próximas cirugías y lo que alimenta las
 * alertas. Go puede mandar null en lugar de una lista vacía: se normaliza aquí.
 */
import type { Estado } from './cirugias'
import type { Semaforo } from './equipos'
import { api } from './api'

export interface DiaSemana { fecha: string, total: number, folios: string[] }

export interface UnidadCiclo {
  unidadId: string
  clave: string
  equipoId: string
  equipo: string
  cicloUsos: number
  cicloMax: number
  semaforo: Semaforo
  purga: { desde: number, cada: number, pendiente: boolean } | null
}

export interface PurgaPendiente {
  unidadId: string
  clave: string
  equipoId: string
  equipo: string
  desde: number
  cada: number
}

export interface InsumoStock {
  insumoId: string
  clave: string
  descripcion: string
  stockActual: number
  stockMinimo: number
  disponible: number
}

export interface Proxima {
  id: string
  folio: string
  procedimiento: string
  doctor: string
  hospital: string
  fecha: string
  entrega: string
  devolucion: string
  estado: Estado
}

export interface Dashboard {
  semana: { desde: string, hasta: string }
  equipos: { total: number, porEstado: Record<string, number> }
  cirugiasSemana: { total: number, porDia: DiaSemana[], hospitales: string[] }
  ciclo: { alerta: number, unidades: UnidadCiclo[] }
  purgasPendientes: PurgaPendiente[]
  insumos: { total: number, bajoMinimo: number, lista: InsumoStock[] }
  proximas: Proxima[]
}

const lista = <T>(x: T[] | null | undefined): T[] => x ?? []

function normalizar (d: Dashboard): Dashboard {
  return {
    semana: d.semana,
    equipos: { total: d.equipos?.total ?? 0, porEstado: d.equipos?.porEstado ?? {} },
    cirugiasSemana: {
      total: d.cirugiasSemana?.total ?? 0,
      porDia: lista(d.cirugiasSemana?.porDia).map(x => ({ ...x, folios: lista(x.folios) })),
      hospitales: lista(d.cirugiasSemana?.hospitales),
    },
    ciclo: { alerta: d.ciclo?.alerta ?? 0, unidades: lista(d.ciclo?.unidades) },
    purgasPendientes: lista(d.purgasPendientes),
    insumos: { total: d.insumos?.total ?? 0, bajoMinimo: d.insumos?.bajoMinimo ?? 0, lista: lista(d.insumos?.lista) },
    proximas: lista(d.proximas),
  }
}

// Regla del inventario: stock actual menor al mínimo.
export const bajoMinimo = (i: InsumoStock) => i.stockActual < i.stockMinimo

export const dashboard = {
  obtener: () => api<Dashboard>('/dashboard').then(d => normalizar(d)),
}
