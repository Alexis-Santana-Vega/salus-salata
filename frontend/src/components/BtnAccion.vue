<!--
  Botón de acción de una fila de tabla (editar, eliminar, abrir): icono pequeño con
  tooltip. ÚNICO lugar con su tamaño y su tooltip: cambiarlo aquí cambia todas las tablas.
  `texto` es la acción ("Editar"); `objeto` (opcional) completa la etiqueta de accesibilidad
  ("Editar Equipos Médicos SA") sin repetirlo en el tooltip. Pasa `to` o `@click` como a un botón.
-->
<template>
  <v-tooltip :color="color" :text="texto">
    <template #activator="{ props: tooltip }">
      <btn-icono
        v-bind="{ ...tooltip, ...$attrs }"
        :aria-label="objeto ? `${texto} ${objeto}` : texto"
        :icon="icono"
        size="small"
      />
    </template>
  </v-tooltip>
</template>

<script lang="ts" setup>
  defineOptions({ inheritAttrs: false })
  // color: del tooltip (por defecto primary; la baja usa error)
  defineProps<{ icono: string, texto: string, objeto?: string, color?: string }>()
</script>
