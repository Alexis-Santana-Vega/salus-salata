import { crearRecurso } from './recursos'

// Lista cerrada de unidades (igual al CHECK de la base y al oneof del back).
export const UNIDADES = [
  { value: 'PIEZA', title: 'Pieza' },
  { value: 'CAJA', title: 'Caja' },
  { value: 'PAQUETE', title: 'Paquete' },
] as const

export function nombreUnidad (u: string) {
  return UNIDADES.find(x => x.value === u)?.title ?? u
}

export interface Insumo {
  id: string
  clave: string
  descripcion: string
  unidad: string
  precio: number
  codigoBarras: string
  stockActual: number
  stockMinimo: number
  apartado: number // piezas apartadas por cirugías programadas que aún no inician la entrega
  disponible: number // stockActual − apartado
  bajoMinimo: boolean
  creadoEn: string
  actualizadoEn: string
}

// En el formulario los números son texto; se convierten al enviar.
export interface DatosInsumo {
  clave: string
  descripcion: string
  unidad: string | null
  precio: string
  codigoBarras: string
  stockActual: string
  stockMinimo: string
  apartado: number // solo lectura
}

// Un back sin apartado manda todo el stock como disponible.
function normalizar (n: Insumo): Insumo {
  const apartado = n.apartado ?? 0
  return { ...n, apartado, disponible: n.disponible ?? n.stockActual - apartado }
}

const base = crearRecurso<Insumo, DatosInsumo>('/insumos')

export const insumos: typeof base = {
  ...base,
  listar: p => base.listar(p).then(r => ({ ...r, data: (r.data ?? []).map(n => normalizar(n)) })),
  obtener: id => base.obtener(id).then(n => normalizar(n)),
  crear: d => base.crear(d).then(n => normalizar(n)),
  actualizar: (id, d) => base.actualizar(id, d).then(n => normalizar(n)),
}

export function aEnvio (d: DatosInsumo) {
  const num = (s: string) => (s.trim() === '' ? null : Number(s))
  const { apartado: _apartado, ...resto } = d
  return { ...resto, precio: num(d.precio), stockActual: num(d.stockActual), stockMinimo: num(d.stockMinimo) }
}
