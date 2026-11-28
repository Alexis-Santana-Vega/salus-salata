import type { Direccion } from '@/utils/direccion'
import { crearRecurso } from './recursos'

export interface HospitalDoctor {
  id: string
  clave: string
  nombre: string
}

export interface Doctor {
  id: string
  numero: string // número interno: lo genera el sistema (solo lectura)
  nombre: string
  correo: string
  telPersonal: string
  telConsultorio: string
  direccion: Direccion
  usuario?: { id: string, usuario: string } | null // acceso al portal (solo lectura)
  hospitales?: HospitalDoctor[] | null // solo en el detalle: donde opera (2.1)
  creadoEn: string
  actualizadoEn: string
}

export interface DatosDoctor {
  numero: string // número interno: lo genera el sistema (solo lectura)
  nombre: string
  correo: string
  telPersonal: string
  telConsultorio: string
  direccion: Direccion
  hospitales: string[] // ids: la lista completa se manda al guardar
}

const base = crearRecurso<Doctor, DatosDoctor>('/doctores')

// Go puede mandar null en lugar de una lista vacía.
export const doctores = {
  ...base,
  obtener: (id: string) => base.obtener(id).then(d => ({ ...d, hospitales: d.hospitales ?? [] })),
}
