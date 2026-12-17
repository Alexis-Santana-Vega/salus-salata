<!-- Listado de kits (pestaña de Catálogos): equipo e insumos que se suman al programar. -->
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
    :nuevo="{ texto: 'Nuevo kit', to: '/catalogos/kits/alta' }"
    placeholder="Buscar por clave o nombre"
    :total="total"
    vacio="kits"
    @editar="k => router.push(`/catalogos/kits/${k.id}`)"
    @eliminar="k => pedir(k)"
    @reactivar="reactivar"
    @reintentar="cargar"
  >
    <template #[`item.numElementos`]="{ item }"><dato vacio="Sin elementos" :valor="textoElementos(item.numElementos)" /></template>
  </listado-crud>

  <dialogo-eliminar
    v-model="abierto"
    :eliminando="eliminando"
    :texto="`«${registro?.nombre}» dejará de aparecer al programar cirugías.`"
    titulo="¿Eliminar el kit?"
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
  import { type Kit, kits } from '@/services/kits'
  import { textoElementos } from '@/services/plantillas'

  const router = useRouter()
  const { items, total, cargando, listo, error, busqueda, estado, pagina, porPagina, orden, hayBusqueda, cargar }
    = useListado(kits.listar, 'nombre')
  const { reactivar } = useReactivar(kits.reactivar, 'Kit reactivado', cargar)
  const { abierto, eliminando, registro, pedir, confirmar }
    = useBaja<Kit>(kits.eliminar, 'Kit eliminado', cargar)

  const columnas: DataTableHeader<Kit>[] = [
    { key: 'clave', title: 'Clave', sortable: true },
    { key: 'nombre', title: 'Nombre', sortable: true },
    { key: 'numElementos', title: 'Elementos', sortable: false, align: 'end' },
  ]
</script>
