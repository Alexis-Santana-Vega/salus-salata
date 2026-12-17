<!--
  Alta y edición de proveedor en diálogo (mock: Proveedores › diálogo), en dos
  secciones: Proveedor (nombre y qué surte) y Contacto (persona, teléfono y correo).
  "Surte" es un selector múltiple: Equipo médico, Insumos o ambos.
  Avisa con un toast y emite `guardado`.
-->
<template>
  <dialogo-base
    v-model="abierto"
    :enviando="guardando"
    etiqueta="Guardar"
    :form="idForm"
    :titulo="proveedor ? 'Editar proveedor' : 'Nuevo proveedor'"
  >
    <v-form :id="idForm" ref="form" @submit.prevent="guardar">
      <alerta-formulario v-if="error" :text="error" />

      <v-row>
        <v-col cols="12">
          <h2 class="text-title-medium">Proveedor</h2>
        </v-col>

        <v-col cols="12">
          <v-text-field
            v-model="datos.nombre"
            autofocus
            :error-messages="errores.nombre"
            label="Nombre del proveedor *"
            maxlength="120"
            :rules="[requerido, maximo(120), textoGeneral]"
            @update:model-value="limpiar('nombre')"
          />
        </v-col>

        <v-col cols="12">
          <v-select
            v-model="seleccion"
            chips
            :error-messages="errores.surte"
            :items="opcionesSurte"
            label="Surte *"
            multiple
            :rules="[requerido]"
            @update:model-value="limpiar('surte')"
          />
        </v-col>

        <v-col cols="12">
          <v-divider />
        </v-col>

        <v-col cols="12">
          <h2 class="text-title-medium">Contacto</h2>
        </v-col>

        <v-col cols="12">
          <v-text-field
            v-model="datos.contacto"
            :error-messages="errores.contacto"
            label="Nombre del contacto"
            maxlength="120"
            :rules="[maximo(120), nombrePersona]"
            @update:model-value="limpiar('contacto')"
          />
        </v-col>

        <v-col cols="12" md="6">
          <v-text-field
            v-model="datos.telefono"
            :error-messages="errores.telefono"
            inputmode="tel"
            label="Teléfono"
            maxlength="20"
            :rules="[maximo(20), telefono]"
            type="tel"
            @update:model-value="limpiar('telefono')"
          />
        </v-col>

        <v-col cols="12" md="6">
          <v-text-field
            v-model="datos.correo"
            :error-messages="errores.correo"
            inputmode="email"
            label="Correo"
            maxlength="254"
            :rules="[maximo(254), correo]"
            type="email"
            @update:model-value="limpiar('correo')"
          />
        </v-col>
      </v-row>
    </v-form>

    <!-- Móvil: la baja se pide desde la edición (la lista solo abre el diálogo) -->
    <template v-if="proveedor && mobile" #izquierda>
      <btn-secundario
        color="error"
        :disabled="guardando"
        prepend-icon="$eliminar"
        @click="emit('desactivar', proveedor)"
      >
        Desactivar
      </btn-secundario>
    </template>
  </dialogo-base>
</template>

<script lang="ts" setup>
  import type { VForm } from 'vuetify/components'
  import { reactive, ref, useId, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import DialogoBase from '@/components/DialogoBase.vue'
  import { ApiError } from '@/services/api'
  import { aEnvio, type DatosProveedor, type Proveedor, proveedores, type Surte } from '@/services/proveedores'
  import { useAvisosStore } from '@/stores/avisos'
  import { correo, maximo, nombrePersona, requerido, telefono, textoGeneral } from '@/utils/rules'

  const props = defineProps<{ proveedor: Proveedor | null }>() // null = alta
  const emit = defineEmits<{ guardado: [p: Proveedor], desactivar: [p: Proveedor] }>()
  const abierto = defineModel<boolean>({ required: true })

  const { mobile } = useDisplay()
  const avisos = useAvisosStore()
  const idForm = `proveedor-${useId()}`
  const form = ref<VForm>()

  const vacio = (): DatosProveedor => ({ nombre: '', surte: null, contacto: '', telefono: '', correo: '' })
  const datos = reactive<DatosProveedor>(vacio())
  const opcionesSurte = [{ title: 'Equipo médico', value: 'EQUIPO' }, { title: 'Insumos', value: 'INSUMO' }]
  const seleccion = ref<string[]>([]) // EQUIPO, INSUMO o los dos (= AMBOS)
  const errores = reactive<Record<string, string[]>>({})
  const error = ref('')
  const guardando = ref(false)

  const aSeleccion = (s: Surte | null) => (s === 'AMBOS' ? ['EQUIPO', 'INSUMO'] : (s ? [s] : []))
  function deSeleccion (v: string[]): Surte | null {
    if (v.length === 2) {
      return 'AMBOS'
    }
    return (v[0] as Surte | undefined) ?? null
  }

  function limpiar (campo: string) {
    delete errores[campo]
  }

  // Cada vez que se abre empieza con el registro (o vacío en el alta).
  watch(abierto, a => {
    if (!a) {
      return
    }
    const p = props.proveedor
    Object.assign(datos, p ? { nombre: p.nombre, surte: p.surte, contacto: p.contacto, telefono: p.telefono, correo: p.correo } : vacio())
    seleccion.value = aSeleccion(datos.surte)
    for (const k of Object.keys(errores)) {
      delete errores[k]
    }
    error.value = ''
    form.value?.resetValidation()
  })

  async function guardar () {
    const { valid } = await form.value!.validate()
    if (!valid) {
      return
    }
    error.value = ''
    guardando.value = true
    datos.surte = deSeleccion(seleccion.value)
    try {
      const p = props.proveedor
        ? await proveedores.actualizar(props.proveedor.id, aEnvio(datos) as DatosProveedor)
        : await proveedores.crear(aEnvio(datos) as DatosProveedor)
      avisos.exito(props.proveedor ? 'Proveedor actualizado' : 'Proveedor dado de alta')
      abierto.value = false
      emit('guardado', p)
    } catch (error_) {
      // Errores por campo junto a su campo (nombre repetido, surte que deja fuera a sus ligados…).
      if (error_ instanceof ApiError && error_.detalles.length > 0) {
        for (const d of error_.detalles) {
          errores[d.field] = [d.message]
        }
        error.value = 'Revise los campos marcados.'
      } else {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      guardando.value = false
    }
  }
</script>
