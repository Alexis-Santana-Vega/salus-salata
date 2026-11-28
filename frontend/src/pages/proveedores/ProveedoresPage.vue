<!--
  Proveedores (mock: Proveedores). Listado con búsqueda, qué surte, contacto,
  teléfono y registros ligados; alta y edición en diálogo. La baja es lógica:
  los equipos e insumos ligados lo conservan.
-->
<template>
  <page-header titulo="Proveedores">
    <template #acciones>
      <btn-primario :block="mobile" prepend-icon="$agregar" @click="abrir(null)">Nuevo proveedor</btn-primario>
    </template>
  </page-header>

  <v-row>
    <v-col cols="12">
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
        placeholder="Buscar proveedor"
        :subtitulo="p => [surte(p.surte).title, p.contacto, p.telefono, ligados(p)].filter(Boolean).join(' · ')"
        texto-vacio="Registre quién surte el equipo médico y los insumos."
        titulo-vacio="Aún no hay proveedores"
        :total="total"
        @editar="p => abrir(p)"
        @eliminar="p => pedir(p)"
        @reintentar="cargar"
      >
        <template #[`item.nombre`]="{ item }"><span class="text-title-small">{{ item.nombre }}</span></template>

        <template #[`item.surte`]="{ item }">
          <v-chip :color="surte(item.surte).color" :text="surte(item.surte).title" />
        </template>

        <template #[`item.contacto`]="{ item }"><dato vacio="" :valor="item.contacto" /></template>
        <template #[`item.telefono`]="{ item }"><dato vacio="" :valor="item.telefono" /></template>
        <template #[`item.ligados`]="{ item }">{{ ligados(item) }}</template>
      </listado-crud>
    </v-col>
  </v-row>

  <dialogo-proveedor v-model="dialogoAbierto" :proveedor="elegido" @desactivar="desactivarDesdeDialogo" @guardado="cargar" />

  <dialogo-eliminar
    v-model="abierto"
    accion="Desactivar"
    :eliminando="eliminando"
    :texto="textoBaja"
    titulo="¿Desactivar el proveedor?"
    @confirmar="confirmar"
  />
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import { computed, ref, shallowRef } from 'vue'
  import { useDisplay } from 'vuetify'
  import Dato from '@/components/Dato.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import DialogoProveedor from '@/components/DialogoProveedor.vue'
  import ListadoCrud from '@/components/ListadoCrud.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useListado } from '@/composables/useListado'
  import { ligados, type Proveedor, proveedores, surte } from '@/services/proveedores'

  const { mobile } = useDisplay()
  const { items, total, cargando, listo, error, busqueda, pagina, porPagina, orden, hayBusqueda, cargar }
    = useListado(proveedores.listar, 'nombre')
  const { abierto, eliminando, registro, pedir, confirmar }
    = useBaja<Proveedor>(proveedores.eliminar, 'Proveedor desactivado', cargar)

  const columnas: DataTableHeader<Proveedor>[] = [
    { key: 'nombre', title: 'Proveedor', sortable: true },
    { key: 'surte', title: 'Surte', sortable: true, nowrap: true },
    { key: 'contacto', title: 'Contacto', sortable: true },
    { key: 'telefono', title: 'Teléfono', sortable: false, nowrap: true },
    { key: 'ligados', title: 'Registros ligados', sortable: false },
  ]

  const textoBaja = computed(() => {
    const p = registro.value
    if (!p) {
      return ''
    }
    const base = `«${p.nombre}» ya no se podrá elegir en altas nuevas.`
    return p.equipos + p.insumos > 0 ? `${base} Los registros ligados (${ligados(p)}) lo conservan.` : base
  })

  // Alta (null) o edición en el diálogo.
  const dialogoAbierto = ref(false)
  const elegido = shallowRef<Proveedor | null>(null)

  function abrir (p: Proveedor | null) {
    elegido.value = p
    dialogoAbierto.value = true
  }

  // Móvil: la baja se pide desde el diálogo de edición.
  function desactivarDesdeDialogo (p: Proveedor) {
    dialogoAbierto.value = false
    pedir(p)
  }
</script>
