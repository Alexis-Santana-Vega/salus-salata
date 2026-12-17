<!--
  Acciones al pie de un formulario (mock: FormActions / FormMovil).
  Web: nota de obligatorios + Cancelar (texto) + Guardar (primario).
  Móvil: Cancelar y Guardar a la mitad cada uno.
  El botón Guardar envía el formulario indicado en `form` (atributo HTML).
-->
<template>
  <v-card-actions v-if="!mobile">
    <span class="text-body-small text-text-muted">Los campos con * son obligatorios.</span>
    <v-spacer />
    <btn-secundario :disabled="guardando" @click="emit('cancelar')">Cancelar</btn-secundario>

    <btn-primario
      :disabled="guardando"
      :form="form"
      :loading="guardando"
      type="submit"
    >
      {{ guardando ? 'Cargando' : etiqueta }}
    </btn-primario>
  </v-card-actions>

  <v-card-actions v-else class="w-100">
    <btn-secundario class="flex-1-1" :disabled="guardando" @click="emit('cancelar')">Cancelar</btn-secundario>

    <btn-primario
      class="flex-1-1"
      :disabled="guardando"
      :form="form"
      :loading="guardando"
      type="submit"
    >
      {{ guardando ? 'Cargando' : etiqueta }}
    </btn-primario>
  </v-card-actions>
</template>

<script lang="ts" setup>
  import { useDisplay } from 'vuetify'

  defineProps<{ etiqueta: string, guardando: boolean, form: string }>()
  const emit = defineEmits<{ cancelar: [] }>()

  const { mobile } = useDisplay()
</script>
