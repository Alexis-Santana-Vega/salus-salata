/**
 * Reglas de validación para `:rules` de Vuetify (sin librerías externas).
 * Cada regla devuelve true o el mensaje para el usuario.
 *
 * Todos los campos de formulario llevan reglas. Son la primera barrera y
 * mejoran la experiencia; la seguridad real está en el backend (valida de
 * nuevo y usa SQL parametrizado) y en Vue (escapa todo lo que se pinta).
 */
export type Regla = (v: unknown) => true | string

const texto = (v: unknown) => (v == null ? '' : String(v))

export const requerido: Regla = v =>
  texto(v).trim().length > 0 || 'Este campo es obligatorio'

export function minimo (n: number): Regla {
  return v =>
    texto(v).length === 0 || [...texto(v)].length >= n || `Mínimo ${n} caracteres`
}

export function maximo (n: number): Regla {
  return v =>
    [...texto(v)].length <= n || `Máximo ${n} caracteres`
}

export const correo: Regla = v =>
  texto(v).length === 0 || /^[^\s@<>]+@[^\s<>@][^\s.<>@]*\.[^\s<>@]+$/.test(texto(v)) || 'Correo inválido'

// Usuario: letras, números, punto, guion y guion bajo (o un correo en el login).
export const usuarioOCorreo: Regla = v =>
  texto(v).length === 0 || /^[\w.@+-]+$/.test(texto(v).trim()) || 'Solo letras, números, punto, guion o @'

// Nombre de usuario nuevo: minúsculas, números, punto, guion y guion bajo; sin espacios.
export const nombreUsuario: Regla = v =>
  texto(v).length === 0 || /^[a-z0-9][a-z0-9._-]*$/.test(texto(v)) || 'Solo minúsculas, números, punto, guion o guion bajo, sin espacios'

// Texto libre: sin etiquetas HTML.
export const textoSeguro: Regla = v =>
  !/[<>]/.test(texto(v)) || 'Sin los caracteres < ni >'

// Mismos límites que el backend (docs/09).
export const contrasena: Regla[] = [requerido, maximo(128)]
export const MIN_CONTRASENA = 12 // misma política del backend (service.MinLargoContrasena)
export const contrasenaNueva: Regla[] = [requerido, minimo(MIN_CONTRASENA), maximo(128)]

// La contraseña no debe contener el usuario ni el correo (misma regla del backend).
export function sinDatosPersonales (v: string, usuario?: string, correo?: string): true | string {
  const baja = v.toLowerCase()
  const contiene = [usuario, correo].some(d => !!d && baja.includes(d.toLowerCase()))
  return !contiene || 'No debe incluir usuario ni correo'
}

// Teléfono opcional: + inicial opcional, dígitos, espacios, guiones o paréntesis (misma regla del back).
export const telefono: Regla = v =>
  texto(v).trim().length === 0 || /^\+?\d[\d ()-]{6,19}$/.test(texto(v).trim()) || 'Teléfono inválido'

// Código postal opcional: exactamente 5 dígitos (misma regla del back).
export const cp: Regla = v =>
  texto(v).trim().length === 0 || /^\d{5}$/.test(texto(v).trim()) || 'El código postal tiene 5 dígitos'

// Opción de una lista cerrada (vacío permitido; para obligatorio, junto con `requerido`).
export function enLista (opciones: readonly { value: string }[]): Regla {
  return v => v == null || v === '' || opciones.some(o => o.value === v) || 'Opción inválida'
}

/*
 * Formatos de texto libre: listas BLANCAS iguales a las del back
 * (backend/internal/handler/reglas.go). Todo lo demás se rechaza, incluidos
 * < > { } [ ] \ ` $ | ^ ~ = * % " ; caracteres de control y emojis.
 */
function formato (re: RegExp, msg: string): Regla {
  return v => texto(v).trim().length === 0 || re.test(texto(v).trim()) || msg
}

