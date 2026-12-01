import type { Direccion } from '@/utils/direccion'
import { direccionCompleta } from '@/utils/direccion'
import { api } from './api'
import { crearRecurso } from './recursos'

export interface Contacto {
  nombre: string
  puesto: string
  telefono: string
}

// Foto guardada (sin los bytes): la imagen se pide aparte con el token.
export interface FotoHospital {
  tipo: string
  tamano: number
  actualizadaEn: string
}

export interface Hospital {
  id: string
  clave: string
  nombre: string
  telefono: string
  direccion: Direccion
  latitud: number | null
  longitud: number | null
  ligaMapa: string
  foto: FotoHospital | null
  contactos: Contacto[]
  creadoEn: string
  actualizadoEn: string
}

// En el formulario latitud y longitud son texto; se convierten al enviar.
export interface DatosHospital {
  clave: string
  nombre: string
  telefono: string
  direccion: Direccion
  latitud: string
  longitud: string
  ligaMapa: string
  contactos: Contacto[]
}

export const hospitales = crearRecurso<Hospital, DatosHospital>('/hospitales')

export function aEnvio (d: DatosHospital) {
  const num = (s: string) => (s.trim() === '' ? null : Number(s))
  return { ...d, latitud: num(d.latitud), longitud: num(d.longitud) }
}

// --- Ficha (docs/09 §20) ---

export interface Ref { id: string, nombre: string }

export interface CirugiaDeHospital {
  id: string
  folio: string
  estado: string
  fecha: string // AAAA-MM-DD
  entrega: string // HH:MM
  procedimiento: string
  doctor: Ref
  equipos: string[]
}

export interface PaginaCirugias {
  data: CirugiaDeHospital[]
  nextCursor: string | null
}

export interface FichaHospital {
  hospital: Hospital
  cirugiasMes: { mes: string, total: number, folios: { cirugiaId: string, folio: string }[] }
  equipoAhora: { unidadId: string, clave: string, equipoId: string, equipoNombre: string, cirugiaId: string, folio: string }[]
  doctores: Ref[]
  cirugias: PaginaCirugias
}

const ruta = (id: string) => `/hospitales/${encodeURIComponent(id)}`

export function ficha (id: string, pageSize = 10) {
  return api<FichaHospital>(`${ruta(id)}/ficha?pageSize=${pageSize}`)
}

export async function masCirugias (id: string, cursor: string, pageSize = 10): Promise<PaginaCirugias> {
  const r = await api<{ data: CirugiaDeHospital[], meta: { nextCursor: string | null } }>(
    `${ruta(id)}/cirugias?${new URLSearchParams({ pageSize: String(pageSize), cursor })}`, { completa: true })
  return { data: r.data, nextCursor: r.meta.nextCursor }
}

// --- Foto: JPEG, PNG o WebP hasta 2 MB (el back revisa los bytes) ---

export const FOTO_MAX_BYTES = 2 * 1024 * 1024
export const TIPOS_FOTO = ['image/jpeg', 'image/png', 'image/webp']

// Lee un archivo o blob como data: URL. La CSP permite `img-src data:`, no
// `blob:`, así que las imágenes se pintan como data: URL.
export function comoDataUrl (b: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const r = new FileReader()
    r.addEventListener('load', () => resolve(String(r.result)))
    r.addEventListener('error', () => reject(r.error))
    r.readAsDataURL(b)
  })
}

// Pide la foto con el token; `v` evita tomar una copia vieja de la caché.
export async function fotoDataUrl (h: Hospital): Promise<string> {
  if (!h.foto) {
    return ''
  }
  const blob = await api<Blob>(`${ruta(h.id)}/foto?v=${encodeURIComponent(h.foto.actualizadaEn)}`, { binario: true })
  return comoDataUrl(blob)
}

export function subirFoto (id: string, archivo: File) {
  const f = new FormData()
  f.append('foto', archivo)
  return api<Hospital>(`${ruta(id)}/foto`, { metodo: 'PUT', formulario: f })
}

export function quitarFoto (id: string) {
  return api<void>(`${ruta(id)}/foto`, { metodo: 'DELETE' })
}

// Liga a Google Maps: por coordenadas si las hay; si no, la liga capturada o
// la dirección.
export function ligaMapa (h: Hospital) {
  if (h.latitud != null && h.longitud != null) {
    return `https://www.google.com/maps/search/?api=1&query=${h.latitud},${h.longitud}`
  }
  if (h.ligaMapa) {
    return h.ligaMapa
  }
  const d = direccionCompleta(h.direccion)
  return d ? `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(d)}` : ''
}
