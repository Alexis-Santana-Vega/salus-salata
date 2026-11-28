<!--
  Alta y edición de proveedor en diálogo (mock: Proveedores › diálogo).
  "Surte" con dos botones de selección: Equipo médico, Insumos o ambos.
  En móvil, a pantalla completa y con la baja (la lista solo abre la edición).
  Avisa con un toast y emite `guardado`.
-->
<template>
  <v-dialog v-model="abierto" :fullscreen="mobile" :persistent="guardando" scrollable>
    <v-card>
      <v-card-item>
        <v-card-title>{{ proveedor ? 'Editar proveedor' : 'Nuevo proveedor' }}</v-card-title>

        <template #append>
          <btn-icono aria-label="Cerrar" :disabled="guardando" icon="$close" @click="abierto = false" />
        </template>
      </v-card-item>

      <v-card-text>
        <v-form :id="idForm" ref="form" @submit.prevent="guardar">
          <alerta-formulario v-if="error" :text="error" />

          <v-row>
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
              <v-input
                :error-messages="errores.surte"
                :model-value="seleccion"
                :rules="[requerido]"
              >
                <div class="d-flex flex-column ga-2">
                  <span class="text-body-small text-text-muted">Surte *</span>

                  <v-chip-group v-model="seleccion" aria-label="Surte" multiple @update:model-value="limpiar('surte')">
                    <v-chip text="Equipo médico" value="EQUIPO" />
                    <v-chip text="Insumos" value="INSUMO" />
                  </v-chip-group>
                </div>
              </v-input>
            </v-col>

            <v-col cols="12" md="6">
              <v-text-field
                v-model="datos.contacto"
                :error-messages="errores.contacto"
                label="Contacto"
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

            <v-col cols="12">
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
      </v-card-text>

      <v-divider />

      <v-card-actions class="flex-wrap">
        <v-btn
          v-if="proveedor && mobile"
          block
          color="error"
          :disabled="guardando"
          prepend-icon="$eliminar"
          @click="emit('desactivar', proveedor)"
        >
          Desactivar
        </v-btn>

        <v-spacer v-if="!mobile" />
        <v-btn :class="{ 'flex-1-1': mobile }" :disabled="guardando" @click="abierto = false">Cancelar</v-btn>

        <btn-primario
          :class="{ 'flex-1-1': mobile }"
          :disabled="guardando"
          :form="idForm"
          :loading="guardando"
          type="submit"
        >
          {{ guardando ? 'Cargando' : 'Guardar' }}
        </btn-primario>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import type { VForm } from 'vuetify/components'
  import { reactive, ref, useId, watch } from 'vue'
  import { useDisplay } from 'vuetify'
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
