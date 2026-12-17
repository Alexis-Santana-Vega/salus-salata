<!-- Encabezado (mock: AppHeader). Móvil: menú, marca centrada y avatar. Web: menú, buscador y avatar con menú de cuenta. -->
<template>
  <v-app-bar>
    <template #prepend>
      <btn-icono aria-label="Menú" icon="$menu" @click="alternarMenu" />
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
              <span class="text-title-medium">{{ auth.iniciales }}</span>
            </avatar-usuario>
          </template>

          <v-card min-width="320">
            <!-- Cuenta: avatar a la izquierda; nombre y rol a la derecha -->
            <v-list>
              <v-list-item
                :subtitle="auth.usuario ? NOMBRE_ROL[auth.usuario.rol] : ''"
                :title="auth.usuario?.nombre"
              >
                <template #prepend>
                  <avatar-usuario>
                    <span class="text-title-medium">{{ auth.iniciales }}</span>
                  </avatar-usuario>
                </template>
              </v-list-item>
            </v-list>

            <v-divider />

            <!-- Opciones compactas: cada una es una acción (sin interruptores), con su texto en la acción que hará -->
            <v-list density="compact">
              <v-list-item v-if="esDoctor" prepend-icon="$usuario" title="Mi perfil" to="/mi/perfil" />

              <v-list-item
                :prepend-icon="app.esOscuro() ? '$modoClaro' : '$modoOscuro'"
                :title="app.esOscuro() ? 'Modo claro' : 'Modo oscuro'"
                @click="app.alternarTema()"
              />

              <!-- Solo desarrollo: muestra los límites de todos los elementos -->
              <v-list-item
                v-if="dev"
                prepend-icon="$inspector"
                :title="app.inspector ? 'Ocultar inspector' : 'Mostrar inspector'"
                @click="app.inspector = !app.inspector"
              />
            </v-list>

            <v-divider />

            <v-list density="compact">
              <v-list-item prepend-icon="$salir" title="Cerrar sesión" @click="salir" />
            </v-list>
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
  const { mobile, lgAndUp } = useDisplay()
  const dev = import.meta.env.DEV

  const auth = useAuthStore()
  const esDoctor = computed(() => auth.tieneRol(['DOCTOR']))
  const router = useRouter()

  // lg o más: colapsa el sidebar a iconos; menor: lo muestra u oculta (flotante).
  function alternarMenu () {
    if (lgAndUp.value) app.rail = !app.rail
    else app.drawer = !app.drawer
  }

  async function salir () {
    await auth.logout()
    await router.replace('/login')
  }
</script>
