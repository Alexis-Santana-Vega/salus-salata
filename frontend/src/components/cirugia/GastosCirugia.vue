<!--
  Gastos ligados de una cirugía (mock: Ficha › Gastos ligados). Registrar,
  editar y borrar solo mientras la cirugía acepta gastos (Programada o En
  entrega). Web: tabla; móvil: lista. Tras cada cambio emite `cambio` para
  que la ficha recargue cotización y resumen económico.
-->
<template>
  <v-card class="h-100">
    <v-card-item>
      <div class="d-flex flex-wrap align-center justify-space-between ga-2">
        <h2 class="text-title-large">Gastos ligados</h2>
        <btn-secundario v-if="cirugia.aceptaGastos" prepend-icon="$agregar" @click="abrir(null)">Registrar gasto</btn-secundario>
      </div>
    </v-card-item>

    <v-card-text v-if="cirugia.gastos.length === 0">
      <estado-vacio icon="$gastos" sin-padding title="Sin gastos ligados" />
    </v-card-text>

    <!-- Móvil: lista -->
    <v-list v-else-if="mobile" lines="two">
      <v-list-item
        v-for="g in cirugia.gastos"
        :key="g.id"
        :subtitle="`${g.categoria.nombre} · ${fecha(g.fecha)}${g.cobrable ? ' · Cobrable' : ''}`"
        :title="g.concepto"
      >
        <template #append>
          <div class="d-flex align-center ga-2">
            <span class="text-body-medium">{{ moneda(g.monto) }}</span>

            <template v-if="cirugia.aceptaGastos">
              <btn-icono :aria-label="`Editar ${g.concepto}`" icon="$editar" @click="abrir(g)" />
              <btn-icono :aria-label="`Borrar ${g.concepto}`" icon="$eliminar" @click="baja.pedir(g)" />
            </template>
          </div>
        </template>
      </v-list-item>
    </v-list>

    <!-- Web: tabla -->
    <v-table v-else>
      <thead>
        <tr>
          <th>Concepto / proveedor</th>
          <th>Categoría</th>
          <th class="text-end">Monto</th>
          <th>Fecha</th>
          <th v-if="cirugia.aceptaGastos" class="text-end">Acciones</th>
        </tr>
      </thead>

      <tbody>
        <tr v-for="g in cirugia.gastos" :key="g.id">
          <td>
            <div class="d-flex flex-wrap align-center ga-2">
              <span>{{ g.concepto }}</span>
              <v-chip v-if="g.cobrable" color="success" text="Cobrable" />
            </div>
          </td>

          <td><v-chip :text="g.categoria.nombre" /></td>
          <td class="text-end text-no-wrap">{{ moneda(g.monto) }}</td>
          <td class="text-no-wrap">{{ fecha(g.fecha) }}</td>

          <td v-if="cirugia.aceptaGastos" class="text-end text-no-wrap">
            <btn-icono :aria-label="`Editar ${g.concepto}`" icon="$editar" @click="abrir(g)" />
            <btn-icono :aria-label="`Borrar ${g.concepto}`" icon="$eliminar" @click="baja.pedir(g)" />
          </td>
        </tr>
      </tbody>
    </v-table>
  </v-card>

  <dialogo-gasto
    v-model="dialogoAbierto"
    :cirugia="{ id: cirugia.id, folio: cirugia.folio, procedimiento: cirugia.procedimiento.nombre }"
    :gasto="editando"
    @hecho="emit('cambio')"
  />

  <dialogo-eliminar
    v-model="baja.abierto.value"
    :eliminando="baja.eliminando.value"
    :texto="`${baja.registro.value?.concepto ?? 'El gasto'} se quitará de la cirugía ${cirugia.folio} y de su resumen económico.`"
    titulo="¿Borrar el gasto?"
    @confirmar="baja.confirmar"
  />
</template>

<script lang="ts" setup>
  import type { Cirugia } from '@/services/cirugias'
  import { ref, shallowRef } from 'vue'
  import { useDisplay } from 'vuetify'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import DialogoGasto from '@/components/gastos/DialogoGasto.vue'
  import { useBaja } from '@/composables/useBaja'
  import { type Gasto, gastos } from '@/services/gastos'
  import { fecha, moneda } from '@/utils/formato'

  defineProps<{ cirugia: Cirugia }>()
  const emit = defineEmits<{ cambio: [] }>()

  const { mobile } = useDisplay()

  const dialogoAbierto = ref(false)
  const editando = shallowRef<Gasto | null>(null)

  function abrir (g: Gasto | null) {
    editando.value = g
    dialogoAbierto.value = true
  }

  const baja = useBaja<Gasto>(gastos.eliminar, 'Gasto borrado', () => emit('cambio'))
</script>
