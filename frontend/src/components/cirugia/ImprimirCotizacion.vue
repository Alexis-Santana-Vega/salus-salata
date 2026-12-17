<!--
  Botón "Imprimir cotización" y su hoja (docs/09 › Historial y cotización
  imprimible): logo, folio, hospital, doctor, procedimiento, fecha y horario,
  renglones (equipo, insumos y gastos cobrables) y total; la final si ya
  existe, si no la inicial. La hoja solo existe mientras se imprime y el
  navegador ofrece "Guardar como PDF". Los estilos de impresión (siempre en
  blanco y negro) están en styles/cotizacion.scss.
  Uso: `cirugia` en la ficha (con el cálculo de cada renglón) o `mi-cirugia`
  en el portal del Doctor (solo lo que él ve: sin costo por hora).
-->
<template>
  <btn-secundario prepend-icon="$imprimir" @click="imprimir">Imprimir cotización</btn-secundario>

  <teleport v-if="hoja" to="body">
    <div class="hoja-cotizacion">
      <header class="cotizacion__cabecera">
        <img ref="logoRef" alt="Salus Salata" class="cotizacion__logo" :src="logo">

        <div class="cotizacion__titulo">
          <h1>{{ hoja.titulo }}</h1>
          <p>Folio {{ hoja.folio }}</p>
          <p>Emitida el {{ hoja.emitida }}</p>
        </div>
      </header>

      <dl class="cotizacion__datos">
        <div v-for="d in hoja.datos" :key="d.etiqueta">
          <dt>{{ d.etiqueta }}</dt>
          <dd>{{ d.valor }}</dd>
        </div>
      </dl>

      <table class="cotizacion__tabla">
        <thead>
          <tr>
            <th>Concepto</th>
            <th>{{ hoja.columna }}</th>
            <th class="cotizacion__importe">Importe</th>
          </tr>
        </thead>

        <tbody>
          <tr v-if="hoja.renglones.length === 0">
            <td colspan="3">Sin conceptos</td>
          </tr>

          <tr v-for="(r, i) in hoja.renglones" :key="i">
            <td>{{ r.concepto }}</td>
            <td>{{ r.cantidad }}</td>
            <td class="cotizacion__importe">{{ moneda(r.importe) }}</td>
          </tr>
        </tbody>

        <tfoot>
          <tr>
            <td colspan="2">Total</td>
            <td class="cotizacion__importe">{{ moneda(hoja.total) }} MXN</td>
          </tr>
        </tfoot>
      </table>

      <p class="cotizacion__nota">{{ hoja.nota }}</p>
    </div>
  </teleport>
</template>

<script lang="ts" setup>
  import type { MiCirugia } from '@/services/portal'
  import type { Direccion } from '@/utils/direccion'
  import { nextTick, onBeforeUnmount, shallowRef, useTemplateRef } from 'vue'
  import logo from '@/assets/logo-claro.webp'
  import { calculo, type Cirugia } from '@/services/cirugias'
  import { direccionCompleta } from '@/utils/direccion'
  import { fechaHora, fechaLarga, hora, horario, moneda, piezas } from '@/utils/formato'

  const props = defineProps<{ cirugia?: Cirugia, miCirugia?: MiCirugia }>()

  interface Hoja {
    titulo: string
    folio: string
    emitida: string
    datos: { etiqueta: string, valor: string }[]
    columna: string
    renglones: { concepto: string, cantidad: string, importe: number }[]
    total: number
    nota: string
  }

  const CLASE = 'imprimiendo-cotizacion'
  const hoja = shallowRef<Hoja | null>(null)
  const logoRef = useTemplateRef<HTMLImageElement>('logoRef')

  // La dirección puede llegar como texto o como objeto.
  function textoDireccion (d: unknown) {
    if (!d) {
      return ''
    }
    return typeof d === 'string' ? d : direccionCompleta(d as Direccion)
  }

  function nota (final: boolean) {
    return final
      ? 'Cotización final: descuenta los insumos que regresaron y suma los gastos cobrables.'
      : 'Cotización inicial: la final descuenta los insumos que regresen.'
  }

  function armar (): Hoja | null {
    const emitida = fechaHora(new Date().toISOString())
    const c = props.cirugia
    if (c) {
      const final = c.cotizacionFinal
      const k = final ?? c.cotizacionInicial
      return {
        titulo: final ? 'Cotización final' : 'Cotización inicial',
        folio: c.folio,
        emitida,
        datos: [
          { etiqueta: 'Hospital', valor: [c.hospital.nombre, textoDireccion(c.hospital.direccion)].filter(Boolean).join(' · ') },
          { etiqueta: 'Doctor', valor: c.doctor.nombre },
          { etiqueta: 'Procedimiento', valor: c.procedimiento.nombre },
          { etiqueta: 'Fecha', valor: fechaLarga(c.fecha) },
          { etiqueta: 'Horario de la cirugía', valor: horario(c.inicio, c.fin) },
          { etiqueta: 'Entrega → devolución en hospital', valor: `${hora(c.entrega)} → ${hora(c.devolucion)} · se cobran ${c.horasCobro} h` },
        ],
        columna: 'Cálculo',
        renglones: k.conceptos.map(x => ({
          concepto: x.descripcion,
          cantidad: x.tipo === 'GASTO' ? 'Servicio' : calculo(x, moneda, c.horasCobro),
          importe: x.importe,
        })),
        total: k.total,
        nota: nota(!!final),
      }
    }
    const m = props.miCirugia
    if (m) {
      const final = m.cotizacionFinal
      const k = final ?? m.cotizacionInicial
      return {
        titulo: final ? 'Cotización final' : 'Cotización inicial',
        folio: m.folio,
        emitida,
        datos: [
          { etiqueta: 'Hospital', valor: [m.hospital.nombre, m.hospital.direccion].filter(Boolean).join(' · ') },
          { etiqueta: 'Doctor', valor: m.doctor ?? '' },
          { etiqueta: 'Procedimiento', valor: m.procedimiento },
          { etiqueta: 'Fecha', valor: fechaLarga(m.fecha) },
          { etiqueta: 'Horario de la cirugía', valor: horario(m.inicio, m.fin) },
          { etiqueta: 'Entrega → devolución en hospital', valor: `${hora(m.entrega)} → ${hora(m.devolucion)}` },
        ].filter(d => d.valor !== ''),
        columna: 'Cantidad',
        renglones: k.conceptos.map(x => ({
          concepto: x.descripcion,
          cantidad: x.unidad === 'SERVICIO' ? 'Servicio' : (x.unidad === 'HORA' ? `${x.cantidad} h` : piezas(x.cantidad)),
          importe: x.importe,
        })),
        total: k.total,
        nota: nota(!!final),
      }
    }
    return null
  }

  function limpiar () {
    document.body.classList.remove(CLASE)
    window.removeEventListener('afterprint', limpiar)
    hoja.value = null
  }

  // Pinta la hoja y abre el diálogo de impresión; se quita al terminar.
  async function imprimir () {
    limpiar()
    hoja.value = armar()
    if (!hoja.value) {
      return
    }
    await nextTick()
    // El logo debe estar cargado antes de abrir el diálogo de impresión.
    await logoRef.value?.decode().catch(() => undefined)
    document.body.classList.add(CLASE)
    window.addEventListener('afterprint', limpiar)
    window.print()
  }

  onBeforeUnmount(limpiar)
</script>
