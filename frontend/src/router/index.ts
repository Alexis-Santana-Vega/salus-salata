// Rutas y guardas. Las guardas solo mejoran la experiencia: la seguridad real
// la aplica el backend en cada petición.
import type { Rol } from '@/stores/auth'
import { createRouter, createWebHistory } from 'vue-router'
import AppLayout from '@/layouts/AppLayout.vue'
import { useAuthStore } from '@/stores/auth'

declare module 'vue-router' {
  interface RouteMeta {
    publica?: boolean // no requiere sesión (login)
    libre?: boolean // con o sin sesión (enlace de activación)
    roles?: Rol[] // si se omite, cualquier rol con sesión
  }
}

// Roles que administran catálogos (docs/02 › Roles y permisos).
const ADMINISTRACION: Rol[] = ['SYSADMIN', 'ADMIN']
const SYSADMIN: Rol[] = ['SYSADMIN']
const DOCTOR: Rol[] = ['DOCTOR']

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/login', component: () => import('@/pages/LoginPage.vue'), meta: { publica: true } },
    { path: '/activar', component: () => import('@/pages/ActivarPage.vue'), meta: { libre: true } },
    { path: '/cambiar-contrasena', component: () => import('@/pages/CambiarContrasenaPage.vue') },
    {
      path: '/',
      component: AppLayout,
      children: [
        { path: '', component: () => import('@/pages/InicioPage.vue') },
        // Solo desarrollo: catálogo visual de componentes estándar.
        ...(import.meta.env.DEV ? [{ path: 'dev/estados-vacios', component: () => import('@/pages/dev/EstadosVaciosPage.vue') }] : []),
        {
          path: 'catalogos',
          component: () => import('@/pages/catalogos/CatalogosPage.vue'),
          meta: { roles: ADMINISTRACION },
          children: [
            { path: '', redirect: '/catalogos/hospitales' },
            { path: 'hospitales', component: () => import('@/pages/catalogos/HospitalesPage.vue') },
            { path: 'doctores', component: () => import('@/pages/catalogos/DoctoresPage.vue') },
            { path: 'tecnicos', component: () => import('@/pages/catalogos/TecnicosPage.vue') },
            { path: 'procedimientos', component: () => import('@/pages/catalogos/ProcedimientosPage.vue') },
            { path: 'kits', component: () => import('@/pages/catalogos/KitsPage.vue') },
            { path: 'tipos-material', component: () => import('@/pages/catalogos/CatalogoSimplePage.vue'), props: { catalogo: 'tiposMaterial' } },
            { path: 'categorias-gasto', component: () => import('@/pages/catalogos/CatalogoSimplePage.vue'), props: { catalogo: 'categoriasGasto' } },
          ],
        },
        { path: 'agenda', component: () => import('@/pages/agenda/AgendaPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'disponibilidad', component: () => import('@/pages/disponibilidad/DisponibilidadPage.vue'), meta: { roles: ADMINISTRACION } },
        // Cirugías: "programar" antes de ":id" para que no se lea como id.
        { path: 'cirugias', component: () => import('@/pages/cirugias/CirugiasPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'cirugias/programar', component: () => import('@/pages/cirugias/CirugiaFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'cirugias/:id/editar', component: () => import('@/pages/cirugias/CirugiaFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'cirugias/:id', component: () => import('@/pages/cirugias/CirugiaPage.vue'), meta: { roles: ADMINISTRACION } },
        // Entregas y devoluciones: lista del día y revisión a pantalla completa.
        { path: 'entregas', component: () => import('@/pages/entregas/EntregasPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'entregas/:cirugiaId/:etapa(entrega|devolucion)', component: () => import('@/pages/entregas/RevisionPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'gastos', component: () => import('@/pages/gastos/GastosPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'reportes', component: () => import('@/pages/reportes/ReportesPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'equipos', component: () => import('@/pages/inventario/EquiposPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'equipos/alta', component: () => import('@/pages/inventario/EquipoFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'equipos/:id/editar', component: () => import('@/pages/inventario/EquipoFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'equipos/:id', component: () => import('@/pages/inventario/EquipoFichaPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'insumos', component: () => import('@/pages/inventario/InsumosPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'insumos/alta', component: () => import('@/pages/inventario/InsumoFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'insumos/:id/editar', component: () => import('@/pages/inventario/InsumoFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'insumos/:id', component: () => import('@/pages/inventario/InsumoFichaPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'proveedores', component: () => import('@/pages/proveedores/ProveedoresPage.vue'), meta: { roles: ADMINISTRACION } },
        // Altas y ediciones: página propia, fuera de las pestañas.
        { path: 'catalogos/hospitales/alta', component: () => import('@/pages/catalogos/HospitalFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/hospitales/:id/editar', component: () => import('@/pages/catalogos/HospitalFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/hospitales/:id', component: () => import('@/pages/catalogos/HospitalFichaPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/doctores/alta', component: () => import('@/pages/catalogos/DoctorFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/doctores/:id', component: () => import('@/pages/catalogos/DoctorFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/tecnicos/alta', component: () => import('@/pages/catalogos/TecnicoFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/tecnicos/:id', component: () => import('@/pages/catalogos/TecnicoFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/procedimientos/alta', component: () => import('@/pages/catalogos/ProcedimientoFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/procedimientos/:id', component: () => import('@/pages/catalogos/ProcedimientoFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/kits/alta', component: () => import('@/pages/catalogos/KitFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/kits/:id', component: () => import('@/pages/catalogos/KitFormPage.vue'), meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/tipos-material/alta', component: () => import('@/pages/catalogos/CatalogoSimpleFormPage.vue'), props: { catalogo: 'tiposMaterial' }, meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/tipos-material/:id', component: () => import('@/pages/catalogos/CatalogoSimpleFormPage.vue'), props: { catalogo: 'tiposMaterial' }, meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/categorias-gasto/alta', component: () => import('@/pages/catalogos/CatalogoSimpleFormPage.vue'), props: { catalogo: 'categoriasGasto' }, meta: { roles: ADMINISTRACION } },
        { path: 'catalogos/categorias-gasto/:id', component: () => import('@/pages/catalogos/CatalogoSimpleFormPage.vue'), props: { catalogo: 'categoriasGasto' }, meta: { roles: ADMINISTRACION } },
        // Usuarios: solo el Sysadmin.
        { path: 'usuarios', component: () => import('@/pages/usuarios/UsuariosPage.vue'), meta: { roles: SYSADMIN } },
        { path: 'usuarios/alta', component: () => import('@/pages/usuarios/UsuarioFormPage.vue'), meta: { roles: SYSADMIN } },
        { path: 'usuarios/:id', component: () => import('@/pages/usuarios/UsuarioFormPage.vue'), meta: { roles: SYSADMIN } },
        // Portal del Doctor: su agenda es el inicio (/); aquí su perfil y sus cirugías.
        { path: 'mi/perfil', component: () => import('@/pages/portal/MiPerfilPage.vue'), meta: { roles: DOCTOR } },
        { path: 'mi/cirugias/:id', component: () => import('@/pages/portal/MiCirugiaPage.vue'), meta: { roles: DOCTOR } },
        { path: 'mi/cirugias/:id/seguimiento', component: () => import('@/pages/portal/MiSeguimientoPage.vue'), meta: { roles: DOCTOR } },
        { path: 'sin-permiso', component: () => import('@/pages/SinPermisoPage.vue') },
        // Errores dentro del layout: se pintan en el área de contenido.
        { path: ':pathMatch(.*)*', component: () => import('@/pages/NoEncontradaPage.vue') },
      ],
    },
  ],
})

// Tras un despliegue nuevo, una pestaña que ya estaba abierta pide archivos de
// pantallas que ya no existen (cambian de nombre en cada build) y la navegación
// falla en silencio. En ese caso se recarga la app directo en la pantalla
// destino. Solo una vez por destino cada 10 s para no ciclar si el servidor cae.
const ERROR_DE_CARGA = /dynamically imported module|Importing a module script failed|error loading dynamically imported module|Unable to preload CSS/i

export function recargarEn (destino: string) {
  const clave = `salus.recarga:${destino}`
  try {
    const antes = Number(sessionStorage.getItem(clave) || 0)
    if (Date.now() - antes < 10_000) {
      return false
    }
    sessionStorage.setItem(clave, String(Date.now()))
  } catch {
    // almacenamiento bloqueado: se recarga igual
  }
  window.location.assign(destino)
  return true
}

router.onError((error, to) => {
  if (ERROR_DE_CARGA.test(String(error?.message ?? error))) {
    recargarEn(to.fullPath)
  }
})

router.beforeEach(async to => {
  const auth = useAuthStore()
  await auth.iniciar() // recupera la sesión con la cookie la primera vez

  if (to.meta.libre) {
    return true
  }
  if (to.meta.publica) {
    return auth.autenticado ? '/' : true
  }
  if (!auth.autenticado) {
    return { path: '/login', query: to.fullPath === '/' ? {} : { volver: to.fullPath } }
  }
  // Primer acceso: hasta cambiar la contraseña no puede ir a otro lado.
  if (auth.usuario!.debeCambiarContrasena) {
    return to.path === '/cambiar-contrasena' ? true : '/cambiar-contrasena'
  }
  if (to.path === '/cambiar-contrasena') {
    return true
  }
  if (!auth.tieneRol(to.meta.roles)) {
    return '/sin-permiso'
  }
  return true
})

export default router
