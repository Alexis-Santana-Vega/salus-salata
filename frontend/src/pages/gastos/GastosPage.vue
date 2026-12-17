<!--
  Gastos operativos (mock: Gastos; docs/09 § 16). Resumen del periodo (por
  defecto el mes en curso): total, número de gastos y las cirugías con más
  gasto. Listado por cursor con búsqueda (folio o concepto) y filtros
  (periodo, categoría, cobrable) como chips. Web: tabla; móvil: lista.
  Editar y borrar solo si la cirugía acepta gastos (Programada o En entrega).
-->
<template>
  <page-header titulo="Gastos operativos">
    <template #acciones>
      <btn-primario prepend-icon="$agregar" @click="abrir(null)">Registrar gasto</btn-primario>
    </template>
  </page-header>

  <v-row>
    <!-- Periodo -->
    <v-col cols="12">
      <div class="d-flex flex-wrap align-center ga-2">
        <btn-icono aria-label="Mes anterior" icon="$diaAnterior" @click="moverMes(-1)" />
        <span class="text-title-medium">{{ textoPeriodo }}</span>
        <btn-icono aria-label="Mes siguiente" icon="$diaSiguiente" @click="moverMes(1)" />
        <btn-secundario v-if="!esMesActual" @click="irAMesActual">Mes en curso</btn-secundario>
      </div>
    </v-col>

    <!-- Resumen del periodo -->
    <v-col cols="12">
      <v-skeleton-loader v-if="cargandoResumen && !resumen" type="card" />

      <estado-vacio
        v-else-if="errorResumen && !resumen"
        icon="$sinConexion"
        :text="errorResumen"
        title="No se pudo cargar el resumen"
      >
        <template #actions>
          <btn-secundario prepend-icon="$reintentar" @click="cargarResumen">Reintentar</btn-secundario>
        </template>
      </estado-vacio>

      <v-fade-transition v-else-if="resumen" mode="out-in">
        <v-row :key="`${resumen.desde}-${resumen.hasta}`">
          <v-col cols="12" md="4">
            <tarjeta-indicador
              :contexto="`${entero(resumen.numero)} ${resumen.numero === 1 ? 'gasto' : 'gastos'}`"
              etiqueta="Total del periodo"
              icono="$gastos"
              :valor="moneda(resumen.total)"
            />
          </v-col>

          <v-col cols="12" md="8">
            <v-card class="h-100">
              <v-card-item>
                <h2 class="text-title-large">Cirugías con más gasto</h2>
              </v-card-item>

              <v-card-text v-if="masGasto.length === 0">
                <estado-vacio icon="$gastos" sin-padding title="Sin gastos en el periodo" />
              </v-card-text>

              <v-list v-else lines="two">
                <v-list-item
                  v-for="x in masGasto"
                  :key="x.cirugiaId"
                  :subtitle="`${entero(x.numero)} ${x.numero === 1 ? 'gasto' : 'gastos'} · ${porcentaje(x.porcentaje)} del total`"
                  :title="`${x.folio} · ${x.procedimiento}`"
                  :to="`/cirugias/${x.cirugiaId}`"
                >
                  <template #append>
                    <span class="text-title-medium">{{ moneda(x.total) }}</span>
                  </template>
                </v-list-item>
              </v-list>
            </v-card>
          </v-col>
        </v-row>
      </v-fade-transition>
    </v-col>

    <!-- Listado -->
    <v-col cols="12">
      <v-card>
        <v-card-text class="d-flex flex-column ga-4">
          <div class="d-flex align-center ga-2">
            <campo-busqueda
              v-model="busqueda"
              aria-label="Buscar gasto por folio o concepto"
              clearable
              maxlength="100"
              placeholder="Buscar gasto"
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
                      <v-col cols="6">
                        <campo-fecha v-model="borrador.desde" label="Desde *" :rules="[requerido]" />
                      </v-col>

                      <v-col cols="6">
                        <campo-fecha
                          v-model="borrador.hasta"
                          label="Hasta *"
                          :rules="[requerido, fechaDesde(() => borrador.desde, 'No puede ser antes de “Desde”')]"
                        />
                      </v-col>

                      <v-col cols="12">
                        <v-select
                          v-model="borrador.categoriaId"
                          clearable
                          :items="categorias"
                          label="Categoría"
                          no-data-text="Sin categorías de gasto"
                          :rules="[enLista(categorias)]"
                        />
                      </v-col>

                      <v-col cols="12">
                        <v-select
                          v-model="borrador.cobrable"
                          clearable
                          :items="OPCIONES_COBRABLE"
                          label="En cotización"
                          :rules="[enLista(OPCIONES_COBRABLE)]"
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
            title="No se pudieron cargar los gastos"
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
            :title="hayFiltros ? 'Sin gastos con esos filtros' : 'Sin gastos en el periodo'"
          >
            <template #actions>
              <btn-secundario v-if="hayFiltros" prepend-icon="$limpiar" @click="limpiarTodo">Limpiar filtros</btn-secundario>
              <btn-secundario v-else prepend-icon="$agregar" @click="abrir(null)">Registrar gasto</btn-secundario>
            </template>
          </estado-vacio>

          <!-- Móvil: lista -->
          <v-list v-else-if="mobile" key="movil" lines="three">
            <v-list-item
              v-for="g in items"
              :key="g.id"
              :subtitle="`${g.folio} · ${g.categoria.nombre} · ${fecha(g.fecha)} · ${g.cobrable ? 'Cobrable' : 'Interno'}`"
              :title="g.concepto"
              :to="`/cirugias/${g.cirugiaId}`"
            >
              <template #append>
                <div class="d-flex align-center ga-2">
                  <span class="text-body-medium">{{ moneda(g.monto) }}</span>

                  <template v-if="aceptaGastos(g.estadoCirugia)">
                    <btn-icono :aria-label="`Editar ${g.concepto}`" icon="$editar" @click.prevent.stop="abrir(g)" />
                    <btn-icono :aria-label="`Borrar ${g.concepto}`" icon="$eliminar" @click.prevent.stop="baja.pedir(g)" />
                  </template>
                </div>
              </template>
            </v-list-item>
          </v-list>

          <!-- Web: tabla -->
          <v-data-table
            v-else
            key="tabla"
            :headers="columnas"
            hide-default-footer
            :items="items"
            :items-per-page="-1"
          >
            <template #[`item.folio`]="{ item }">
              <router-link class="text-primary" :to="`/cirugias/${item.cirugiaId}`">{{ item.folio }}</router-link>
            </template>

            <template #[`item.categoria`]="{ item }"><v-chip :text="item.categoria.nombre" /></template>
            <template #[`item.monto`]="{ item }">{{ moneda(item.monto) }}</template>
            <template #[`item.fecha`]="{ item }">{{ fecha(item.fecha) }}</template>

            <template #[`item.cobrable`]="{ item }">
              <v-chip :color="item.cobrable ? 'success' : undefined" :text="item.cobrable ? 'Sí · cobrable' : 'No · interno'" />
            </template>

            <template #[`item.acciones`]="{ item }">
              <template v-if="aceptaGastos(item.estadoCirugia)">
                <div class="d-flex justify-end ga-2">
                  <btn-accion icono="$editar" :objeto="item.concepto" texto="Editar" @click="abrir(item)" />

                  <btn-accion
                    color="error"
                    icono="$eliminar"
                    :objeto="item.concepto"
                    texto="Eliminar"
                    @click="baja.pedir(item)"
                  />
                </div>
              </template>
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

  <dialogo-gasto v-model="dialogoAbierto" :gasto="editando" @hecho="recargarTodo" />

  <dialogo-eliminar
    v-model="baja.abierto.value"
    :eliminando="baja.eliminando.value"
    :texto="`${baja.registro.value?.concepto ?? 'El gasto'} se quitará de la cirugía ${baja.registro.value?.folio ?? ''} y de su resumen económico.`"
    titulo="¿Borrar el gasto?"
    @confirmar="baja.confirmar"
  />
