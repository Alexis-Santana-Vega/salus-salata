<!--
  Estado vacío estandarizado: sin datos, sin resultados, error o sin señal.
  Icono en un avatar neutro, título (Poppins), texto corto y acciones
  secundarias en el slot "actions" (reintentar, recargar, limpiar filtros).
  Sin texto ni acciones, el título se muestra con el diseño del subtítulo.
  Por defecto lleva padding; `sin-padding` lo quita para espacios apretados
  (tablas, cards). `pagina` lo centra en el área de contenido cuando
  reemplaza a toda la vista.
-->
<template>
  <div
    class="d-flex flex-column align-center justify-center text-center ga-2"
    :class="{ 'pa-4': !sinPadding, 'h-100': pagina }"
  >
    <avatar-usuario color="surface-variant" size="48">
      <v-icon :icon="icon" />
    </avatar-usuario>

    <div>
      <h3 v-if="detalle" class="text-title-medium">{{ title }}</h3>
      <p v-else class="text-body-medium text-text-muted">{{ title }}</p>

      <p v-if="text" class="text-body-medium text-text-muted">{{ text }}</p>
    </div>

    <div v-if="$slots.actions || $slots.default" class="d-flex flex-wrap justify-center ga-2">
      <slot name="actions" />
      <slot />
    </div>
  </div>
</template>

<script lang="ts" setup>
  import { computed, useSlots } from 'vue'

  const props = defineProps<{
    icon: string
    title: string
    text?: string
    sinPadding?: boolean
    pagina?: boolean
  }>()

  const slots = useSlots()
  // Con texto o acciones, el título va como título; solo, hace de subtítulo.
  const detalle = computed(() => !!props.text || !!slots.actions || !!slots.default)
</script>
