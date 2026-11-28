<!--
  Página de error (mock: Errores / ErrorMovil). Se pinta dentro del área de
  contenido del layout, centrada; nunca reemplaza el sidebar ni el header.
-->
<template>
  <v-row align-content="center" class="h-100" justify="center">
    <v-col class="d-flex flex-column align-center text-center ga-4" cols="12" md="6" sm="8">
      <div aria-hidden="true" class="codigo-error text-brand">{{ codigo }}</div>

      <div>
        <h1 :class="mobile ? 'text-headline-small' : 'text-headline-large'">{{ info.titulo }}</h1>
        <p class="text-body-large text-text-muted">{{ info.texto }}</p>
      </div>

      <div class="d-flex flex-column flex-sm-row justify-center ga-2 w-100 w-sm-auto">
        <v-btn v-if="info.secundaria" :block="mobile" @click="secundaria">{{ info.secundaria }}</v-btn>

        <btn-primario :block="mobile" to="/">Volver al inicio</btn-primario>
      </div>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import { computed } from 'vue'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import { useAuthStore } from '@/stores/auth'

  const props = defineProps<{ codigo: '404' | '403' | '500' | '503' }>()

  const router = useRouter()
  const auth = useAuthStore()
  const { mobile } = useDisplay()

  const textos = {
    404: { titulo: 'Página no encontrada', texto: 'La página no existe.', secundaria: '' },
    403: { titulo: 'Sin permiso', texto: 'Sin acceso a esta sección.', secundaria: 'Cambiar de cuenta' },
    500: { titulo: 'Error del servidor', texto: 'Reintente en unos minutos.', secundaria: 'Reintentar' },
    503: { titulo: 'En mantenimiento', texto: 'Disponible en breve.', secundaria: 'Reintentar' },
  }
  const info = computed(() => textos[props.codigo])

  // 403 → cerrar sesión para entrar con otra cuenta; 500/503 → recargar.
  async function secundaria () {
    if (props.codigo === '403') {
      await auth.logout()
      await router.push('/login')
    } else {
      router.go(0)
    }
  }
</script>

<style scoped>
/* Caso especial: el código gigante del mock (96 px móvil → 168 px web) no existe en la escala de Vuetify. */
.codigo-error {
  font-family: 'Poppins', system-ui, sans-serif;
  font-weight: 700;
  font-size: clamp(6rem, 14vw, 10.5rem);
  line-height: 1;
  letter-spacing: -0.03em;
}
</style>
