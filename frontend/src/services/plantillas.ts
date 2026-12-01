/**
 * Plantillas de material (docs/09 §18): la del procedimiento y la de cada kit
 * son la misma lista de renglones, cada uno un modelo de equipo o un insumo
 * con su cantidad.
 */

export type TipoElemento = 'EQUIPO' | 'INSUMO'

export interface ElementoPlantilla {
  tipo: TipoElemento
  equipoId: string | null
  insumoId: string | null
  clave: string
  nombre: string // nombre del equipo o descripción del insumo
  cantidad: number
  activo: boolean // false: dado de baja (no se precarga al programar)
}

// Renglón en el formulario (cantidad como número del v-number-input).
export interface FilaPlantilla {
  fila: number
  tipo: TipoElemento
  id: string | null
  cantidad: number | null
  // Lo que ya venía guardado: sirve de opción aunque no esté en la primera página del catálogo.
  clave?: string
  nombre?: string
  activo?: boolean
}

// Topes iguales al back: el equipo, como en una cirugía; el insumo, en piezas.
export const MAX_ELEMENTOS = 100
export const MAX_CANTIDAD: Record<TipoElemento, number> = { EQUIPO: 20, INSUMO: 9999 }

let filas = 0
export function nuevaFila (tipo: TipoElemento, f: Partial<FilaPlantilla> = {}): FilaPlantilla {
  return { fila: ++filas, tipo, id: null, cantidad: 1, ...f }
}

export function aFilas (els: ElementoPlantilla[] | undefined): FilaPlantilla[] {
  return (els ?? []).map(e => nuevaFila(e.tipo, {
    id: e.equipoId ?? e.insumoId, cantidad: e.cantidad, clave: e.clave, nombre: e.nombre, activo: e.activo,
  }))
}

export function aEnvioFilas (fs: FilaPlantilla[]) {
  return fs.map(f => ({
    equipoId: f.tipo === 'EQUIPO' ? f.id : null,
    insumoId: f.tipo === 'INSUMO' ? f.id : null,
    cantidad: Number(f.cantidad),
  }))
}

// "1 elemento", "3 elementos"; '' sin elementos (la celda muestra su texto vacío).
export function textoElementos (n: number) {
  if (n === 0) {
    return ''
  }
  return n === 1 ? '1 elemento' : `${n.toLocaleString('es-MX')} elementos`
}
