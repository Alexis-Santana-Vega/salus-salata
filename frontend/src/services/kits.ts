import { aEnvioFilas, type ElementoPlantilla, type FilaPlantilla } from './plantillas'
import { crearRecurso } from './recursos'

export interface Kit {
  id: string
  clave: string // KIT-001, la genera el sistema
  nombre: string
  numElementos: number
  elementos?: ElementoPlantilla[] // solo en el detalle
  creadoEn: string
  actualizadoEn: string
}

export interface DatosKit {
  nombre: string
  elementos: FilaPlantilla[]
}

export const kits = crearRecurso<Kit, DatosKit>('/kits')

export function aEnvioKit (d: DatosKit) {
  return { nombre: d.nombre, elementos: aEnvioFilas(d.elementos) }
}
