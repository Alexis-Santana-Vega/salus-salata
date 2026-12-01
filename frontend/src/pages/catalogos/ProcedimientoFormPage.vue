<!-- Alta y edición de procedimiento con su plantilla base (mock: AltaProcedimiento). -->
<template>
  <error-pagina v-if="noEncontrado" codigo="404" />

  <formulario-crud
    v-else
    :cargando="cargando"
    :error="error"
    :etiqueta-guardar="esEdicion ? 'Guardar cambios' : 'Guardar procedimiento'"
    :guardando="guardando"
    subtitulo="Tipo de cirugía"
    :titulo="titulo"
    @cancelar="volver"
    @guardar="guardar"
  >
    <template v-if="esEdicion" #acciones>
      <v-btn :block="mobile" color="error" prepend-icon="$eliminar" @click="baja.pedir({ id: id! })">Eliminar</v-btn>
    </template>

    <seccion-formulario primera titulo="Datos del procedimiento">
      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.nombre"
          autofocus
          :error-messages="errores.nombre"
          label="Nombre *"
          maxlength="120"
          :rules="[requerido, maximo(120), textoGeneral]"
          @update:model-value="limpiarError('nombre')"
        />
      </v-col>

      <!-- Al programar llena el fin de la cirugía desde el inicio (docs/09 › Duración típica). -->
      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.duracionHoras"
          :error-messages="errores.duracionHoras"
          inputmode="numeric"
          label="Duración típica (horas)"
          maxlength="2"
          :rules="[enteroEntre(1, 24)]"
          @update:model-value="limpiarError('duracionHoras')"
        />
      </v-col>

      <v-col cols="12">
        <v-textarea
          v-model="datos.descripcion"
          auto-grow
          :error-messages="errores.descripcion"
          label="Descripción"
          maxlength="500"
          rows="2"
          :rules="[maximo(500), textoGeneral]"
          @update:model-value="limpiarError('descripcion')"
        />
      </v-col>
    </seccion-formulario>

    <!-- Se precarga al programar y se puede ajustar (docs/09 §18). -->
    <editor-plantilla
      v-model="datos.plantilla"
      campo="plantilla"
      :errores="errores"
      texto-vacio="Agregue el equipo y los insumos que suele llevar este procedimiento."
      titulo="Plantilla base (opcional)"
      @limpiar="limpiarError"
    />
  </formulario-crud>

  <dialogo-eliminar
    v-model="baja.abierto.value"
    :eliminando="baja.eliminando.value"
    :texto="`«${datos.nombre}» dejará de aparecer al programar cirugías. Las cirugías que ya lo usan lo conservan.`"
    titulo="¿Eliminar el procedimiento?"
    @confirmar="baja.confirmar"
  />
</template>

<script lang="ts" setup>
  import { computed } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import EditorPlantilla from '@/components/EditorPlantilla.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import FormularioCrud from '@/components/FormularioCrud.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useFormulario } from '@/composables/useFormulario'
  import { aFilas } from '@/services/plantillas'
  import { aEnvio, type DatosProcedimiento, procedimientos } from '@/services/procedimientos'
  import { enteroEntre, maximo, requerido, textoGeneral } from '@/utils/rules'

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const id = computed(() => (route.params.id as string | undefined) || undefined)

  const { datos, errores, error, cargando, guardando, noEncontrado, esEdicion, guardar, limpiarError }
    = useFormulario(procedimientos, {
      id,
      vacio: (): DatosProcedimiento => ({ nombre: '', duracionHoras: '', descripcion: '', plantilla: [] }),
      desde: p => ({
        nombre: p.nombre,
        duracionHoras: p.duracionHoras == null ? '' : String(p.duracionHoras),
        descripcion: p.descripcion ?? '',
        plantilla: aFilas(p.plantilla),
      }),
      enviar: aEnvio,
      mensajes: { creado: 'Procedimiento dado de alta', actualizado: 'Procedimiento actualizado' },
      alGuardar: volver,
    })

  const titulo = computed(() => (esEdicion.value ? 'Editar procedimiento' : 'Alta de procedimiento'))

  // En móvil la baja se hace desde aquí (la lista solo abre la edición).
  const baja = useBaja<{ id: string }>(procedimientos.eliminar, 'Procedimiento eliminado', volver)

  function volver () {
    router.push('/catalogos/procedimientos')
  }
</script>
