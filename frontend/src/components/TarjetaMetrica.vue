<!--
  Card de métrica (mock: Disponibilidad › Resumen por estado; guía 05 › Cards
  de métricas). Componente propio permitido: fondo pastel del color del tema
  con el texto del mismo tono, etiqueta, número grande y una línea de contexto.
-->
<template>
  <v-card class="h-100" :color="color" variant="tonal">
    <v-card-text class="d-flex flex-column">
      <span class="text-label-large">{{ etiqueta }}</span>
      <!-- En móvil, los importes largos ($5,050.00) bajan de tamaño en lugar de partirse. -->
      <span class="text-no-wrap" :class="mobile && String(valor).length > 6 ? 'text-headline-small' : 'text-headline-large'">{{ valor }}</span>
      <span v-if="contexto" class="text-body-small">{{ contexto }}</span>
    </v-card-text>
  </v-card>
</template>

<script lang="ts" setup>
  import { useDisplay } from 'vuetify'

  const { mobile } = useDisplay()

  defineProps<{
    etiqueta: string
    valor: string | number
    contexto?: string
    color: string // color del tema (success, info, transito…)
  }>()
</script>
