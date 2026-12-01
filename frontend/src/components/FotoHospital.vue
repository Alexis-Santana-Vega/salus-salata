<!--
  Foto del hospital en su ficha (mock: FichaHospital › "Foto del hospital").
  Skeleton propio mientras llega (es otra petición) y estado vacío sin foto.
  `foto` es una data: URL (la CSP permite img-src data:, no blob:).
-->
<template>
  <v-skeleton-loader v-if="cargando" type="image" />

  <v-img
    v-else-if="foto"
    alt="Foto del hospital"
    :aspect-ratio="4 / 3"
    class="h-100"
    cover
    :src="foto"
  />

  <estado-vacio v-else icon="$foto" pagina title="Sin foto" />
</template>

<script lang="ts" setup>
  import EstadoVacio from '@/components/EstadoVacio.vue'

  defineProps<{ foto: string, cargando: boolean }>()
</script>
