<!--
  Movimiento manual de stock (docs/09 › Stock y movimientos): registrar
  entrada (cantidad ≥ 1, nota opcional) o ajuste (suma o resta, motivo
  obligatorio). Sin insumo fijo (desde el listado) se elige en el diálogo o,
  en la entrada, leyendo su código de barras (lector USB, teclado o la
  cámara en móvil); así la entrada se guarda "por escaneo".
  En móvil, a pantalla completa. Avisa con un toast y emite `hecho`.
-->
<template>
  <v-dialog v-model="abierto" :fullscreen="mobile" :persistent="enviando" scrollable>
    <v-card>
      <v-card-item>
        <v-card-title>{{ modo === 'entrada' ? 'Registrar entrada' : 'Ajuste de stock' }}</v-card-title>
        <v-card-subtitle v-if="insumo" class="text-wrap">{{ `${insumo.clave} · ${insumo.descripcion} · ${stock(insumo)}` }}</v-card-subtitle>

        <template #append>
          <btn-icono aria-label="Cerrar" :disabled="enviando" icon="$close" @click="abierto = false" />
        </template>
      </v-card-item>

      <v-card-text>
        <v-form :id="idForm" ref="form" @submit.prevent="enviar">
          <alerta-formulario v-if="error" :text="error" />

          <v-row>
            <!-- Entrada por código de barras: lector USB o teclado (Enter) o la cámara en móvil -->
            <v-col v-if="porCodigo" cols="12">
              <campo-escaneo
                ref="campoCodigo"
                v-model="datos.codigo"
                autofocus
                :error-messages="errores.codigo"
                label="Código de barras"
                :loading="buscando"
                maxlength="64"
                placeholder="Escanee con el lector USB o escriba el código"
                :rules="[maximo(64), codigo]"
                @keydown.enter.prevent="buscarCodigo(datos.codigo)"
                @update:model-value="limpiar('codigo')"
              >
                <template v-if="mobile" #append-inner>
                  <btn-icono aria-label="Leer con la cámara" icon="$escanear" @click="lectorAbierto = true" />
                </template>
              </campo-escaneo>
            </v-col>

            <v-expand-transition>
              <v-col v-if="escaneado && escaneado.id === datos.insumoId" cols="12">
                <v-alert color="success" icon="$success" :text="stock(escaneado)" :title="`${escaneado.clave} · ${escaneado.descripcion}`" />
              </v-col>
            </v-expand-transition>

            <v-col v-if="!insumo" cols="12">
              <v-autocomplete
                v-model="datos.insumoId"
                :error-messages="errores.insumoId"
                :item-props="true"
                :items="opciones.opciones.value"
                label="Insumo *"
                :loading="opciones.cargando.value"
                no-data-text="No hay insumos con ese nombre"
                :rules="[requerido, enLista(opciones.opciones.value)]"
                @update:model-value="limpiar('insumoId')"
              />
            </v-col>

            <v-col v-if="modo === 'ajuste'" cols="12">
              <v-btn-toggle v-model="datos.sentido" aria-label="Tipo de ajuste">
                <v-btn prepend-icon="$agregar" value="suma">Sumar</v-btn>
                <v-btn prepend-icon="$quitar" value="resta">Restar</v-btn>
              </v-btn-toggle>
            </v-col>

            <v-col cols="12">
              <v-number-input
                ref="campoCantidad"
                v-model="datos.cantidad"
                :autofocus="!porCodigo"
                :error-messages="errores.cantidad"
                label="Cantidad *"
                :max="1_000_000"
                :min="1"
                :rules="[requerido, enteroEntre(1, 1_000_000)]"
                :suffix="unidadElegida"
                @update:model-value="limpiar('cantidad')"
              />
            </v-col>

            <v-col cols="12">
              <v-textarea
                v-model="datos.nota"
                auto-grow
                :error-messages="modo === 'entrada' ? errores.nota : errores.motivo"
                :label="modo === 'entrada' ? 'Nota' : 'Motivo *'"
                maxlength="200"
                rows="2"
                :rules="modo === 'entrada' ? [maximo(200), textoGeneral] : [requerido, maximo(200), textoGeneral]"
                @update:model-value="limpiar(modo === 'entrada' ? 'nota' : 'motivo')"
              />
            </v-col>
          </v-row>
        </v-form>
      </v-card-text>

      <v-divider />

      <v-card-actions>
        <v-spacer v-if="!mobile" />
        <v-btn :class="{ 'flex-1-1': mobile }" :disabled="enviando" @click="abierto = false">Cancelar</v-btn>

        <btn-primario
          :class="{ 'flex-1-1': mobile }"
          :disabled="enviando"
          :form="idForm"
          :loading="enviando"
          type="submit"
        >
          {{ enviando ? 'Cargando' : (modo === 'entrada' ? 'Registrar entrada' : 'Guardar ajuste') }}
        </btn-primario>
      </v-card-actions>
    </v-card>

    <lector-codigos
      v-if="porCodigo && mobile"
      v-model="lectorAbierto"
      v-model:resultado="resultadoLector"
      indicacion="Escanee el código de barras de la caja o pieza para sumar al inventario."
      :procesando="buscando"
      titulo="Entrada de insumos"
      @leido="buscarCodigo"
    >
      <template #accion>
        <btn-primario class="flex-1-1" @click="lectorAbierto = false">Elegir a mano</btn-primario>
      </template>
    </lector-codigos>
  </v-dialog>
