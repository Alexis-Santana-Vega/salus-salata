<!--
  Login. Web: a la izquierda panel de marca con frase y animación; a la
  derecha el formulario con la marca centrada y el pie legal. Móvil: solo el
  formulario.
-->
<template>
  <auth-layout>
    <v-form ref="form" @submit.prevent="entrar">
      <v-row>
        <v-col class="text-center pb-6" cols="12">
          <h1 :class="mobile ? 'text-headline-medium' : 'text-display-small'">Hola de nuevo</h1>
          <p class="text-body-medium text-text-muted">Ingrese sus datos para continuar.</p>
        </v-col>

        <v-expand-transition>
          <v-col v-if="error" cols="12">
            <alerta-formulario :text="error" />
          </v-col>
        </v-expand-transition>

        <v-col cols="12">
          <v-text-field
            v-model.trim="usuario"
            autocomplete="username"
            label="Usuario o correo"
            maxlength="254"
            :rules="[requerido, maximo(254), usuarioOCorreo]"
          />
        </v-col>

        <v-col cols="12">
          <campo-contrasena
            ref="inputContrasena"
            v-model="contrasenaValor"
            autocomplete="current-password"
            label="Contraseña"
            :messages="mayusculas ? 'Bloq Mayús activado' : undefined"
            :rules="contrasena"
            @blur="mayusculas = false"
            @keydown="revisarMayusculas"
            @keyup="revisarMayusculas"
          />
        </v-col>

        <v-col cols="12">
          <btn-primario
            block
            :disabled="cargando"
            :loading="cargando"
            type="submit"
          >
            {{ cargando ? 'Cargando' : 'Entrar' }}
          </btn-primario>
        </v-col>
      </v-row>
    </v-form>
  </auth-layout>
</template>

<script lang="ts" setup>
  import type { VForm } from 'vuetify/components'
  import { nextTick, onMounted, ref } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoContrasena from '@/components/CampoContrasena.vue'
  import AuthLayout from '@/layouts/AuthLayout.vue'
  import { ApiError } from '@/services/api'
  import { useAuthStore } from '@/stores/auth'
  import { contrasena, maximo, requerido, usuarioOCorreo } from '@/utils/rules'

  const router = useRouter()
  const route = useRoute()
  const auth = useAuthStore()
  const { mobile } = useDisplay()
  const form = ref<VForm>()
  const usuario = ref('')
  const contrasenaValor = ref('')
  const cargando = ref(false)
  const error = ref('')
  const mayusculas = ref(false)
  const inputContrasena = ref<InstanceType<typeof CampoContrasena>>()

  // Último usuario de este equipo (nunca la contraseña).
  const CLAVE_USUARIO = 'salus.ultimoUsuario'

  onMounted(async () => {
    try {
      usuario.value = localStorage.getItem(CLAVE_USUARIO) ?? ''
    } catch {
      // almacenamiento bloqueado: se escribe a mano
    }
    if (usuario.value) {
      await nextTick()
      inputContrasena.value?.$el.querySelector('input')?.focus()
    }
  })

  function revisarMayusculas (e: KeyboardEvent) {
    // getModifierState no existe en algunos eventos sintéticos (autocompletado).
    if (typeof e.getModifierState === 'function') {
      mayusculas.value = e.getModifierState('CapsLock')
    }
  }

  async function entrar () {
    error.value = ''
    const { valid } = await form.value!.validate()
    if (!valid) return
    cargando.value = true
    try {
      await auth.login(usuario.value, contrasenaValor.value)
      try {
        localStorage.setItem(CLAVE_USUARIO, usuario.value)
      } catch {
        // sin almacenamiento: no se recuerda
      }
      // Solo rutas internas: evita redirigir a otro sitio con ?volver=.
      const v = route.query.volver
      const volver = typeof v === 'string' && v.startsWith('/') && !v.startsWith('//') ? v : '/'
      // La contraseña no se borra aquí: si la navegación falla, el usuario no
      // pierde lo que escribió. Si el router no pudo navegar (p. ej. la pestaña
      // quedó vieja tras un despliegue), se entra recargando la app.
      const fallo = await router.replace(volver)
      if (fallo) window.location.assign(volver)
    } catch (error_) {
      error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
    } finally {
      cargando.value = false
    }
  }
</script>
