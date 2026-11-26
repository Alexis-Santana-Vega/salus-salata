<!--
  Card de métrica (mock: Disponibilidad › Resumen por estado; guía 05 › Cards
  de métricas). Componente propio permitido: fondo pastel del color del tema
  con el texto del mismo tono, etiqueta, número grande y una línea de contexto.
-->
<template>
  <v-card class="h-100" :color="color" variant="tonal">
    <v-card-text class="d-flex flex-column">
      <span class="text-label-large">{{ etiqueta }}</span>
      <span class="text-headline-large font-weight-semibold">{{ valor }}</span>
      <span v-if="contexto" class="text-body-small">{{ contexto }}</span>
    </v-card-text>
  </v-card>
</template>

<script lang="ts" setup>
  defineProps<{
    etiqueta: string
    valor: string | number
    contexto?: string
    color: string // color del tema (success, info, transito…)
  }>()
</script>
