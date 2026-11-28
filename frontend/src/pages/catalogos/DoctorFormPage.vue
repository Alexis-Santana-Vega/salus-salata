<!-- Alta y edición de doctor (mock: AltaDoctor). El acceso al portal se ve aquí y se da en Usuarios. -->
<template>
  <error-pagina v-if="noEncontrado" codigo="404" />

  <formulario-crud
    v-else
    :cargando="cargando"
    :error="error"
    :etiqueta-guardar="esEdicion ? 'Guardar cambios' : 'Guardar doctor'"
    :guardando="guardando"
    :migas="[{ title: 'Catálogos', to: '/catalogos/doctores' }, { title: titulo }]"
    subtitulo="Médico encargado de las cirugías."
    :titulo="titulo"
    @cancelar="volver"
    @guardar="guardar"
  >
    <template v-if="esEdicion" #acciones>
      <v-btn :block="mobile" color="error" prepend-icon="$eliminar" @click="baja.pedir({ id: id! })">Eliminar</v-btn>
    </template>

    <seccion-formulario ayuda="Con un usuario de rol Doctor vinculado, consulta su agenda en el portal." primera titulo="Datos del doctor">
      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.nombre"
          autofocus
          :error-messages="errores.nombre"
          label="Nombre del doctor *"
          maxlength="120"
          :rules="[requerido, maximo(120), nombrePersona]"
          @update:model-value="limpiarError('nombre')"
        />
      </v-col>

      <!-- El número interno lo genera el sistema al dar de alta (DOC-0001). -->
      <v-col v-if="esEdicion" cols="12" md="6">
        <campo-generado label="Número interno" :valor="datos.numero" />
      </v-col>

      <!-- Acceso al portal: se administra en Sistema › Usuarios. -->
      <v-col v-if="esEdicion" cols="12" md="6">
        <campo-generado
          hint="Se administra en Sistema › Usuarios"
          label="Acceso al portal"
          :valor="acceso ? `Usuario ${acceso.usuario}` : 'Sin acceso'"
        />
      </v-col>

      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.correo"
          autocomplete="email"
          :error-messages="errores.correo"
          inputmode="email"
          label="Correo *"
          maxlength="254"
          :rules="[requerido, maximo(254), correo]"
          type="email"
          @update:model-value="limpiarError('correo')"
        />
      </v-col>

      <v-col cols="12" md="3">
        <v-text-field
          v-model="datos.telPersonal"
          :error-messages="errores.telPersonal"
          inputmode="tel"
          label="Teléfono personal"
          maxlength="20"
          :rules="[telefono, maximo(20)]"
          type="tel"
          @update:model-value="limpiarError('telPersonal')"
        />
      </v-col>

      <v-col cols="12" md="3">
        <v-text-field
          v-model="datos.telConsultorio"
          :error-messages="errores.telConsultorio"
          inputmode="tel"
          label="Teléfono de consultorio"
          maxlength="20"
          :rules="[telefono, maximo(20)]"
          type="tel"
          @update:model-value="limpiarError('telConsultorio')"
        />
      </v-col>
    </seccion-formulario>

    <seccion-formulario ayuda="Sirve para sugerir el hospital al programar." titulo="Hospitales donde opera">
      <v-col cols="12">
        <v-autocomplete
          v-model="datos.hospitales"
          chips
          closable-chips
          :error-messages="errores.hospitales"
          :items="hospitales.opciones.value"
          label="Hospitales"
          :loading="hospitales.cargando.value"
          multiple
          no-data-text="No hay hospitales con ese nombre"
          :rules="[todosEnLista(() => hospitales.opciones.value)]"
          @update:model-value="limpiarError('hospitales')"
        />
      </v-col>
    </seccion-formulario>

    <seccion-formulario ayuda="Opcional. Escribe el C.P. y elige la colonia: el municipio y el estado se llenan solos." titulo="Dirección">
      <campos-direccion v-model="datos.direccion" :errores="errores" @limpiar="limpiarError" />
    </seccion-formulario>
  </formulario-crud>

  <dialogo-eliminar
    v-model="baja.abierto.value"
    :eliminando="baja.eliminando.value"
    :texto="`${datos.nombre} dejará de aparecer al programar cirugías. Las cirugías que ya tiene lo conservan y, si tiene acceso al portal, su usuario también se da de baja.`"
    titulo="¿Eliminar al doctor?"
    @confirmar="baja.confirmar"
  />
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoGenerado from '@/components/CampoGenerado.vue'
  import CamposDireccion from '@/components/CamposDireccion.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import FormularioCrud from '@/components/FormularioCrud.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useFormulario } from '@/composables/useFormulario'
  import { useOpciones } from '@/composables/useOpciones'
  import { doctores } from '@/services/doctores'
  import { hospitales as apiHospitales } from '@/services/hospitales'
  import { direccionVacia } from '@/utils/direccion'
  import { correo, maximo, nombrePersona, requerido, telefono, todosEnLista } from '@/utils/rules'

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const id = computed(() => (route.params.id as string | undefined) || undefined)

  // Usuario del portal vinculado (solo lectura; no viaja al guardar).
  const acceso = ref<{ id: string, usuario: string } | null>(null)

  const hospitales = useOpciones(apiHospitales.listar, 'nombre', h => ({ value: h.id, title: `${h.nombre} · ${h.clave}` }))

  const { datos, errores, error, cargando, guardando, noEncontrado, esEdicion, guardar, limpiarError }
    = useFormulario(doctores, {
      id,
      vacio: () => ({ numero: '', nombre: '', correo: '', telPersonal: '', telConsultorio: '', direccion: direccionVacia(), hospitales: [] }),
      desde: d => {
        acceso.value = d.usuario ?? null
        // Sus hospitales aparecen aunque no vengan en la primera página de opciones.
        const suyos = d.hospitales ?? []
        for (const h of suyos) {
          hospitales.asegurar({ value: h.id, title: `${h.nombre} · ${h.clave}` })
        }
        return {
          numero: d.numero, nombre: d.nombre, correo: d.correo,
          telPersonal: d.telPersonal, telConsultorio: d.telConsultorio,
          direccion: { ...d.direccion },
          hospitales: suyos.map(h => h.id),
        }
      },
      mensajes: { creado: 'Doctor dado de alta', actualizado: 'Doctor actualizado' },
      alGuardar: volver,
    })

  const titulo = computed(() => (esEdicion.value ? 'Editar doctor' : 'Alta de doctor'))

  // En móvil la baja se hace desde aquí (la lista solo abre la edición).
  const baja = useBaja<{ id: string }>(doctores.eliminar, 'Doctor eliminado', volver)

  function volver () {
    router.push('/catalogos/doctores')
  }
</script>
