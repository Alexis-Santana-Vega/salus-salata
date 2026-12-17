/**
 * Usuarios de la plataforma (docs/09 › Usuarios y portal Doctor). Solo el
 * Sysadmin. Al dar de alta o restablecer, el back genera un enlace de
 * activación de un solo uso que se muestra una sola vez (no hay correo).
 */
import type { Rol } from '@/stores/auth'
import { api } from './api'
import { crearRecurso, type Recurso } from './recursos'

export const ROLES: { value: Rol, title: string, descripcion: string, color: string }[] = [
  { value: 'SYSADMIN', title: 'Sysadmin', descripcion: 'Toda la plataforma: usuarios, configuración y operación.', color: 'transito' },
  { value: 'ADMIN', title: 'Administrador', descripcion: 'Catálogos, programación, entregas, mantenimiento e inventario.', color: 'info' },
  { value: 'DOCTOR', title: 'Doctor', descripcion: 'Solo consulta su agenda, su material y su cotización.', color: 'surface-variant' },
]

export function rol (r: string) {
  return ROLES.find(x => x.value === r) ?? { value: r, title: r, descripcion: '', color: 'surface-variant' }
}

export interface Usuario {
  id: string
  usuario: string
  nombre: string
  correo: string
  rol: Rol
  doctor: { id: string, numero: string, nombre: string } | null
  activo: boolean
  ultimoAcceso: string | null
  creadoEn: string
  activacion?: Activacion // solo en la respuesta del alta
}

export interface DatosUsuario {
  usuario: string // solo en el alta
  nombre: string
  correo: string
  rol: Rol | null
  doctorId: string | null // obligatorio solo si el rol es Doctor
}

// Enlace de activación (docs/09 §25): el token sale una sola vez. La liga
// lleva el token en el fragmento (#): el navegador no lo manda al servidor.
export interface Activacion { token: string, expiraEn: string }

export function enlaceActivacion (a: Activacion) {
  return `${window.location.origin}/activar#${a.token}`
}

const base = crearRecurso<Usuario, DatosUsuario>('/usuarios')

// El alta responde {usuario, activacion}: se junta en un solo objeto para que
// useFormulario lo reciba como cualquier registro.
export const usuarios: Recurso<Usuario, DatosUsuario> & { restablecer: (id: string) => Promise<Activacion> } = {
  ...base,
  crear: datos => api<{ usuario: Usuario, activacion: Activacion }>('/usuarios', { metodo: 'POST', cuerpo: datos })
    .then(r => ({ ...r.usuario, activacion: r.activacion })),
  restablecer: id => api<{ activacion: Activacion }>(`/usuarios/${encodeURIComponent(id)}/restablecimiento`, { metodo: 'POST', cuerpo: {} })
    .then(r => r.activacion),
}
