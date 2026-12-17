<!--
  Enlace de activación (docs/09 §25): el usuario elige su contraseña y entra
  directo. El token llega en el fragmento (#), que el navegador no envía al
  servidor; se lee una vez, se quita de la barra de direcciones y solo vive
  en memoria. Mismo layout del login.
-->
<template>
  <auth-layout>
    <v-fade-transition mode="out-in">
      <v-skeleton-loader v-if="estado === 'cargando'" type="heading, list-item-two-line, list-item-two-line, button" />

      <estado-vacio
        v-else-if="estado === 'invalido' || estado === 'sinEnlace'"
        icon="$enlace"
        :text="estado === 'sinEnlace' ? 'Abra de nuevo el enlace que recibió.' : 'Pida uno nuevo al administrador.'"
        title="Enlace no válido"
      >
        <template #actions>
          <btn-secundario to="/login">Iniciar sesión</btn-secundario>
        </template>
      </estado-vacio>

      <estado-vacio
        v-else-if="estado === 'error'"
        icon="$reintentar"
        text="Sin conexión con el servidor."
        title="No se pudo cargar el enlace"
      >
        <template #actions>
          <btn-secundario prepend-icon="$reintentar" @click="consultar">Reintentar</btn-secundario>
        </template>
      </estado-vacio>

      <v-form v-else ref="form" @submit.prevent="guardar">
        <v-row>
          <v-col class="text-center pb-6" cols="12">
            <h1 :class="mobile ? 'text-headline-medium' : 'text-display-small'">
              {{ datos!.primerAcceso ? 'Active su cuenta' : 'Nueva contraseña' }}
            </h1>

            <p class="text-body-medium text-text-muted">{{ datos!.nombre }}</p>
          </v-col>

          <v-expand-transition>
            <v-col v-if="error" cols="12">
              <alerta-formulario :text="error" />
            </v-col>
          </v-expand-transition>

          <v-col cols="12">
            <!-- Con autocomplete=username el gestor de contraseñas guarda el par correcto. -->
            <v-text-field
              autocomplete="username"
              :counter="false"
              hint="Con este usuario inicia sesión"
              label="Usuario"
              :model-value="datos!.usuario"
              persistent-hint
              readonly
              :rules="[]"
            />
          </v-col>

          <v-col cols="12">
            <campo-contrasena-nueva
              v-model="contrasena"
              :correo="datos!.correo"
              :error-messages="errorCampo"
              label="Contraseña"
              :usuario="datos!.usuario"
              @update:model-value="errorCampo = []"
            />
          </v-col>

          <v-col cols="12">
            <btn-primario
              block
              :disabled="guardando"
              :loading="guardando"
              type="submit"
            >
              {{ guardando ? 'Cargando' : 'Guardar y entrar' }}
            </btn-primario>
          </v-col>
        </v-row>
      </v-form>
    </v-fade-transition>
  </auth-layout>
</template>

<script lang="ts" setup>
  import type { VForm } from 'vuetify/components'
  import { onMounted, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoContrasenaNueva from '@/components/CampoContrasenaNueva.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import AuthLayout from '@/layouts/AuthLayout.vue'
  import { ApiError } from '@/services/api'
  import { type DatosActivacion, useAuthStore } from '@/stores/auth'

  const router = useRouter()
  const auth = useAuthStore()
  const { mobile } = useDisplay()
  const form = ref<VForm>()

  const estado = ref<'cargando' | 'invalido' | 'sinEnlace' | 'error' | 'listo'>('cargando')
  const datos = ref<DatosActivacion | null>(null)
  const contrasena = ref('')
  const guardando = ref(false)
  const error = ref('')
  const errorCampo = ref<string[]>([])

  // El token se toma del fragmento y se borra de la URL de inmediato (no
  // queda en el historial ni a la vista). Solo vive en esta variable.
  // También al pegar otro enlace en la misma pestaña (solo cambia el #).
  const route = useRoute()
  let token = ''

  function tomarToken (hash: string) {
    token = hash.slice(1)
    window.history.replaceState(window.history.state, '', route.path)
  }

  tomarToken(route.hash)
  onMounted(consultar)
  watch(() => route.hash, h => {
    if (h) {
      tomarToken(h)
      contrasena.value = ''
      error.value = ''
      consultar()
    }
  })

  async function consultar () {
    if (!token) {
      estado.value = 'sinEnlace'
      return
    }
    if (!/^[0-9a-f]{64}$/.test(token)) {
      estado.value = 'invalido'
      return
    }
    estado.value = 'cargando'
    try {
      datos.value = await auth.consultarActivacion(token)
      estado.value = 'listo'
    } catch (error_) {
      // 410: vencido, usado o alterado. Otro error (sin conexión): se
      // reintenta con el token en memoria (ya no está en la URL).
      estado.value = error_ instanceof ApiError && error_.status === 410 ? 'invalido' : 'error'
    }
  }

  async function guardar () {
    error.value = ''
    const { valid } = await form.value!.validate()
    if (!valid) return
    guardando.value = true
    try {
      await auth.activar(token, contrasena.value)
      try {
        localStorage.setItem('salus.ultimoUsuario', datos.value!.usuario) // el login lo trae listo
      } catch {
        // sin almacenamiento: no se recuerda
      }
      const fallo = await router.replace('/')
      if (fallo) window.location.assign('/')
    } catch (error_) {
      if (error_ instanceof ApiError && error_.status === 410) {
        estado.value = 'invalido'
      } else if (error_ instanceof ApiError && error_.detalles.length > 0) {
        errorCampo.value = error_.detalles.map(d => d.message)
      } else {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      guardando.value = false
    }
  }
</script>
