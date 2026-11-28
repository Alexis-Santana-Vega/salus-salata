<!--
  Indicador del dashboard (mock: Main › Indicadores). Card de métrica propia:
  etiqueta en mayúsculas con su icono, número grande con su unidad, una línea
  de contexto y la gráfica en el slot. Con `to` toda la card lleva a su módulo;
  el slot `lista` va fuera del texto para filas con enlace propio.
-->
<template>
  <v-card class="h-100" :to="to">
    <v-card-text class="d-flex flex-column ga-2">
      <div class="d-flex justify-space-between align-center ga-2">
        <span class="text-label-medium text-uppercase text-text-muted">{{ etiqueta }}</span>
        <v-avatar color="surface-light" size="36"><v-icon :icon="icono" size="18" /></v-avatar>
      </div>

      <div v-if="valor !== undefined" class="d-flex flex-wrap align-baseline ga-2">
        <span class="text-headline-large font-weight-semibold">{{ valor }}</span>
        <span v-if="unidad" class="text-body-medium text-text-muted">{{ unidad }}</span>
      </div>

      <span v-if="contexto" class="text-body-medium text-text-muted">{{ contexto }}</span>

      <slot />
    </v-card-text>

    <slot name="lista" />
  </v-card>
</template>

<script lang="ts" setup>
  defineProps<{
    etiqueta: string
    icono: string
    valor?: string | number
    unidad?: string
    contexto?: string
    to?: string
  }>()
</script>
