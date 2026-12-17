<!--
  Foto del hospital en su ficha (mock: FichaHospital › "Foto del hospital").
  Skeleton propio mientras llega (es otra petición) y estado vacío sin foto.
  Al tocarla se abre el visor a pantalla completa (VisorFotos).
  `foto` es una data: URL (la CSP permite img-src data:, no blob:).
-->
<template>
  <v-skeleton-loader v-if="cargando" type="image" />

  <template v-else-if="foto">
    <v-card
      aria-label="Ver la foto completa"
      border="0"
      class="h-100"
      rounded="0"
      @click="visor = true"
    >
      <v-img
        alt="Foto del hospital"
        :aspect-ratio="4 / 3"
        class="h-100"
        cover
        :src="foto"
      />
    </v-card>

    <visor-fotos v-model="visor" :fotos="[foto]" titulo="Foto del hospital" />
  </template>

  <estado-vacio v-else icon="$foto" pagina title="Sin foto" />
</template>

<script lang="ts" setup>
  import { ref } from 'vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import VisorFotos from '@/components/VisorFotos.vue'

  defineProps<{ foto: string, cargando: boolean }>()

  const visor = ref(false)
</script>
