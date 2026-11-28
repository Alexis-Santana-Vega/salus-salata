<!--
  Encabezado de página (mock: Componentes › PageHeader). ÚNICO encabezado de
  la app: cambiar su tamaño o espaciado aquí lo cambia en todas las páginas.
  Web: título + subtítulo corto a la izquierda; a la derecha el slot
  "acciones" para el botón de acción principal. Móvil: acciones debajo, a
  todo el ancho.
-->
<template>
  <v-row align="center">
    <v-col cols="12" sm>
      <h1 :class="mobile ? 'text-headline-medium' : 'text-headline-large'">{{ titulo }}</h1>
      <p v-if="subtitulo" class="text-body-medium text-text-muted">{{ subtitulo }}</p>
    </v-col>

    <v-col v-if="$slots.acciones" class="d-flex flex-column flex-sm-row" cols="12" sm="auto">
      <slot name="acciones" />
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import { useDisplay } from 'vuetify'

  defineProps<{ titulo: string, subtitulo?: string }>()

  const { mobile } = useDisplay()
</script>
