<!--
  Equipos (modelos maestros) con su número de unidades. La fila abre la ficha
  del equipo (estado, ciclo y mantenimiento por unidad); el lápiz, la edición.
-->
<template>
  <page-header subtitulo="Renta por hora" titulo="Equipos">
    <template #acciones>
      <btn-primario :block="mobile" prepend-icon="$agregar" to="/equipos/alta">Nuevo equipo</btn-primario>
    </template>
  </page-header>

  <v-row>
    <v-col cols="12">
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
        :nuevo="{ texto: 'Nuevo equipo', to: '/equipos/alta' }"
        placeholder="Buscar por clave, nombre o marca"
        :total="total"
        vacio="equipos"
        @abrir="e => router.push(`/equipos/${e.id}`)"
        @editar="e => router.push(`/equipos/${e.id}/editar`)"
        @eliminar="e => pedir(e)"
        @reactivar="reactivar"
        @reintentar="cargar"
      >
        <template #[`item.costoHora`]="{ item }">{{ moneda(item.costoHora) }}</template>
        <template #[`item.numUnidades`]="{ item }">{{ entero(item.numUnidades) }}</template>
        <template #[`item.cicloMax`]="{ item }">{{ entero(item.cicloMax) }} usos</template>
        <template #[`item.purga`]="{ item }">{{ item.requierePurga ? `Cada ${item.purgaCada} usos` : 'No requiere' }}</template>
      </listado-crud>
    </v-col>
  </v-row>

  <dialogo-eliminar
    v-model="abierto"
    :eliminando="eliminando"
    :texto="`${registro?.clave} ${registro?.nombre} dejará de aparecer al programar cirugías. Su clave no se podrá volver a usar.`"
    titulo="¿Eliminar el equipo?"
    @confirmar="confirmar"
  />
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ListadoCrud from '@/components/ListadoCrud.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useListado } from '@/composables/useListado'
  import { useReactivar } from '@/composables/useReactivar'
  import { type Equipo, equipos } from '@/services/equipos'
  import { entero, moneda } from '@/utils/formato'

  const router = useRouter()
  const { mobile } = useDisplay()
  const { items, total, cargando, listo, error, busqueda, estado, pagina, porPagina, orden, hayBusqueda, cargar }
    = useListado(equipos.listar, 'clave')
  const { reactivar } = useReactivar(equipos.reactivar, 'Equipo reactivado', cargar)
  const { abierto, eliminando, registro, pedir, confirmar }
    = useBaja<Equipo>(equipos.eliminar, 'Equipo eliminado', cargar)

  const columnas: DataTableHeader<Equipo>[] = [
    { key: 'clave', title: 'Clave', sortable: true },
    { key: 'nombre', title: 'Nombre', sortable: true },
    { key: 'marcaModelo', title: 'Marca / modelo', sortable: true },
    { key: 'costoHora', title: 'Costo por hora', sortable: false, align: 'end' },
    { key: 'numUnidades', title: 'Unidades', sortable: false, align: 'end' },
    { key: 'cicloMax', title: 'Ciclo', sortable: true, align: 'end' },
    { key: 'purga', title: 'Purga', sortable: false },
  ]
</script>
