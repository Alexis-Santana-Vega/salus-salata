import { api } from './api'
import { crearRecurso } from './recursos'

export interface Tarifa {
  costoHora: number
  vigenteDesde: string // AAAA-MM-DD
}

export interface Unidad {
  id: string
  clave: string // EQ-001-01, la genera el sistema
  numSerie: string
  fechaAlta: string // AAAA-MM-DD
  usosPrevios: number
  usos?: number // usos previos + cirugías cerradas (calculado por el back)
}

// Fila del formulario: sin id es nueva (aún sin clave).
export interface DatosUnidad {
  id?: string
  clave: string
  numSerie: string
  fechaAlta: string
  usosPrevios: string
  usos?: number // solo lectura
}

export interface Equipo {
  id: string
  clave: string
  nombre: string
  marcaModelo: string
  cicloMax: number
  requierePurga: boolean
  purgaCada: number | null
  notas: string
  costoHora: number // vigente hoy
  tarifas: Tarifa[] // historial (solo en el detalle), la más reciente primero
  numUnidades: number
  unidades: Unidad[] // activas, por clave (solo en el detalle)
  proveedor: { id: string, nombre: string } | null // se conserva aunque el proveedor se dé de baja
  creadoEn: string
  actualizadoEn: string
}

// En el formulario los números son texto; se convierten al enviar.
export interface DatosEquipo {
  clave: string // solo lectura (la genera el sistema)
  nombre: string
  marcaModelo: string
  cicloMax: string
  requierePurga: boolean
  purgaCada: string
  notas: string
  costoHora: string
  tarifas: Tarifa[] // solo lectura
  unidades: DatosUnidad[]
  proveedorId: string | null
}

export const equipos = crearRecurso<Equipo, DatosEquipo>('/equipos')

export function aEnvio (d: DatosEquipo) {
  const num = (s: string) => (s.trim() === '' ? null : Number(s))
  return {
    nombre: d.nombre, marcaModelo: d.marcaModelo, requierePurga: d.requierePurga,
    cicloMax: num(d.cicloMax), costoHora: num(d.costoHora),
    purgaCada: d.requierePurga ? num(d.purgaCada) : null,
    notas: d.notas.trim(),
    // PUT completo: sin proveedorId se quitaría.
    proveedorId: d.proveedorId || null,
    // Estado completo: las unidades guardadas que no vengan se dan de baja.
    unidades: d.unidades.map(u => ({ id: u.id, numSerie: u.numSerie.trim(), fechaAlta: u.fechaAlta, usosPrevios: num(u.usosPrevios) })),
  }
}

/*
 * Ficha del equipo, mantenimiento y semáforo (docs/09 › Mantenimiento y
 * semáforo). Go puede mandar null en lugar de una lista vacía: se normaliza aquí.
 */
const lista = <T>(x: T[] | null | undefined): T[] => x ?? []
const enc = encodeURIComponent

export type Semaforo = 'VERDE' | 'AMARILLO' | 'ROJO'
export type Servicio = 'ACTIVA' | 'MANTENIMIENTO' | 'FUERA'

// Acciones con diálogo sobre una unidad.
export type ModoDialogo = 'registrar' | 'purga' | 'envio' | 'fuera'

// Colores del semáforo con los del tema.
export function colorSemaforo (s: string) {
  if (s === 'ROJO') {
    return 'error'
  }
  return s === 'AMARILLO' ? 'warning' : 'success'
}

// Avance del ciclo en porcentaje (0–100) para la barra.
export const avanceCiclo = (usos: number, max: number) => (max > 0 ? Math.min(100, Math.round(usos / max * 100)) : 0)

export const TIPOS_MANTENIMIENTO = [
  { value: 'PREVENTIVO', title: 'Preventivo' },
  { value: 'CORRECTIVO', title: 'Correctivo' },
  { value: 'PURGA', title: 'Purga' },
] as const

