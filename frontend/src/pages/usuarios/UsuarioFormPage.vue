<!--
  Alta y edición de usuario (mock: AltaUsuario). Solo el Sysadmin. No hay
  correo: al dar de alta y al restablecer se muestra una contraseña temporal
  una sola vez. El doctor vinculado solo aplica (y es obligatorio) con el rol
  Doctor; el usuario no se cambia después del alta.
-->
<template>
  <error-pagina v-if="noEncontrado" codigo="404" />

  <formulario-crud
    v-else
    :cargando="cargando"
    :error="error"
    :etiqueta-guardar="esEdicion ? 'Guardar cambios' : 'Crear usuario'"
    :guardando="guardando"
    :migas="[{ title: 'Usuarios', to: '/usuarios' }, { title: titulo }]"
    subtitulo="Solo el Sysadmin crea usuarios y asigna roles."
    :titulo="titulo"
    @cancelar="volver"
    @guardar="guardar"
  >
    <template v-if="esEdicion" #acciones>
      <div class="d-flex flex-column flex-sm-row ga-2">
        <v-btn :block="mobile" prepend-icon="$restablecer" @click="restablecerAbierto = true">Restablecer contraseña</v-btn>
        <v-btn :block="mobile" color="error" prepend-icon="$eliminar" @click="baja.pedir({ id: id! })">Eliminar</v-btn>
      </div>
    </template>

    <seccion-formulario
      ayuda="Al crear el usuario verás una contraseña temporal para compartirla; deberá cambiarla al entrar."
      primera
      titulo="Datos de acceso"
    >
      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.nombre"
          autofocus
          :error-messages="errores.nombre"
          label="Nombre completo *"
          maxlength="120"
          :rules="[requerido, maximo(120), nombrePersona]"
          @update:model-value="limpiarError('nombre')"
        />
      </v-col>

      <v-col cols="12" md="6">
        <v-text-field
          v-if="!esEdicion"
          autocapitalize="none"
          autocomplete="off"
          :error-messages="errores.usuario"
          hint="En minúsculas y sin espacios. No se puede cambiar después."
          label="Usuario *"
          maxlength="50"
          :model-value="datos.usuario"
          :rules="[requerido, minimo(3), maximo(50), nombreUsuario]"
          spellcheck="false"
          @update:model-value="(v: string) => { datos.usuario = v.toLowerCase(); limpiarError('usuario') }"
        />

        <campo-generado v-else hint="El usuario no se cambia" label="Usuario" :valor="datos.usuario" />
      </v-col>

      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.correo"
          autocomplete="off"
          :error-messages="errores.correo"
          inputmode="email"
          label="Correo *"
          maxlength="254"
          :rules="[requerido, maximo(254), correo]"
          type="email"
          @update:model-value="limpiarError('correo')"
        />
      </v-col>
    </seccion-formulario>

    <seccion-formulario ayuda="Define qué puede ver y hacer en la plataforma." titulo="Rol">
      <v-col cols="12" md="6">
        <v-select
          v-model="datos.rol"
          :error-messages="errores.rol"
          :hint="datos.rol ? rol(datos.rol).descripcion : ''"
          :items="ROLES"
          label="Rol *"
          persistent-hint
          :rules="[requerido, enLista(ROLES)]"
          @update:model-value="limpiarError('rol'); limpiarError('doctorId')"
        />
      </v-col>

      <!-- Solo con el rol Doctor: el doctor del catálogo cuya agenda verá -->
      <v-expand-transition>
        <v-col v-if="datos.rol === 'DOCTOR'" cols="12" md="6">
          <v-autocomplete
            v-model="datos.doctorId"
            :error-messages="errores.doctorId"
            item-props
            :items="doctores.opciones.value"
            label="Doctor vinculado *"
            :loading="doctores.cargando.value"
            no-data-text="No hay doctores con ese nombre"
            :rules="[requerido, enLista(doctores.opciones.value), disponible(motivoDoctor)]"
            @update:model-value="limpiarError('doctorId')"
          />
        </v-col>
      </v-expand-transition>
    </seccion-formulario>
  </formulario-crud>

  <dialogo-eliminar
    v-model="baja.abierto.value"
    :eliminando="baja.eliminando.value"
    texto="Perderá el acceso a la plataforma y se cerrarán sus sesiones. Su historial se conserva."
    :titulo="`¿Eliminar a ${datos.nombre || 'este usuario'}?`"
    @confirmar="baja.confirmar"
  />

  <!-- Restablecer: confirmación -->
  <v-dialog v-model="restablecerAbierto" :persistent="restableciendo">
    <v-card>
      <v-card-item>
        <template #prepend>
          <v-avatar color="primary" icon="$restablecer" variant="tonal" />
        </template>

        <v-card-title>¿Restablecer la contraseña?</v-card-title>
      </v-card-item>

      <v-card-text>
        <p class="text-body-medium text-text-secondary">
          Se generará una contraseña temporal nueva, la actual dejará de servir y se cerrarán sus sesiones abiertas.
        </p>
      </v-card-text>

      <v-card-actions>
        <v-spacer />
        <v-btn :disabled="restableciendo" @click="restablecerAbierto = false">Cancelar</v-btn>

        <btn-primario :disabled="restableciendo" :loading="restableciendo" @click="restablecer">
          {{ restableciendo ? 'Cargando' : 'Restablecer' }}
        </btn-primario>
      </v-card-actions>
    </v-card>
  </v-dialog>

  <dialogo-contrasena-temporal
    v-model="temporalAbierta"
    :contrasena="temporal"
    :nombre="datos.nombre"
    :titulo="esEdicion ? 'Contraseña restablecida' : 'Usuario creado'"
    @cerrado="alCerrarTemporal"
  />
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoGenerado from '@/components/CampoGenerado.vue'
  import DialogoContrasenaTemporal from '@/components/DialogoContrasenaTemporal.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import FormularioCrud from '@/components/FormularioCrud.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useFormulario } from '@/composables/useFormulario'
  import { useOpciones } from '@/composables/useOpciones'
  import { ApiError } from '@/services/api'
  import { doctores as apiDoctores, type Doctor } from '@/services/doctores'
  import { rol, ROLES, type Usuario, usuarios } from '@/services/usuarios'
  import { useAvisosStore } from '@/stores/avisos'
  import { correo, disponible, enLista, maximo, minimo, nombrePersona, nombreUsuario, requerido } from '@/utils/rules'

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const avisos = useAvisosStore()
  const id = computed(() => (route.params.id as string | undefined) || undefined)

  // Doctores del catálogo con el usuario que ya tienen (si tienen).
  const accesos = new Map<string, { id: string, usuario: string }>() // doctorId → usuario vinculado
  const doctores = useOpciones(apiDoctores.listar, 'nombre', (d: Doctor) => {
    if (d.usuario) {
      accesos.set(d.id, d.usuario)
    }
    return { value: d.id, title: d.nombre, subtitle: `${d.numero} · ${d.usuario ? `Acceso: ${d.usuario.usuario}` : 'Sin acceso'}` }
  })

  // Un doctor tiene a lo más un usuario: avisa antes de guardar (el back decide).
  function motivoDoctor () {
    const otro = datos.doctorId ? accesos.get(datos.doctorId) : undefined
    return otro && otro.id !== id.value ? `Este doctor ya tiene el usuario ${otro.usuario}` : ''
  }

  const { datos, errores, error, cargando, guardando, noEncontrado, esEdicion, guardar, limpiarError }
    = useFormulario(usuarios, {
      id,
      vacio: () => ({ usuario: '', nombre: '', correo: '', rol: null, doctorId: null }),
      desde: (u: Usuario) => {
        if (u.doctor) {
          doctores.asegurar({ value: u.doctor.id, title: u.doctor.nombre, subtitle: u.doctor.numero })
        }
        return { usuario: u.usuario, nombre: u.nombre, correo: u.correo, rol: u.rol, doctorId: u.doctor?.id ?? null }
      },
      // El usuario solo viaja en el alta; el doctor solo con el rol Doctor.
      enviar: d => ({
        ...(id.value ? {} : { usuario: d.usuario.trim().toLowerCase() }),
        nombre: d.nombre.trim(),
        correo: d.correo.trim(),
        rol: d.rol,
        ...(d.rol === 'DOCTOR' ? { doctorId: d.doctorId } : {}),
      }),
      mensajes: { creado: 'Usuario creado', actualizado: 'Usuario actualizado' },
      alGuardar: (u: Usuario) => {
        if (u.contrasenaTemporal) {
          mostrarTemporal(u.contrasenaTemporal)
        } else {
          volver()
        }
      },
    })

  const titulo = computed(() => (esEdicion.value ? 'Editar usuario' : 'Alta de usuario'))

  // En móvil la baja se hace desde aquí (la lista solo abre la edición).
  const baja = useBaja<{ id: string }>(usuarios.eliminar, 'Usuario eliminado', volver)

  // Contraseña temporal: vive solo mientras el diálogo está abierto.
  const temporal = ref('')
  const temporalAbierta = ref(false)

  function mostrarTemporal (c: string) {
    temporal.value = c
    temporalAbierta.value = true
  }

  function alCerrarTemporal () {
    temporal.value = ''
    if (!esEdicion.value) {
      volver()
    }
  }

  const restablecerAbierto = ref(false)
  const restableciendo = ref(false)

  async function restablecer () {
    restableciendo.value = true
    try {
      const c = await usuarios.restablecer(id.value!)
      restablecerAbierto.value = false
      mostrarTemporal(c)
    } catch (error_) {
      restablecerAbierto.value = false
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Intenta de nuevo.')
    } finally {
      restableciendo.value = false
    }
  }

  function volver () {
    router.push('/usuarios')
  }
</script>
