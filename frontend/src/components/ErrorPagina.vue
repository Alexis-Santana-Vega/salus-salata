<!--
  Página de error (mock: Errores / ErrorMovil). Se pinta dentro del área de
  contenido del layout, centrada; nunca reemplaza el sidebar ni el header.
  404/403 por ruta o por registro; 500/503 cuando la carga de la vista falla
  en el servidor (`codigoPagina` de services/api). Con `@reintentar`, el botón
  Reintentar vuelve a cargar solo la vista; sin él, recarga la página.
-->
<template>
  <v-row align-content="center" class="h-100" justify="center">
    <v-col class="d-flex flex-column align-center text-center ga-4" cols="12" md="6" sm="8">
      <div aria-hidden="true" class="codigo-error text-brand">{{ codigo }}</div>

      <div>
        <h1 :class="mobile ? 'text-headline-small' : 'text-headline-large'">{{ info.titulo }}</h1>
        <p class="text-body-medium text-text-muted">{{ info.texto }}</p>
      </div>

      <div class="d-flex justify-center ga-2" :class="{ 'flex-column w-100': mobile }">
        <btn-secundario
          v-if="info.secundaria"
          :block="mobile"
          :disabled="ocupado"
          :loading="ocupado"
          @click="secundaria"
        >
          {{ ocupado ? 'Cargando' : info.secundaria }}
        </btn-secundario>

        <btn-primario :block="mobile" to="/">Volver al inicio</btn-primario>
      </div>

      <p class="text-body-small text-text-muted">
        Código de error {{ codigo }} · Si el problema continúa, comuníquese con el administrador del sistema.
      </p>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import type { CodigoError } from '@/services/api'
  import { computed, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import { useAuthStore } from '@/stores/auth'

  const props = defineProps<{
    codigo: CodigoError
    onReintentar?: () => unknown // @reintentar: vuelve a cargar la vista
  }>()

  const router = useRouter()
  const auth = useAuthStore()
  const { mobile } = useDisplay()
  const ocupado = ref(false)

  const textos = {
    404: { titulo: 'Página no encontrada', texto: 'La página no existe o cambió de dirección.', secundaria: '' },
    403: { titulo: 'Sin permiso', texto: 'El rol de esta cuenta no tiene acceso a esta sección.', secundaria: 'Cambiar de cuenta' },
    500: { titulo: 'Algo salió mal', texto: 'Error en el servidor. Reintente en unos minutos.', secundaria: 'Reintentar' },
    503: { titulo: 'Servicio en mantenimiento', texto: 'La plataforma estará disponible en breve.', secundaria: 'Reintentar' },
  }
  const info = computed(() => textos[props.codigo])

  // 403 → cerrar sesión para entrar con otra cuenta; 500/503 → volver a cargar.
  async function secundaria () {
    if (props.codigo === '403') {
      await auth.logout()
      await router.push('/login')
      return
    }
    if (!props.onReintentar) {
      router.go(0)
      return
    }
    ocupado.value = true
    try {
      await props.onReintentar()
    } finally {
      ocupado.value = false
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
