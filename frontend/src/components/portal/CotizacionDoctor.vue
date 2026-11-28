<!--
  Cotización de una cirugía para el Doctor (mock: SeguimientoDoctor ›
  Cotización inicial): conceptos con cantidad e importe, sin costo por hora.
  Con la final (al cerrar la devolución), muestra ambas columnas.
-->
<template>
  <v-card class="h-100">
    <v-card-item>
      <div class="d-flex flex-wrap align-center justify-space-between ga-2">
        <h2 class="text-title-large font-weight-semibold">{{ final ? 'Cotización final' : 'Cotización inicial' }}</h2>

        <div v-if="final" class="d-flex flex-wrap align-center ga-4">
          <span class="text-body-medium text-text-muted">Inicial {{ moneda(inicial.total) }}</span>
          <span class="text-headline-small font-weight-semibold text-primary">{{ moneda(final.total) }} MXN</span>
        </div>

        <span v-else class="text-headline-small font-weight-semibold text-primary">{{ moneda(inicial.total) }} MXN</span>
      </div>
    </v-card-item>

    <v-card-text v-if="filas.length === 0">
      <p class="text-body-medium text-text-muted">Sin conceptos: la cirugía no lleva equipo ni insumos.</p>
    </v-card-text>

    <v-table v-else>
      <thead>
        <tr>
          <th>Concepto</th>
          <th class="text-end">Cantidad</th>
          <th class="text-end">{{ final ? 'Inicial' : 'Importe' }}</th>
          <th v-if="final" class="text-end">Final</th>
        </tr>
      </thead>

      <tbody>
        <tr v-for="(f, i) in filas" :key="i">
          <td>{{ f.descripcion }}</td>
          <td class="text-end text-text-secondary">{{ f.cantidad }}</td>
          <td class="text-end">{{ f.inicial == null ? '—' : moneda(f.inicial) }}</td>
          <td v-if="final" class="text-end">{{ f.final == null ? '—' : moneda(f.final) }}</td>
        </tr>

        <tr>
          <td class="font-weight-semibold" colspan="2">Total</td>
          <td class="text-end font-weight-semibold">{{ moneda(inicial.total) }}</td>
          <td v-if="final" class="text-end font-weight-semibold">{{ moneda(final.total) }}</td>
        </tr>
      </tbody>
    </v-table>

    <v-card-text>
      <p class="text-body-small text-text-muted">
        {{ final
          ? 'La final descuenta las piezas que regresaron y suma los gastos cobrables.'
          : 'La final se ajusta al recoger el material: se descuenta lo que no se usó.' }}
      </p>
    </v-card-text>
  </v-card>
</template>

<script lang="ts" setup>
  import type { ConceptoDoctor, CotizacionDoctor } from '@/services/portal'
  import { computed } from 'vue'
  import { entero, moneda, piezas } from '@/utils/formato'

  const props = defineProps<{ inicial: CotizacionDoctor, final: CotizacionDoctor | null }>()

  const cantidad = (c: ConceptoDoctor) => (c.unidad === 'HORA' ? `${entero(c.cantidad)} h` : piezas(c.cantidad))

  // Con la final, se emparejan los conceptos por descripción (la final puede
  // traer gastos que la inicial no tenía).
  const filas = computed(() => {
    if (!props.final) {
      return props.inicial.conceptos.map(c => ({ descripcion: c.descripcion, cantidad: cantidad(c), inicial: c.importe as number | null, final: null as number | null }))
    }
    const restantes = [...props.final.conceptos]
    const xs = props.inicial.conceptos.map(c => {
      const i = restantes.findIndex(f => f.descripcion === c.descripcion)
      const f = i === -1 ? undefined : restantes.splice(i, 1)[0]
      return { descripcion: c.descripcion, cantidad: cantidad(f ?? c), inicial: c.importe as number | null, final: f ? f.importe : null }
    })
    for (const f of restantes) {
      xs.push({ descripcion: f.descripcion, cantidad: cantidad(f), inicial: null, final: f.importe })
    }
    return xs
  })
</script>
