<!--
  Personal de apoyo de una cirugía para el Doctor (mock: SeguimientoDoctor ›
  Personal de apoyo): nombre, puesto y contacto como enlaces tel: / mailto:.
-->
<template>
  <v-card class="h-100">
    <v-card-item>
      <h2 class="text-title-large font-weight-semibold">Personal de apoyo</h2>
    </v-card-item>

    <v-card-text v-if="personal.length === 0">
      <p class="text-body-medium text-text-muted">Aún no hay personal asignado.</p>
    </v-card-text>

    <v-list v-else lines="two">
      <v-list-item
        v-for="(p, i) in personal"
        :key="i"
        :subtitle="nombrePuesto(p.puesto)"
        :title="p.nombre"
      >
        <template #append>
          <btn-icono
            v-if="p.telefono"
            :aria-label="`Llamar a ${p.nombre} (${p.telefono})`"
            :href="`tel:${p.telefono.replace(/[^\d+]/g, '')}`"
            icon="$telefono"
          />

          <btn-icono
            v-if="p.correo"
            :aria-label="`Escribir a ${p.nombre} (${p.correo})`"
            :href="`mailto:${p.correo}`"
            icon="$correo"
          />
        </template>
      </v-list-item>
    </v-list>
  </v-card>
</template>

<script lang="ts" setup>
  import type { MiCirugia } from '@/services/portal'
  import { nombrePuesto } from '@/services/tecnicos'

  defineProps<{ personal: MiCirugia['personal'] }>()
</script>
