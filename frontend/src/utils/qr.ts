/**
 * QR en SVG para las etiquetas de las unidades (docs/09 › Lector de códigos).
 * El contenido es la clave de la unidad. La librería se carga bajo demanda
 * (solo al imprimir) para no inflar el bundle inicial.
 */
import type { EncodeHintType as TipoPista } from '@zxing/library'

export interface Qr {
  lado: number // módulos por lado, con la zona de silencio
  trazo: string // `d` de un <path>: un rectángulo por tramo de módulos oscuros
}

export async function generarQr (texto: string): Promise<Qr> {
  const { BarcodeFormat, EncodeHintType, QRCodeWriter } = await import('@zxing/library')
  const hints = new Map<TipoPista, unknown>([
    [EncodeHintType.MARGIN, 2],
    [EncodeHintType.ERROR_CORRECTION, 'M'],
  ])
  // Tamaño 0: la matriz sale de un módulo por píxel (el SVG escala sin perder nitidez).
  const m = new QRCodeWriter().encode(texto, BarcodeFormat.QR_CODE, 0, 0, hints)
  const lado = m.getWidth()
  let trazo = ''
  for (let y = 0; y < m.getHeight(); y++) {
    let x = 0
    while (x < lado) {
      if (!m.get(x, y)) {
        x++
        continue
      }
      // Tramo horizontal de módulos oscuros seguidos.
      const inicio = x
      while (x < lado && m.get(x, y)) {
        x++
      }
      trazo += `M${inicio} ${y}h${x - inicio}v1h${inicio - x}z`
    }
  }
  return { lado, trazo }
}
