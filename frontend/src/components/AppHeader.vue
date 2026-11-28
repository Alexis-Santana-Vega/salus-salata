<!-- Encabezado (mock: AppHeader). Móvil: menú, marca centrada y avatar. Web: menú, buscador y avatar con menú de cuenta. -->
<template>
  <v-app-bar>
    <template #prepend>
      <btn-icono aria-label="Abrir menú" icon="$menu" @click="app.drawer = !app.drawer" />
    </template>

    <v-app-bar-title v-if="mobile">
      <div class="d-flex justify-center">
        <app-marca tamano="32" />
      </div>
    </v-app-bar-title>

    <template #append>
      <div class="d-flex align-center ga-2">
        <!-- El buscador es de la operación de SALUS: el Doctor no lo tiene -->
        <buscador-global v-if="!esDoctor" />

        <v-menu>
          <template #activator="{ props }">
            <avatar-usuario v-bind="props" aria-label="Cuenta" tag="button">
              <span class="text-title-small">{{ auth.iniciales }}</span>
            </avatar-usuario>
          </template>

          <v-card min-width="320">
            <v-card-text class="d-flex flex-column align-center text-center ga-2">
              <avatar-usuario size="56">
                <span class="text-title-large">{{ auth.iniciales }}</span>
              </avatar-usuario>

              <p class="text-title-small">{{ auth.usuario?.nombre }}</p>

              <v-chip color="primary" size="x-small">{{ auth.usuario ? NOMBRE_ROL[auth.usuario.rol] : '' }}</v-chip>
            </v-card-text>

            <v-divider />

            <v-list>
              <v-list-item v-if="esDoctor" prepend-icon="$usuario" title="Mi perfil" to="/mi/perfil" />

              <v-list-item
                :prepend-icon="app.esOscuro() ? '$modoOscuro' : '$modoClaro'"
                title="Modo oscuro"
                @click="app.alternarTema()"
              >
                <template #append>
                  <v-switch
                    aria-label="Modo oscuro"
                    hide-details
                    :model-value="app.esOscuro()"
                    @click.stop
                    @update:model-value="app.alternarTema()"
                  />
                </template>
              </v-list-item>

              <!-- Solo desarrollo: muestra los límites de todos los elementos -->
              <v-list-item
                v-if="dev"
                prepend-icon="$inspector"
                title="Inspector"
                @click="app.inspector = !app.inspector"
              >
                <template #append>
                  <v-switch
                    v-model="app.inspector"
                    aria-label="Inspector de espacios"
                    hide-details
                    @click.stop
                  />
                </template>
              </v-list-item>
            </v-list>

            <v-divider />

            <v-card-text>
              <btn-primario block prepend-icon="$salir" @click="salir">Cerrar sesión</btn-primario>
            </v-card-text>
          </v-card>
        </v-menu>
      </div>
    </template>
  </v-app-bar>
</template>

<script lang="ts" setup>
  import { computed } from 'vue'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import AppMarca from '@/components/AppMarca.vue'
  import BuscadorGlobal from '@/components/BuscadorGlobal.vue'
  import { useAppStore } from '@/stores/app'
  import { NOMBRE_ROL, useAuthStore } from '@/stores/auth'

  const app = useAppStore()
  const { mobile } = useDisplay()
  const dev = import.meta.env.DEV

  const auth = useAuthStore()
  const esDoctor = computed(() => auth.tieneRol(['DOCTOR']))
  const router = useRouter()

  async function salir () {
    await auth.logout()
    await router.replace('/login')
  }
</script>
