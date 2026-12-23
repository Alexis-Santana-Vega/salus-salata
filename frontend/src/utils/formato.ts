// Formatos de presentación (es-MX).
const pesos = new Intl.NumberFormat('es-MX', { style: 'currency', currency: 'MXN' })
const enteros = new Intl.NumberFormat('es-MX')

export const moneda = (n: number) => pesos.format(n)
export const entero = (n: number) => enteros.format(n)

// "2026-11-14" → "14 nov 2026"
const fechas = new Intl.DateTimeFormat('es-MX', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })
export const fecha = (iso: string) => fechas.format(new Date(`${iso}T00:00:00Z`))

// 1 → "1 unidad", 3 → "3 unidades"
export const unidades = (n: number) => `${entero(n)} ${n === 1 ? 'unidad' : 'unidades'}`

// Fecha de negocio de hoy en México, "AAAA-MM-DD" (igual que el back).
const hoyMx = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Mexico_City', year: 'numeric', month: '2-digit', day: '2-digit' })
export const hoyISO = () => hoyMx.format(new Date())

// "2026-11-14" → "sábado 14 nov 2026"
const fechasLargas = new Intl.DateTimeFormat('es-MX', { weekday: 'long', day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })
export const fechaLarga = (iso: string) => fechasLargas.format(new Date(`${iso}T00:00:00Z`))

// Fecha y hora de un instante (ISO con zona), en la hora de México.
const instantes = new Intl.DateTimeFormat('es-MX', { day: 'numeric', month: 'short', year: 'numeric', hour: 'numeric', minute: '2-digit', timeZone: 'America/Mexico_City' })
export const fechaHora = (iso: string) => instantes.format(new Date(iso))

// "09:00" → "9:00"
export const hora = (h: string) => h.replace(/^0(\d)/, '$1')

// "14:05" → "2:05 p. m." (campos de hora y su entorno, docs/09 §26)
export function hora12 (h: string) {
  const m = /^(\d{2}):(\d{2})$/.exec(h)
  if (!m) {
    return ''
  }
  const n = Number(m[1])
  return `${n % 12 || 12}:${m[2]} ${n < 12 ? 'a. m.' : 'p. m.'}`
}

// "09:00", "14:20" → "9:00 – 14:20"
export const horario = (desde: string, hasta: string) => `${hora(desde)} – ${hora(hasta)}`

// "HH:MM" → minutos desde la medianoche (null si no es una hora válida).
export function minutos (h: string): number | null {
  const m = /^(\d{2}):(\d{2})$/.exec(h)
  return m ? Number(m[1]) * 60 + Number(m[2]) : null
}

// 320 → "5 h 20 min", 300 → "5 h", 40 → "40 min"
export function duracion (min: number) {
  const h = Math.floor(min / 60)
  const m = min % 60
  return [h > 0 ? `${h} h` : '', m > 0 || h === 0 ? `${m} min` : ''].filter(Boolean).join(' ')
}

// 1 → "1 pieza", 3 → "3 piezas"
export const piezas = (n: number) => `${entero(n)} ${n === 1 ? 'pieza' : 'piezas'}`

// Minutos desde la medianoche → "HH:MM" (null si se pasa del día).
export function aHora (min: number): string | null {
  if (!Number.isInteger(min) || min < 0 || min > 23 * 60 + 59) {
    return null
  }
  return `${String(Math.floor(min / 60)).padStart(2, '0')}:${String(min % 60).padStart(2, '0')}`
}

// Hora de un instante (ISO con zona), en la hora de México: "5:06".
const horasInstante = new Intl.DateTimeFormat('es-MX', { hour: 'numeric', minute: '2-digit', timeZone: 'America/Mexico_City' })
export const horaDe = (iso: string) => horasInstante.format(new Date(iso))

// Suma o resta días a una fecha "AAAA-MM-DD".
export function sumarDias (iso: string, dias: number) {
  const d = new Date(`${iso}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + dias)
  return d.toISOString().slice(0, 10)
}

// Día de la semana de una fecha "AAAA-MM-DD": 0 = lunes … 6 = domingo.
export const diaSemana = (iso: string) => (new Date(`${iso}T00:00:00Z`).getUTCDay() + 6) % 7

// Lunes de la semana (lunes a domingo) de una fecha.
export const lunesDe = (iso: string) => sumarDias(iso, -diaSemana(iso))

// Último día del mes de una fecha: "2026-11-14" → "2026-11-30".
export function finDeMes (iso: string) {
  const d = new Date(`${iso.slice(0, 7)}-01T00:00:00Z`)
  d.setUTCMonth(d.getUTCMonth() + 1, 0)
  return d.toISOString().slice(0, 10)
}

// Partes de una fecha sin puntos de abreviatura ("jue." → "jue").
function partesDe (f: Intl.DateTimeFormat, iso: string) {
  const p: Record<string, string> = {}
  for (const x of f.formatToParts(new Date(`${iso}T00:00:00Z`))) {
    p[x.type] = x.value.replace(/\./g, '')
  }
  return p
}

// "2026-11-05" → "jue 5"
const fmtDiaNum = new Intl.DateTimeFormat('es-MX', { weekday: 'short', day: 'numeric', timeZone: 'UTC' })
export function diaNumero (iso: string) {
  const p = partesDe(fmtDiaNum, iso)
  return `${p.weekday} ${p.day}`
}

// "2026-11-05" → "jue 5 nov"
const fmtDiaCorto = new Intl.DateTimeFormat('es-MX', { weekday: 'short', day: 'numeric', month: 'short', timeZone: 'UTC' })
export function diaCorto (iso: string) {
  const p = partesDe(fmtDiaCorto, iso)
  return `${p.weekday} ${p.day} ${p.month}`
}

// "2026-11-05" → "noviembre de 2026"
const fmtMes = new Intl.DateTimeFormat('es-MX', { month: 'long', year: 'numeric', timeZone: 'UTC' })
export const mesAnio = (iso: string) => fmtMes.format(new Date(`${iso}T00:00:00Z`))

// Periodo legible: "3 al 9 de agosto de 2026", "30 de noviembre al 6 de
// diciembre de 2026" o "28 de diciembre de 2026 al 3 de enero de 2027".
const fmtDiaMes = new Intl.DateTimeFormat('es-MX', { day: 'numeric', month: 'long', timeZone: 'UTC' })
export function periodo (desde: string, hasta: string) {
  const dm = (iso: string) => fmtDiaMes.format(new Date(`${iso}T00:00:00Z`))
  const [a1, a2] = [desde.slice(0, 4), hasta.slice(0, 4)]
  if (a1 !== a2) {
    return `${dm(desde)} de ${a1} al ${dm(hasta)} de ${a2}`
  }
  if (desde.slice(0, 7) === hasta.slice(0, 7)) {
    return `${Number(desde.slice(8))} al ${dm(hasta)} de ${a2}`
  }
  return `${dm(desde)} al ${dm(hasta)} de ${a2}`
}

// ["a", "b", "c"] → "a, b y c"
export function unirY (xs: string[]) {
  return xs.length <= 1 ? (xs[0] ?? '') : `${xs.slice(0, -1).join(', ')} y ${xs.at(-1)}`
}

/** Texto en minúsculas y sin acentos, para comparar búsquedas locales. */
export function sinAcentos (texto: string): string {
  return texto.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()
}