export function tipoMantenimiento (t: string) {
  return TIPOS_MANTENIMIENTO.find(x => x.value === t)?.title ?? t
}

export interface UnidadFicha {
  id: string
  clave: string
  numSerie: string
  fechaAlta: string
  usosPrevios: number
  usos: number
  ciclo: { usos: number, max: number, semaforo: Semaforo }
  purga: { cada: number, desde: number, pendiente: boolean } | null
  servicio: { estado: Servicio, desde: string | null, regresoEstimado: string | null, motivo: string | null }
  estado: string // estado del tablero (DISPONIBLE, RESERVADO, EN_TRANSITO, EN_HOSPITAL, MANTENIMIENTO, FUERA)
  hospital: { id: string, clave: string, nombre: string } | null
  cirugiaActual: { cirugiaId: string, folio: string } | null
  libreDesde: string | null
  proximaReserva: { cirugiaId: string, folio: string, entrega: string, hospital: unknown } | null
  ultimoMantenimiento: { tipo: string, fecha: string, usoNumero: number } | null
}

export interface Ficha {
  equipo: {
    id: string
    clave: string
    nombre: string
    marcaModelo: string
    costoHora: number
    cicloMax: number
    requierePurga: boolean
    purgaCada: number | null
    notas: string
    numUnidades: number
    proveedor: { id: string, nombre: string } | null
  }
  resumen: { disponibles: number, enUso: number, mantenimiento: number, fuera: number }
  unidades: UnidadFicha[]
}

// Referencia a un catálogo: la API puede mandar el objeto o solo el nombre.
type Ref = string | { nombre?: string } | null | undefined

export interface UsoUnidad {
  cirugiaId: string
  folio: string
  estado: string
  fecha: string
  entrega: string
  devolucion: string
  hospital: Ref
  doctor: Ref
  horas: number
}

export interface Mantenimiento {
  id: string
  tipo: string
  fecha: string
  usoNumero: number
  responsable: string
  costo: number | null
  notas: string | null
  creadoPor: Ref
  creadoEn: string
}

export const nombreRef = (r: Ref) => (typeof r === 'string' ? r : r?.nombre ?? '')

export interface DatosMantenimiento { tipo: string, fecha: string, responsable: string, costo?: number, notas?: string }
export interface ResultadoServicio { unidad: unknown, reasignadas: string[] }

const unidad = (id: string) => `/unidades/${enc(id)}`

export const mantenimiento = {
  ficha: (equipoId: string) =>
    api<Ficha>(`/equipos/${enc(equipoId)}/ficha`)
      .then(f => ({ ...f, equipo: { ...f.equipo, notas: f.equipo.notas ?? '' }, unidades: lista(f.unidades) })),
  usos: (unidadId: string) => api<UsoUnidad[] | null>(`${unidad(unidadId)}/usos`).then(r => lista(r)),
  historial: (unidadId: string) => api<Mantenimiento[] | null>(`${unidad(unidadId)}/mantenimientos`).then(r => lista(r)),
  registrar: (unidadId: string, d: DatosMantenimiento) =>
    api<Mantenimiento>(`${unidad(unidadId)}/mantenimientos`, { metodo: 'POST', cuerpo: d }),
  enviar: (unidadId: string, d: { regresoEstimado: string, motivo?: string }) =>
    api<ResultadoServicio>(`${unidad(unidadId)}/envio-mantenimiento`, { metodo: 'POST', cuerpo: d })
      .then(r => ({ ...r, reasignadas: lista(r?.reasignadas) })),
  fuera: (unidadId: string, d: { motivo: string }) =>
    api<ResultadoServicio>(`${unidad(unidadId)}/fuera-de-servicio`, { metodo: 'POST', cuerpo: d })
      .then(r => ({ ...r, reasignadas: lista(r?.reasignadas) })),
  regresar: (unidadId: string) =>
    api<{ unidad: unknown }>(`${unidad(unidadId)}/regreso-a-servicio`, { metodo: 'POST', cuerpo: {} }),
}
