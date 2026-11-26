import { crearRecurso } from './recursos'

export interface Procedimiento {
  id: string
  nombre: string
  duracionHoras: number | null // duración típica (2.1), entero 1–24
  creadoEn: string
  actualizadoEn: string
}

// En el formulario la duración es texto; se convierte al enviar.
export interface DatosProcedimiento {
  nombre: string
  duracionHoras: string
}

export const procedimientos = crearRecurso<Procedimiento, DatosProcedimiento>('/procedimientos')

export function aEnvio (d: DatosProcedimiento) {
  const t = d.duracionHoras.trim()
  return { nombre: d.nombre, duracionHoras: t === '' ? null : Number(t) }
}
