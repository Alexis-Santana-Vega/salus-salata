<!--
  Renglón de una lista que se captura (equipo e insumos al programar, plantilla
  y kits, contactos, unidades): bloque con borde, su título ("Equipo 1") y el
  botón de quitar arriba a la derecha, para que se vea qué campos son de cuál
  (docs/09 §26). Los campos van en el slot como v-col.
-->
<template>
  <v-card>
    <v-card-item>
      <h3 class="text-title-small">{{ titulo }}</h3>

      <template #append>
        <btn-accion
          color="error"
          icono="$eliminar"
          :objeto="titulo"
          texto="Quitar"
          @click="emit('quitar')"
        />
      </template>
    </v-card-item>

    <v-card-text>
      <v-row>
        <slot />
      </v-row>
    </v-card-text>
  </v-card>
</template>

<script lang="ts" setup>
  import BtnAccion from '@/components/BtnAccion.vue'

  defineProps<{ titulo: string }>()
  const emit = defineEmits<{ quitar: [] }>()
</script>
