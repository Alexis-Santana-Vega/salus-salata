<!--
  Botón de acción de una fila de tabla (editar, eliminar, abrir): btn-icono (su tamaño es el default) con
  tooltip. El tamaño es el de todo btn-icono (plugins/vuetify.ts); el tooltip vive aquí.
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
      />
    </template>
  </v-tooltip>
</template>

<script lang="ts" setup>
  defineOptions({ inheritAttrs: false })
  // color: del tooltip (por defecto primary; la baja usa error)
  defineProps<{ icono: string, texto: string, objeto?: string, color?: string }>()
</script>
