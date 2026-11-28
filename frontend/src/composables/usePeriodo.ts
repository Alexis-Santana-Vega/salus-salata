/**
 * Periodo de una agenda (Día, Semana o Mes) guardado en la query de la URL
 * (?vista=semana&fecha=AAAA-MM-DD) para volver igual: rango que se pide al
 * back, texto del periodo y anterior / hoy / siguiente. Lo usan la agenda de
 * SALUS y la del Doctor; cada una dice qué vistas ofrece.
 */
import type { LocationQueryRaw } from 'vue-router'
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fechaLarga, finDeMes, hoyISO, lunesDe, mesAnio, periodo, sumarDias } from '@/utils/formato'

export type Vista = 'dia' | 'semana' | 'mes'

export const NOMBRE_VISTA: Record<Vista, string> = { dia: 'Día', semana: 'Semana', mes: 'Mes' }
export const VACIO_PERIODO: Record<Vista, string> = { dia: 'este día', semana: 'esta semana', mes: 'este mes' }

// Lo mínimo que una agenda necesita de cada cirugía.
export interface CirugiaDelPeriodo { fecha: string, entrega: string }

// Lo que pinta CalendarioCirugias de cada cirugía.
export interface CirugiaCalendario extends CirugiaDelPeriodo {
  id: string
  folio: string
  estado: string
  procedimiento: string
  hospital: string
  inicio: string // HH:MM
  fin: string
  devolucion: string
}

export function usePeriodo (vistas: Vista[], porDefecto: Vista = 'semana') {
  const route = useRoute()
  const router = useRouter()
  const hoy = hoyISO()

  function texto (k: string) {
    const v = route.query[k]
    return typeof v === 'string' && v !== '' ? v : null
  }

  const vista = computed<Vista>(() => {
    const v = texto('vista') as Vista | null
    return v && vistas.includes(v) ? v : porDefecto
  })

  const fechaRef = computed(() => {
    const f = texto('fecha')
    return f && /^\d{4}-\d{2}-\d{2}$/.test(f) && !Number.isNaN(Date.parse(f)) ? f : hoy
  })

  // Cambia la query sin apilar historial; undefined quita la clave.
  function irA (cambios: LocationQueryRaw) {
    const query: LocationQueryRaw = { ...route.query, ...cambios }
    for (const k of Object.keys(query)) {
      if ([undefined, null, ''].includes(query[k] as string | null | undefined)) {
        delete query[k]
      }
    }
    router.replace({ query })
  }

  const vistaElegida = computed({
    get: () => vista.value,
    set: (v: Vista) => irA({ vista: v === porDefecto ? undefined : v }),
  })

  // Rango que se pide al back. Mes: del lunes de la primera semana al domingo
  // de la última (máximo 42 días).
  const rango = computed(() => {
    const f = fechaRef.value
    if (vista.value === 'dia') {
      return { desde: f, hasta: f }
    }
    if (vista.value === 'semana') {
      const desde = lunesDe(f)
      return { desde, hasta: sumarDias(desde, 6) }
    }
    return { desde: lunesDe(`${f.slice(0, 7)}-01`), hasta: sumarDias(lunesDe(finDeMes(f)), 6) }
  })

  const esHoy = computed(() => hoy >= rango.value.desde && hoy <= rango.value.hasta
    && (vista.value !== 'mes' || hoy.slice(0, 7) === fechaRef.value.slice(0, 7)))

  const textoPeriodo = computed(() => {
    if (vista.value === 'dia') {
      return fechaLarga(rango.value.desde)
    }
    if (vista.value === 'semana') {
      return periodo(rango.value.desde, rango.value.hasta)
    }
    return mesAnio(fechaRef.value)
  })

  function mover (paso: number) {
    const f = fechaRef.value
    if (vista.value === 'mes') {
      const d = new Date(`${f.slice(0, 7)}-01T00:00:00Z`)
      d.setUTCMonth(d.getUTCMonth() + paso)
      irA({ fecha: d.toISOString().slice(0, 10) })
      return
    }
    irA({ fecha: sumarDias(f, paso * (vista.value === 'dia' ? 1 : 7)) })
  }

  // Cirugías del periodo visible (en Mes, solo las del mes), por entrega.
  function delPeriodo<T extends CirugiaDelPeriodo> (items: T[]) {
    const xs = items.filter(c => vista.value !== 'mes' || c.fecha.slice(0, 7) === fechaRef.value.slice(0, 7))
    xs.sort((a, b) => (a.fecha + a.entrega).localeCompare(b.fecha + b.entrega))
    return xs
  }

  return { hoy, texto, vista, vistaElegida, fechaRef, rango, esHoy, textoPeriodo, irA, mover, delPeriodo }
}
