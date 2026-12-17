<!--
  Listado de cirugías (guía 05 › Búsqueda y filtros). Buscador por folio y
  botón "Filtros" dentro de la card; filtros activos como chips. Web: tabla;
  móvil: tarjetas. Paginación por cursor con "Cargar más" (la entrega más
  reciente primero, la ordena el back).
-->
<template>
  <page-header subtitulo="Programación y estado" titulo="Cirugías">
    <template #acciones>
      <btn-primario prepend-icon="$agregar" to="/cirugias/programar">Programar cirugía</btn-primario>
    </template>
  </page-header>

  <v-row>
    <v-col cols="12">
      <v-card>
        <v-card-text class="d-flex flex-column ga-4">
          <div class="d-flex align-center ga-2">
            <campo-busqueda
              v-model="busqueda"
              aria-label="Buscar cirugía"
              clearable
              maxlength="20"
              placeholder="Folio, procedimiento, hospital o doctor"
            />

            <component :is="mobile ? VDialog : VMenu" v-model="filtrosAbiertos" v-bind="propsFiltros">
              <template #activator="{ props: activador }">
                <btn-secundario v-bind="activador" prepend-icon="$filtros">
                  Filtros
                  <v-badge v-if="activos.length > 0" color="primary" :content="activos.length" inline />
                </btn-secundario>
              </template>

              <v-card>
                <v-card-item>
                  <v-card-title>Filtros</v-card-title>

                  <template #append>
                    <btn-icono aria-label="Cerrar filtros" icon="$close" @click="filtrosAbiertos = false" />
                  </template>
                </v-card-item>

                <v-card-text>
                  <v-form :id="idFiltros" ref="formFiltros" @submit.prevent="aplicar">
                    <v-row>
                      <v-col cols="12">
                        <v-select
                          v-model="borrador.estado"
                          clearable
                          :items="ESTADOS"
                          label="Estado"
                          :rules="[enLista(ESTADOS)]"
                        />
                      </v-col>

                      <v-col cols="12">
                        <v-autocomplete
                          v-model="borrador.hospitalId"
                          clearable
                          :items="hospitales.opciones.value"
                          label="Hospital"
                          no-data-text="No hay hospitales con ese nombre"
                          :rules="[enLista(hospitales.opciones.value)]"
                        />
                      </v-col>

                      <v-col cols="12">
                        <v-autocomplete
                          v-model="borrador.doctorId"
                          clearable
                          :items="doctores.opciones.value"
                          label="Doctor"
                          no-data-text="No hay doctores con ese nombre"
                          :rules="[enLista(doctores.opciones.value)]"
                        />
                      </v-col>

                      <v-col cols="6">
                        <campo-fecha v-model="borrador.desde" label="Desde" :rules="[]" />
                      </v-col>

                      <v-col cols="6">
                        <campo-fecha
                          v-model="borrador.hasta"
                          label="Hasta"
                          :rules="[fechaDesde(() => borrador.desde, 'No puede ser antes de “Desde”')]"
                        />
                      </v-col>
                    </v-row>
                  </v-form>
                </v-card-text>

                <v-card-actions>
                  <v-spacer />
                  <btn-secundario @click="restablecer">Restablecer</btn-secundario>
                  <btn-primario :form="idFiltros" type="submit">Aplicar</btn-primario>
                </v-card-actions>
              </v-card>
            </component>
          </div>

          <v-expand-transition>
            <div v-if="activos.length > 0" class="d-flex flex-wrap align-center ga-2">
              <v-chip
                v-for="a in activos"
                :key="a.clave"
                closable
                :close-label="`Quitar filtro ${a.texto}`"
                :text="a.texto"
                @click:close="quitar(a.clave)"
              />

              <btn-secundario prepend-icon="$limpiar" @click="limpiarFiltros">Limpiar filtros</btn-secundario>
            </div>
          </v-expand-transition>
        </v-card-text>

        <!-- Carga inicial (y al cambiar filtros): un solo skeleton -->
        <v-skeleton-loader v-if="!listo || (cargando && !cargandoMas)" :type="mobile ? 'list-item-three-line@5' : 'table-tbody'" />

        <v-fade-transition v-else mode="out-in">
          <estado-vacio
            v-if="error && items.length === 0"
            key="error"
            icon="$sinConexion"
            :text="error"
            title="No se pudieron cargar las cirugías"
          >
            <template #actions>
              <btn-secundario :disabled="cargando" :loading="cargando" prepend-icon="$reintentar" @click="cargar()">
                {{ cargando ? 'Cargando' : 'Reintentar' }}
              </btn-secundario>
            </template>
          </estado-vacio>

          <estado-vacio
            v-else-if="items.length === 0"
            key="vacio"
            :icon="hayFiltros ? '$sinResultados' : '$vacio'"
            :text="hayFiltros ? 'Pruebe con otros filtros o con otro folio.' : ''"
            :title="hayFiltros ? 'Sin cirugías con esos filtros' : 'Aún no hay cirugías'"
          >
            <template #actions>
              <btn-secundario v-if="hayFiltros" prepend-icon="$limpiar" @click="limpiarTodo">Limpiar filtros</btn-secundario>
              <btn-secundario v-else prepend-icon="$agregar" to="/cirugias/programar">Programar cirugía</btn-secundario>
            </template>
          </estado-vacio>

          <!-- Móvil: tarjetas -->
          <v-list v-else-if="mobile" key="movil" lines="three">
            <v-list-item
              v-for="c in items"
              :key="c.id"
              :subtitle="`${nombreDe(c.hospital)} · ${nombreDe(c.doctor)} · ${fecha(c.fecha)}, ${horario(c.entrega, c.devolucion)} · ${moneda(c.total)}`"
              :title="`${c.folio} · ${nombreDe(c.procedimiento)}`"
              :to="`/cirugias/${c.id}`"
            >
              <template #append>
                <v-chip :color="estado(c.estado).color" :text="estado(c.estado).title" />
              </template>
            </v-list-item>
          </v-list>

          <!-- Web: tabla -->
          <v-data-table
            v-else
            key="tabla"
            :headers="columnas"
            hide-default-footer
            hover
            :items="items"
            :items-per-page="-1"
            @click:row="(_: unknown, { item }: { item: CirugiaResumen }) => router.push(`/cirugias/${item.id}`)"
          >
            <template #[`item.folio`]="{ item }">{{ item.folio }}</template>
            <template #[`item.fecha`]="{ item }">{{ fecha(item.fecha) }}</template>
            <template #[`item.horario`]="{ item }">{{ horario(item.entrega, item.devolucion) }}</template>
            <template #[`item.procedimiento`]="{ item }">{{ nombreDe(item.procedimiento) }}</template>
            <template #[`item.hospital`]="{ item }">{{ nombreDe(item.hospital) }}</template>
            <template #[`item.doctor`]="{ item }">{{ nombreDe(item.doctor) }}</template>
            <template #[`item.estado`]="{ item }"><v-chip :color="estado(item.estado).color" :text="estado(item.estado).title" /></template>
            <template #[`item.total`]="{ item }">{{ moneda(item.total) }}</template>

            <template #[`item.acciones`]="{ item }">
              <btn-accion
                icono="$abrir"
                :objeto="item.folio"
                texto="Ver"
                :to="`/cirugias/${item.id}`"
                @click.stop
              />
            </template>
          </v-data-table>
        </v-fade-transition>

        <!-- Cargar más: skeleton de filas mientras llega la siguiente página -->
        <v-skeleton-loader v-if="cargandoMas" :type="mobile ? 'list-item-three-line@2' : 'table-row@3'" />

        <v-expand-transition>
          <v-card-actions v-if="listo && (cargandoMas || (cursor && !cargando))" class="justify-center">
            <btn-secundario :disabled="cargandoMas" :loading="cargandoMas" @click="cargar(true)">
              {{ cargandoMas ? 'Cargando' : 'Cargar más' }}
            </btn-secundario>
          </v-card-actions>
        </v-expand-transition>
      </v-card>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import type { VForm } from 'vuetify/components'
  import { computed, onMounted, reactive, ref, shallowRef, useId, watch } from 'vue'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import { VDialog, VMenu } from 'vuetify/components'
  import BtnAccion from '@/components/BtnAccion.vue'
  import CampoFecha from '@/components/CampoFecha.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { useOpciones } from '@/composables/useOpciones'
  import { ApiError } from '@/services/api'
  import { type CirugiaResumen, cirugias, estado, ESTADOS, type FiltrosCirugias, nombreDe } from '@/services/cirugias'
  import { doctores as apiDoctores } from '@/services/doctores'
  import { hospitales as apiHospitales } from '@/services/hospitales'
  import { useAvisosStore } from '@/stores/avisos'
  import { fecha, horario, moneda } from '@/utils/formato'
  import { enLista, fechaDesde } from '@/utils/rules'

  const ESPERA_BUSQUEDA = 300 // ms

  const router = useRouter()
  const avisos = useAvisosStore()
  const { mobile } = useDisplay()

  const hospitales = useOpciones(apiHospitales.listar, 'nombre', h => ({ value: h.id, title: h.nombre, subtitle: h.clave }))
  const doctores = useOpciones(apiDoctores.listar, 'nombre', d => ({ value: d.id, title: d.nombre, subtitle: d.numero }))

  const columnas: DataTableHeader<CirugiaResumen>[] = [
    { key: 'folio', title: 'Folio', sortable: false, nowrap: true },
    { key: 'fecha', title: 'Fecha', sortable: false, nowrap: true },
    { key: 'horario', title: 'Entrega – devolución', sortable: false, nowrap: true },
    { key: 'procedimiento', title: 'Procedimiento', sortable: false },
    { key: 'hospital', title: 'Hospital', sortable: false },
    { key: 'doctor', title: 'Doctor', sortable: false },
    { key: 'estado', title: 'Estado', sortable: false, nowrap: true },
    { key: 'total', title: 'Total', sortable: false, nowrap: true, align: 'end' },
    { key: 'acciones', title: '', sortable: false, align: 'end' },
  ]

  // Filtros aplicados y borrador del panel (se aplica con "Aplicar").
  interface Filtros { estado: string | null, hospitalId: string | null, doctorId: string | null, desde: string, hasta: string }
  const vacios = (): Filtros => ({ estado: null, hospitalId: null, doctorId: null, desde: '', hasta: '' })
  const filtros = reactive<Filtros>(vacios())
  const borrador = reactive<Filtros>(vacios())
  const busqueda = ref('')
  const filtrosAbiertos = ref(false)
  const formFiltros = ref<VForm>()
  const idFiltros = `filtros-${useId()}`

  // Web: popover junto al botón; móvil: hoja a pantalla completa.
  const propsFiltros = computed(() => (mobile.value
    ? { fullscreen: true }
    : { closeOnContentClick: false, location: 'bottom end' as const, width: 400 }))

  watch(filtrosAbiertos, abierto => {
    if (abierto) {
      Object.assign(borrador, filtros)
    }
  })

  async function aplicar () {
    const { valid } = await formFiltros.value!.validate()
    if (!valid) {
      return
    }
    Object.assign(filtros, borrador)
    filtrosAbiertos.value = false
  }

  function restablecer () {
    Object.assign(borrador, vacios())
  }

  // Chips de los filtros activos.
  const activos = computed(() => {
    const lista: { clave: keyof Filtros, texto: string }[] = []
    if (filtros.estado) {
      lista.push({ clave: 'estado', texto: estado(filtros.estado).title })
    }
    if (filtros.hospitalId) {
      lista.push({ clave: 'hospitalId', texto: hospitales.titulo(filtros.hospitalId) || 'Hospital' })
    }
    if (filtros.doctorId) {
      lista.push({ clave: 'doctorId', texto: doctores.titulo(filtros.doctorId) || 'Doctor' })
    }
    if (filtros.desde) {
      lista.push({ clave: 'desde', texto: `Desde ${fecha(filtros.desde)}` })
    }
    if (filtros.hasta) {
      lista.push({ clave: 'hasta', texto: `Hasta ${fecha(filtros.hasta)}` })
    }
    return lista
  })

  const hayFiltros = computed(() => activos.value.length > 0 || busqueda.value.trim() !== '')

  function quitar (clave: keyof Filtros) {
    Object.assign(filtros, { [clave]: vacios()[clave] })
  }

  function limpiarFiltros () {
    Object.assign(filtros, vacios())
  }

  function limpiarTodo () {
    limpiarFiltros()
    busqueda.value = ''
  }

  // Listado por cursor.
  const items = shallowRef<CirugiaResumen[]>([])
  const cursor = ref<string | null>(null)
  const cargando = ref(false)
  const cargandoMas = ref(false)
  const listo = ref(false)
  const error = ref('')

  // Solo cuenta la respuesta de la última petición (una lenta no pisa a otra).
  let turno = 0

  async function cargar (mas = false) {
    const mio = ++turno
    cargando.value = true
    cargandoMas.value = mas
    error.value = ''
    const f: FiltrosCirugias = { ...filtros, q: busqueda.value }
    try {
      const r = await cirugias.listar(f, mas ? cursor.value : null)
      if (mio !== turno) {
        return
      }
      items.value = mas ? [...items.value, ...r.data] : r.data
      cursor.value = r.meta.nextCursor
    } catch (error_) {
      if (mio !== turno) {
        return
      }
      const mensaje = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      if (mas) {
        error.value = ''
        avisos.error(mensaje)
      } else {
        items.value = []
        cursor.value = null
        error.value = mensaje
      }
    } finally {
      if (mio === turno) {
        cargando.value = false
        cargandoMas.value = false
        listo.value = true
      }
    }
  }

  let espera: ReturnType<typeof setTimeout> | undefined
  watch(busqueda, () => {
    clearTimeout(espera)
    espera = setTimeout(() => cargar(), ESPERA_BUSQUEDA)
  })
  watch(filtros, () => cargar(), { deep: true })
  onMounted(() => cargar())
</script>
