<!--
  Perfil del Doctor (mock: PerfilDoctor / PerfilDoctorMovil): sus datos de
  solo lectura (para cambiarlos, con SALUS) y el cambio de contraseña.
-->
<template>
  <page-header subtitulo="Solo consulta. Para actualizar tus datos, comunícate con SALUS." titulo="Mi perfil">
    <template #acciones>
      <btn-primario :block="mobile" prepend-icon="$restablecer" to="/cambiar-contrasena">Cambiar contraseña</btn-primario>
    </template>
  </page-header>

  <v-skeleton-loader v-if="cargando" type="card, card" />

  <v-empty-state
    v-else-if="error || !p"
    icon="$sinConexion"
    :text="error"
    title="No pudimos cargar tu perfil"
  >
    <template #actions>
      <btn-primario @click="cargar">Reintentar</btn-primario>
    </template>
  </v-empty-state>

  <v-row v-else>
    <!-- Identidad -->
    <v-col cols="12" md="4">
      <v-card class="h-100">
        <v-card-text class="d-flex flex-column align-center ga-4 text-center">
          <v-avatar color="primary" size="104" variant="tonal">
            <span class="text-headline-medium font-weight-semibold">{{ auth.iniciales }}</span>
          </v-avatar>

          <div>
            <h2 class="text-title-large font-weight-semibold">{{ p.doctor?.nombre ?? p.nombre }}</h2>

            <p class="text-body-medium text-text-muted">
              {{ ['Doctor', p.doctor?.numero ? `No. ${p.doctor.numero}` : ''].filter(Boolean).join(' · ') }}
            </p>
          </div>
        </v-card-text>
      </v-card>
    </v-col>

    <!-- Datos -->
    <v-col cols="12" md="8">
      <v-card class="h-100">
        <v-card-item>
          <h2 class="text-title-large font-weight-semibold">Datos de contacto</h2>
        </v-card-item>

        <v-list lines="two">
          <v-list-item v-for="d in datos" :key="d.etiqueta" :href="d.href" :prepend-icon="d.icono">
            <v-list-item-subtitle>{{ d.etiqueta }}</v-list-item-subtitle>
            <v-list-item-title class="text-wrap">{{ d.valor || '—' }}</v-list-item-title>
          </v-list-item>
        </v-list>
      </v-card>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import { computed, onMounted, ref, shallowRef } from 'vue'
  import { useDisplay } from 'vuetify'
  import PageHeader from '@/components/PageHeader.vue'
  import { ApiError } from '@/services/api'
  import { type MiPerfil, portal } from '@/services/portal'
  import { useAuthStore } from '@/stores/auth'

  const auth = useAuthStore()
  const { mobile } = useDisplay()

  const p = shallowRef<MiPerfil>()
  const cargando = ref(true)
  const error = ref('')

  async function cargar () {
    cargando.value = true
    error.value = ''
    try {
      p.value = await portal.perfil()
    } catch (error_) {
      error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Intenta de nuevo.'
    } finally {
      cargando.value = false
    }
  }

  onMounted(cargar)

  const tel = (t: string) => (t ? `tel:${t.replace(/[^\d+]/g, '')}` : undefined)

  const datos = computed(() => {
    if (!p.value) {
      return []
    }
    const d = p.value.doctor
    const correo = d?.correo || p.value.correo
    return [
      { etiqueta: 'Usuario', valor: p.value.usuario, icono: '$usuario', href: undefined },
      { etiqueta: 'Correo', valor: correo, icono: '$correo', href: correo ? `mailto:${correo}` : undefined },
      { etiqueta: 'Teléfono personal', valor: d?.telPersonal ?? '', icono: '$telefono', href: tel(d?.telPersonal ?? '') },
      { etiqueta: 'Teléfono de consultorio', valor: d?.telConsultorio ?? '', icono: '$telefono', href: tel(d?.telConsultorio ?? '') },
    ]
  })
</script>
