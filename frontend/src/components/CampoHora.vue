<!--
  Campo de hora con el reloj de Vuetify (v-time-picker, AM / PM). Nunca el
  selector nativo (docs/09 §26). El modelo es "HH:MM" (24 h, como la API y
  las reglas); el campo muestra "9:30 a. m." y es de solo lectura: abre el
  reloj y al elegir los minutos se cierra. Las reglas reciben el modelo.
-->
<template>
  <v-menu v-model="abierto" :close-on-content-click="false" location="bottom start">
    <template #activator="{ props: menu }">
      <v-text-field
        v-bind="{ ...menu, ...$attrs }"
        :counter="false"
        :model-value="texto"
        prepend-inner-icon="$clock"
        readonly
        :rules="reglas"
      />
    </template>

    <v-time-picker
      v-model="modelo"
      :max="max"
      :min="min"
      @update:minute="abierto = false"
    />
  </v-menu>
</template>

<script lang="ts" setup>
  import type { Regla } from '@/utils/rules'
  import { computed, ref } from 'vue'
  import { hora12 } from '@/utils/formato'

  defineOptions({ inheritAttrs: false })

  const props = defineProps<{ rules: Regla[], min?: string, max?: string }>()
  const modelo = defineModel<string>({ default: '' })
  const abierto = ref(false)

  const texto = computed(() => hora12(modelo.value))

  const reglas = computed(() => props.rules.map(r => () => r(modelo.value)))
</script>
