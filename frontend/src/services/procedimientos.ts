import { aEnvioFilas, type ElementoPlantilla, type FilaPlantilla } from './plantillas'
import { crearRecurso } from './recursos'

export interface Procedimiento {
  id: string
  nombre: string
  duracionHoras: number | null // duración típica (2.1), entero 1–24
  descripcion: string
  numElementos: number // renglones de la plantilla
  plantilla?: ElementoPlantilla[] // solo en el detalle
  creadoEn: string
  actualizadoEn: string
}

// En el formulario la duración es texto; se convierte al enviar.
export interface DatosProcedimiento {
  nombre: string
  duracionHoras: string
  descripcion: string
  plantilla: FilaPlantilla[]
}

export const procedimientos = crearRecurso<Procedimiento, DatosProcedimiento>('/procedimientos')

export function aEnvio (d: DatosProcedimiento) {
  const t = d.duracionHoras.trim()
  return {
    nombre: d.nombre,
    duracionHoras: t === '' ? null : Number(t),
    descripcion: d.descripcion,
    plantilla: aEnvioFilas(d.plantilla),
  }
}
