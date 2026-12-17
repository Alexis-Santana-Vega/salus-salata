<!--
  Agenda del Doctor (mock: PortalDoctor / PortalDoctorMovil): solo sus
  cirugías, en Semana o Mes con anterior / hoy / siguiente; móvil en lista por
  día. Solo consulta: clic en una cirugía abre su detalle.
-->
<template>
  <page-header :subtitulo="[auth.usuario?.nombre, textoPeriodo].filter(Boolean).join(' · ')" titulo="Mi agenda" />

  <v-row>
    <v-col cols="12">
      <v-card>
        <v-card-text>
          <div class="d-flex flex-wrap align-center ga-2">
            <btn-icono :aria-label="`${NOMBRE_VISTA[vista]} anterior`" icon="$diaAnterior" @click="mover(-1)" />
            <btn-secundario :disabled="esHoy" @click="irA({ fecha: undefined })">Hoy</btn-secundario>
            <btn-icono :aria-label="`${NOMBRE_VISTA[vista]} siguiente`" icon="$diaSiguiente" @click="mover(1)" />
            <v-spacer />

            <v-btn-toggle v-model="vistaElegida" aria-label="Vista de la agenda">
              <v-btn v-for="v in VISTAS" :key="v" :text="NOMBRE_VISTA[v]" :value="v" />
            </v-btn-toggle>
          </div>
        </v-card-text>

        <v-skeleton-loader v-if="cargando" :type="mobile ? 'list-item-two-line@5' : 'table-tbody'" />

        <v-fade-transition v-else mode="out-in">
          <estado-vacio
            v-if="error"
            key="error"
            icon="$sinConexion"
            :text="error"
            title="No se pudo cargar la agenda"
          >
            <template #actions>
              <btn-secundario prepend-icon="$reintentar" @click="cargar">Reintentar</btn-secundario>
            </template>
          </estado-vacio>

          <estado-vacio
            v-else-if="visibles.length === 0"
            key="vacio"
            icon="$vacio"
            text="Cambie de periodo para ver otras fechas."
            :title="`Sin cirugías ${VACIO_PERIODO[vista]}`"
          />

          <div v-else :key="vista">
            <calendario-cirugias
              :descripcion="descripcion"
              :desde="rango.desde"
              :hasta="rango.hasta"
              :items="visibles"
              :mes="fechaRef.slice(0, 7)"
              :ruta="c => `/mi/cirugias/${c.id}`"
              :subtitulo-lista="c => `${c.hospital} · ${horario(c.inicio, c.fin)}`"
              :titulo-lista="c => `${c.folio} · ${c.procedimiento}`"
              :vista="vista"
              @dia="fecha => irA({ vista: undefined, fecha })"
            >
              <template #bloque="{ c }">
                <strong class="text-truncate">{{ c.folio }} · {{ c.procedimiento }}</strong>
                <span class="text-truncate">{{ c.hospital }}</span>
                <span class="text-truncate">Cirugía {{ horario(c.inicio, c.fin) }}</span>
                <span class="text-truncate">{{ estado(c.estado).title }}</span>
              </template>
            </calendario-cirugias>
          </div>
        </v-fade-transition>
      </v-card>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import { computed, ref, shallowRef, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import CalendarioCirugias from '@/components/CalendarioCirugias.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { NOMBRE_VISTA, usePeriodo, VACIO_PERIODO, type Vista } from '@/composables/usePeriodo'
  import { ApiError } from '@/services/api'
  import { estado } from '@/services/cirugias'
  import { type MiCirugiaAgenda, portal } from '@/services/portal'
  import { useAuthStore } from '@/stores/auth'
  import { hora, horario } from '@/utils/formato'

  const VISTAS: Vista[] = ['semana', 'mes']

  const { mobile } = useDisplay()
  const auth = useAuthStore()
  const { vista, vistaElegida, fechaRef, rango, esHoy, textoPeriodo, irA, mover, delPeriodo } = usePeriodo(VISTAS)

  // Carga: solo cuenta la respuesta de la última petición.
  const items = shallowRef<MiCirugiaAgenda[]>([])
  const cargando = ref(true)
  const error = ref('')
  let turno = 0

  async function cargar () {
    const mio = ++turno
    cargando.value = true
    error.value = ''
    try {
      const r = await portal.agenda(rango.value.desde, rango.value.hasta)
      if (mio === turno) {
        items.value = r
      }
    } catch (error_) {
      if (mio === turno) {
        items.value = []
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      if (mio === turno) {
        cargando.value = false
      }
    }
  }

  watch(rango, () => cargar(), { immediate: true, deep: true })

  const visibles = computed(() => delPeriodo(items.value))

  function descripcion (c: MiCirugiaAgenda) {
    return [
      `${c.folio} · ${c.procedimiento}`,
      c.hospital,
      `Cirugía ${horario(c.inicio, c.fin)}`,
      `Entrega ${hora(c.entrega)} · Devolución ${hora(c.devolucion)}`,
      estado(c.estado).title,
    ].join(' · ')
  }
</script>
