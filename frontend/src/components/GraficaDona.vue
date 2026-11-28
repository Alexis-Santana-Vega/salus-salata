<!--
  Dona simple (mock: Main › Equipos por estado). SVG con los colores del tema
  (clase text-<color> + currentColor), total al centro y leyenda a un lado.
  Accesible: role="img" con la descripción completa y un <title> por segmento.
-->
<template>
  <div class="d-flex flex-wrap align-center ga-4">
    <svg
      :aria-label="descripcion"
      height="104"
      role="img"
      viewBox="0 0 104 104"
      width="104"
    >
      <g fill="none" stroke-width="14" transform="rotate(-90 52 52)">
        <circle
          class="text-surface-light"
          cx="52"
          cy="52"
          r="40"
          stroke="currentColor"
        />

        <circle
          v-for="s in arcos"
          :key="s.etiqueta"
          :class="`text-${s.color}`"
          cx="52"
          cy="52"
          r="40"
          stroke="currentColor"
          :stroke-dasharray="`${s.largo} ${CIRCUNFERENCIA}`"
          :stroke-dashoffset="-s.inicio"
        >
          <title>{{ s.etiqueta }}: {{ s.valor }}</title>
        </circle>
      </g>

      <text
        fill="currentColor"
        font-size="22"
        font-weight="600"
        text-anchor="middle"
        x="52"
        y="54"
      >{{ total }}</text>

      <text
        class="text-text-muted"
        fill="currentColor"
        font-size="10"
        text-anchor="middle"
        x="52"
        y="70"
      >{{ etiquetaTotal }}</text>
    </svg>

    <div aria-hidden="true" class="d-flex flex-column ga-2 text-body-medium">
      <span v-for="s in visibles" :key="s.etiqueta" class="d-flex align-center ga-2">
        <v-sheet :color="s.color" height="10" rounded="sm" width="10" />
        {{ s.etiqueta }}
        <strong>{{ s.valor }}</strong>
      </span>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed } from 'vue'

  export interface Segmento { etiqueta: string, valor: number, color: string }

  const props = defineProps<{
    segmentos: Segmento[]
    total: number
    etiquetaTotal: string
  }>()

  const CIRCUNFERENCIA = 2 * Math.PI * 40

  // Solo los segmentos con valor (la leyenda tampoco muestra ceros).
  const visibles = computed(() => props.segmentos.filter(s => s.valor > 0))

  const arcos = computed(() => {
    const suma = visibles.value.reduce((t, s) => t + s.valor, 0)
    let inicio = 0
    return visibles.value.map(s => {
      const largo = suma > 0 ? s.valor / suma * CIRCUNFERENCIA : 0
      const arco = { ...s, largo, inicio }
      inicio += largo
      return arco
    })
  })

  const descripcion = computed(() => visibles.value.length > 0
    ? `${props.total} ${props.etiquetaTotal}: ${visibles.value.map(s => `${s.valor} ${s.etiqueta.toLocaleLowerCase('es-MX')}`).join(', ')}`
    : `Sin ${props.etiquetaTotal}`)
</script>
