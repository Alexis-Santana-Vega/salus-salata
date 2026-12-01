<!--
  Detalle de una cirugía del Doctor (mock: PortalDoctor › detalle): hospital,
  fecha y horario, personal, material por modelo con cantidad y estado,
  insumos y cotización (inicial y, al cerrar la devolución, final). Sin costos
  por hora ni claves de unidad. Si no es suya, el back responde 404.
-->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <template v-else>
    <v-skeleton-loader v-if="cargando" type="heading, text, card, card" />

    <estado-vacio
      v-else-if="error || !c"
      icon="$sinConexion"
      pagina
      :text="error"
      title="No se pudo cargar la cirugía"
    >
      <template #actions>
        <v-btn prepend-icon="$reintentar" @click="cargar">Reintentar</v-btn>
      </template>
    </estado-vacio>

    <template v-else>
      <page-header
        :subtitulo="`${c.hospital.nombre} · ${fechaLarga(c.fecha)}, ${horario(c.inicio, c.fin)}`"
        :titulo="`${c.folio} · ${c.procedimiento}`"
      >
        <template #acciones>
          <div class="d-flex flex-column flex-sm-row align-sm-center ga-2">
            <v-chip :color="estado(c.estado).color" :text="estado(c.estado).title" />
            <imprimir-cotizacion :mi-cirugia="c" />
            <btn-primario append-icon="$abrir" :block="mobile" :to="`/mi/cirugias/${c.id}/seguimiento`">Ver seguimiento completo</btn-primario>
          </div>
        </template>
      </page-header>

      <v-row>
        <!-- Fecha y horario -->
        <v-col cols="12" md="7">
          <v-card class="h-100">
            <v-card-item>
              <h2 class="text-title-large">Fecha y horario</h2>
            </v-card-item>

            <v-list lines="two">
              <v-list-item v-for="d in horarios" :key="d.etiqueta">
                <v-list-item-subtitle>{{ d.etiqueta }}</v-list-item-subtitle>
                <v-list-item-title class="text-wrap">{{ d.valor }}</v-list-item-title>
              </v-list-item>
            </v-list>
          </v-card>
        </v-col>

        <!-- Hospital -->
        <v-col cols="12" md="5">
          <v-card class="h-100">
            <v-card-item>
              <template #prepend>
                <v-avatar color="primary" icon="$hospital" variant="tonal" />
              </template>

              <h2 class="text-title-large">{{ c.hospital.nombre }}</h2>
            </v-card-item>

            <v-list lines="two">
              <v-list-item prepend-icon="$ubicacion">
                <v-list-item-subtitle>Dirección</v-list-item-subtitle>
                <v-list-item-title class="text-wrap">{{ c.hospital.direccion || 'Sin dirección registrada' }}</v-list-item-title>
              </v-list-item>

              <v-list-item prepend-icon="$usuario">
                <v-list-item-subtitle>Contacto</v-list-item-subtitle>
                <v-list-item-title class="text-wrap">{{ c.hospital.contacto || 'Sin contacto registrado' }}</v-list-item-title>
              </v-list-item>

              <v-list-item
                v-if="c.hospital.telefono"
                :href="`tel:${c.hospital.telefono.replace(/[^\d+]/g, '')}`"
                prepend-icon="$telefono"
              >
                <v-list-item-subtitle>Teléfono</v-list-item-subtitle>
                <v-list-item-title class="text-primary">{{ c.hospital.telefono }}</v-list-item-title>
              </v-list-item>
            </v-list>
          </v-card>
        </v-col>

        <material-doctor :cirugia="c" />

        <v-col cols="12" md="5">
          <personal-doctor :personal="c.personal" />
        </v-col>

        <v-col cols="12" md="7">
          <cotizacion-doctor :final="c.cotizacionFinal" :inicial="c.cotizacionInicial" />
        </v-col>
      </v-row>
    </template>
  </template>
</template>

<script lang="ts" setup>
  import { computed, ref, shallowRef, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import ImprimirCotizacion from '@/components/cirugia/ImprimirCotizacion.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import CotizacionDoctor from '@/components/portal/CotizacionDoctor.vue'
  import MaterialDoctor from '@/components/portal/MaterialDoctor.vue'
  import PersonalDoctor from '@/components/portal/PersonalDoctor.vue'
  import { ApiError, type CodigoError, codigoPagina } from '@/services/api'
  import { estado } from '@/services/cirugias'
  import { type MiCirugia, portal } from '@/services/portal'
  import { fechaLarga, hora, horario } from '@/utils/formato'

  const route = useRoute()
  const { mobile } = useDisplay()

  const c = shallowRef<MiCirugia>()
  const cargando = ref(true)
  const error = ref('')
  const codigoError = ref<CodigoError | null>(null) // 404/403/500/503 al cargar

  async function cargar () {
    cargando.value = true
    error.value = ''
    codigoError.value = null
    try {
      c.value = await portal.cirugia(String(route.params.id))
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

  const horarios = computed(() => c.value
    ? [
      { etiqueta: 'Fecha', valor: fechaLarga(c.value.fecha) },
      { etiqueta: 'Cirugía', valor: horario(c.value.inicio, c.value.fin) },
      { etiqueta: 'Entrega del material', valor: hora(c.value.entrega) },
      { etiqueta: 'Devolución del material', valor: hora(c.value.devolucion) },
    ]
    : [])
</script>
