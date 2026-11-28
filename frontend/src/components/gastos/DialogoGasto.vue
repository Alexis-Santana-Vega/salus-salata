<!--
  Registrar / editar un gasto (mock: Gastos › Registrar gasto; docs/09 § 16).
  Desde la ficha la cirugía va fija; en la pantalla Gastos se elige entre las
  Programadas o En entrega. Al editar la cirugía no cambia. En móvil, a
  pantalla completa. Avisa con un toast y emite `hecho`.
-->
<template>
  <v-dialog v-model="abierto" :fullscreen="mobile" :persistent="enviando" scrollable>
    <v-card>
      <v-card-item>
        <v-card-title>{{ gasto ? 'Editar gasto' : 'Registrar gasto' }}</v-card-title>

        <template #append>
          <btn-icono aria-label="Cerrar" :disabled="enviando" icon="$close" @click="abierto = false" />
        </template>
      </v-card-item>

      <v-card-text>
        <v-form :id="idForm" ref="form" @submit.prevent="enviar">
          <v-expand-transition>
            <div v-if="error">
              <alerta-formulario :text="error" />
            </div>
          </v-expand-transition>

          <v-row>
            <v-col cols="12" md="6">
              <v-text-field
                v-if="cirugiaFija"
                :counter="false"
                label="Cirugía"
                :model-value="cirugiaFija"
                readonly
                :rules="[]"
              />

              <v-autocomplete
                v-else
                v-model="datos.cirugiaId"
                v-model:search="busquedaCirugia"
                :error-messages="errores.cirugiaId"
                :items="cirugiasAbiertas"
                label="Cirugía *"
                :loading="cargandoCirugias"
                no-data-text="Sin cirugías programadas o en entrega con ese folio"
                :rules="[requerido, enLista(cirugiasAbiertas)]"
                @update:model-value="limpiar('cirugiaId')"
              />
            </v-col>

            <v-col cols="12" md="6">
              <v-select
                v-model="datos.categoriaId"
                :error-messages="errores.categoriaId"
                :items="categorias"
                label="Categoría *"
                :loading="cargandoCategorias"
                no-data-text="Sin categorías de gasto"
                :rules="[requerido, enLista(categorias)]"
                @update:model-value="limpiar('categoriaId')"
              />
            </v-col>

            <v-col cols="12">
              <v-text-field
                v-model="datos.concepto"
                :error-messages="errores.concepto"
                label="Concepto / proveedor *"
                maxlength="200"
                :rules="[requerido, maximo(200), textoGeneral]"
                @update:model-value="limpiar('concepto')"
              />
            </v-col>

            <v-col cols="12" md="6">
              <v-text-field
                v-model="datos.monto"
                :error-messages="errores.monto"
                inputmode="decimal"
                label="Monto (MXN) *"
                maxlength="13"
                placeholder="0.00"
                prefix="$"
                :rules="[requerido, dinero, dineroMayorACero]"
                @update:model-value="limpiar('monto')"
              />
            </v-col>

            <v-col cols="12" md="6">
              <v-text-field
                v-model="datos.fecha"
                :error-messages="errores.fecha"
                label="Fecha *"
                :rules="[requerido]"
                type="date"
                @update:model-value="limpiar('fecha')"
              />
            </v-col>

            <v-col cols="12">
              <v-switch
                v-model="datos.cobrable"
                :error-messages="errores.cobrable"
                hint="El monto se suma a la cotización de la cirugía."
                label="Cobrar en la cotización"
                persistent-hint
                :rules="[]"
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
          {{ enviando ? 'Cargando' : 'Guardar gasto' }}
        </btn-primario>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import type { Opcion } from '@/composables/useOpciones'
  import type { VForm } from 'vuetify/components'
  import { computed, reactive, ref, shallowRef, useId, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import { ApiError } from '@/services/api'
  import { cirugias, nombreDe } from '@/services/cirugias'
  import { type Gasto, gastos } from '@/services/gastos'
  import { useAvisosStore } from '@/stores/avisos'
  import { fecha, hoyISO } from '@/utils/formato'
  import { dinero, dineroMayorACero, enLista, maximo, requerido, textoGeneral } from '@/utils/rules'

  const ESPERA_BUSQUEDA = 300 // ms

  const props = defineProps<{
    gasto?: Gasto | null // al editar
    cirugia?: { id: string, folio: string, procedimiento: string } | null // fija (desde la ficha)
  }>()
  const emit = defineEmits<{ hecho: [] }>()
  const abierto = defineModel<boolean>({ required: true })

  const { mobile } = useDisplay()
  const avisos = useAvisosStore()
  const idForm = `gasto-${useId()}`
  const form = ref<VForm>()

  // Al editar, o desde la ficha, la cirugía no se elige.
  const cirugiaFija = computed(() => {
    if (props.gasto) {
      return `${props.gasto.folio} · ${props.gasto.procedimiento}`
    }
    return props.cirugia ? `${props.cirugia.folio} · ${props.cirugia.procedimiento}` : ''
  })

  const vacio = () => ({ cirugiaId: null as string | null, categoriaId: null as string | null, concepto: '', monto: '', fecha: hoyISO(), cobrable: false })
  const datos = reactive(vacio())
  const errores = reactive<Record<string, string[]>>({})
  const error = ref('')
  const enviando = ref(false)

  function limpiar (campo: string) {
    delete errores[campo]
  }

  // Categorías activas; la del gasto se conserva aunque ya esté dada de baja.
  const categorias = shallowRef<Opcion[]>([])
  const cargandoCategorias = ref(false)

  async function cargarCategorias () {
    cargandoCategorias.value = true
    try {
      const xs: Opcion[] = (await gastos.categorias()).map(k => ({ value: k.id, title: k.nombre }))
      const actual = props.gasto?.categoria
      if (actual && !xs.some(o => o.value === actual.id)) {
        xs.push({ value: actual.id, title: actual.nombre })
      }
      categorias.value = xs
    } catch {
      // El campo queda sin opciones; el error real se ve al guardar.
      const actual = props.gasto?.categoria
      categorias.value = actual ? [{ value: actual.id, title: actual.nombre }] : []
    } finally {
      cargandoCategorias.value = false
    }
  }

  // Cirugías que aceptan gastos: Programadas y En entrega (búsqueda por folio).
  const cirugiasAbiertas = shallowRef<Opcion[]>([])
  const cargandoCirugias = ref(false)
  const busquedaCirugia = ref<string | undefined>('')
  let turno = 0

  async function cargarCirugias (q: string) {
    const mio = ++turno
    cargandoCirugias.value = true
    try {
      const paginas = await Promise.all(['PROGRAMADA', 'EN_ENTREGA'].map(e => cirugias.listar({ estado: e, q }, null, 100)))
      if (mio !== turno) {
        return
      }
      const nuevas: Opcion[] = paginas.flatMap(p => p.data).map(c => ({
        value: c.id,
        title: `${c.folio} · ${nombreDe(c.procedimiento)}`,
        subtitle: fecha(c.fecha),
      }))
      // La elegida se conserva aunque la búsqueda nueva no la traiga.
      const elegida = cirugiasAbiertas.value.find(o => o.value === datos.cirugiaId)
      if (elegida && !nuevas.some(o => o.value === elegida.value)) {
        nuevas.push(elegida)
      }
      cirugiasAbiertas.value = nuevas
    } catch {
      // Sin opciones; el error real se ve al guardar.
    } finally {
      if (mio === turno) {
        cargandoCirugias.value = false
      }
    }
  }

  let espera: ReturnType<typeof setTimeout> | undefined
  watch(busquedaCirugia, q => {
    if (!abierto.value || cirugiaFija.value) {
      return
    }
    // Si ya hay opciones cargadas que coinciden (o se acaba de elegir una), el
    // filtro local basta; si no, se busca por folio en el servidor.
    const texto = (q ?? '').trim()
    const t = texto.toLowerCase()
    if (cirugiasAbiertas.value.some(o => o.title.toLowerCase().includes(t))) {
      return
    }
    clearTimeout(espera)
    espera = setTimeout(() => cargarCirugias(texto.slice(0, 100)), ESPERA_BUSQUEDA)
  })

  // Cada vez que se abre empieza limpio (o con los datos del gasto).
  watch(abierto, a => {
    if (!a) {
      return
    }
    const g = props.gasto
    Object.assign(datos, vacio(), g
      ? { cirugiaId: g.cirugiaId, categoriaId: g.categoria.id, concepto: g.concepto, monto: g.monto.toFixed(2), fecha: g.fecha, cobrable: g.cobrable }
      : { cirugiaId: props.cirugia?.id ?? null })
    for (const k of Object.keys(errores)) {
      delete errores[k]
    }
    error.value = ''
    form.value?.resetValidation()
    cargarCategorias()
    if (!cirugiaFija.value) {
      cargarCirugias('')
    }
  })

  async function enviar () {
    const { valid } = await form.value!.validate()
    if (!valid) {
      return
    }
    error.value = ''
    enviando.value = true
    const cuerpo = {
      cirugiaId: datos.cirugiaId!,
      concepto: datos.concepto.trim(),
      categoriaId: datos.categoriaId!,
      monto: Number(datos.monto.trim()),
      fecha: datos.fecha,
      cobrable: datos.cobrable,
    }
    try {
      await (props.gasto ? gastos.actualizar(props.gasto.id, cuerpo) : gastos.crear(cuerpo))
      avisos.exito(props.gasto ? 'Gasto actualizado' : 'Gasto registrado')
      abierto.value = false
      emit('hecho')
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
    if (e.status === 422 && e.detalles.length > 0) {
      for (const d of e.detalles) {
        errores[d.field] = [d.message]
      }
      error.value = 'Revise los campos marcados.'
      return
    }
    error.value = e.mensaje
    // La cirugía cambió de estado en otro lado: quien abrió el diálogo recarga.
    if (e.code === 'GASTOS_CERRADOS') {
      emit('hecho')
    }
  }
</script>
