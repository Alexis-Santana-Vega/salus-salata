<!--
  Historial de cambios de la cirugía (mock: Ficha › Historial de cambios):
  lo más reciente primero, cada evento con lo que cambió (antes → después),
  quién y cuándo. Petición propia (skeleton propio); se recarga cuando la
  ficha cambia (gastos, pasos de entrega). Solo Sysadmin y Admin.
-->
<template>
  <v-card>
    <v-card-item>
      <h2 class="text-title-large">Historial de cambios</h2>
    </v-card-item>

    <v-skeleton-loader v-if="cargando" type="list-item-two-line@3" />

    <estado-vacio
      v-else-if="error"
      icon="$sinConexion"
      sin-padding
      :text="error"
      title="No se pudo cargar el historial"
    >
      <template #actions>
        <btn-secundario prepend-icon="$reintentar" @click="cargar">Reintentar</btn-secundario>
      </template>
    </estado-vacio>

    <estado-vacio v-else-if="eventos.length === 0" icon="$vacio" sin-padding title="Sin cambios registrados" />

    <v-card-text v-else class="d-flex flex-column ga-4">
      <v-timeline align="start" density="compact" side="end" truncate-line="both">
        <v-timeline-item
          v-for="(e, i) in eventos"
          :key="e.id"
          :dot-color="i === 0 ? 'primary' : 'text-muted'"
          size="x-small"
        >
          <div class="d-flex flex-column ga-2">
            <p class="text-body-medium">{{ e.detalle }}</p>

            <div v-if="e.cambios.length > 0" class="d-flex flex-column ga-2">
              <p v-for="k in e.cambios" :key="k.campo" class="text-body-small text-text-secondary">
                {{ k.etiqueta }}: {{ k.antes ?? 'Sin dato' }} → {{ k.despues ?? 'Sin dato' }}
              </p>
            </div>

            <p class="text-body-small text-text-muted">{{ e.usuario }} · {{ fechaHora(e.creadoEn) }}</p>
          </div>
        </v-timeline-item>
      </v-timeline>

      <v-expand-transition>
        <div v-if="siguiente">
          <btn-secundario :disabled="masCargando" :loading="masCargando" @click="cargarMas">
            {{ masCargando ? 'Cargando' : 'Ver más' }}
          </btn-secundario>
        </div>
      </v-expand-transition>
    </v-card-text>
  </v-card>
</template>

<script lang="ts" setup>
  import type { Cirugia } from '@/services/cirugias'
  import { ref, shallowRef, watch } from 'vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import { ApiError } from '@/services/api'
  import { type EventoHistorial, historial } from '@/services/historial'
  import { useAvisosStore } from '@/stores/avisos'
  import { fechaHora } from '@/utils/formato'

  const props = defineProps<{ cirugia: Cirugia }>()
  const avisos = useAvisosStore()

  const eventos = shallowRef<EventoHistorial[]>([])
  const siguiente = ref<string | null>(null)
  const cargando = ref(true)
  const error = ref('')
  const masCargando = ref(false)

  const mensaje = (e: unknown) => e instanceof ApiError ? e.mensaje : 'Algo salió mal. Reintente.'

  // Primera página. Al recargar por un cambio de la ficha no vuelve al skeleton.
  async function cargar (silencioso = false) {
    if (!silencioso) {
      cargando.value = true
    }
    error.value = ''
    try {
      const r = await historial.listar(props.cirugia.id, null)
      eventos.value = r.data
      siguiente.value = r.meta.nextCursor
    } catch (error_) {
      if (silencioso) {
        avisos.error(mensaje(error_))
      } else {
        error.value = mensaje(error_)
      }
    } finally {
      cargando.value = false
    }
  }

  async function cargarMas () {
    masCargando.value = true
    try {
      const r = await historial.listar(props.cirugia.id, siguiente.value)
      eventos.value = [...eventos.value, ...r.data]
      siguiente.value = r.meta.nextCursor
    } catch (error_) {
      avisos.error(mensaje(error_))
    } finally {
      masCargando.value = false
    }
  }

  // La ficha se vuelve a pedir tras cada operación: el historial la sigue.
  watch(() => props.cirugia, (nueva, vieja) => cargar(vieja?.id === nueva.id), { immediate: true })
</script>
