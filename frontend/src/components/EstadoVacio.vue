<!--
  Estado vacío estandarizado: sin datos, sin resultados, error o sin señal.
  Icono en un avatar neutro, título (Poppins), texto corto y acciones
  secundarias en el slot "actions" (reintentar, recargar, limpiar filtros).
  Por defecto lleva padding; `sin-padding` lo quita para espacios apretados
  (tablas, cards). `pagina` lo centra en el área de contenido cuando
  reemplaza a toda la vista.
-->
<template>
  <div
    class="d-flex flex-column align-center justify-center text-center ga-2"
    :class="{ 'pa-4': !sinPadding, 'h-100': pagina }"
  >
    <avatar-usuario color="text-secondary" size="48">
      <v-icon :icon="icon" />
    </avatar-usuario>

    <h3 class="text-title-medium">{{ title }}</h3>

    <p v-if="text" class="text-body-medium text-text-muted">{{ text }}</p>

    <div v-if="$slots.actions || $slots.default" class="d-flex flex-wrap justify-center ga-2">
      <slot name="actions" />
      <slot />
    </div>
  </div>
</template>

<script lang="ts" setup>
  defineProps<{
    icon: string
    title: string
    text?: string
    sinPadding?: boolean
    pagina?: boolean
  }>()
</script>
