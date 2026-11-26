/**
 * Disponibilidad de equipo y personal (docs/09 › Disponibilidad y Tablero de
 * unidades). Las ventanas van en hora de México: "AAAA-MM-DDTHH:MM".
 */
import { api } from './api'

export interface UnidadRef { unidadId: string, clave: string }

export interface DisponibilidadEquipo {
  equipoId: string
  clave: string
  nombre: string
  marcaModelo: string
  numUnidades: number
  libres: number
  unidadesLibres: UnidadRef[]
  ocupadas: (UnidadRef & { folio: string, cirugiaId: string })[]
}

export interface DisponibilidadTecnico {
  tecnicoId: string
  nombre: string
  puesto: string
  libre: boolean
  folios: string[]
}

// Estados del tablero (Mantenimiento y Fuera de servicio llegan en la Fase 4).
export const ESTADOS_UNIDAD = [
  { value: 'DISPONIBLE', title: 'Disponible', plural: 'Disponibles', contexto: 'en almacén', color: 'success' },
  { value: 'RESERVADO', title: 'Reservado', plural: 'Reservados', contexto: 'salen esta semana', color: 'text-secondary' },
  { value: 'EN_TRANSITO', title: 'En tránsito', plural: 'En tránsito', contexto: 'rumbo al hospital', color: 'transito' },
  { value: 'EN_HOSPITAL', title: 'En hospital', plural: 'En hospital', contexto: 'en cirugía', color: 'info' },
] as const

export function estadoUnidad (e: string) {
  return ESTADOS_UNIDAD.find(x => x.value === e) ?? { value: e, title: e, plural: e, contexto: '', color: 'text-secondary' }
}

export interface UnidadTablero {
  unidadId: string
  clave: string
  equipoId: string
  equipoClave: string
  equipoNombre: string
  posicion: number
  numUnidades: number
  estado: string
  hospital: { id: string, clave: string, nombre: string } | null
  cirugiaActual: { cirugiaId: string, folio: string } | null
  libreDesde: string | null // ISO; null = ahora
  proximaReserva: { cirugiaId: string, folio: string, entrega: string, hospital: unknown } | null
}

export interface Ventana {
  desde: string
  hasta: string
  cirugiaId?: string // al reprogramar: no cuenta contra sí misma
}

// Go puede mandar null en lugar de una lista vacía: se normaliza aquí.
const lista = <T>(x: T[] | null | undefined): T[] => x ?? []

function consulta (v: Ventana) {
  const qs = new URLSearchParams({ desde: v.desde, hasta: v.hasta })
  if (v.cirugiaId) {
    qs.set('cirugiaId', v.cirugiaId)
  }
  return qs
}

export const disponibilidad = {
  equipos: (v: Ventana) =>
    api<DisponibilidadEquipo[] | null>(`/disponibilidad/equipos?${consulta(v)}`)
      .then(r => lista(r).map(e => ({ ...e, unidadesLibres: lista(e.unidadesLibres), ocupadas: lista(e.ocupadas) }))),
  tecnicos: (v: Ventana) =>
    api<DisponibilidadTecnico[] | null>(`/disponibilidad/tecnicos?${consulta(v)}`)
      .then(r => lista(r).map(t => ({ ...t, folios: lista(t.folios) }))),
  unidades: () => api<UnidadTablero[] | null>('/disponibilidad/unidades').then(r => lista(r)),
}

// "1 libre de 2", "3 libres de 3"
export const libresDe = (libres: number, total: number) => `${libres} ${libres === 1 ? 'libre' : 'libres'} de ${total}`

// Folios distintos en los que están ocupadas las unidades de un modelo.
export const foliosOcupadas = (e: DisponibilidadEquipo) => [...new Set(e.ocupadas.map(o => o.folio))]
