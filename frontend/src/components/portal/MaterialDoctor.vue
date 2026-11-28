<!--
  Material de una cirugía para el Doctor (mock: SeguimientoDoctor › Equipo
  médico e Insumos): equipo por modelo con cantidad y estado, e insumos en
  piezas (tras la devolución, también retornadas y cobradas). Sin claves de
  unidad ni costos.
-->
<template>
  <v-col cols="12" md="6">
    <v-card class="h-100">
      <v-card-item>
        <div class="d-flex flex-wrap align-center ga-2">
          <h2 class="text-title-large font-weight-semibold">Equipo médico</h2>
          <v-chip color="primary" :text="unidades(totalEquipos)" />
        </div>
      </v-card-item>

      <v-card-text v-if="cirugia.equipos.length === 0">
        <p class="text-body-medium text-text-muted">Esta cirugía no lleva equipo.</p>
      </v-card-text>

      <v-table v-else>
        <thead>
          <tr>
            <th>Equipo</th>
            <th class="text-end">Cantidad</th>
            <th>Estado</th>
          </tr>
        </thead>

        <tbody>
          <tr v-for="(e, i) in cirugia.equipos" :key="i">
            <td>
              {{ e.nombre }}
              <span v-if="e.marcaModelo" class="text-text-muted">· {{ e.marcaModelo }}</span>
            </td>

            <td class="text-end">{{ entero(e.cantidad) }}</td>
            <td><v-chip :color="estadoMaterial(e.estado).color" :text="estadoMaterial(e.estado).title" /></td>
          </tr>
        </tbody>
      </v-table>
    </v-card>
  </v-col>

  <v-col cols="12" md="6">
    <v-card class="h-100">
      <v-card-item>
        <div class="d-flex flex-wrap align-center ga-2">
          <h2 class="text-title-large font-weight-semibold">Insumos</h2>
          <v-chip color="primary" :text="piezas(totalPiezas)" />
        </div>
      </v-card-item>

      <v-card-text v-if="cirugia.insumos.length === 0">
        <p class="text-body-medium text-text-muted">Esta cirugía no lleva insumos.</p>
      </v-card-text>

      <template v-else>
        <v-table>
          <thead>
            <tr>
              <th>Insumo</th>
              <th class="text-end">{{ conDevolucion ? 'Llevadas' : 'Piezas' }}</th>

              <template v-if="conDevolucion">
                <th class="text-end">Retornadas</th>
                <th class="text-end">Se cobran</th>
              </template>
            </tr>
          </thead>

          <tbody>
            <tr v-for="(n, i) in cirugia.insumos" :key="i">
              <td>{{ n.descripcion }}</td>
              <td class="text-end">{{ entero(n.piezas) }}</td>

              <template v-if="conDevolucion">
                <td class="text-end">{{ entero(n.retornados ?? 0) }}</td>
                <td class="text-end font-weight-medium">{{ entero(n.cobrados ?? n.piezas - (n.retornados ?? 0)) }}</td>
              </template>
            </tr>
          </tbody>
        </v-table>

        <v-card-text v-if="!conDevolucion">
          <p class="text-body-small text-text-muted">Al recoger el material se registran las piezas que regresan; solo se cobra lo consumido.</p>
        </v-card-text>
      </template>
    </v-card>
  </v-col>
</template>

<script lang="ts" setup>
  import type { MiCirugia } from '@/services/portal'
  import { computed } from 'vue'
  import { estadoMaterial } from '@/services/portal'
  import { entero, piezas, unidades } from '@/utils/formato'

  const props = defineProps<{ cirugia: MiCirugia }>()

  const totalEquipos = computed(() => props.cirugia.equipos.reduce((s, e) => s + e.cantidad, 0))
  const totalPiezas = computed(() => props.cirugia.insumos.reduce((s, n) => s + n.piezas, 0))

  // Con la devolución registrada ya hay retornadas y cobradas.
  const conDevolucion = computed(() => props.cirugia.insumos.some(n => n.retornados != null || n.cobrados != null))
</script>
