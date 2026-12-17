<!--
  Listado de un catálogo (mock: Catálogos / CatalogosMovil, guía 05 › CRUD).
  Card con buscador y v-data-table-server paginada en el servidor, columnas ordenables y
  acciones por fila (editar, eliminar); con `abrible`, la fila abre la ficha.
  En pantallas chicas la tabla usa su propio diseño móvil (no hay listas hechas a mano).
  Todo el diseño del listado vive aquí: cambiarlo cambia todos los catálogos.
-->
<template>
  <v-card>
    <v-card-text :class="{ 'd-flex flex-column ga-4': $slots.activos }">
      <div class="d-flex flex-wrap align-center ga-2">
        <campo-busqueda
          v-model="busqueda"
          :aria-label="placeholder"
          clearable
          :placeholder="placeholder"
        />

        <slot name="filtros" />

        <!-- La baja es lógica: los desactivados siguen visibles y se filtran por estado -->
        <v-select
          v-model="estado"
          aria-label="Estado"
          hide-details
          item-title="title"
          item-value="value"
          :items="ESTADOS"
          max-width="160"
          single-line
        />
      </div>

      <!-- Chips de filtros activos (listados con filtros) -->
      <slot name="activos" />
    </v-card-text>

    <!-- Primera carga: un solo skeleton para todo el contenido -->
    <v-skeleton-loader v-if="!listo" type="table-tbody" />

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
          <btn-secundario :disabled="cargando" :loading="cargando" prepend-icon="$reintentar" @click="emit('reintentar')">
            {{ cargando ? 'Cargando' : 'Reintentar' }}
          </btn-secundario>
        </template>
      </estado-vacio>

      <!-- Sin registros o sin resultados (prosa estándar: docs/14-glosario.md) -->
      <estado-vacio
        v-else-if="total === 0 && (hayFiltros || estado !== 'todos')"
        key="filtros"
        icon="$sinResultados"
        title="Sin resultados"
      >
        <template #actions>
          <btn-secundario prepend-icon="$limpiar" @click="busqueda = ''; estado = 'todos'; emit('limpiar')">Limpiar filtros</btn-secundario>
        </template>
      </estado-vacio>

      <estado-vacio
        v-else-if="total === 0"
        key="vacio"
        :icon="hayBusqueda ? '$sinResultados' : '$vacio'"
        :title="hayBusqueda ? 'Sin resultados' : `Sin ${vacio}`"
      >
        <template #actions>
          <btn-secundario v-if="hayBusqueda" prepend-icon="$limpiar" @click="busqueda = ''">Limpiar búsqueda</btn-secundario>
          <btn-secundario v-else-if="nuevo" prepend-icon="$agregar" :to="nuevo.to">{{ nuevo.texto }}</btn-secundario>
        </template>
      </estado-vacio>

      <!-- Tabla: en pantallas chicas la propia v-data-table pasa a su diseño móvil (fila apilada con el título de cada columna) -->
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
        :row-props="filaProps"
        @click:row="abrirFila"
      >
        <template v-for="(_, nombre) in slotsDeCelda" #[nombre]="scope">
          <slot :name="nombre" v-bind="scope" />
        </template>

        <template #[`item.activo`]="{ item }">
          <v-chip
            :color="(item as Fila).activo === false ? 'surface-variant' : 'success'"
            :text="(item as Fila).activo === false ? 'Inactivo' : 'Activo'"
          />
        </template>

        <!-- Activo: editar y dar de baja. Inactivo: solo reactivar. -->
        <template #[`item.acciones`]="{ item }">
          <div class="d-flex justify-end ga-2">
            <btn-accion
              v-if="(item as Fila).activo === false"
              icono="$restablecer"
              :objeto="String((item as Fila)[campoTitulo])"
              texto="Reactivar"
              @click.stop="emit('reactivar', item)"
            />

            <template v-else>
              <btn-accion icono="$editar" :objeto="String((item as Fila)[campoTitulo])" texto="Editar" @click.stop="emit('editar', item)" />

              <btn-accion
                color="error"
                icono="$eliminar"
                :objeto="String((item as Fila)[campoTitulo])"
                :texto="accionBaja ?? 'Eliminar'"
                @click.stop="emit('eliminar', item)"
              />
            </template>
          </div>
        </template>

        <!-- Pie: filas por página a la izquierda; rango y paginación a la derecha -->
        <template #bottom>
          <v-divider />

          <div class="d-flex flex-wrap align-center justify-space-between ga-4 pa-4">
            <v-select
              v-model="porPagina"
              aria-label="Filas por página"
              density="compact"
              hide-details
              :items="[10, 20, 50, 100]"
              max-width="104"
            />

            <div class="d-flex align-center ga-4">
              <span class="text-body-medium">{{ rango }}</span>

              <v-pagination
                v-model="pagina"
                :disabled="cargando"
                :length="paginas"
                :show-first-last-page="true"
                total-visible="0"
              />
            </div>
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
  import type { Estado } from '@/services/recursos'
  import type { DataTableHeader } from 'vuetify'
  import { computed, useSlots } from 'vue'
  import BtnAccion from '@/components/BtnAccion.vue'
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
    campoTitulo: string // campo que nombra la fila en las etiquetas de accesibilidad de sus acciones
    placeholder: string
    vacio: string // plural en minúsculas: el estado vacío dice "Sin {vacio}"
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
    reactivar: [item: T] // volver a activar un registro dado de baja
  }>()

  const busqueda = defineModel<string>('busqueda', { required: true })
  const pagina = defineModel<number>('pagina', { required: true })
  const porPagina = defineModel<number>('porPagina', { required: true })
  const orden = defineModel<Orden[]>('orden', { required: true })
  const estado = defineModel<Estado>('estado', { required: true })

  const slots = useSlots()

  const ESTADOS = [
    { value: 'todos', title: 'Todos' },
    { value: 'activos', title: 'Activos' },
    { value: 'inactivos', title: 'Inactivos' },
  ]

  // Las columnas de estado y de acciones se agregan solas al final.
  const encabezados = computed<DataTableHeader<T>[]>(() => [
    ...props.columnas,
    ...props.columnas.some(c => c.key === 'activo') ? [] : [{ key: 'activo', title: 'Estado', sortable: false, nowrap: true } as DataTableHeader<T>],
    { key: 'acciones', title: 'Acciones', sortable: false, align: 'end' },
  ])

  // Fila de un registro desactivado: texto tenue.
  function filaProps ({ item }: { item: T }) {
    return (item as Fila).activo === false ? { class: 'text-text-muted' } : {}
  }

  // Celdas personalizadas que manda la página (#item.campo).
  const slotsDeCelda = computed(() =>
    Object.fromEntries(Object.entries(slots).filter(([n]) => n.startsWith('item.'))),
  )

  const paginas = computed(() => Math.max(1, Math.ceil(props.total / porPagina.value)))
  const rango = computed(() => {
    const desde = (pagina.value - 1) * porPagina.value + 1
    return `${desde} - ${Math.min(pagina.value * porPagina.value, props.total)} de ${props.total}`
  })

  function abrirFila (_: Event, fila: { item: T }) {
    if (props.abrible) {
      emit('abrir', fila.item)
    }
  }
</script>
