<!-- SOLO DESARROLLO (/dev/estados-vacios): muestra todas las variantes del estado vacío estándar. -->
<template>
  <page-header subtitulo="Variantes de EstadoVacio" titulo="Estados vacíos" />

  <v-row>
    <v-col v-for="e in ejemplos" :key="e.titulo" cols="12" md="6">
      <v-card>
        <v-card-item :title="e.nota" />

        <v-divider />

        <estado-vacio :icon="e.icono" :text="e.texto" :title="e.titulo">
          <btn-secundario v-if="e.accion" :prepend-icon="e.iconoAccion">{{ e.accion }}</btn-secundario>
        </estado-vacio>
      </v-card>
    </v-col>

    <v-col cols="12" md="6">
      <v-card>
        <v-card-item title="Sin padding (tablas y espacios apretados)" />

        <v-divider />

        <estado-vacio icon="$vacio" sin-padding title="Aún no hay registros" />
      </v-card>
    </v-col>

    <v-col cols="12" md="6">
      <v-card height="320">
        <v-card-item title="Página (centrado en toda la vista)" />

        <v-divider />

        <estado-vacio icon="$sinConexion" pagina text="Revise la conexión." title="Sin conexión">
          <btn-secundario prepend-icon="$reintentar">Reintentar</btn-secundario>
        </estado-vacio>
      </v-card>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'

  const ejemplos = [
    { nota: 'Error al cargar', icono: '$sinConexion', titulo: 'No se pudo cargar la información', texto: 'Sin conexión con el servidor.', accion: 'Reintentar', iconoAccion: '$reintentar' },
    { nota: 'Sin resultados', icono: '$sinResultados', titulo: 'Sin coincidencias', texto: 'Pruebe otros filtros.', accion: 'Limpiar filtros', iconoAccion: '$limpiar' },
    { nota: 'Sin datos', icono: '$vacio', titulo: 'Aún no hay insumos', texto: 'Cree el primero.', accion: 'Nuevo insumo', iconoAccion: '$agregar' },
    { nota: 'Sin acción', icono: '$entregas', titulo: 'Sin movimientos este día', texto: '', accion: '', iconoAccion: '' },
  ]
</script>
