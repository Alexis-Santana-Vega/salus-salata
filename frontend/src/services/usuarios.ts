/**
 * Usuarios de la plataforma (docs/09 › Usuarios y portal Doctor). Solo el
 * Sysadmin. Al dar de alta o restablecer, el back genera una contraseña
 * temporal que se muestra una sola vez (no hay correo).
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
  contrasenaTemporal?: string // solo en la respuesta del alta
}

export interface DatosUsuario {
  usuario: string // solo en el alta
  nombre: string
  correo: string
  rol: Rol | null
  doctorId: string | null // obligatorio solo si el rol es Doctor
}

const base = crearRecurso<Usuario, DatosUsuario>('/usuarios')

// El alta responde {usuario, contrasenaTemporal}: se junta en un solo objeto
// para que useFormulario lo reciba como cualquier registro.
export const usuarios: Recurso<Usuario, DatosUsuario> & { restablecer: (id: string) => Promise<string> } = {
  ...base,
  crear: datos => api<{ usuario: Usuario, contrasenaTemporal: string }>('/usuarios', { metodo: 'POST', cuerpo: datos })
    .then(r => ({ ...r.usuario, contrasenaTemporal: r.contrasenaTemporal })),
  restablecer: id => api<{ contrasenaTemporal: string }>(`/usuarios/${encodeURIComponent(id)}/restablecimiento`, { metodo: 'POST', cuerpo: {} })
    .then(r => r.contrasenaTemporal),
}
