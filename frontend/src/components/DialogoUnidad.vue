<!--
  Acciones de servicio de una unidad de equipo (mock: Dialogo / DialogoMovil;
  docs/09 › Mantenimiento y semáforo). Un solo diálogo con cuatro modos:
  registrar mantenimiento, purgar ahora, enviar a mantenimiento y fuera de
  servicio. En móvil, a pantalla completa. Avisa con un toast y emite `hecho`.
-->
<template>
  <v-dialog v-model="abierto" :fullscreen="mobile" :persistent="enviando" scrollable>
    <v-card>
      <v-card-item>
        <v-card-title>{{ textos.titulo }}</v-card-title>
        <v-card-subtitle class="text-wrap">{{ subtitulo }}</v-card-subtitle>

        <template #append>
          <btn-icono aria-label="Cerrar" :disabled="enviando" icon="$close" @click="abierto = false" />
        </template>
      </v-card-item>

      <v-card-text>
        <v-form :id="idForm" ref="form" @submit.prevent="enviar">
          <alerta-formulario v-if="error" :text="error" />

          <v-row>
            <v-col v-if="textos.aviso" cols="12">
              <v-alert :color="modo === 'fuera' ? 'warning' : 'info'" icon="$info" :text="textos.aviso" />
            </v-col>

            <!-- Registrar mantenimiento / purgar -->
            <template v-if="esRegistro">
              <v-col cols="12" md="6">
                <v-select
                  v-if="modo === 'registrar'"
                  v-model="datos.tipo"
                  :error-messages="errores.tipo"
                  :items="tipos"
                  label="Tipo *"
                  :rules="[requerido, enLista(tipos)]"
                  @update:model-value="limpiar('tipo')"
                />

                <campo-generado v-else label="Tipo" valor="Purga" />
              </v-col>

              <v-col cols="12" md="6">
                <v-text-field
                  v-model="datos.fecha"
                  :error-messages="errores.fecha"
                  label="Fecha *"
                  :max="hoy"
                  :rules="[requerido, fechaNoFutura(hoy)]"
                  type="date"
                  @update:model-value="limpiar('fecha')"
                />
              </v-col>

              <v-col cols="12" md="6">
                <v-text-field
                  v-model="datos.responsable"
                  :error-messages="errores.responsable"
                  label="Responsable / proveedor *"
                  maxlength="120"
                  :rules="[requerido, maximo(120), textoGeneral]"
                  @update:model-value="limpiar('responsable')"
                />
              </v-col>

              <v-col cols="12" md="6">
                <v-text-field
                  v-model="datos.costo"
                  :error-messages="errores.costo"
                  inputmode="decimal"
                  label="Costo (MXN)"
                  maxlength="13"
                  placeholder="0.00"
                  prefix="$"
                  :rules="[dinero]"
                  @update:model-value="limpiar('costo')"
                />
              </v-col>

              <v-col cols="12">
                <v-textarea
                  v-model="datos.notas"
                  auto-grow
                  :error-messages="errores.notas"
                  label="Notas"
                  maxlength="500"
                  rows="3"
                  :rules="[maximo(500), textoGeneral]"
                  @update:model-value="limpiar('notas')"
                />
              </v-col>
            </template>

            <!-- Enviar a mantenimiento -->
            <v-col v-if="modo === 'envio'" cols="12" md="6">
              <v-text-field
                v-model="datos.regresoEstimado"
                :error-messages="errores.regresoEstimado"
                label="Regreso estimado *"
                :min="hoy"
                :rules="[requerido, fechaDesde(() => hoy, 'El regreso no puede ser antes de hoy')]"
                type="date"
                @update:model-value="limpiar('regresoEstimado')"
              />
            </v-col>

            <!-- Enviar a mantenimiento (motivo opcional) y fuera de servicio (obligatorio) -->
            <v-col v-if="!esRegistro" cols="12">
              <v-textarea
                v-model="datos.motivo"
                auto-grow
                :error-messages="errores.motivo"
                :label="modo === 'fuera' ? 'Motivo *' : 'Motivo'"
                maxlength="200"
                rows="3"
                :rules="modo === 'fuera' ? [requerido, maximo(200), textoGeneral] : [maximo(200), textoGeneral]"
                @update:model-value="limpiar('motivo')"
              />
            </v-col>
          </v-row>
        </v-form>
      </v-card-text>

      <v-divider />

      <v-card-actions>
        <v-spacer v-if="!mobile" />
        <v-btn :class="{ 'flex-1-1': mobile }" :disabled="enviando" size="large" @click="abierto = false">Cancelar</v-btn>

        <btn-primario
          :class="{ 'flex-1-1': mobile }"
          :disabled="enviando"
          :form="idForm"
          :loading="enviando"
          size="large"
          type="submit"
        >
          {{ enviando ? 'Cargando' : textos.boton }}
        </btn-primario>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import type { VForm } from 'vuetify/components'
  import { computed, reactive, ref, useId, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import CampoGenerado from '@/components/CampoGenerado.vue'
  import { ApiError } from '@/services/api'
  import { mantenimiento, type ModoDialogo, TIPOS_MANTENIMIENTO, type UnidadFicha } from '@/services/equipos'
  import { useAvisosStore } from '@/stores/avisos'
  import { entero, hoyISO } from '@/utils/formato'
  import { dinero, enLista, fechaDesde, fechaNoFutura, maximo, requerido, textoGeneral } from '@/utils/rules'

  const props = defineProps<{
    modo: ModoDialogo
    unidad: UnidadFicha
    equipo: { clave: string, nombre: string, requierePurga: boolean }
  }>()
  const emit = defineEmits<{ hecho: [] }>()
  const abierto = defineModel<boolean>({ required: true })

  const { mobile } = useDisplay()
  const avisos = useAvisosStore()
  const idForm = `unidad-${useId()}`
  const form = ref<VForm>()
  const hoy = hoyISO()

  const esRegistro = computed(() => props.modo === 'registrar' || props.modo === 'purga')

  // La purga solo se ofrece si el modelo la requiere.
  const tipos = computed(() => TIPOS_MANTENIMIENTO.filter(t => t.value !== 'PURGA' || props.equipo.requierePurga))

  const textos = computed(() => {
    switch (props.modo) {
      case 'purga': {
        return { titulo: 'Purgar ahora', boton: 'Registrar purga', aviso: '' }
      }
      case 'envio': {
        return {
          titulo: 'Enviar a mantenimiento',
          boton: 'Enviar a mantenimiento',
          aviso: 'Las cirugías programadas con esta unidad que caigan antes del regreso estimado se pasarán a otra unidad libre del mismo modelo.',
        }
      }
      case 'fuera': {
        return {
          titulo: 'Fuera de servicio',
          boton: 'Poner fuera de servicio',
          aviso: 'No se asignará a ninguna cirugía hasta regresarla a servicio. Sus cirugías programadas se pasarán a otra unidad libre del mismo modelo.',
        }
      }
      default: {
        return { titulo: 'Registrar mantenimiento', boton: 'Guardar', aviso: '' }
      }
    }
  })

  const subtitulo = computed(() => {
    const base = `${props.equipo.clave} ${props.equipo.nombre} · unidad ${props.unidad.clave}`
    if (props.modo === 'registrar') {
      return `${base} · uso n.º ${entero(props.unidad.usos)}. Al guardar un preventivo o correctivo, el ciclo vuelve a 0.`
    }
    if (props.modo === 'purga') {
      return `${base} · uso n.º ${entero(props.unidad.usos)}. El contador de purga vuelve a 0.`
    }
    return base
  })

  const vacio = () => ({ tipo: 'PREVENTIVO', fecha: hoy, responsable: '', costo: '', notas: '', regresoEstimado: '', motivo: '' })
  const datos = reactive(vacio())
  const errores = reactive<Record<string, string[]>>({})
  const error = ref('')
  const enviando = ref(false)

  function limpiar (campo: string) {
    delete errores[campo]
  }

  // Cada vez que se abre empieza limpio.
  watch(abierto, a => {
    if (!a) {
      return
    }
    Object.assign(datos, vacio(), props.modo === 'purga' ? { tipo: 'PURGA' } : {})
    for (const k of Object.keys(errores)) {
      delete errores[k]
    }
    error.value = ''
    form.value?.resetValidation()
  })

  const opcional = (s: string) => (s.trim() === '' ? undefined : s.trim())

  async function enviar () {
    const { valid } = await form.value!.validate()
    if (!valid) {
      return
    }
    error.value = ''
    enviando.value = true
    const id = props.unidad.id
    try {
      let reasignadas: string[] = []
      let mensaje = ''
      switch (props.modo) {
        case 'envio': {
          reasignadas = (await mantenimiento.enviar(id, { regresoEstimado: datos.regresoEstimado, motivo: opcional(datos.motivo) })).reasignadas
          mensaje = `${props.unidad.clave} enviada a mantenimiento`
          break
        }
        case 'fuera': {
          reasignadas = (await mantenimiento.fuera(id, { motivo: datos.motivo.trim() })).reasignadas
          mensaje = `${props.unidad.clave} fuera de servicio`
          break
        }
        default: {
          await mantenimiento.registrar(id, {
            tipo: datos.tipo,
            fecha: datos.fecha,
            responsable: datos.responsable.trim(),
            costo: datos.costo.trim() === '' ? undefined : Number(datos.costo),
            notas: opcional(datos.notas),
          })
          mensaje = datos.tipo === 'PURGA' ? 'Purga registrada' : 'Mantenimiento registrado'
        }
      }
      avisos.exito(reasignadas.length > 0 ? `${mensaje}. Se pasaron a otra unidad: ${reasignadas.join(', ')}` : mensaje)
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
      error.value = 'Algo salió mal. Intenta de nuevo.'
      return
    }
    // Reservas que no tienen otra unidad libre: se dice qué folios.
    if (e.code === 'CHOQUE') {
      // Cada detalle es un folio (en `field`, o en el mensaje si el campo no lo es).
      const folios = [...new Set(e.detalles.map(d => (/^CIR-/i.test(d.field) ? d.field : d.message)).filter(Boolean))]
      error.value = folios.length > 0
        ? `No hay otra unidad libre para pasar estas cirugías: ${folios.join(', ')}. No se hizo ningún cambio.`
        : 'Algunas cirugías programadas no tienen otra unidad libre. No se hizo ningún cambio.'
      return
    }
    if (e.status === 422 && e.detalles.length > 0) {
      for (const d of e.detalles) {
        errores[d.field] = [d.message]
      }
      error.value = 'Revisa los campos marcados.'
      return
    }
    error.value = e.mensaje
  }
</script>
