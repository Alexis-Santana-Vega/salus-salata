/**
 * Disponibilidad de equipo y personal (docs/09 › Disponibilidad y Tablero de
 * unidades). Las ventanas van en hora de México: "AAAA-MM-DDTHH:MM".
 */
import { api } from './api'

export interface UnidadRef { unidadId: string, clave: string }

// Ciclo de una unidad libre (Fase 4): para avisar si se asigna en rojo o con purga pendiente.
export interface UnidadLibre extends UnidadRef {
  semaforo?: string
  cicloUsos?: number
  cicloMax?: number
  purgaPendiente?: boolean
}

// Unidad ocupada en la ventana: por una cirugía (folio) o por mantenimiento / fuera de servicio (folio null).
export interface UnidadOcupada extends UnidadRef {
  folio: string | null
  cirugiaId: string | null
  motivo?: string | null
}

export interface DisponibilidadEquipo {
  equipoId: string
  clave: string
  nombre: string
  marcaModelo: string
  numUnidades: number
  libres: number
  unidadesLibres: UnidadLibre[]
  ocupadas: UnidadOcupada[]
}

export interface DisponibilidadTecnico {
  tecnicoId: string
  nombre: string
  puesto: string
  libre: boolean
  folios: string[]
}

// Estados del tablero (docs/09 › Tablero de unidades y Mantenimiento y semáforo).
export const ESTADOS_UNIDAD = [
  { value: 'DISPONIBLE', title: 'Disponible', plural: 'Disponibles', contexto: 'en almacén', color: 'success' },
  { value: 'RESERVADO', title: 'Reservado', plural: 'Reservados', contexto: 'salen esta semana', color: 'surface-variant' },
  { value: 'EN_TRANSITO', title: 'En tránsito', plural: 'En tránsito', contexto: 'rumbo al hospital', color: 'transito' },
  { value: 'EN_HOSPITAL', title: 'En hospital', plural: 'En hospital', contexto: 'en cirugía', color: 'info' },
  { value: 'MANTENIMIENTO', title: 'Mantenimiento', plural: 'Mantenimiento', contexto: 'en servicio técnico', color: 'warning' },
  { value: 'FUERA', title: 'Fuera de servicio', plural: 'Fuera de servicio', contexto: 'no se asignan', color: 'error' },
] as const

export function estadoUnidad (e: string) {
  return ESTADOS_UNIDAD.find(x => x.value === e) ?? { value: e, title: e, plural: e, contexto: '', color: 'surface-variant' }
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
export const foliosOcupadas = (e: DisponibilidadEquipo) => [...new Set(e.ocupadas.flatMap(o => (o.folio ? [o.folio] : [])))]

// Por qué una unidad no está libre sin ser por una cirugía. `motivo` puede
// llegar como clave (MANTENIMIENTO, FUERA) o ya como texto para el usuario.
export function motivoOcupada (o: UnidadOcupada) {
  switch (o.motivo) {
    case 'MANTENIMIENTO': {
      return 'en mantenimiento'
    }
    case 'FUERA': {
      return 'fuera de servicio'
    }
    case null:
    case undefined:
    case '':
    case 'CIRUGIA': {
      return o.folio ?? 'no disponible'
    }
    default: {
      // Texto del back ("En mantenimiento hasta 30 nov"): va a media frase.
      return o.motivo.charAt(0).toLocaleLowerCase('es-MX') + o.motivo.slice(1)
    }
  }
}

// Unidades fuera de uso por mantenimiento o fuera de servicio: "EQ-001-03 en mantenimiento".
export function fueraDeUso (e: DisponibilidadEquipo) {
  return e.ocupadas.filter(o => !o.folio).map(o => `${o.clave} ${motivoOcupada(o)}`)
}

// "Sin unidades libres · ocupadas en CIR-001-26 · EQ-001-03 en mantenimiento"
export function sinLibres (e: DisponibilidadEquipo) {
  const folios = foliosOcupadas(e)
  const partes = [
    ...(folios.length > 0 ? [`ocupadas en ${folios.join(', ')}`] : []),
    ...fueraDeUso(e),
  ]
  return ['Sin unidades libres', ...partes].join(' · ')
}

// Dónde está una unidad según su estado.
export function dondeEsta (estado: string, hospital: { clave: string, nombre: string } | null) {
  const h = hospital ? `${hospital.nombre} (${hospital.clave})` : ''
  if (estado === 'EN_HOSPITAL' && h) {
    return h
  }
  if (estado === 'EN_TRANSITO' && h) {
    return `Camino a ${h}`
  }
  return estado === 'MANTENIMIENTO' ? 'Servicio técnico' : 'Almacén'
}
