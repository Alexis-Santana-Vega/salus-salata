<!--
  Barras simples (mock: Main › Cirugías esta semana y Stock de insumos). Cada
  barra con el color del tema que le toca, alto proporcional al mayor valor y
  tooltip con su detalle; etiquetas cortas debajo. Accesible: role="img" con
  la descripción que da la página.
-->
<template>
  <div :aria-label="descripcion" class="d-flex flex-column ga-1" role="img">
    <v-sheet class="d-flex align-end ga-2 border-b" color="transparent" :height="alto">
      <v-tooltip v-for="(b, i) in barras" :key="i" location="top" :text="b.detalle">
        <template #activator="{ props: activador }">
          <v-sheet
            v-bind="activador"
            class="flex-1-1-0"
            :color="b.valor > 0 ? b.color : 'surface-light'"
            :height="altoDe(b.valor)"
            rounded="t"
          />
        </template>
      </v-tooltip>
    </v-sheet>

    <div aria-hidden="true" class="d-flex ga-2 text-label-small text-text-muted">
      <span v-for="(b, i) in barras" :key="i" class="flex-1-1-0 text-center text-truncate">{{ b.etiqueta }}</span>
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed } from 'vue'

  export interface Barra { etiqueta: string, valor: number, color: string, detalle: string }

  const props = withDefaults(defineProps<{
    barras: Barra[]
    descripcion: string
    alto?: number
  }>(), { alto: 64 })

  const mayor = computed(() => Math.max(0, ...props.barras.map(b => b.valor)))

  // Una barra en cero se ve como una línea (3 px), igual que en el mock.
  function altoDe (v: number) {
    return mayor.value > 0 && v > 0 ? Math.max(3, Math.round(v / mayor.value * props.alto)) : 3
  }
</script>