</template>

<script lang="ts" setup>
  import type { Opcion } from '@/composables/useOpciones'
  import type { DataTableHeader } from 'vuetify'
  import type { VForm } from 'vuetify/components'
  import { computed, onMounted, reactive, ref, shallowRef, useId, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import { VDialog, VMenu } from 'vuetify/components'
  import BtnAccion from '@/components/BtnAccion.vue'
  import CampoFecha from '@/components/CampoFecha.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import DialogoGasto from '@/components/gastos/DialogoGasto.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import TarjetaIndicador from '@/components/TarjetaIndicador.vue'
  import { useBaja } from '@/composables/useBaja'
  import { ApiError } from '@/services/api'
  import { aceptaGastos, type FiltrosGastos, type Gasto, gastos, type ResumenGastos } from '@/services/gastos'
  import { useAvisosStore } from '@/stores/avisos'
  import { entero, fecha, finDeMes, hoyISO, mesAnio, moneda, periodo } from '@/utils/formato'
  import { enLista, fechaDesde, requerido } from '@/utils/rules'

  const ESPERA_BUSQUEDA = 300 // ms
  const MAS_GASTO = 5 // cirugías que se muestran en el resumen

  const avisos = useAvisosStore()
  const { mobile } = useDisplay()

  const OPCIONES_COBRABLE = [
    { value: 'true', title: 'Sí · cobrable' },
    { value: 'false', title: 'No · interno' },
  ]

  const columnas: DataTableHeader<Gasto>[] = [
    { key: 'folio', title: 'Cirugía', sortable: false, nowrap: true },
    { key: 'concepto', title: 'Concepto / proveedor', sortable: false },
    { key: 'categoria', title: 'Categoría', sortable: false },
    { key: 'monto', title: 'Monto', sortable: false, nowrap: true, align: 'end' },
    { key: 'fecha', title: 'Fecha', sortable: false, nowrap: true },
    { key: 'cobrable', title: 'En cotización', sortable: false, nowrap: true },
    { key: 'acciones', title: 'Acciones', sortable: false, align: 'end', nowrap: true },
  ]

  // Categorías activas para el filtro.
  const categorias = shallowRef<Opcion[]>([])
  onMounted(async () => {
    try {
      categorias.value = (await gastos.categorias()).map(k => ({ value: k.id, title: k.nombre }))
    } catch {
      // Sin opciones en el filtro; el listado sigue funcionando.
    }
  })

  // Periodo: por defecto el mes en curso; en Filtros, un rango propio.
  const hoy = hoyISO()
  const mesDe = (iso: string) => ({ desde: `${iso.slice(0, 7)}-01`, hasta: finDeMes(iso) })

  // Filtros aplicados y borrador del panel (se aplica con "Aplicar").
  interface Filtros { desde: string, hasta: string, categoriaId: string | null, cobrable: string | null }
  const vacios = (): Filtros => ({ ...mesDe(hoy), categoriaId: null, cobrable: null })
  const filtros = reactive<Filtros>(vacios())
  const borrador = reactive<Filtros>(vacios())
  const busqueda = ref('')
  const filtrosAbiertos = ref(false)
  const formFiltros = ref<VForm>()
  const idFiltros = `filtros-${useId()}`

  const esMes = computed(() => {
    const m = mesDe(filtros.desde)
    return filtros.desde === m.desde && filtros.hasta === m.hasta
  })
  const esMesActual = computed(() => esMes.value && filtros.desde === mesDe(hoy).desde)
  const textoPeriodo = computed(() => (esMes.value ? mesAnio(filtros.desde) : periodo(filtros.desde, filtros.hasta)))

  function moverMes (paso: number) {
    const d = new Date(`${filtros.desde.slice(0, 7)}-01T00:00:00Z`)
    d.setUTCMonth(d.getUTCMonth() + paso)
    Object.assign(filtros, mesDe(d.toISOString().slice(0, 10)))
  }

  function irAMesActual () {
    Object.assign(filtros, mesDe(hoy))
  }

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

  // Chips de los filtros activos (el mes en curso no cuenta como filtro).
  type Clave = 'periodo' | 'categoriaId' | 'cobrable'
  const activos = computed(() => {
    const lista: { clave: Clave, texto: string }[] = []
    if (!esMesActual.value) {
      lista.push({ clave: 'periodo', texto: textoPeriodo.value })
    }
    if (filtros.categoriaId) {
      lista.push({ clave: 'categoriaId', texto: categorias.value.find(o => o.value === filtros.categoriaId)?.title || 'Categoría' })
    }
    if (filtros.cobrable) {
      lista.push({ clave: 'cobrable', texto: OPCIONES_COBRABLE.find(o => o.value === filtros.cobrable)?.title ?? '' })
    }
    return lista
  })

  const hayFiltros = computed(() => activos.value.length > 0 || busqueda.value.trim() !== '')

  function quitar (clave: Clave) {
    if (clave === 'periodo') {
      irAMesActual()
    } else {
      filtros[clave] = null
    }
  }

  function limpiarFiltros () {
    Object.assign(filtros, vacios())
  }

  function limpiarTodo () {
    limpiarFiltros()
    busqueda.value = ''
  }

  // Resumen del periodo (petición propia: su propio skeleton).
  const resumen = shallowRef<ResumenGastos | null>(null)
  const cargandoResumen = ref(false)
  const errorResumen = ref('')
  let turnoResumen = 0

  const masGasto = computed(() => resumen.value?.porCirugia.slice(0, MAS_GASTO) ?? [])
  const porcentaje = (n: number) => `${n.toLocaleString('es-MX', { maximumFractionDigits: 1 })}%`

  async function cargarResumen () {
    const mio = ++turnoResumen
    cargandoResumen.value = true
    errorResumen.value = ''
    try {
      const r = await gastos.resumen(filtros.desde, filtros.hasta)
      if (mio === turnoResumen) {
        resumen.value = r
      }
    } catch (error_) {
      if (mio === turnoResumen) {
        resumen.value = null
        errorResumen.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      if (mio === turnoResumen) {
        cargandoResumen.value = false
      }
    }
  }

  // Listado por cursor.
  const items = shallowRef<Gasto[]>([])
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
    const f: FiltrosGastos = {
      q: busqueda.value.slice(0, 100),
      desde: filtros.desde,
      hasta: filtros.hasta,
      categoriaId: filtros.categoriaId,
      cobrable: filtros.cobrable === null ? null : filtros.cobrable === 'true',
    }
    try {
      const r = await gastos.listar(f, mas ? cursor.value : null)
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

  function recargarTodo () {
    cargar()
    cargarResumen()
  }

  let espera: ReturnType<typeof setTimeout> | undefined
  watch(busqueda, () => {
    clearTimeout(espera)
    espera = setTimeout(() => cargar(), ESPERA_BUSQUEDA)
  })
  watch(() => [filtros.desde, filtros.hasta], cargarResumen)
  watch(filtros, () => cargar(), { deep: true })
  onMounted(recargarTodo)

  // Registrar / editar y borrar.
  const dialogoAbierto = ref(false)
  const editando = shallowRef<Gasto | null>(null)

  function abrir (g: Gasto | null) {
    editando.value = g
    dialogoAbierto.value = true
  }

  const baja = useBaja<Gasto>(gastos.eliminar, 'Gasto borrado', recargarTodo)
</script>
