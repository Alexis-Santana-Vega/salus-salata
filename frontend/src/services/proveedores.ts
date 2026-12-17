/**
 * Proveedores de equipo, de insumos o de ambos (docs/09 › Inventario, gastos
 * y proveedores). CRUD con el patrón de catálogos y filtro `surte`: EQUIPO o
 * INSUMO incluyen a los que surten AMBOS.
 */
import type { Pagina } from './api'
import type { ParametrosListado } from './recursos'
import { apiPagina } from './api'
import { crearRecurso } from './recursos'

export type Surte = 'EQUIPO' | 'INSUMO' | 'AMBOS'

export const SURTE = [
  { value: 'EQUIPO', title: 'Equipo médico', color: 'info' },
  { value: 'INSUMO', title: 'Insumos', color: 'secondary' },
  { value: 'AMBOS', title: 'Equipo e insumos', color: 'success' },
] as const

export function surte (s: string) {
  return SURTE.find(x => x.value === s) ?? { value: s, title: s, color: 'surface-variant' }
}

export interface Proveedor {
  id: string
  nombre: string
  surte: Surte
  contacto: string
  telefono: string
  correo: string
  equipos: number // equipos activos ligados
  insumos: number // insumos activos ligados
  creadoEn: string
  actualizadoEn: string
}

export interface DatosProveedor {
  nombre: string
  surte: Surte | null
  contacto: string
  telefono: string
  correo: string
}

const ruta = '/proveedores'
const base = crearRecurso<Proveedor, DatosProveedor>(ruta)

// Solo los que surten ese tipo (o ambos), para los selects de equipo e insumo.
function listarQueSurten (tipo: 'EQUIPO' | 'INSUMO') {
  return (p: ParametrosListado): Promise<Pagina<Proveedor>> => {
    const qs = new URLSearchParams({ page: String(p.page), pageSize: String(p.pageSize), surte: tipo })
    if (p.sort) {
      qs.set('sort', p.sort)
    }
    return apiPagina<Proveedor>(`${ruta}?${qs}`)
  }
}

export const proveedores = { ...base, listarQueSurten }

export function aEnvio (d: DatosProveedor) {
  return {
    nombre: d.nombre.trim(),
    surte: d.surte,
    contacto: d.contacto.trim(),
    telefono: d.telefono.trim(),
    correo: d.correo.trim(),
  }
}

// "2 equipos · 1 insumo" o "Sin registros".
export function ligados (p: Pick<Proveedor, 'equipos' | 'insumos'>) {
  const partes: string[] = []
  if (p.equipos > 0) {
    partes.push(`${p.equipos} ${p.equipos === 1 ? 'equipo' : 'equipos'}`)
  }
  if (p.insumos > 0) {
    partes.push(`${p.insumos} ${p.insumos === 1 ? 'insumo' : 'insumos'}`)
  }
  return partes.length > 0 ? partes.join(' · ') : 'Sin registros'
}
