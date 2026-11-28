<!--
  Inicio: Sysadmin y Admin ven el dashboard (Fase 5); el Doctor conserva este
  inicio hasta que llegue su agenda (Fase 6).
-->
<template>
  <dashboard-page v-if="auth.tieneRol(['SYSADMIN', 'ADMIN'])" />

  <template v-else>
    <page-header subtitulo="Resumen de la operación" titulo="Dashboard" />
    <v-alert icon="$info" text="Pronto podrás ver aquí tu agenda de cirugías. Por ahora puedes navegar por el menú." />
  </template>
</template>

<script lang="ts" setup>
  import { defineAsyncComponent } from 'vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { useAuthStore } from '@/stores/auth'

  const DashboardPage = defineAsyncComponent(() => import('@/pages/dashboard/DashboardPage.vue'))

  const auth = useAuthStore()
</script>
