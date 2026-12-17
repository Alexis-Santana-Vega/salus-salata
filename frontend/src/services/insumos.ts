import type { Pagina } from './api'
import type { ParametrosListado } from './recursos'
import { api, apiPagina } from './api'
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

// Estado del stock (docs/09 › Inventario): SIN = 0, BAJO < mínimo, OK.
export type EstadoStock = 'SIN' | 'BAJO' | 'OK'

export const ESTADOS_STOCK = [
  { value: 'BAJO', title: 'Bajo mínimo', color: 'warning' },
  { value: 'OK', title: 'OK', color: 'success' },
  { value: 'SIN', title: 'Sin stock', color: 'error' },
] as const

export function estadoStock (e: string) {
  return ESTADOS_STOCK.find(x => x.value === e) ?? { value: e, title: e, color: 'surface-variant' }
}

// Registro de catálogo dentro de otro (si se dio de baja, conserva su nombre).
export interface Ref { id: string, nombre: string }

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
  tipoMaterial: Ref | null
  proveedor: Ref | null
  notas: string | null
  entradas: number // suma de las entradas
  usadas: number // salidas − retornos
  estado: EstadoStock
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
  stockActual: string // solo en el alta; después cambia con entradas y ajustes
  stockMinimo: string
  tipoMaterialId: string | null
  proveedorId: string | null
  notas: string
  apartado: number // solo lectura
}

// Go puede mandar null en lugar de una lista vacía o de un número.
function normalizar (n: Insumo): Insumo {
  const apartado = n.apartado ?? 0
  return {
    ...n,
    apartado,
    disponible: n.disponible ?? n.stockActual - apartado,
    tipoMaterial: n.tipoMaterial ?? null,
    proveedor: n.proveedor ?? null,
    notas: n.notas ?? null,
    entradas: n.entradas ?? 0,
    usadas: n.usadas ?? 0,
  }
}

export interface FiltrosInsumos { estado?: string | null, tipoMaterialId?: string | null }

const ruta = '/insumos'
const enc = encodeURIComponent
const base = crearRecurso<Insumo, DatosInsumo>(ruta)

function listarCon (p: ParametrosListado, f: FiltrosInsumos = {}): Promise<Pagina<Insumo>> {
  const qs = new URLSearchParams({ page: String(p.page), pageSize: String(p.pageSize) })
  // `estado` del API es el de la baja (activos, inactivos, todos); el filtro de stock (SIN, BAJO, OK) va en `stock`.
  const { estado: stock, ...resto } = f
  for (const [k, v] of Object.entries({ q: p.q, sort: p.sort, estado: p.estado, stock, ...resto })) {
    if (typeof v === 'string' && v !== '') {
      qs.set(k, v)
    }
  }
  return apiPagina<Insumo>(`${ruta}?${qs}`).then(r => ({ ...r, data: (r.data ?? []).map(n => normalizar(n)) }))
}

export const insumos = {
  ...base,
  listar: (p: ParametrosListado) => listarCon(p),
  listarCon,
  obtener: (id: string) => base.obtener(id).then(n => normalizar(n)),
  crear: (d: DatosInsumo) => base.crear(d).then(n => normalizar(n)),
  actualizar: (id: string, d: DatosInsumo) => base.actualizar(id, d).then(n => normalizar(n)),
  // Por código de barras o clave (lector o teclado); 404 si no hay uno activo.
  porCodigo: (codigo: string) => api<Insumo>(`${ruta}/por-codigo/${enc(codigo)}`).then(n => normalizar(n)),
  entrada: (id: string, d: { cantidad: number, nota?: string, metodo?: MetodoMovimiento }) =>
    api<Insumo>(`${ruta}/${enc(id)}/entradas`, { metodo: 'POST', cuerpo: d }).then(n => normalizar(n)),
  ajuste: (id: string, d: { cantidad: number, motivo: string }) =>
    api<Insumo>(`${ruta}/${enc(id)}/ajustes`, { metodo: 'POST', cuerpo: d }).then(n => normalizar(n)),
}

