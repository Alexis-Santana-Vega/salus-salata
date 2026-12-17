<!--
  Confirmación de baja (guía 05 › Eliminar), con el diálogo estándar (DialogoBase):
  encabezado con título y cerrar, texto que explica la consecuencia, y pie con
  Cancelar y la baja, ambos en rojo. Persistente: solo se sale con cerrar o Cancelar.
-->
<template>
  <dialogo-base
    v-model="abierto"
    :enviando="eliminando"
    :etiqueta="accion ?? 'Eliminar'"
    :pantalla-completa="false"
    peligro
    :titulo="titulo"
    @confirmar="emit('confirmar')"
  >
    <p class="text-body-medium text-text-secondary">{{ texto }}</p>
  </dialogo-base>
</template>

<script lang="ts" setup>
  import DialogoBase from '@/components/DialogoBase.vue'

  defineProps<{ titulo: string, texto: string, eliminando: boolean, accion?: string }>() // accion: texto del botón ("Desactivar")
  const emit = defineEmits<{ confirmar: [] }>()
  const abierto = defineModel<boolean>({ required: true })
</script>
