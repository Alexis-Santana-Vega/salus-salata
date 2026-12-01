<!-- Alta y edición de un catálogo de solo nombre (tipo de material o categoría de gasto), como las demás pestañas. -->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <formulario-crud
    v-else
    :cargando="cargando"
    :error="error"
    :etiqueta-guardar="esEdicion ? 'Guardar cambios' : 'Guardar'"
    :guardando="guardando"
    subtitulo="Catálogo base"
    :titulo="esEdicion ? `Editar ${def.singular}` : `Alta de ${def.singular}`"
    @cancelar="volver"
    @guardar="guardar"
  >
    <template v-if="esEdicion" #acciones>
      <v-btn :block="mobile" color="error" prepend-icon="$eliminar" @click="baja.pedir({ id: id! })">Desactivar</v-btn>
    </template>

    <seccion-formulario primera :titulo="`Datos ${def.articulo === 'el' ? 'del' : 'de la'} ${def.singular}`">
      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.nombre"
          autofocus
          :error-messages="errores.nombre"
          label="Nombre *"
          maxlength="80"
          :placeholder="def.placeholder"
          :rules="[requerido, maximo(80), textoGeneral]"
          @update:model-value="limpiarError('nombre')"
        />
      </v-col>
    </seccion-formulario>
  </formulario-crud>

  <dialogo-eliminar
    v-model="baja.abierto.value"
    accion="Desactivar"
    :eliminando="baja.eliminando.value"
    :texto="`«${datos.nombre}» ya no se podrá elegir en registros nuevos. Los registros que ya ${def.articulo === 'el' ? 'lo' : 'la'} usan ${def.articulo === 'el' ? 'lo' : 'la'} conservan.`"
    :titulo="`¿Desactivar ${def.articulo} ${def.singular}?`"
    @confirmar="baja.confirmar"
  />
</template>

<script lang="ts" setup>
  import { computed } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import FormularioCrud from '@/components/FormularioCrud.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useFormulario } from '@/composables/useFormulario'
  import { catalogosSimples, type ClaveCatalogo, type DefinicionCatalogo } from '@/services/catalogosSimples'
  import { maximo, requerido, textoGeneral } from '@/utils/rules'

  const props = defineProps<{ catalogo: ClaveCatalogo }>()

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const id = computed(() => (route.params.id as string | undefined) || undefined)
  // La ruta fija el catálogo: no cambia en la vida de la página.
  const def: DefinicionCatalogo = catalogosSimples[props.catalogo]

  const { datos, errores, error, cargando, guardando, codigoError, esEdicion, cargar, guardar, limpiarError }
    = useFormulario(def.recurso, {
      id,
      vacio: () => ({ nombre: '' }),
      desde: x => ({ nombre: x.nombre }),
      enviar: d => ({ nombre: d.nombre.trim() }),
      mensajes: { creado: def.creado, actualizado: def.actualizado },
      alGuardar: volver,
    })

  // En móvil la baja se hace desde aquí (la lista solo abre la edición).
  const baja = useBaja<{ id: string }>(def.recurso.eliminar, def.desactivado, volver)

  function volver () {
    router.push(def.to)
  }
</script>
