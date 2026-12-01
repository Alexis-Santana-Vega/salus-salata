/**
 * Pestañas de la página Catálogos (mock: Catálogos). Cada catálogo se agrega
 * aquí al construirse: su ruta, y el texto y destino del botón "Nuevo".
 */
export interface PestanaCatalogo {
  titulo: string
  to: string
  nuevo: { texto: string, to: string }
}

export const pestanasCatalogos: PestanaCatalogo[] = [
  {
    titulo: 'Hospitales',
    to: '/catalogos/hospitales',
    nuevo: { texto: 'Nuevo hospital', to: '/catalogos/hospitales/alta' },
  },
  {
    titulo: 'Doctores',
    to: '/catalogos/doctores',
    nuevo: { texto: 'Nuevo doctor', to: '/catalogos/doctores/alta' },
  },
  {
    titulo: 'Técnicos',
    to: '/catalogos/tecnicos',
    nuevo: { texto: 'Nuevo técnico', to: '/catalogos/tecnicos/alta' },
  },
  {
    titulo: 'Procedimientos',
    to: '/catalogos/procedimientos',
    nuevo: { texto: 'Nuevo procedimiento', to: '/catalogos/procedimientos/alta' },
  },
  {
    titulo: 'Kits',
    to: '/catalogos/kits',
    nuevo: { texto: 'Nuevo kit', to: '/catalogos/kits/alta' },
  },
  {
    titulo: 'Tipos de material',
    to: '/catalogos/tipos-material',
    nuevo: { texto: 'Nuevo tipo de material', to: '/catalogos/tipos-material/alta' },
  },
  {
    titulo: 'Categorías de gasto',
    to: '/catalogos/categorias-gasto',
    nuevo: { texto: 'Nueva categoría de gasto', to: '/catalogos/categorias-gasto/alta' },
  },
]
