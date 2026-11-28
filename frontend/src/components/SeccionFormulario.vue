<!--
  Sección de un formulario: título y sus campos en rejilla
  (mock: "1 · Modelo", "Datos generales"…). Entre secciones va un divisor.
  El slot "extra" va junto al título (p. ej. el chip con el total de unidades).
-->
<template>
  <v-divider v-if="!primera" />

  <v-card-text>
    <div class="d-flex flex-wrap align-center ga-2">
      <h2 class="text-title-medium">{{ titulo }}</h2>
      <slot name="extra" />
    </div>

    <v-row>
      <slot />
    </v-row>
  </v-card-text>
</template>

<script lang="ts" setup>
  defineProps<{ titulo: string, primera?: boolean }>()
</script>
