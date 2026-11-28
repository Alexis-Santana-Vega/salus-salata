<!--
  Listado de un catálogo (mock: Catálogos / CatalogosMovil, guía 05 › CRUD).
  Web: card con buscador y tabla paginada en el servidor, columnas ordenables y
  acciones por fila (editar, eliminar); con `abrible`, la fila abre la ficha.
  Móvil: lista de tarjetas con chevron.
  Todo el diseño del listado vive aquí: cambiarlo cambia todos los catálogos.
-->
<template>
  <v-card>
    <v-card-text :class="{ 'd-flex flex-column ga-4': $slots.activos }">
      <div v-if="$slots.filtros" class="d-flex align-center ga-2">
        <campo-busqueda
          v-model="busqueda"
          :aria-label="placeholder"
          clearable
          :placeholder="placeholder"
        />

        <slot name="filtros" />
      </div>

      <campo-busqueda
        v-else
        v-model="busqueda"
        :aria-label="placeholder"
        clearable
        :placeholder="placeholder"
      />

      <!-- Chips de filtros activos (listados con filtros) -->
      <slot name="activos" />
    </v-card-text>

    <!-- Primera carga: un solo skeleton para todo el contenido -->
    <v-skeleton-loader v-if="!listo" :type="mobile ? 'list-item-two-line@5' : 'table-tbody'" />

    <v-fade-transition v-else mode="out-in">
      <!-- Error al consultar -->
      <estado-vacio
        v-if="error"
        key="error"
        icon="$sinConexion"
        :text="error"
        title="No se pudo cargar la información"
      >
        <template #actions>
          <v-btn :disabled="cargando" :loading="cargando" prepend-icon="$reintentar" @click="emit('reintentar')">
            {{ cargando ? 'Cargando' : 'Reintentar' }}
          </v-btn>
        </template>
      </estado-vacio>

      <!-- Sin registros o sin coincidencias -->
      <estado-vacio
        v-else-if="total === 0 && hayFiltros"
        key="filtros"
        icon="$sinResultados"
        text="Pruebe con otra palabra o quite los filtros aplicados."
        title="Sin coincidencias"
      >
        <template #actions>
          <v-btn prepend-icon="$limpiar" @click="busqueda = ''; emit('limpiar')">Limpiar filtros</v-btn>
        </template>
      </estado-vacio>

      <estado-vacio
        v-else-if="total === 0"
        key="vacio"
        :icon="hayBusqueda ? '$sinResultados' : '$vacio'"
        :text="hayBusqueda ? 'Pruebe con otra búsqueda.' : textoVacio"
        :title="hayBusqueda ? `Sin coincidencias para “${busqueda.trim()}”` : tituloVacio"
      >
        <template #actions>
          <v-btn v-if="hayBusqueda" prepend-icon="$limpiar" @click="busqueda = ''">Limpiar búsqueda</v-btn>
          <btn-primario v-else-if="nuevo" prepend-icon="$agregar" :to="nuevo.to">{{ nuevo.texto }}</btn-primario>
        </template>
      </estado-vacio>

      <!-- Móvil: tarjetas -->
      <div v-else-if="mobile" key="movil">
        <v-list lines="two">
          <v-list-item
            v-for="item in items"
            :key="(item as Fila).id"
            append-icon="$abrir"
            :subtitle="subtitulo?.(item)"
            :title="String((item as Fila)[campoTitulo])"
            @click="abrible ? emit('abrir', item) : emit('editar', item)"
          />
        </v-list>

        <v-pagination v-model="pagina" :disabled="cargando" :length="paginas" total-visible="5" />
      </div>

      <!-- Web: tabla -->
      <v-data-table-server
        v-else
        key="tabla"
        v-model:items-per-page="porPagina"
        v-model:page="pagina"
        v-model:sort-by="orden"
        :headers="encabezados"
        :items="items"
        :items-length="total"
        :loading="cargando"
        must-sort
        @click:row="abrirFila"
      >
        <template v-for="(_, nombre) in slotsDeCelda" #[nombre]="scope">
          <slot :name="nombre" v-bind="scope" />
        </template>

        <template #[`item.acciones`]="{ item }">
          <div class="d-flex justify-end ga-2">
            <btn-icono :aria-label="`Editar ${String((item as Fila)[campoTitulo])}`" icon="$editar" @click.stop="emit('editar', item)" />
            <btn-icono :aria-label="`${accionBaja ?? 'Eliminar'} ${String((item as Fila)[campoTitulo])}`" icon="$eliminar" @click.stop="emit('eliminar', item)" />
          </div>
        </template>

        <!-- Al paginar u ordenar: skeleton de filas -->
        <template #loading>
          <v-skeleton-loader type="table-row@5" />
        </template>
      </v-data-table-server>
    </v-fade-transition>
  </v-card>
</template>

<script lang="ts" setup generic="T extends { id: string }">
  import type { Orden } from '@/composables/useListado'
  import type { DataTableHeader } from 'vuetify'
  import { computed, useSlots } from 'vue'
  import { useDisplay } from 'vuetify'
  import EstadoVacio from '@/components/EstadoVacio.vue'

  type Fila = Record<string, unknown> & { id: string }

  const props = defineProps<{
    columnas: DataTableHeader<T>[]
    items: T[]
    total: number
    cargando: boolean
    listo: boolean
    error: string
    hayBusqueda: boolean
    campoTitulo: string // campo que titula la tarjeta en móvil
    subtitulo?: (item: T) => string
    placeholder: string
    tituloVacio: string
    textoVacio: string
    nuevo?: { texto: string, to: string }
    abrible?: boolean // tiene ficha: la fila (y la tarjeta en móvil) la abre; el lápiz edita
    hayFiltros?: boolean // hay filtros aplicados (slot `filtros`): el vacío ofrece limpiarlos
    accionBaja?: string // texto de la baja ("Desactivar"); por omisión "Eliminar"
  }>()

  const emit = defineEmits<{
    editar: [item: T]
    abrir: [item: T]
    eliminar: [item: T]
    reintentar: []
    limpiar: [] // "Limpiar filtros" del estado vacío
  }>()

  const busqueda = defineModel<string>('busqueda', { required: true })
  const pagina = defineModel<number>('pagina', { required: true })
  const porPagina = defineModel<number>('porPagina', { required: true })
  const orden = defineModel<Orden[]>('orden', { required: true })

  const { mobile } = useDisplay()
  const slots = useSlots()

  // La columna de acciones se agrega sola al final.
  const encabezados = computed<DataTableHeader<T>[]>(() => [
    ...props.columnas,
    { key: 'acciones', title: 'Acciones', sortable: false, align: 'end' },
  ])

  // Celdas personalizadas que manda la página (#item.campo).
  const slotsDeCelda = computed(() =>
    Object.fromEntries(Object.entries(slots).filter(([n]) => n.startsWith('item.'))),
  )

  const paginas = computed(() => Math.max(1, Math.ceil(props.total / porPagina.value)))

  function abrirFila (_: Event, fila: { item: T }) {
    if (props.abrible) {
      emit('abrir', fila.item)
    }
  }
</script>
