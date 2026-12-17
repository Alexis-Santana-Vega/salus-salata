<!--
  Inventario de insumos (mock: Inventario / InventarioMovil). Mosaicos del
  resumen, listado con búsqueda, filtros (estado y tipo de material) con chips
  de filtros activos, registrar entrada y últimos movimientos. La fila (o la
  tarjeta en móvil) abre la ficha; el lápiz, la edición.
-->
<template>
  <page-header subtitulo="Stock y precios" titulo="Inventario de insumos">
    <template #acciones>
      <btn-secundario prepend-icon="$entrada" @click="entradaAbierta = true">Registrar entrada</btn-secundario>
      <btn-primario prepend-icon="$agregar" to="/insumos/alta">Nuevo insumo</btn-primario>
    </template>
  </page-header>

  <v-row>
    <!-- Mosaicos del resumen: petición propia con su skeleton -->
    <template v-if="!resumen">
      <v-col v-for="n in 4" :key="n" cols="6" md="3">
        <v-skeleton-loader v-if="!errorResumen" type="article" />
      </v-col>
    </template>

    <v-col
      v-for="m in mosaicos"
      v-else
      :key="m.etiqueta"
      cols="6"
      md="3"
    >
      <tarjeta-metrica :color="m.color" :contexto="m.contexto" :etiqueta="m.etiqueta" :valor="m.valor" />
    </v-col>

    <v-col cols="12">
      <listado-crud
        v-model:busqueda="busqueda"
        v-model:estado="estado"
        v-model:orden="orden"
        v-model:pagina="pagina"
        v-model:por-pagina="porPagina"
        abrible
        campo-titulo="descripcion"
        :cargando="cargando"
        :columnas="columnas"
        :error="error"
        :hay-busqueda="hayBusqueda"
        :hay-filtros="activos.length > 0"
        :items="items"
        :listo="listo"
        :nuevo="{ texto: 'Nuevo insumo', to: '/insumos/alta' }"
        placeholder="Buscar insumo"
        :subtitulo="subtitulo"
        :total="total"
        vacio="insumos"
        @abrir="i => router.push(`/insumos/${i.id}`)"
        @editar="i => router.push(`/insumos/${i.id}/editar`)"
        @eliminar="i => pedir(i)"
        @limpiar="limpiarFiltros"
        @reactivar="reactivar"
        @reintentar="cargar"
      >
        <template #filtros>
          <component :is="mobile ? VDialog : VMenu" v-model="filtrosAbiertos" v-bind="propsFiltros">
            <template #activator="{ props: activador }">
              <btn-secundario v-bind="activador" prepend-icon="$filtros">
                Filtros
                <v-badge v-if="activos.length > 0" color="primary" :content="activos.length" inline />
              </btn-secundario>
            </template>

            <v-card>
              <v-card-item>
                <v-card-title>{{ mobile ? 'Filtros y orden' : 'Filtros' }}</v-card-title>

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
                        :items="ESTADOS_STOCK"
                        label="Estado"
                        :rules="[enLista(ESTADOS_STOCK)]"
                      />
                    </v-col>

                    <v-col cols="12">
                      <v-autocomplete
                        v-model="borrador.tipoMaterialId"
                        clearable
                        :items="tipos.opciones.value"
                        label="Tipo de material"
                        :loading="tipos.cargando.value"
                        no-data-text="No hay tipos con ese nombre"
                        :rules="[enLista(tipos.opciones.value)]"
                      />
                    </v-col>

                    <!-- En móvil no hay encabezados de tabla: el orden se elige aquí -->
                    <v-col v-if="mobile" cols="12">
                      <v-select
                        v-model="borrador.orden"
                        :items="ORDENES"
                        label="Ordenar por"
                        :rules="[enLista(ORDENES)]"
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
        </template>

        <template #activos>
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
        </template>

        <template #[`item.clave`]="{ item }">
          <router-link class="text-primary" :to="`/insumos/${item.id}`" @click.stop>{{ item.clave }}</router-link>
        </template>

        <template #[`item.entradas`]="{ item }">{{ entero(item.entradas) }}</template>
        <template #[`item.usadas`]="{ item }">{{ entero(item.usadas) }}</template>
        <template #[`item.stockActual`]="{ item }">{{ entero(item.stockActual) }}</template>
        <template #[`item.stockMinimo`]="{ item }">{{ entero(item.stockMinimo) }}</template>

        <template #[`item.estado`]="{ item }">
          <v-chip :color="estadoStock(item.estado).color" :text="estadoStock(item.estado).title" />
        </template>
      </listado-crud>
    </v-col>

    <!-- Últimos movimientos: petición propia con su skeleton -->
    <v-col cols="12">
      <v-card>
        <v-card-item title="Últimos movimientos" />

        <v-skeleton-loader v-if="!movimientosListos" :type="mobile ? 'list-item-two-line@3' : 'table-tbody'" />

        <v-fade-transition v-else mode="out-in">
          <estado-vacio
            v-if="errorMovimientos"
            key="error"
            icon="$sinConexion"
            :text="errorMovimientos"
            title="No se pudo cargar la información"
          >
            <btn-secundario prepend-icon="$reintentar" @click="cargarMovimientos">Reintentar</btn-secundario>
          </estado-vacio>

          <estado-vacio v-else-if="ultimos.length === 0" key="vacio" icon="$vacio" title="Sin movimientos" />

          <!-- Móvil: lista -->
          <v-list v-else-if="mobile" key="movil" lines="two">
            <v-list-item
              v-for="m in ultimos"
              :key="m.id"
              :subtitle="[tipoMovimiento(m).title, m.folio, m.usuario, fechaHora(m.fecha)].filter(Boolean).join(' · ')"
              :title="`${m.clave} · ${m.descripcion}`"
              :to="`/insumos/${m.insumoId}`"
            >
              <template #append>
                <span class="text-title-small">{{ conSigno(m.cantidad) }}</span>
              </template>
            </v-list-item>
          </v-list>

          <!-- Web: tabla -->
          <v-data-table
            v-else
            key="tabla"
            :headers="columnasMovimientos"
            hide-default-footer
            :items="ultimos"
            :items-per-page="-1"
          >
            <template #[`item.fecha`]="{ item }">{{ fechaHora(item.fecha) }}</template>

            <template #[`item.insumo`]="{ item }">
              <router-link class="text-primary" :to="`/insumos/${item.insumoId}`">{{ item.clave }}</router-link>
              · {{ item.descripcion }}
            </template>

            <template #[`item.tipo`]="{ item }">
              <v-chip :color="tipoMovimiento(item).color" :text="tipoMovimiento(item).title" />
            </template>

            <template #[`item.cantidad`]="{ item }">{{ conSigno(item.cantidad) }}</template>

            <template #[`item.folio`]="{ item }">
              <router-link v-if="item.cirugiaId && item.folio" class="text-primary" :to="`/cirugias/${item.cirugiaId}`">{{ item.folio }}</router-link>
              <dato v-else vacio="Sin folio" />
            </template>
          </v-data-table>
        </v-fade-transition>
      </v-card>
    </v-col>
  </v-row>

  <dialogo-eliminar
    v-model="abierto"
    :eliminando="eliminando"
    :texto="`${registro?.clave} dejará de aparecer al programar cirugías. Su clave no se podrá volver a usar.`"
    titulo="¿Eliminar el insumo?"
    @confirmar="confirmar"
  />

  <dialogo-movimiento-insumo v-model="entradaAbierta" modo="entrada" @hecho="recargarTodo" />
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import type { VForm } from 'vuetify/components'
  import { computed, onMounted, reactive, ref, shallowRef, useId, watch } from 'vue'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import { VDialog, VMenu } from 'vuetify/components'
  import Dato from '@/components/Dato.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import DialogoMovimientoInsumo from '@/components/DialogoMovimientoInsumo.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import ListadoCrud from '@/components/ListadoCrud.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import TarjetaMetrica from '@/components/TarjetaMetrica.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useListado } from '@/composables/useListado'
  import { useOpciones } from '@/composables/useOpciones'
  import { useReactivar } from '@/composables/useReactivar'
  import { ApiError } from '@/services/api'
  import { tiposMaterial } from '@/services/catalogosSimples'
  import {
    conSigno, ESTADOS_STOCK, estadoStock, type Insumo, insumos, type Movimiento, movimientos,
    type ResumenInventario, resumenInventario, tipoMovimiento,
  } from '@/services/insumos'
  import { entero, fechaHora, piezas } from '@/utils/formato'
  import { enLista } from '@/utils/rules'

  const router = useRouter()
  const { mobile } = useDisplay()

  const tipos = useOpciones(tiposMaterial.listar, 'nombre', t => ({ value: t.id, title: t.nombre }))

  // Filtros aplicados y borrador del panel (se aplica con "Aplicar").
  interface Filtros { estado: string | null, tipoMaterialId: string | null }
  const vacios = (): Filtros => ({ estado: null, tipoMaterialId: null })
  const filtros = reactive<Filtros>(vacios())

  const { items, total, cargando, listo, error, busqueda, estado, pagina, porPagina, orden, hayBusqueda, cargar }
    = useListado(p => insumos.listarCon(p, { ...filtros }), 'clave')
  const { reactivar } = useReactivar(insumos.reactivar, 'Insumo reactivado', cargar)
  const { abierto, eliminando, registro, pedir, confirmar }
    = useBaja<Insumo>(insumos.eliminar, 'Insumo eliminado', recargarTodo)

  // Columnas del mock ("Stock inicial" = suma de entradas).
  const columnas: DataTableHeader<Insumo>[] = [
    { key: 'clave', title: 'Clave', sortable: true, nowrap: true },
    { key: 'descripcion', title: 'Descripción / material', sortable: true },
    { key: 'entradas', title: 'Entradas', sortable: false, align: 'end' },
    { key: 'usadas', title: 'Usadas', sortable: false, align: 'end' },
    { key: 'stockActual', title: 'Stock actual', sortable: true, align: 'end' },
    { key: 'stockMinimo', title: 'Mínimo', sortable: true, align: 'end' },
    { key: 'estado', title: 'Estado', sortable: false, nowrap: true },
  ]

  function subtitulo (i: Insumo) {
    const partes = [i.clave, i.stockActual === 0 ? 'sin stock' : `stock ${entero(i.stockActual)}`]
    if (i.apartado > 0) {
      partes.push(`${entero(i.apartado)} apartadas`)
    }
    partes.push(estadoStock(i.estado).title)
    return partes.join(' · ')
  }

  // Panel de filtros: popover en web, pantalla completa en móvil (como Cirugías).
  const ORDENES = [
    { value: 'clave', title: 'Clave (A–Z)' },
    { value: 'stockActual', title: 'Stock (menor primero)' },
    { value: 'descripcion', title: 'Descripción' },
  ]
  const borrador = reactive({ ...vacios(), orden: 'clave' })
  const filtrosAbiertos = ref(false)
  const formFiltros = ref<VForm>()
  const idFiltros = `filtros-${useId()}`
  const propsFiltros = computed(() => (mobile.value
    ? { fullscreen: true }
    : { closeOnContentClick: false, location: 'bottom end' as const, width: 400 }))

  watch(filtrosAbiertos, a => {
    if (a) {
      Object.assign(borrador, filtros, { orden: orden.value[0]?.key ?? 'clave' })
    }
  })

  async function aplicar () {
    const { valid } = await formFiltros.value!.validate()
    if (!valid) {
      return
    }
    filtros.estado = borrador.estado
    filtros.tipoMaterialId = borrador.tipoMaterialId
    if (mobile.value && borrador.orden !== orden.value[0]?.key) {
      orden.value = [{ key: borrador.orden, order: 'asc' }]
    }
    filtrosAbiertos.value = false
  }

  function restablecer () {
    Object.assign(borrador, vacios(), { orden: 'clave' })
  }

  // Chips de los filtros activos.
  const activos = computed(() => {
    const lista: { clave: keyof Filtros, texto: string }[] = []
    if (filtros.estado) {
      lista.push({ clave: 'estado', texto: `Estado: ${estadoStock(filtros.estado).title.toLowerCase()}` })
    }
    if (filtros.tipoMaterialId) {
      lista.push({ clave: 'tipoMaterialId', texto: `Tipo: ${tipos.titulo(filtros.tipoMaterialId) || 'elegido'}` })
    }
    return lista
  })

  function quitar (clave: keyof Filtros) {
    filtros[clave] = null
  }

  function limpiarFiltros () {
    Object.assign(filtros, vacios())
  }

  // Al cambiar los filtros se vuelve a la primera página.
  watch(filtros, () => {
    if (pagina.value === 1) {
      cargar()
    } else {
      pagina.value = 1
    }
  })

  // Mosaicos
  const resumen = shallowRef<ResumenInventario | null>(null)
  const errorResumen = ref(false)

  async function cargarResumen () {
    try {
      resumen.value = await resumenInventario()
      errorResumen.value = false
    } catch {
      errorResumen.value = true // los mosaicos no bloquean el listado
    }
  }

  function claves (c: { total: number, claves: string[] }, porDefecto: string) {
    return c.claves.length > 0 ? c.claves.join(' · ') + (c.total > c.claves.length ? '…' : '') : porDefecto
  }

  const mosaicos = computed(() => {
    const r = resumen.value
    if (!r) {
      return []
    }
    return [
      { etiqueta: 'Insumos activos', valor: entero(r.insumos), color: 'info', contexto: `${piezas(r.piezas)} en stock` },
      { etiqueta: 'Bajo mínimo', valor: entero(r.bajoMinimo.total), color: 'warning', contexto: claves(r.bajoMinimo, 'Todo sobre el mínimo') },
      { etiqueta: 'Sin stock', valor: entero(r.sinStock.total), color: 'error', contexto: claves(r.sinStock, 'Todos con existencias') },
      { etiqueta: 'Retornadas este mes', valor: entero(r.mes.retornadas), color: 'success', contexto: `de ${piezas(r.mes.llevadas)} llevadas` },
    ]
  })

  // Últimos movimientos
  const ultimos = shallowRef<Movimiento[]>([])
  const movimientosListos = ref(false)
  const errorMovimientos = ref('')

  const columnasMovimientos: DataTableHeader<Movimiento>[] = [
    { key: 'fecha', title: 'Fecha', sortable: false, nowrap: true },
    { key: 'insumo', title: 'Insumo', sortable: false },
    { key: 'tipo', title: 'Tipo', sortable: false, nowrap: true },
    { key: 'cantidad', title: 'Cantidad', sortable: false, align: 'end' },
    { key: 'folio', title: 'Cirugía', sortable: false, nowrap: true },
    { key: 'usuario', title: 'Usuario', sortable: false },
  ]

  async function cargarMovimientos () {
    try {
      ultimos.value = (await movimientos.ultimos(5)).data
      errorMovimientos.value = ''
    } catch (error_) {
      errorMovimientos.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
    } finally {
      movimientosListos.value = true
    }
  }

  onMounted(() => {
    cargarResumen()
    cargarMovimientos()
  })

  // Tras una entrada o una baja cambian el listado, los mosaicos y los movimientos.
  const entradaAbierta = ref(false)

  function recargarTodo () {
    return Promise.all([cargar(), cargarResumen(), cargarMovimientos()])
  }
</script>
