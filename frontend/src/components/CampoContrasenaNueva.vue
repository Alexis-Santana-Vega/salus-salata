<!--
  Contraseña nueva con sus requisitos en vivo (docs/09 §25): cada requisito
  pasa a verde al cumplirse. Mismas reglas que el backend; con `actual`,
  además que sea distinta de la contraseña actual. Sin campo de confirmación:
  el ojo de CampoContrasena basta para revisarla.
-->
<template>
  <campo-contrasena
    v-model="valor"
    autocomplete="new-password"
    :error-messages="errorMessages"
    :label="label"
    :rules="reglas"
  />

  <v-list aria-label="Requisitos de la contraseña" density="compact" slim>
    <v-list-item v-for="r in requisitos" :key="r.texto" :title="r.texto">
      <template #prepend>
        <v-icon
          :color="r.cumple ? 'success' : 'surface-variant'"
          :icon="r.cumple ? '$success' : '$requisito'"
          size="small"
        />
      </template>
    </v-list-item>
  </v-list>
</template>

<script lang="ts" setup>
  import { computed } from 'vue'
  import CampoContrasena from '@/components/CampoContrasena.vue'
  import { contrasenaNueva, MIN_CONTRASENA, sinDatosPersonales } from '@/utils/rules'

  const props = withDefaults(defineProps<{
    usuario?: string
    correo?: string
    actual?: string
    label?: string
    errorMessages?: string[]
  }>(), { usuario: '', correo: '', actual: undefined, label: 'Contraseña nueva', errorMessages: () => [] })

  const valor = defineModel<string>({ default: '' })

  const requisitos = computed(() => {
    const v = valor.value
    const lista = [
      { texto: `Mínimo ${MIN_CONTRASENA} caracteres`, cumple: [...v].length >= MIN_CONTRASENA },
      { texto: 'Sin su usuario ni correo', cumple: v.length > 0 && sinDatosPersonales(v, props.usuario, props.correo) === true },
    ]
    if (props.actual !== undefined) {
      lista.push({ texto: 'Distinta de la actual', cumple: v.length > 0 && v !== props.actual })
    }
    return lista
  })

  const reglas = computed(() => [
    ...contrasenaNueva,
    (v: unknown) => sinDatosPersonales(String(v ?? ''), props.usuario, props.correo),
    ...(props.actual === undefined ? [] : [(v: unknown) => v !== props.actual || 'Debe ser distinta de la actual']),
  ])
</script>
