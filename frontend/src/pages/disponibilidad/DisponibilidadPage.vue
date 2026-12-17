<!--
  Tablero de disponibilidad (mock: Disponibilidad / DisponibilidadMovil; docs/09 ›
  Tablero de unidades). Resumen por estado, filtros con contador, una fila por
  unidad activa (tarjetas en móvil) y la consulta "¿Qué está libre?" de A a B.
  La línea de tiempo es de la Fase 9. La clave de cada unidad abre la ficha de su equipo.
-->
<template>
  <page-header subtitulo="Libre y ocupado" titulo="Disponibilidad de equipo" />

  <!-- Primera carga: un solo skeleton para el tablero -->
  <v-skeleton-loader v-if="!listo" type="heading, table-tbody" />

  <v-fade-transition v-else mode="out-in">
    <estado-vacio
      v-if="error"
      key="error"
      icon="$sinConexion"
      pagina
      :text="error"
      title="No se pudo cargar la disponibilidad"
    >
      <template #actions>
        <btn-secundario :disabled="cargando" :loading="cargando" prepend-icon="$reintentar" @click="cargar">
          {{ cargando ? 'Cargando' : 'Reintentar' }}
        </btn-secundario>
      </template>
    </estado-vacio>

    <v-row v-else key="tablero">
      <!-- Resumen por estado -->
      <v-col
        v-for="e in resumen"
        :key="e.value"
        cols="6"
        lg="2"
        md="4"
      >
        <tarjeta-metrica :color="e.color" :contexto="e.contexto" :etiqueta="e.plural" :valor="e.total" />
      </v-col>

      <!-- Unidades -->
      <v-col cols="12">
        <v-card>
          <v-card-text class="d-flex flex-column ga-4">
            <campo-busqueda
              v-model="busqueda"
              aria-label="Buscar por clave o modelo"
              clearable
              maxlength="60"
              placeholder="Buscar por clave o modelo"
            />

            <v-chip-group v-model="filtro" aria-label="Filtrar por estado" mandatory>
              <v-chip v-for="f in filtros" :key="f.value" :text="`${f.title} · ${f.total}`" :value="f.value" />
            </v-chip-group>
          </v-card-text>

          <v-fade-transition mode="out-in">
            <estado-vacio
              v-if="visibles.length === 0"
              key="vacio"
              :icon="unidades.length > 0 ? '$sinResultados' : '$vacio'"
              :text="unidades.length > 0 ? 'Pruebe con otro estado o con otra palabra.' : ''"
              :title="unidades.length > 0 ? 'Sin unidades con ese filtro' : 'Aún no hay unidades de equipo'"
            >
              <template #actions>
                <btn-secundario v-if="unidades.length > 0" prepend-icon="$limpiar" @click="limpiarFiltros">Limpiar filtros</btn-secundario>
                <btn-secundario v-else prepend-icon="$agregar" to="/equipos">Ir a equipos</btn-secundario>
              </template>
            </estado-vacio>

            <!-- Móvil: tarjetas -->
            <v-card-text v-else-if="mobile" key="movil" class="d-flex flex-column ga-2">
              <v-card v-for="u in visibles" :key="u.unidadId">
                <v-card-item :subtitle="`Unidad ${u.posicion} de ${u.numUnidades}`" :title="u.equipoNombre">
                  <template #append>
                    <v-chip :color="estadoUnidad(u.estado).color" :text="estadoUnidad(u.estado).title" />
                  </template>
                </v-card-item>

                <v-card-text class="d-flex flex-column ga-2">
                  <div class="d-flex flex-wrap align-center ga-2">
                    <btn-enlace :to="`/equipos/${u.equipoId}`">{{ u.clave }}</btn-enlace>
                    <span class="text-body-medium text-text-secondary">{{ donde(u) }}</span>
                  </div>

                  <div class="d-flex flex-wrap align-center justify-space-between ga-2 text-body-small text-text-muted">
                    <span>Libre: <strong>{{ libre(u) }}</strong></span>

                    <btn-enlace v-if="u.proximaReserva" :to="`/cirugias/${u.proximaReserva.cirugiaId}`">
                      {{ reserva(u) }}
                    </btn-enlace>

                    <span v-else>Sin reservas</span>
                  </div>
                </v-card-text>
              </v-card>
            </v-card-text>

            <!-- Web: tabla -->
            <v-data-table
              v-else
              key="tabla"
              :headers="columnas"
              hide-default-footer
              hover
              :items="visibles"
              :items-per-page="-1"
            >
              <template #[`item.clave`]="{ item }"><btn-enlace :to="`/equipos/${item.equipoId}`">{{ item.clave }}</btn-enlace></template>
              <template #[`item.modelo`]="{ item }">{{ item.equipoNombre }} · unidad {{ item.posicion }} de {{ item.numUnidades }}</template>
              <template #[`item.estado`]="{ item }"><v-chip :color="estadoUnidad(item.estado).color" :text="estadoUnidad(item.estado).title" /></template>
              <template #[`item.donde`]="{ item }">{{ donde(item) }}</template>
              <template #[`item.libre`]="{ item }">{{ libre(item) }}</template>

              <template #[`item.reserva`]="{ item }">
                <btn-enlace v-if="item.proximaReserva" :to="`/cirugias/${item.proximaReserva.cirugiaId}`">{{ reserva(item) }}</btn-enlace>
                <dato v-else vacio="Sin reserva" />
              </template>
            </v-data-table>
          </v-fade-transition>
        </v-card>
      </v-col>

      <!-- ¿Qué está libre? -->
      <v-col cols="12">
        <v-card>
          <v-card-item>
            <h2 class="text-title-large">¿Qué está libre?</h2>
            <p class="text-body-medium text-text-muted">Defina el periodo para ver unidades libres.</p>
          </v-card-item>

          <v-card-text>
            <v-form :id="idConsulta" ref="formConsulta" @submit.prevent="consultar">
              <v-row>
                <v-col cols="12" md="3" sm="6">
                  <campo-fecha v-model="ventana.desdeFecha" label="Desde *" :rules="[requerido]" />
                </v-col>

                <v-col cols="12" md="2" sm="6">
                  <campo-hora v-model="ventana.desdeHora" label="Hora *" :rules="[requerido]" />
                </v-col>

                <v-col cols="12" md="3" sm="6">
                  <campo-fecha
                    v-model="ventana.hastaFecha"
                    label="Hasta *"
                    :min="ventana.desdeFecha || undefined"
                    :rules="[requerido, fechaDesde(() => ventana.desdeFecha, 'No puede ser antes de “Desde”')]"
                  />
                </v-col>

                <v-col cols="12" md="2" sm="6">
                  <campo-hora
                    v-model="ventana.hastaHora"
                    label="Hora *"
                    :rules="[requerido, () => fechaHoraDespuesDe(() => desde, 'Debe ser después de “Desde”')(hasta)]"
                  />
                </v-col>

                <v-col cols="12" md="2">
                  <btn-primario
                    block
                    :disabled="consultando"
                    :form="idConsulta"
                    :loading="consultando"
                    type="submit"
                  >
                    {{ consultando ? 'Cargando' : 'Consultar' }}
                  </btn-primario>
                </v-col>
              </v-row>
            </v-form>

            <v-fade-transition mode="out-in">
              <v-skeleton-loader v-if="consultando" key="cargando" type="list-item-two-line@3" />

              <estado-vacio
                v-else-if="errorConsulta"
                key="error"
                icon="$sinConexion"
                sin-padding
                :text="errorConsulta"
                title="No se pudo consultar la disponibilidad"
              >
                <btn-secundario prepend-icon="$reintentar" @click="consultar">Reintentar</btn-secundario>
              </estado-vacio>

              <estado-vacio
                v-else-if="modelos && modelos.length === 0"
                key="vacio"
                icon="$equipo"
                sin-padding
                title="Aún no hay equipos"
              />

              <div v-else-if="modelos" key="modelos" class="d-flex flex-column ga-4">
                <template v-for="(m, i) in modelos" :key="m.equipoId">
                  <v-divider v-if="i > 0" />

                  <div class="d-flex flex-column ga-2">
                    <div class="d-flex flex-wrap align-center justify-space-between ga-2">
                      <div>
                        <p class="text-title-medium">{{ m.nombre }}</p>
                        <p class="text-body-small text-text-muted">{{ [m.clave, m.marcaModelo].filter(Boolean).join(' · ') }}</p>
                      </div>

                      <v-chip :color="m.libres > 0 ? 'success' : 'error'" :text="libresDe(m.libres, m.numUnidades)" />
                    </div>

                    <div v-if="m.unidadesLibres.length > 0 || m.ocupadas.length > 0" class="d-flex flex-wrap align-center ga-2">
                      <v-chip v-for="u in m.unidadesLibres" :key="u.unidadId" color="success" :text="`${u.clave} · Libre`" />

                      <v-chip
                        v-for="u in m.ocupadas"
                        :key="`${u.unidadId}-${u.folio ?? u.motivo}`"
                        :append-icon="u.cirugiaId ? '$abrir' : undefined"
                        :color="u.folio ? 'surface-variant' : 'warning'"
                        :text="`${u.clave} · ${motivoOcupada(u)}`"
                        :to="u.cirugiaId ? `/cirugias/${u.cirugiaId}` : undefined"
                      />
                    </div>
                  </div>
                </template>
              </div>
            </v-fade-transition>
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>
  </v-fade-transition>
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import type { VForm } from 'vuetify/components'
  import { computed, onMounted, reactive, ref, shallowRef, useId } from 'vue'
  import { useDisplay } from 'vuetify'
  import CampoFecha from '@/components/CampoFecha.vue'
  import CampoHora from '@/components/CampoHora.vue'
  import Dato from '@/components/Dato.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import TarjetaMetrica from '@/components/TarjetaMetrica.vue'
  import { ApiError } from '@/services/api'
  import {
    disponibilidad, type DisponibilidadEquipo, dondeEsta, ESTADOS_UNIDAD, estadoUnidad, libresDe, motivoOcupada, type UnidadTablero,
  } from '@/services/disponibilidad'
  import { fechaHora } from '@/utils/formato'
  import { fechaDesde, fechaHoraDespuesDe, requerido } from '@/utils/rules'

  const TODOS = 'TODOS'

  const { mobile } = useDisplay()

  const columnas: DataTableHeader<UnidadTablero>[] = [
    { key: 'clave', title: 'Unidad', sortable: true },
    { key: 'modelo', title: 'Modelo', sortable: false },
    { key: 'estado', title: 'Estado', sortable: false },
    { key: 'donde', title: 'Dónde está', sortable: false },
    { key: 'libre', title: 'Libre a partir de', sortable: false },
    { key: 'reserva', title: 'Próxima reserva', sortable: false },
  ]

  // Unidades: se traen todas y se filtran aquí para que los contadores cuadren.
  const unidades = shallowRef<UnidadTablero[]>([])
  const cargando = ref(false)
  const listo = ref(false)
  const error = ref('')

  async function cargar () {
    cargando.value = true
    error.value = ''
    try {
      unidades.value = await disponibilidad.unidades()
    } catch (error_) {
      error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
    } finally {
      cargando.value = false
      listo.value = true
    }
  }
  onMounted(cargar)

  const resumen = computed(() => ESTADOS_UNIDAD.map(e => ({
    ...e,
    total: unidades.value.filter(u => u.estado === e.value).length,
  })))

  const filtro = ref<string>(TODOS)
  const busqueda = ref('')

  // Búsqueda por clave de la unidad o del modelo, o por nombre del modelo.
  const buscadas = computed(() => {
    const q = busqueda.value.trim().toLocaleLowerCase('es-MX')
    if (q === '') {
      return unidades.value
    }
    return unidades.value.filter(u =>
      [u.clave, u.equipoClave, u.equipoNombre].some(t => t.toLocaleLowerCase('es-MX').includes(q)))
  })

  const filtros = computed(() => [
    { value: TODOS, title: 'Todos', total: buscadas.value.length },
    ...ESTADOS_UNIDAD.map(e => ({ value: e.value as string, title: e.title as string, total: buscadas.value.filter(u => u.estado === e.value).length })),
  ])

  const visibles = computed(() => (filtro.value === TODOS ? buscadas.value : buscadas.value.filter(u => u.estado === filtro.value)))

  function limpiarFiltros () {
    filtro.value = TODOS
    busqueda.value = ''
  }

  const donde = (u: UnidadTablero) => dondeEsta(u.estado, u.hospital)

  // Fuera de servicio no tiene fecha de regreso; en mantenimiento, libre a partir del regreso estimado.
  function libre (u: UnidadTablero) {
    if (u.estado === 'FUERA') {
      return 'Sin fecha'
    }
    return u.libreDesde ? fechaHora(u.libreDesde) : 'Ahora'
  }
  const reserva = (u: UnidadTablero) => (u.proximaReserva ? `${u.proximaReserva.folio} · ${fechaHora(u.proximaReserva.entrega)}` : '')

  // ¿Qué está libre de A a B?
  const idConsulta = `consulta-${useId()}`
  const formConsulta = ref<VForm>()
  const ventana = reactive({ desdeFecha: '', desdeHora: '', hastaFecha: '', hastaHora: '' })
  const desde = computed(() => (ventana.desdeFecha && ventana.desdeHora ? `${ventana.desdeFecha}T${ventana.desdeHora}` : ''))
  const hasta = computed(() => (ventana.hastaFecha && ventana.hastaHora ? `${ventana.hastaFecha}T${ventana.hastaHora}` : ''))
  const modelos = shallowRef<DisponibilidadEquipo[] | null>(null)
  const consultando = ref(false)
  const errorConsulta = ref('')

  async function consultar () {
    const { valid } = await formConsulta.value!.validate()
    if (!valid) {
      return
    }
    consultando.value = true
    errorConsulta.value = ''
    try {
      modelos.value = await disponibilidad.equipos({ desde: desde.value, hasta: hasta.value })
    } catch (error_) {
      modelos.value = null
      errorConsulta.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
    } finally {
      consultando.value = false
    }
  }
</script>
