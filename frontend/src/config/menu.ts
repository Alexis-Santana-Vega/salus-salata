import type { Rol } from '@/stores/auth'

/**
 * Menú del sidebar. Una opción sola lleva directo a su página; una opción
 * con `hijos` se despliega con la página principal y sus altas.
 * Los módulos se agregan aquí conforme se construyen.
 */
export interface OpcionMenu {
  titulo: string
  icono: string
  to?: string
  roles?: Rol[] // si se omite, la ven todos los roles con sesión
  hijos?: { titulo: string, to: string }[]
}

export interface SeccionMenu {
  titulo: string
  opciones: OpcionMenu[]
}

export const menu: SeccionMenu[] = [
  {
    titulo: 'Menú',
    opciones: [
      { titulo: 'Dashboard', icono: '$inicio', to: '/', roles: ['SYSADMIN', 'ADMIN'] },
      // Portal del Doctor (mock: PortalDoctor): solo su agenda y su perfil.
      { titulo: 'Mi agenda', icono: '$cirugias', to: '/', roles: ['DOCTOR'] },
      { titulo: 'Mi perfil', icono: '$usuario', to: '/mi/perfil', roles: ['DOCTOR'] },
      { titulo: 'Disponibilidad', icono: '$disponibilidad', to: '/disponibilidad', roles: ['SYSADMIN', 'ADMIN'] },
      {
        // Mock: Sidebar › Agenda (agenda semanal y programar); el listado de
        // cirugías se conserva dentro del mismo grupo.
        titulo: 'Agenda',
        icono: '$cirugias',
        roles: ['SYSADMIN', 'ADMIN'],
        hijos: [
          { titulo: 'Agenda semanal', to: '/agenda' },
          { titulo: 'Cirugías', to: '/cirugias' },
          { titulo: 'Programar cirugía', to: '/cirugias/programar' },
        ],
      },
      { titulo: 'Entregas y devoluciones', icono: '$entregas', to: '/entregas', roles: ['SYSADMIN', 'ADMIN'] },
    ],
  },
  {
    titulo: 'Inventario',
    opciones: [
      {
        titulo: 'Equipo',
        icono: '$equipo',
        roles: ['SYSADMIN', 'ADMIN'],
        hijos: [
          { titulo: 'Equipos y mantenimiento', to: '/equipos' },
          { titulo: 'Alta de equipo', to: '/equipos/alta' },
        ],
      },
      {
        titulo: 'Insumos',
        icono: '$insumos',
        roles: ['SYSADMIN', 'ADMIN'],
        hijos: [
          { titulo: 'Inventario', to: '/insumos' },
          { titulo: 'Alta de insumo', to: '/insumos/alta' },
        ],
      },
    ],
  },
  {
    titulo: 'Administración',
    opciones: [
      {
        titulo: 'Catálogos',
        icono: '$catalogos',
        roles: ['SYSADMIN', 'ADMIN'],
        hijos: [
          { titulo: 'Catálogos', to: '/catalogos' },
          { titulo: 'Alta de hospital', to: '/catalogos/hospitales/alta' },
          { titulo: 'Alta de doctor', to: '/catalogos/doctores/alta' },
          { titulo: 'Alta de técnico', to: '/catalogos/tecnicos/alta' },
          { titulo: 'Alta de procedimiento', to: '/catalogos/procedimientos/alta' },
        ],
      },
    ],
  },
  {
    titulo: 'Sistema',
    opciones: [
      {
        titulo: 'Usuarios',
        icono: '$usuarios',
        roles: ['SYSADMIN'],
        hijos: [
          { titulo: 'Usuarios', to: '/usuarios' },
          { titulo: 'Alta de usuario', to: '/usuarios/alta' },
        ],
      },
    ],
  },
]