</template>

<script lang="ts" setup>
  import type { ResultadoLector } from '@/components/LectorCodigos.vue'
  import type { VForm, VNumberInput, VTextField } from 'vuetify/components'
  import { computed, defineAsyncComponent, nextTick, reactive, ref, useId, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import { useOpciones } from '@/composables/useOpciones'
  import { ApiError } from '@/services/api'
  import { type Insumo, insumos, type MetodoMovimiento, nombreUnidad } from '@/services/insumos'
  import { useAvisosStore } from '@/stores/avisos'
  import { entero } from '@/utils/formato'
  import { codigo, enLista, enteroEntre, maximo, requerido, textoGeneral } from '@/utils/rules'

  // El lector de la cámara solo se carga en móvil.
  const LectorCodigos = defineAsyncComponent(() => import('@/components/LectorCodigos.vue'))

  type InsumoDialogo = Pick<Insumo, 'id' | 'clave' | 'descripcion' | 'unidad' | 'stockActual' | 'apartado'>

  const props = defineProps<{
    modo: 'entrada' | 'ajuste'
    insumo?: InsumoDialogo | null // fijo (ficha); sin él se elige en el diálogo
  }>()
  const emit = defineEmits<{ hecho: [insumo: Insumo] }>()
  const abierto = defineModel<boolean>({ required: true })

  const { mobile } = useDisplay()
  const avisos = useAvisosStore()
  const idForm = `movimiento-${useId()}`
  const form = ref<VForm>()

  // Opciones del insumo (solo si no viene fijo): clave y descripción, con el stock de apoyo.
  const unidadDe = new Map<string, string>()
  const opciones = useOpciones(insumos.listar, 'clave', i => {
    unidadDe.set(i.id, i.unidad)
    return { value: i.id, title: `${i.clave} · ${i.descripcion}`, subtitle: stock(i) }
  })

  function stock (i: Pick<Insumo, 'stockActual' | 'apartado'>) {
    const base = `${entero(i.stockActual)} en stock`
    return i.apartado > 0 ? `${base} · ${entero(i.apartado)} apartadas` : base
  }

  function vacio () {
    return {
      insumoId: null as string | null,
      sentido: 'suma' as 'suma' | 'resta',
      cantidad: null as number | null,
      nota: '',
      codigo: '',
      metodo: 'MANUAL' as MetodoMovimiento,
    }
  }
  const datos = reactive(vacio())
  const errores = reactive<Record<string, string[]>>({})
  const error = ref('')
  const enviando = ref(false)

  const unidadElegida = computed(() => {
    const u = props.insumo?.unidad ?? (datos.insumoId ? unidadDe.get(datos.insumoId) : undefined)
    return u ? nombreUnidad(u).toLowerCase() : undefined
  })

  function limpiar (campo: string) {
    delete errores[campo]
  }

  // Entrada por código de barras (docs/09 › Lector de códigos): solo desde el
  // inventario, sin insumo fijo. El código encontrado elige el insumo y la
  // entrada se registra "por escaneo"; elegir otro a mano la vuelve manual.
  const porCodigo = computed(() => props.modo === 'entrada' && !props.insumo)
  const campoCodigo = ref<VTextField>()
  const campoCantidad = ref<VNumberInput>()
  const buscando = ref(false)
  const escaneado = ref<Insumo | null>(null)
  const lectorAbierto = ref(false)
  const resultadoLector = ref<ResultadoLector | null>(null)

  async function buscarCodigo (crudo: string) {
    const c = crudo.trim()
    if (!c || buscando.value) {
      return
    }
    if (codigo(c) !== true) {
      errores.codigo = [codigo(c) as string]
      return
    }
    buscando.value = true
    limpiar('codigo')
    try {
      const i = await insumos.porCodigo(c)
      unidadDe.set(i.id, i.unidad)
      opciones.asegurar({ value: i.id, title: `${i.clave} · ${i.descripcion}`, subtitle: stock(i) })
      escaneado.value = i
      datos.insumoId = i.id
      datos.metodo = 'ESCANEO'
      datos.codigo = ''
      datos.cantidad ??= 1
      limpiar('insumoId')
      lectorAbierto.value = false
      await nextTick()
      campoCantidad.value?.focus()
    } catch (error_) {
      const texto = error_ instanceof ApiError && error_.status === 404
        ? `No hay un insumo con el código ${c}. Elíjalo de la lista.`
        : (error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.')
      errores.codigo = [texto]
      resultadoLector.value = { tipo: 'error', codigo: `Código de barras · ${c}`, titulo: 'Código desconocido', detalle: texto }
    } finally {
      buscando.value = false
    }
  }

  // Elegido a mano (otro insumo): la entrada ya no es por escaneo.
  watch(() => datos.insumoId, id => {
    if (!escaneado.value || id !== escaneado.value.id) {
      datos.metodo = 'MANUAL'
    }
  })

  // Cada vez que se abre empieza limpio.
  watch(abierto, a => {
    if (!a) {
      return
    }
    escaneado.value = null
    Object.assign(datos, vacio())
    for (const k of Object.keys(errores)) {
      delete errores[k]
    }
    error.value = ''
    form.value?.resetValidation()
  })

  async function enviar () {
    const { valid } = await form.value!.validate()
    if (!valid) {
      return
    }
    const id = props.insumo?.id ?? datos.insumoId
    if (!id) {
      return
    }
    error.value = ''
    enviando.value = true
    const cantidad = Number(datos.cantidad)
    const nota = datos.nota.trim()
    try {
      let r: Insumo
      if (props.modo === 'entrada') {
        r = await insumos.entrada(id, { cantidad, nota: nota || undefined, metodo: datos.metodo })
        avisos.exito(`Entrada registrada: ${r.clave} queda con ${entero(r.stockActual)} en stock`)
      } else {
        r = await insumos.ajuste(id, { cantidad: datos.sentido === 'resta' ? -cantidad : cantidad, motivo: nota })
        avisos.exito(`Ajuste guardado: ${r.clave} queda con ${entero(r.stockActual)} en stock`)
      }
      abierto.value = false
      emit('hecho', r)
    } catch (error_) {
      mostrarError(error_)
    } finally {
      enviando.value = false
    }
  }

  function mostrarError (e: unknown) {
    if (!(e instanceof ApiError)) {
      error.value = 'Algo salió mal. Reintente.'
      return
    }
    // 422 por campo y 409 STOCK_INSUFICIENTE (en "cantidad"): junto a su campo.
    if (e.detalles.length > 0) {
      for (const d of e.detalles) {
        errores[d.field] = [d.message]
      }
      if (e.detalles.some(d => !['cantidad', 'nota', 'motivo'].includes(d.field))) {
        error.value = 'Revise los campos marcados.'
      }
      return
    }
    error.value = e.status === 404 ? 'El insumo ya no existe o fue dado de baja.' : e.mensaje
  }
</script>
