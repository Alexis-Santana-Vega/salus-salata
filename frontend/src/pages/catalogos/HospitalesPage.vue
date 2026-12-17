<!-- Listado de hospitales (pestaña de Catálogos; mock: Catálogos › Hospitales). La fila abre la ficha. -->
<template>
  <listado-crud
    v-model:busqueda="busqueda"
    v-model:estado="estado"
    v-model:orden="orden"
    v-model:pagina="pagina"
    v-model:por-pagina="porPagina"
    abrible
    campo-titulo="nombre"
    :cargando="cargando"
    :columnas="columnas"
    :error="error"
    :hay-busqueda="hayBusqueda"
    :items="items"
    :listo="listo"
    :nuevo="{ texto: 'Nuevo hospital', to: '/catalogos/hospitales/alta' }"
    placeholder="Buscar por clave, nombre o municipio"
    :total="total"
    vacio="hospitales"
    @abrir="h => router.push(`/catalogos/hospitales/${h.id}`)"
    @editar="h => router.push(`/catalogos/hospitales/${h.id}/editar`)"
    @eliminar="h => pedir(h)"
    @reactivar="reactivar"
    @reintentar="cargar"
  >
    <template #[`item.ciudad`]="{ item }"><dato vacio="" :valor="ciudad(item.direccion)" /></template>
    <template #[`item.telefono`]="{ item }"><dato vacio="" :valor="item.telefono" /></template>
    <template #[`item.contacto`]="{ item }"><dato vacio="" :valor="item.contactos[0]?.nombre" /></template>
  </listado-crud>

  <dialogo-eliminar
    v-model="abierto"
    :eliminando="eliminando"
    :texto="`${registro?.nombre} dejará de aparecer al programar cirugías. Las cirugías que ya tiene lo conservan.`"
    titulo="¿Eliminar el hospital?"
    @confirmar="confirmar"
  />
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import { useRouter } from 'vue-router'
  import Dato from '@/components/Dato.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ListadoCrud from '@/components/ListadoCrud.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useListado } from '@/composables/useListado'
  import { useReactivar } from '@/composables/useReactivar'
  import { type Hospital, hospitales } from '@/services/hospitales'
  import { ciudad } from '@/utils/direccion'

  const router = useRouter()
  const { items, total, cargando, listo, error, busqueda, estado, pagina, porPagina, orden, hayBusqueda, cargar }
    = useListado(hospitales.listar, 'nombre')
  const { reactivar } = useReactivar(hospitales.reactivar, 'Hospital reactivado', cargar)
  const { abierto, eliminando, registro, pedir, confirmar }
    = useBaja<Hospital>(hospitales.eliminar, 'Hospital eliminado', cargar)

  const columnas: DataTableHeader<Hospital>[] = [
    { key: 'clave', title: 'Clave', sortable: true },
    { key: 'nombre', title: 'Nombre', sortable: true },
    { key: 'ciudad', title: 'Ciudad', sortable: false },
    { key: 'telefono', title: 'Teléfono', sortable: false },
    { key: 'contacto', title: 'Contacto', sortable: false },
  ]
</script>
