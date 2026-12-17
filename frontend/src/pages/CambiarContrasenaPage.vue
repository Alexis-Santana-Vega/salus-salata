<!--
  Cambio de contraseña: obligatorio en el primer acceso del admin inicial
  (INITIAL_ADMIN_*) y voluntario desde el perfil. Los demás usuarios eligen
  su contraseña con el enlace de activación (ActivarPage).
  Mismo layout del login (marca arriba, formulario centrado).
-->
<template>
  <auth-layout>
    <v-form ref="form" @submit.prevent="guardar">
      <v-row>
        <v-col class="text-center pb-6" cols="12">
          <h1 :class="mobile ? 'text-headline-medium' : 'text-display-small'">Cambiar contraseña</h1>
          <p class="text-body-medium text-text-muted">{{ obligatorio ? 'Elija una contraseña nueva para continuar.' : 'Contraseña actual y nueva.' }}</p>
        </v-col>

        <v-expand-transition>
          <v-col v-if="error" cols="12">
            <alerta-formulario :text="error" />
          </v-col>
        </v-expand-transition>

        <v-col cols="12">
          <campo-contrasena
            v-model="actual"
            autocomplete="current-password"
            :error-messages="errores.contrasenaActual"
            label="Contraseña actual"
            :rules="contrasena"
            @update:model-value="delete errores.contrasenaActual"
          />
        </v-col>

        <v-col cols="12">
          <campo-contrasena-nueva
            v-model="nueva"
            :actual="actual"
            :correo="auth.usuario?.correo"
            :error-messages="errores.contrasenaNueva"
            :usuario="auth.usuario?.usuario"
            @update:model-value="delete errores.contrasenaNueva"
          />
        </v-col>

        <v-col cols="12">
          <btn-primario
            block
            :disabled="cargando"
            :loading="cargando"
            type="submit"
          >
            {{ cargando ? 'Cargando' : 'Guardar contraseña' }}
          </btn-primario>
        </v-col>

        <v-col cols="12">
          <btn-secundario v-if="obligatorio" block @click="salir">Cerrar sesión</btn-secundario>
          <btn-secundario v-else block @click="volver">Cancelar</btn-secundario>
        </v-col>
      </v-row>
    </v-form>
  </auth-layout>
</template>

<script lang="ts" setup>
  import type { VForm } from 'vuetify/components'
  import { computed, reactive, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoContrasena from '@/components/CampoContrasena.vue'
  import CampoContrasenaNueva from '@/components/CampoContrasenaNueva.vue'
  import AuthLayout from '@/layouts/AuthLayout.vue'
  import { ApiError } from '@/services/api'
  import { useAuthStore } from '@/stores/auth'
  import { contrasena } from '@/utils/rules'

  const router = useRouter()
  const auth = useAuthStore()
  const { mobile } = useDisplay()
  const form = ref<VForm>()
  const actual = ref('')
  const nueva = ref('')
  const cargando = ref(false)
  const error = ref('')
  const errores = reactive<Record<string, string[]>>({})

  // Sin cambio pendiente, se llegó desde el perfil: se puede cancelar.
  const obligatorio = computed(() => !!auth.usuario?.debeCambiarContrasena)

  async function guardar () {
    error.value = ''
    for (const k of Object.keys(errores)) delete errores[k]
    const { valid } = await form.value!.validate()
    if (!valid) return
    cargando.value = true
    try {
      await auth.cambiarContrasena(actual.value, nueva.value)
      await router.replace('/')
    } catch (error_) {
      // Errores por campo del servidor junto a su campo; el resto, arriba.
      if (error_ instanceof ApiError && error_.detalles.length > 0) {
        for (const d of error_.detalles) errores[d.field] = [d.message]
        error.value = 'Revise los campos marcados.'
      } else {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      cargando.value = false
    }
  }

  function volver () {
    router.replace(auth.tieneRol(['DOCTOR']) ? '/mi/perfil' : '/')
  }

  async function salir () {
    await auth.logout()
    await router.replace('/login')
  }
</script>
