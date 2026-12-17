<!--
  Resumen económico de la ficha (mock: Ficha › Resumen económico): cotización
  (inicial o final, ya con los cobrables), gastos ligados y ganancia
  (estimada sin cotización final, neta con ella).
-->
<template>
  <v-card class="h-100">
    <v-card-item>
      <h2 class="text-title-large">Resumen económico</h2>
    </v-card-item>

    <v-list>
      <v-list-item :title="economico.tipo === 'NETA' ? 'Cotización final' : 'Cotización inicial'">
        <template #append>
          <span class="text-body-medium">{{ moneda(economico.cotizacion) }}</span>
        </template>
      </v-list-item>

      <v-list-item title="Gastos ligados">
        <template #append>
          <span class="text-body-medium">{{ moneda(economico.gastos) }}</span>
        </template>
      </v-list-item>

      <v-divider />

      <v-list-item :title="economico.tipo === 'NETA' ? 'Ganancia neta' : 'Ganancia estimada'">
        <template #append>
          <span class="text-headline-small" :class="economico.ganancia < 0 ? 'text-error' : 'text-success'">
            {{ moneda(economico.ganancia) }}
          </span>
        </template>
      </v-list-item>
    </v-list>
  </v-card>
</template>

<script lang="ts" setup>
  import type { Economico } from '@/services/cirugias'
  import { moneda } from '@/utils/formato'

  defineProps<{ economico: Economico }>()
</script>
