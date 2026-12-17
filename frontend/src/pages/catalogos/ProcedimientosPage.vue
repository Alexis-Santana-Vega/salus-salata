<!-- Listado de procedimientos (pestaña de Catálogos). -->
<template>
  <listado-crud
    v-model:busqueda="busqueda"
    v-model:estado="estado"
    v-model:orden="orden"
    v-model:pagina="pagina"
    v-model:por-pagina="porPagina"
    campo-titulo="nombre"
    :cargando="cargando"
    :columnas="columnas"
    :error="error"
    :hay-busqueda="hayBusqueda"
    :items="items"
    :listo="listo"
    :nuevo="{ texto: 'Nuevo procedimiento', to: '/catalogos/procedimientos/alta' }"
    placeholder="Buscar procedimiento"
    :total="total"
    vacio="procedimientos"
    @editar="p => router.push(`/catalogos/procedimientos/${p.id}`)"
    @eliminar="p => pedir(p)"
    @reactivar="reactivar"
    @reintentar="cargar"
  >
    <template #[`item.duracionHoras`]="{ item }"><dato vacio="Sin duración" :valor="item.duracionHoras ? `${item.duracionHoras} h` : ''" /></template>
    <template #[`item.numElementos`]="{ item }"><dato vacio="Sin plantilla" :valor="textoElementos(item.numElementos)" /></template>
  </listado-crud>

  <dialogo-eliminar
    v-model="abierto"
    :eliminando="eliminando"
    :texto="`«${registro?.nombre}» dejará de aparecer al programar cirugías. Las cirugías que ya lo usan lo conservan.`"
    titulo="¿Eliminar el procedimiento?"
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
  import { textoElementos } from '@/services/plantillas'
  import { type Procedimiento, procedimientos } from '@/services/procedimientos'

  const router = useRouter()
  const { items, total, cargando, listo, error, busqueda, estado, pagina, porPagina, orden, hayBusqueda, cargar }
    = useListado(procedimientos.listar, 'nombre')
  const { reactivar } = useReactivar(procedimientos.reactivar, 'Procedimiento reactivado', cargar)
  const { abierto, eliminando, registro, pedir, confirmar }
    = useBaja<Procedimiento>(procedimientos.eliminar, 'Procedimiento eliminado', cargar)

  const columnas: DataTableHeader<Procedimiento>[] = [
    { key: 'nombre', title: 'Nombre', sortable: true },
    { key: 'duracionHoras', title: 'Duración típica', sortable: false, align: 'end' },
    { key: 'numElementos', title: 'Plantilla', sortable: false, align: 'end' },
  ]
</script>
