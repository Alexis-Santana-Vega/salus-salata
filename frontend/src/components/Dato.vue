<!--
  Valor de una celda o ficha: si no hay dato muestra un texto tenue
  ("Sin teléfono", "Sin fecha"…) en lugar de un guion.
-->
<template>
  <span v-if="tiene">{{ valor }}</span>
  <span v-else class="text-disabled">{{ vacio }}</span>
</template>

<script lang="ts" setup>
  import { computed } from 'vue'

  const props = withDefaults(defineProps<{ valor?: string | number | null, vacio?: string }>(), { vacio: 'Sin dato' })

  const tiene = computed(() => props.valor !== undefined && props.valor !== null && props.valor !== '')
</script>
