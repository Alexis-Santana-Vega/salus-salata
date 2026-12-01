<!-- Alta y edición de kit: clave generada, nombre y sus elementos (docs/09 §18). -->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <formulario-crud
    v-else
    :cargando="cargando"
    :error="error"
    :etiqueta-guardar="esEdicion ? 'Guardar cambios' : 'Guardar kit'"
    :guardando="guardando"
    subtitulo="Equipo e insumos que se agregan juntos"
    :titulo="titulo"
    @cancelar="volver"
    @guardar="guardar"
  >
    <template v-if="esEdicion" #acciones>
      <v-btn :block="mobile" color="error" prepend-icon="$eliminar" @click="baja.pedir({ id: id! })">Eliminar</v-btn>
    </template>

    <seccion-formulario primera titulo="Datos del kit">
      <v-col v-if="esEdicion" cols="12" md="3">
        <campo-generado label="Clave" :valor="clave" />
      </v-col>

      <v-col cols="12" :md="esEdicion ? 9 : 12">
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
    </seccion-formulario>

    <editor-plantilla
      v-model="datos.elementos"
      campo="elementos"
      :errores="errores"
      texto-vacio="Agregue al menos un equipo o insumo."
      titulo="Elementos"
      @limpiar="limpiarError"
    />
  </formulario-crud>

  <dialogo-eliminar
    v-model="baja.abierto.value"
    :eliminando="baja.eliminando.value"
    :texto="`«${datos.nombre}» dejará de aparecer al programar cirugías.`"
    titulo="¿Eliminar el kit?"
    @confirmar="baja.confirmar"
  />
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoGenerado from '@/components/CampoGenerado.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import EditorPlantilla from '@/components/EditorPlantilla.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import FormularioCrud from '@/components/FormularioCrud.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useFormulario } from '@/composables/useFormulario'
  import { aEnvioKit, type DatosKit, kits } from '@/services/kits'
  import { aFilas } from '@/services/plantillas'
  import { maximo, requerido, textoGeneral } from '@/utils/rules'

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const id = computed(() => (route.params.id as string | undefined) || undefined)
  const clave = ref('')

  const { datos, errores, error, cargando, guardando, codigoError, esEdicion, cargar, guardar, limpiarError }
    = useFormulario(kits, {
      id,
      vacio: (): DatosKit => ({ nombre: '', elementos: [] }),
      desde: k => {
        clave.value = k.clave
        return { nombre: k.nombre, elementos: aFilas(k.elementos) }
      },
      enviar: aEnvioKit,
      mensajes: { creado: 'Kit dado de alta', actualizado: 'Kit actualizado' },
      alGuardar: volver,
    })

  const titulo = computed(() => (esEdicion.value ? 'Editar kit' : 'Alta de kit'))

  const baja = useBaja<{ id: string }>(kits.eliminar, 'Kit eliminado', volver)

  function volver () {
    router.push('/catalogos/kits')
  }
</script>
