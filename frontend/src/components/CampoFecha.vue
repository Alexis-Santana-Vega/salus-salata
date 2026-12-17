<!--
  Campo de fecha con el calendario de Vuetify (v-date-input). Nunca el
  selector nativo (docs/09 §26). El modelo es "AAAA-MM-DD" (como la API y
  las reglas); min y max también. Las reglas reciben ese texto, no lo que se
  pinta en el campo.
-->
<template>
  <v-date-input
    v-bind="$attrs"
    v-model="fecha"
    :max="max ? aFecha(max) : undefined"
    :min="min ? aFecha(min) : undefined"
    :rules="reglas"
  />
</template>

<script lang="ts" setup>
  import type { Regla } from '@/utils/rules'
  import { computed } from 'vue'

  defineOptions({ inheritAttrs: false })

  const props = defineProps<{ rules: Regla[], min?: string, max?: string }>()
  const modelo = defineModel<string>({ default: '' })

  // "AAAA-MM-DD" ↔ Date a medianoche local (new Date('AAAA-MM-DD') la tomaría en UTC).
  function aFecha (iso: string) {
    const [a, m, d] = iso.split('-').map(Number)
    return new Date(a!, m! - 1, d!)
  }
  const dos = (n: number) => String(n).padStart(2, '0')

  const fecha = computed({
    get: () => (/^\d{4}-\d{2}-\d{2}$/.test(modelo.value) ? aFecha(modelo.value) : null),
    set: (d: unknown) => {
      modelo.value = d instanceof Date && !Number.isNaN(d.getTime())
        ? `${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())}`
        : ''
    },
  })

  const reglas = computed(() => props.rules.map(r => () => r(modelo.value)))
</script>
