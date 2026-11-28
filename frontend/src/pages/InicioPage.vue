<!--
  Inicio según el rol: Sysadmin y Admin ven el dashboard (Fase 5); el Doctor,
  su agenda (portal, Fase 6).
-->
<template>
  <dashboard-page v-if="auth.tieneRol(['SYSADMIN', 'ADMIN'])" />
  <mi-agenda-page v-else-if="auth.tieneRol(['DOCTOR'])" />
</template>

<script lang="ts" setup>
  import { defineAsyncComponent } from 'vue'
  import { useAuthStore } from '@/stores/auth'

  const DashboardPage = defineAsyncComponent(() => import('@/pages/dashboard/DashboardPage.vue'))
  const MiAgendaPage = defineAsyncComponent(() => import('@/pages/portal/MiAgendaPage.vue'))

  const auth = useAuthStore()
</script>
