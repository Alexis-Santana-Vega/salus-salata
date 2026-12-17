<!-- Listado de usuarios (mock: Usuarios). Solo el Sysadmin. -->
<template>
  <page-header subtitulo="Accesos y roles" titulo="Usuarios">
    <template #acciones>
      <btn-primario :block="mobile" prepend-icon="$agregar" to="/usuarios/alta">Nuevo usuario</btn-primario>
    </template>
  </page-header>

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
    :nuevo="{ texto: 'Nuevo usuario', to: '/usuarios/alta' }"
    placeholder="Buscar por usuario, nombre o correo"
    :total="total"
    vacio="usuarios"
    @editar="u => router.push(`/usuarios/${u.id}`)"
    @eliminar="u => pedir(u)"
    @reactivar="reactivar"
    @reintentar="cargar"
  >
    <template #[`item.rol`]="{ item }">
      <v-chip :color="rol(item.rol).color" :text="rol(item.rol).title" />
    </template>

    <template #[`item.doctor`]="{ item }"><dato vacio="" :valor="item.doctor?.nombre" /></template>
    <template #[`item.ultimoAcceso`]="{ item }">{{ item.ultimoAcceso ? fechaHora(item.ultimoAcceso) : 'Nunca' }}</template>
  </listado-crud>

  <dialogo-eliminar
    v-model="abierto"
    :eliminando="eliminando"
    texto="Perderá el acceso a la plataforma y se cerrarán sus sesiones. Su historial se conserva."
    :titulo="`¿Eliminar a ${registro?.nombre ?? 'este usuario'}?`"
    @confirmar="confirmar"
  />
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import Dato from '@/components/Dato.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ListadoCrud from '@/components/ListadoCrud.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useListado } from '@/composables/useListado'
  import { useReactivar } from '@/composables/useReactivar'
  import { rol, type Usuario, usuarios } from '@/services/usuarios'
  import { fechaHora } from '@/utils/formato'

  const router = useRouter()
  const { mobile } = useDisplay()
  const { items, total, cargando, listo, error, busqueda, estado, pagina, porPagina, orden, hayBusqueda, cargar }
    = useListado(usuarios.listar, 'nombre')
  const { reactivar } = useReactivar(usuarios.reactivar, 'Usuario reactivado', cargar)
  const { abierto, eliminando, registro, pedir, confirmar }
    = useBaja<Usuario>(usuarios.eliminar, 'Usuario eliminado', cargar)

  const columnas: DataTableHeader<Usuario>[] = [
    { key: 'usuario', title: 'Usuario', sortable: true },
    { key: 'nombre', title: 'Nombre', sortable: true },
    { key: 'correo', title: 'Correo', sortable: true },
    { key: 'rol', title: 'Rol', sortable: true },
    { key: 'doctor', title: 'Doctor', sortable: false },
    { key: 'ultimoAcceso', title: 'Último acceso', sortable: true },
  ]
</script>