// Nombres de personas: letras (con acentos y ñ), espacios, punto, apóstrofo y guion.
export const nombrePersona = formato(/^[\p{L}\p{M}][\p{L}\p{M} .'-]*$/u, 'Solo letras, espacios, punto, apóstrofo o guion')

// Texto general (procedimientos, calles, puestos, nombres de hospital).
export const textoGeneral = formato(/^[\p{L}\p{M}\p{N}][\p{L}\p{M}\p{N} .,#/()'&+°-]*$/u, 'Solo letras, números, espacios y . , # / ( ) \' & + - °')

// Número exterior o interior ("120-B", "S/N").
export const numDomicilio = formato(/^[\p{L}\p{N}][\p{L}\p{N} #/.-]*$/u, 'Solo letras, números, espacios y # / . -')

// Códigos y claves (DOC-001, GTO-001).
export const codigo = formato(/^[A-Z0-9][A-Z0-9-]*$/i, 'Solo letras sin acento, números y guion')

// Número decimal opcional dentro de un rango (latitud, longitud).
export function rango (min: number, max: number, nombre: string): Regla {
  return v => {
    const t = texto(v).trim()
    if (t === '') {
      return true
    }
    const n = Number(t)
    return (/^-?\d+(?:\.\d+)?$/.test(t) && n >= min && n <= max) || `${nombre} entre ${min} y ${max}`
  }
}

// Coordenada opcional (latitud o longitud) en rango y con a lo más 6 decimales
// (NUMERIC(9,6); mismo límite del back: gte/lte + seisdecimales).
export function coordenada (min: number, max: number, nombre: string): Regla {
  return v => {
    const t = texto(v).trim()
    if (t === '') {
      return true
    }
    const n = Number(t)
    return (/^-?\d{1,3}(?:\.\d{1,6})?$/.test(t) && n >= min && n <= max) || `${nombre} entre ${min} y ${max}, hasta 6 decimales`
  }
}

// Latitud y longitud van juntas: si la otra tiene valor, esta también (back: required_with).
export function juntoCon (otra: () => string, mensaje: string): Regla {
  return v => texto(v).trim() !== '' || otra().trim() === '' || mensaje
}

// Archivo de imagen opcional: tipo permitido y tamaño máximo (el back revisa
// además los bytes, no el tipo que dice el navegador).
// Una o varias fotos: cada una del tipo y del tamaño permitidos.
export function imagen (tipos: readonly string[], maxBytes: number): Regla {
  return v => {
    const fotos = (Array.isArray(v) ? v : [v]).filter(Boolean) as File[]
    if (fotos.some(f => !tipos.includes(f.type))) {
      return 'Solo fotos JPEG, PNG o WebP'
    }
    const mb = Math.round(maxBytes / 1024 / 1024)
    return fotos.every(f => f.size <= maxBytes) || (fotos.length > 1 ? `Cada foto debe pesar máximo ${mb} MB` : `La foto pesa más de ${mb} MB`)
  }
}

// Liga opcional: debe ser https://
export const ligaHttps: Regla = v =>
  texto(v).trim().length === 0 || /^https:\/\/[^\s<>"]+$/.test(texto(v).trim()) || 'Liga inválida (https://)'

// Importe en pesos: no negativo y con a lo más 2 decimales (mismo límite del back).
export const dinero: Regla = v => {
  const t = texto(v).trim()
  if (t === '') {
    return true
  }
  return (/^\d{1,10}(?:\.\d{1,2})?$/.test(t)) || 'Importe inválido (máx. 2 decimales)'
}

// Importe mayor a cero (monto de un gasto); el formato lo revisa `dinero`.
export const dineroMayorACero: Regla = v => {
  const t = texto(v).trim()
  return t === '' || Number(t) > 0 || 'El monto debe ser mayor a 0'
}

// Entero no negativo (piezas en stock).
export const enteroPositivo: Regla = v => {
  const t = texto(v).trim()
  return t === '' || (/^\d{1,7}$/.test(t) && Number(t) <= 1_000_000) || 'Entero de 0 a 1,000,000'
}

// Entero mayor a cero (ciclo, purga cada cuántos usos).
export const enteroMayorACero: Regla = v => {
  const t = texto(v).trim()
  return t === '' || (/^\d{1,6}$/.test(t) && Number(t) >= 1 && Number(t) <= 100_000) || 'Entero de 1 a 100,000'
}

// Número de serie opcional: letras sin acento, números y . / - (misma regla del back).
export const serie = formato(/^[A-Z0-9][A-Z0-9./-]*$/i, 'Solo letras sin acento, números y . / -')

// Fecha "AAAA-MM-DD" que no sea posterior a hoy (las ISO se comparan como texto).
export function fechaNoFutura (hoy: string): Regla {
  return v => {
    const t = texto(v).trim()
    return t === '' || (/^\d{4}-\d{2}-\d{2}$/.test(t) && t <= hoy) || 'La fecha no puede ser futura'
  }
}

// Hora "HH:MM" que no sea anterior (o, si `estricta`, igual o anterior) a otra
// hora del mismo formulario. Las horas "HH:MM" se comparan como texto.
export function horaDespuesDe (otra: () => string, mensaje: string, estricta = false): Regla {
  return v => {
    const t = texto(v).trim()
    const o = otra()
    if (t === '' || o === '') {
      return true
    }
    return (estricta ? t > o : t >= o) || mensaje
  }
}

// Fecha "AAAA-MM-DD" que no sea anterior a otra (rango desde/hasta).
export function fechaDesde (otra: () => string | undefined, mensaje: string): Regla {
  return v => {
    const t = texto(v).trim()
    const o = otra() ?? ''
    return t === '' || o === '' || t >= o || mensaje
  }
}

// Entero dentro de un rango (cantidades de una cirugía; mismos topes del back).
export function enteroEntre (min: number, max: number): Regla {
  return v => {
    const t = texto(v).trim()
    return t === '' || (/^\d{1,7}$/.test(t) && Number(t) >= min && Number(t) <= max) || `Entero de ${min.toLocaleString('es-MX')} a ${max.toLocaleString('es-MX')}`
  }
}

// Devolución de horas completas desde la entrega (docs/09 › Horas completas):
// "HH:MM" posterior a la entrega por un múltiplo exacto de 60 minutos.
export function horasCompletasDesde (entrega: () => string): Regla {
  return v => {
    const t = texto(v).trim()
    const e = /^(\d{2}):(\d{2})$/.exec(entrega())
    const d = /^(\d{2}):(\d{2})$/.exec(t)
    if (t === '' || !e) {
      return true
    }
    const diferencia = d ? (Number(d[1]) * 60 + Number(d[2])) - (Number(e[1]) * 60 + Number(e[2])) : -1
    return (diferencia > 0 && diferencia % 60 === 0) || 'Horas completas desde la entrega'
  }
}

// Fecha y hora "AAAA-MM-DDTHH:MM" posterior a otra (rango desde/hasta).
export function fechaHoraDespuesDe (otra: () => string, mensaje: string): Regla {
  return v => {
    const t = texto(v).trim()
    const o = otra()
    return t === '' || o === '' || t > o || mensaje
  }
}

// Disponibilidad calculada fuera del campo (equipo o personal ocupado en el
// horario): `motivo` devuelve '' si está libre o el porqué para el usuario.
export function disponible (motivo: () => string): Regla {
  return () => motivo() || true
}

// Varias opciones de una lista cerrada (autocompletes múltiples).
export function todosEnLista (opciones: () => readonly { value: string }[]): Regla {
  return v => {
    const valores = Array.isArray(v) ? v : []
    const validas = new Set(opciones().map(o => o.value))
    return valores.every(x => validas.has(String(x))) || 'Opción inválida'
  }
}

// Piezas que no pasan del stock actual (null = aún no se sabe el stock).
export function hastaStock (stock: () => number | null, mensaje?: () => string): Regla {
  return v => {
    const s = stock()
    return s == null || v === '' || v == null || Number(v) <= s || mensaje?.() || `Solo hay ${s} en stock`
  }
}

// Entero que no baje de un mínimo calculado (stock que no baje de lo apartado).
export function alMenos (min: () => number, mensaje: string): Regla {
  return v => {
    const t = texto(v).trim()
    return t === '' || !/^\d+$/.test(t) || Number(t) >= min() || mensaje
  }
}
