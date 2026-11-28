<!--
  Listado de un catálogo de solo nombre (pestañas Tipos de material y
  Categorías de gasto). La baja es lógica: los registros ligados lo conservan.
-->
<template>
  <listado-crud
    v-model:busqueda="busqueda"
    v-model:orden="orden"
    v-model:pagina="pagina"
    v-model:por-pagina="porPagina"
    accion-baja="Desactivar"
    campo-titulo="nombre"
    :cargando="cargando"
    :columnas="columnas"
    :error="error"
    :hay-busqueda="hayBusqueda"
    :items="items"
    :listo="listo"
    :nuevo="{ texto: def.nuevo, to: `${def.to}/alta` }"
    :placeholder="`Buscar ${def.singular}`"
    :subtitulo="x => ligadosDe(def, x.ligados)"
    :texto-vacio="`Sin ${def.plural} registrados.`"
    :titulo-vacio="`Aún no hay ${def.plural}`"
    :total="total"
    @editar="x => router.push(`${def.to}/${x.id}`)"
    @eliminar="x => pedir(x)"
    @reintentar="cargar"
  >
    <template #[`item.ligados`]="{ item }">{{ ligadosDe(def, item.ligados) }}</template>
  </listado-crud>

  <dialogo-eliminar
    v-model="abierto"
    accion="Desactivar"
    :eliminando="eliminando"
    :texto="textoBaja"
    :titulo="`¿Desactivar ${def.articulo} ${def.singular}?`"
    @confirmar="confirmar"
  />
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import { computed } from 'vue'
  import { useRouter } from 'vue-router'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ListadoCrud from '@/components/ListadoCrud.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useListado } from '@/composables/useListado'
  import { type CatalogoSimple, catalogosSimples, type ClaveCatalogo, type DefinicionCatalogo, ligadosDe } from '@/services/catalogosSimples'

  const props = defineProps<{ catalogo: ClaveCatalogo }>()

  const router = useRouter()
  // La ruta fija el catálogo: no cambia en la vida de la página.
  const def: DefinicionCatalogo = catalogosSimples[props.catalogo]

  const { items, total, cargando, listo, error, busqueda, pagina, porPagina, orden, hayBusqueda, cargar }
    = useListado(def.recurso.listar, 'nombre')
  const { abierto, eliminando, registro, pedir, confirmar }
    = useBaja<CatalogoSimple>(def.recurso.eliminar, def.desactivado, cargar)

  const columnas: DataTableHeader<CatalogoSimple>[] = [
    { key: 'nombre', title: 'Nombre', sortable: true },
    { key: 'ligados', title: 'Registros ligados', sortable: false },
  ]

  const textoBaja = computed(() => {
    const x = registro.value
    if (!x) {
      return ''
    }
    const base = `«${x.nombre}» ya no se podrá elegir en registros nuevos.`
    return x.ligados > 0 ? `${base} Los registros ligados (${ligadosDe(def, x.ligados)}) ${def.articulo === 'el' ? 'lo' : 'la'} conservan.` : base
  })
</script>
