/**
 * Catálogos de solo nombre con baja lógica (docs/09 › Catálogos simples):
 * tipos de material (ligados: insumos) y categorías de gasto (ligados:
 * gastos). Un mismo listado y formulario para los dos; cada uno declara aquí
 * su ruta y sus textos.
 */
import { crearRecurso, type Recurso } from './recursos'

export interface CatalogoSimple {
  id: string
  nombre: string
  ligados: number // registros activos que lo usan
  creadoEn: string
  actualizadoEn: string
}

export interface DatosCatalogoSimple { nombre: string }

export const tiposMaterial = crearRecurso<CatalogoSimple, DatosCatalogoSimple>('/tipos-material')
export const categoriasGasto = crearRecurso<CatalogoSimple, DatosCatalogoSimple>('/categorias-gasto')

// Textos de cada catálogo (con su género gramatical ya resuelto).
export interface DefinicionCatalogo {
  recurso: Recurso<CatalogoSimple, DatosCatalogoSimple>
  to: string // listado (pestaña de Catálogos)
  singular: string // "tipo de material"
  plural: string
  articulo: 'el' | 'la'
  nuevo: string // "Nuevo tipo de material"
  creado: string // toast del alta
  actualizado: string
  desactivado: string
  ligado: [string, string] // registro que lo usa: singular y plural
  placeholder: string
}

export const catalogosSimples = {
  tiposMaterial: {
    recurso: tiposMaterial,
    to: '/catalogos/tipos-material',
    singular: 'tipo de material',
    plural: 'tipos de material',
    articulo: 'el',
    nuevo: 'Nuevo tipo de material',
    creado: 'Tipo de material dado de alta',
    actualizado: 'Tipo de material actualizado',
    desactivado: 'Tipo de material desactivado',
    ligado: ['insumo', 'insumos'],
    placeholder: 'Sondas',
  },
  categoriasGasto: {
    recurso: categoriasGasto,
    to: '/catalogos/categorias-gasto',
    singular: 'categoría de gasto',
    plural: 'categorías de gasto',
    articulo: 'la',
    nuevo: 'Nueva categoría de gasto',
    creado: 'Categoría de gasto dada de alta',
    actualizado: 'Categoría de gasto actualizada',
    desactivado: 'Categoría de gasto desactivada',
    ligado: ['gasto', 'gastos'],
    placeholder: 'Transporte',
  },
} satisfies Record<string, DefinicionCatalogo>

export type ClaveCatalogo = keyof typeof catalogosSimples

export function ligadosDe (d: DefinicionCatalogo, n: number) {
  return n > 0 ? `${n.toLocaleString('es-MX')} ${n === 1 ? d.ligado[0] : d.ligado[1]}` : 'Sin registros'
}
