<!--
  Seguimiento de una cirugía del Doctor (mock: SeguimientoDoctor /
  SeguimientoDoctorMovil): avance por los 5 estados con hora, quién y
  detalle; estado del material; contacto del personal y cotización (final al
  cerrar la devolución). Si se canceló, lo avisa. En móvil, una columna.
-->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <template v-else>
    <v-breadcrumbs
      :items="[
        { title: 'Mi agenda', to: '/' },
        { title: c?.folio ?? 'Cirugía', to: `/mi/cirugias/${route.params.id}` },
        { title: 'Seguimiento' },
      ]"
    >
      <template #divider>
        <v-icon icon="$abrir" />
      </template>
    </v-breadcrumbs>

    <v-skeleton-loader v-if="cargando" type="heading, text, card, card" />

    <estado-vacio
      v-else-if="error || !c || !s"
      icon="$sinConexion"
      pagina
      :text="error"
      title="No se pudo cargar el seguimiento"
    >
      <template #actions>
        <btn-secundario prepend-icon="$reintentar" @click="cargar">Reintentar</btn-secundario>
      </template>
    </estado-vacio>

    <template v-else>
      <page-header
        :subtitulo="`${fechaLarga(c.fecha)}, ${horario(c.inicio, c.fin)} · ${c.hospital.nombre}`"
        :titulo="`Seguimiento · ${s.folio} · ${c.procedimiento}`"
      >
        <template #acciones>
          <v-chip :color="estado(s.estado).color" :text="estado(s.estado).title" />
        </template>
      </page-header>

      <v-row>
        <v-expand-transition>
          <v-col v-if="s.cancelada" cols="12">
            <v-alert
              color="error"
              icon="$cancelarCirugia"
              text="SALUS canceló esta cirugía. No se entregará material ni se cobrará."
              title="Cirugía cancelada"
            />
          </v-col>
        </v-expand-transition>

        <!-- Avance -->
        <v-col cols="12" md="5">
          <v-card class="h-100">
            <v-card-item>
              <h2 class="text-title-large">Avance</h2>
            </v-card-item>

            <v-card-text>
              <v-timeline>
                <v-timeline-item
                  v-for="(p, i) in s.pasos"
                  :key="p.estado"
                  :dot-color="p.hecho ? estado(p.estado).color : 'surface-light'"
                  :icon="p.hecho ? '$revisado' : undefined"
                  :size="i === actual ? 'default' : 'small'"
                >
                  <div class="d-flex flex-column">
                    <span class="text-title-small" :class="{ 'text-text-muted': !p.hecho }">
                      {{ estado(p.estado).title }}
                    </span>

                    <span v-if="p.en || p.por" class="text-body-small text-text-secondary">
                      {{ [p.en ? fechaHora(p.en) : '', p.por ?? ''].filter(Boolean).join(' · ') }}
                    </span>

                    <span v-else-if="!p.hecho" class="text-body-small text-text-muted">Pendiente</span>
                    <span v-if="p.detalle" class="text-body-small text-text-secondary">{{ p.detalle }}</span>
                  </div>
                </v-timeline-item>
              </v-timeline>
            </v-card-text>
          </v-card>
        </v-col>

        <v-col cols="12" md="7">
          <personal-doctor :personal="c.personal" />
        </v-col>

        <material-doctor :cirugia="c" />

        <v-col cols="12">
          <cotizacion-doctor :final="c.cotizacionFinal" :inicial="c.cotizacionInicial" />
        </v-col>
      </v-row>
    </template>
  </template>
</template>

<script lang="ts" setup>
  import { computed, ref, shallowRef, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import CotizacionDoctor from '@/components/portal/CotizacionDoctor.vue'
  import MaterialDoctor from '@/components/portal/MaterialDoctor.vue'
  import PersonalDoctor from '@/components/portal/PersonalDoctor.vue'
  import { ApiError, type CodigoError, codigoPagina } from '@/services/api'
  import { estado } from '@/services/cirugias'
  import { type MiCirugia, portal, type Seguimiento } from '@/services/portal'
  import { fechaHora, fechaLarga, horario } from '@/utils/formato'

  const route = useRoute()

  const c = shallowRef<MiCirugia>()
  const s = shallowRef<Seguimiento>()
  const cargando = ref(true)
  const error = ref('')
  const codigoError = ref<CodigoError | null>(null) // 404/403/500/503 al cargar

  // El avance y el detalle (material, personal, cotización) llegan en paralelo.
  async function cargar () {
    cargando.value = true
    error.value = ''
    codigoError.value = null
    const id = String(route.params.id)
    try {
      const [detalle, seguimiento] = await Promise.all([portal.cirugia(id), portal.seguimiento(id)])
      c.value = detalle
      s.value = seguimiento
    } catch (error_) {
      codigoError.value = codigoPagina(error_)
      if (!codigoError.value) {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      cargando.value = false
    }
  }

  watch(() => route.params.id, cargar, { immediate: true })

  // Paso actual: el último hecho.
  const actual = computed(() => (s.value ? s.value.pasos.map(p => p.hecho).lastIndexOf(true) : -1))
</script>
