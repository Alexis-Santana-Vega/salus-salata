// Dirección de México: se captura calle, números y la colonia del catálogo
// (por su id); C.P., municipio y estado vienen del catálogo SEPOMEX/INEGI.
export interface Direccion {
  calle: string
  numExterior: string
  numInterior: string
  asentamientoId: string | null
  // Solo lectura (los llena el catálogo):
  cp: string
  colonia: string
  municipio: string
  estado: string // abreviatura (HGO)
  estadoNombre: string
}

export function direccionVacia (): Direccion {
  return {
    calle: '', numExterior: '', numInterior: '', asentamientoId: null,
    cp: '', colonia: '', municipio: '', estado: '', estadoNombre: '',
  }
}

// "Pachuca de Soto, HGO" para listados (vacío si no hay datos).
export function ciudad (d: Direccion) {
  return [d.municipio, d.estado].filter(Boolean).join(', ')
}

// "Av. Juárez #120 Int. 3, Centro, Pachuca de Soto, HGO" (vacío si no hay datos).
export function direccionCompleta (d: Direccion) {
  const calle = [d.calle, d.numExterior && `#${d.numExterior}`, d.numInterior && `Int. ${d.numInterior}`].filter(Boolean).join(' ')
  return [calle, d.colonia, d.municipio, d.estado].filter(Boolean).join(', ')
}