// PUT completo: proveedor, tipo y notas siempre viajan (null los quita, nunca "").
// El stock solo va en el alta; en la edición el back lo ignora.
export function aEnvio (d: DatosInsumo) {
  const num = (s: string) => (s.trim() === '' ? null : Number(s))
  const notas = d.notas.trim()
  return {
    descripcion: d.descripcion,
    unidad: d.unidad,
    precio: num(d.precio),
    codigoBarras: d.codigoBarras,
    stockActual: num(d.stockActual),
    stockMinimo: num(d.stockMinimo),
    tipoMaterialId: d.tipoMaterialId || null,
    proveedorId: d.proveedorId || null,
    notas: notas === '' ? null : notas,
  }
}

/*
 * Movimientos de stock (docs/09 › Stock y movimientos): cantidad con signo y
 * el saldo que dejó. Listados por cursor (los más recientes primero).
 */
export type TipoMovimiento = 'ENTRADA' | 'SALIDA' | 'RETORNO' | 'AJUSTE'
export type MetodoMovimiento = 'MANUAL' | 'ESCANEO'

export interface Movimiento {
  id: string
  insumoId: string
  clave: string
  descripcion: string
  tipo: TipoMovimiento
  cantidad: number
  saldo: number
  cirugiaId: string | null
  folio: string | null
  nota: string | null
  metodo?: MetodoMovimiento | null // las entradas dicen si se leyó el código
  fecha: string // instante ISO
  usuario: string
}

export interface PaginaMovimientos {
  data: Movimiento[]
  meta: { pageSize: number, nextCursor: string | null }
}

const NOTA_CARGA_INICIAL = 'Carga inicial'

// Etiqueta y color del tipo; la carga inicial y la entrada por escaneo se
// distinguen de una entrada normal.
export function tipoMovimiento (m: Pick<Movimiento, 'tipo' | 'nota' | 'metodo'>) {
  switch (m.tipo) {
    case 'ENTRADA': {
      if (m.nota === NOTA_CARGA_INICIAL) {
        return { title: 'Entrada · carga inicial', color: 'success' }
      }
      return { title: m.metodo === 'ESCANEO' ? 'Entrada · por escaneo' : 'Entrada', color: 'success' }
    }
    case 'SALIDA': {
      return { title: 'Salida a hospital', color: 'info' }
    }
    case 'RETORNO': {
      return { title: 'Retorno', color: 'secondary' }
    }
    default: {
      return { title: 'Ajuste', color: 'warning' }
    }
  }
}

// Nota visible: la de la carga inicial ya va en el tipo.
export const notaMovimiento = (m: Movimiento) => (m.nota && m.nota !== NOTA_CARGA_INICIAL ? m.nota : '')

// Cantidad con signo ("+10", "−7").
export const conSigno = (n: number) => (n > 0 ? `+${n.toLocaleString('es-MX')}` : `−${Math.abs(n).toLocaleString('es-MX')}`)

function paginaMovimientos (url: string, cursor: string | null, pageSize: number) {
  const qs = new URLSearchParams({ pageSize: String(pageSize) })
  if (cursor) {
    qs.set('cursor', cursor)
  }
  return api<PaginaMovimientos>(`${url}?${qs}`, { completa: true }).then(r => ({ ...r, data: r.data ?? [] }))
}

export const movimientos = {
  delInsumo: (id: string, cursor: string | null, pageSize = 20) => paginaMovimientos(`${ruta}/${enc(id)}/movimientos`, cursor, pageSize),
  ultimos: (pageSize = 5) => paginaMovimientos('/movimientos-insumo', null, pageSize),
}

// Mosaicos del inventario (GET /inventario/resumen).
export interface ResumenInventario {
  insumos: number
  piezas: number
  bajoMinimo: { total: number, claves: string[] }
  sinStock: { total: number, claves: string[] }
  mes: { desde: string, retornadas: number, llevadas: number }
}

export function resumenInventario () {
  return api<ResumenInventario>('/inventario/resumen').then(r => ({
    ...r,
    bajoMinimo: { ...r.bajoMinimo, claves: r.bajoMinimo?.claves ?? [] },
    sinStock: { ...r.sinStock, claves: r.sinStock?.claves ?? [] },
  }))
}
