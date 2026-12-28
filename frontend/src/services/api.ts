/**
 * Cliente HTTP de la API. Único lugar que habla con el backend.
 *
 * - Mismo origen: `/api/v1` (nginx en Docker, el proxy de Vite en desarrollo).
 * - El token de acceso viaja en `Authorization` y vive solo en memoria.
 * - Ante un 401 renueva la sesión UNA vez (una sola renovación a la vez,
 *   compartida por todas las peticiones) y reintenta.
 */
import { useConexionStore } from '@/stores/conexion'

const BASE = '/api/v1'

export interface DetalleCampo { field: string, message: string }

// Error de la API ya normalizado. `mensaje` es apto para mostrar al usuario.
export class ApiError extends Error {
  constructor (
    public status: number,
    public code: string,
    public mensaje: string,
    public detalles: DetalleCampo[] = [],
  ) {
    super(code)
  }
}

// Página de error que corresponde a un fallo al cargar una vista. Sin
// respuesta del servidor (status 0) no hay página: lo cubren el aviso de
// conexión y el estado vacío con Reintentar de cada vista.
export type CodigoError = '404' | '403' | '500' | '503'

export function codigoPagina (e: unknown): CodigoError | null {
  if (!(e instanceof ApiError) || e.status === 0) {
    return null
  }
  if ([403, 404, 503].includes(e.status)) {
    return String(e.status) as CodigoError
  }
  return e.status >= 500 ? '500' : null
}

// Fallo que no dice nada de los datos ni de la sesión: sin respuesta del
// servidor, límite de peticiones o error del servidor. Se reintenta igual.
export function esPasajero (e: ApiError) {
  return e.status === 0 || e.status === 429 || e.status >= 500
}

interface Hooks {
  token: () => string | null
  renovar: () => Promise<boolean>
}
let hooks: Hooks = { token: () => null, renovar: async () => false }

// El store de sesión se registra aquí (evita una dependencia circular).
export function configurarApi (h: Hooks) {
  hooks = h
}

let renovando: Promise<boolean> | null = null

// Renovación compartida: si varias peticiones reciben 401 a la vez, todas
// esperan la misma promesa (dos renovaciones simultáneas parecen robo).
function renovarUnaVez () {
  renovando ??= hooks.renovar().finally(() => {
    renovando = null
  })
  return renovando
}

interface Opciones {
  metodo?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE'
  cuerpo?: unknown
  sinRenovar?: boolean // para /auth/*: no reintentar con refresh
  completa?: boolean // devuelve {data, meta} en lugar de solo data (listados)
  formulario?: FormData // cuerpo multipart (subida de archivos); el navegador pone el Content-Type
  binario?: boolean // devuelve el Blob de la respuesta (imágenes)
}

export async function api<T> (ruta: string, op: Opciones = {}): Promise<T> {
  const enviar = () => {
    const headers: Record<string, string> = { Accept: 'application/json' }
    const token = hooks.token()
    if (token) {
      headers.Authorization = `Bearer ${token}`
    }
    if (op.cuerpo !== undefined) {
      headers['Content-Type'] = 'application/json'
    }
    if (op.binario) {
      headers.Accept = 'image/*'
    }
    return fetch(BASE + ruta, {
      method: op.metodo ?? 'GET',
      headers,
      body: op.formulario ?? (op.cuerpo === undefined ? undefined : JSON.stringify(op.cuerpo)),
      credentials: 'same-origin', // la cookie del refresh solo viaja en /api/v1/auth
    })
  }

  const conexion = useConexionStore()
  let res: Response
  try {
    res = await enviar()
    if (res.status === 401 && !op.sinRenovar && hooks.token() && await renovarUnaVez()) {
      res = await enviar()
    }
  } catch (error_) {
    // La renovación falló por algo pasajero (p. ej. 429): llega tal cual.
    if (error_ instanceof ApiError) {
      throw error_
    }
    conexion.marcar(false)
    throw new ApiError(0, 'NETWORK_ERROR', 'Sin conexión con el servidor. Reintente.')
  }
  // 502/504: el proxy no alcanza la API (caída o reiniciando).
  if (res.status === 502 || res.status === 504) {
    conexion.marcar(false)
    throw new ApiError(0, 'NETWORK_ERROR', 'Sin conexión con el servidor. Reintente.')
  }
  conexion.marcar(true)

  if (res.status === 204) {
    return undefined as T
  }
  if (op.binario && res.ok) {
    return await res.blob() as T
  }
  const json = await res.json().catch(() => null)
  if (!res.ok) {
    const e = json?.error ?? {}
    // nginx responde 413 sin el JSON de la API.
    const code = e.code ?? (res.status === 413 ? 'PAYLOAD_TOO_LARGE' : 'INTERNAL_ERROR')
    throw new ApiError(res.status, code, mensajeAmigable(code, e.message), e.details ?? [])
  }
  return (op.completa ? json : json?.data) as T
}

/**
 * Traduce el código de la API a un mensaje para el usuario. Para los códigos
 * que ya traen un mensaje pensado para el usuario (validación, credenciales)
 * se usa el del servidor; para el resto, uno genérico propio.
 */
function mensajeAmigable (code?: string, delServidor?: string): string {
  switch (code) {
    case 'INVALID_CREDENTIALS':
    case 'ENLACE_INVALIDO':
    case 'VALIDATION_ERROR':
    case 'TOO_MANY_REQUESTS':
    case 'PASSWORD_CHANGE_REQUIRED': {
      return delServidor ?? 'Datos inválidos. Revíselos.'
    }
    case 'UNAUTHORIZED': {
      return 'Sesión terminada. Inicie sesión.'
    }
    case 'FORBIDDEN': {
      return 'Sin permiso para realizar esta acción.'
    }
    case 'NOT_FOUND': {
      return 'No se encontró el registro.'
    }
    case 'CONFLICT': {
      // El servidor explica el conflicto (duplicado, cirugía que ya no está
      // programada, equipo con reservas, stock insuficiente al iniciar una
      // entrega…), a veces con el folio o el insumo.
      return delServidor ?? 'Ya existe un registro con esos datos.'
    }
    case 'STOCK_INSUFICIENTE': {
      // Entrada o ajuste que no alcanza: el servidor dice lo que hay y lo apartado.
      return delServidor ?? 'No alcanza el stock para ese movimiento.'
    }
    case 'CODIGO_AJENO': {
      // Código leído que no es de la revisión: la página dice cuál y de qué etapa.
      return 'El código no pertenece a esta revisión. Revise la etiqueta o escríbalo de nuevo.'
    }
    case 'FALTAN_REVISAR': {
      return 'Faltan elementos por revisar.'
    }
    case 'CHOQUE': {
      return 'Hay choques de horario con otras cirugías.'
    }
    case 'GASTOS_CERRADOS': {
      return 'La cotización de esta cirugía ya está cerrada: sus gastos ya no se pueden registrar, editar ni borrar.'
    }
    case 'PAYLOAD_TOO_LARGE': {
      return 'El archivo es demasiado grande.'
    }
    case 'SERVICE_UNAVAILABLE': {
      return 'Servicio no disponible. Reintente en unos minutos.'
    }
    default: {
      return 'Algo salió mal. Reintente en unos minutos.'
    }
  }
}

// Listados: misma forma en toda la API ({data, meta}).
export interface Meta { page: number, pageSize: number, total: number }
export interface Pagina<T> { data: T[], meta: Meta }

export function apiPagina<T> (ruta: string): Promise<Pagina<T>> {
  return api<Pagina<T>>(ruta, { completa: true })
}
