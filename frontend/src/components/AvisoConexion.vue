<!--
  Conexión perdida (mock: Estados › aviso superior): franja arriba del
  contenido que no bloquea la pantalla ni recarga la vista. Aparece sin red o
  cuando la API no responde y se va sola al volver la conexión.
-->
<template>
  <v-expand-transition>
    <div v-if="conexion.perdida" class="pb-4">
      <alerta-conexion role="status">
        <div class="d-flex flex-wrap align-center justify-space-between ga-2">
          <span><strong>Sin conexión.</strong> No se pudo comunicar con el servidor.</span>

          <btn-secundario
            color="warning"
            :disabled="conexion.verificando"
            :loading="conexion.verificando"
            prepend-icon="$reintentar"
            @click="conexion.verificar()"
          >
            {{ conexion.verificando ? 'Cargando' : 'Reintentar' }}
          </btn-secundario>
        </div>
      </alerta-conexion>
    </div>
  </v-expand-transition>
</template>

<script lang="ts" setup>
  import { onBeforeUnmount, onMounted } from 'vue'
  import { useConexionStore } from '@/stores/conexion'

  const conexion = useConexionStore()

  const alPerder = () => conexion.marcar(false)
  // Al volver la red se comprueba la API antes de quitar el aviso.
  const alVolver = () => conexion.verificar()

  onMounted(() => {
    window.addEventListener('offline', alPerder)
    window.addEventListener('online', alVolver)
    if (!navigator.onLine) {
      alPerder()
    }
  })

  onBeforeUnmount(() => {
    window.removeEventListener('offline', alPerder)
    window.removeEventListener('online', alVolver)
  })
</script>
