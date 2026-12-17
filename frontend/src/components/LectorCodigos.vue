<!--
  Lector de códigos con la cámara (mock: EscanerMovil). Diálogo a pantalla
  completa con la cámara trasera, marco de lectura, linterna si el
  dispositivo la soporta y "Escribir código". Lee QR y códigos de barras
  (EAN, UPC, Code 128 y Code 39). Emite `leido` con el código; quien lo usa
  decide qué hacer y, si quiere, pinta el resultado en la hoja inferior
  (v-model:resultado) con "Seguir escaneando". Sin cámara o sin permiso:
  aviso y el campo para escribir el código. Al cerrar libera la cámara.
  La librería se carga bajo demanda.
-->
<template>
  <v-dialog v-model="abierto" fullscreen transition="dialog-bottom-transition">
    <v-card :border="false" class="lector d-flex flex-column" rounded="0" theme="salusOscuro">
      <video
        v-show="estado === 'leyendo'"
        ref="video"
        class="lector__video"
        muted
        playsinline
      />

      <div class="lector__capa d-flex flex-column flex-1-1 ga-4 pa-4">
        <!-- Encabezado: cerrar, título y linterna -->
        <div class="d-flex align-center justify-space-between ga-2">
          <btn-icono aria-label="Cerrar lector" icon="$close" @click="abierto = false" />
          <h2 class="text-title-large text-center">{{ titulo }}</h2>

          <btn-icono
            v-if="linterna !== null"
            :aria-label="linterna ? 'Apagar linterna' : 'Encender linterna'"
            :aria-pressed="linterna"
            :icon="linterna ? '$linternaApagada' : '$linterna'"
            @click="alternarLinterna"
          />

          <span v-else class="lector__hueco" />
        </div>

        <!-- Marco de lectura o el aviso si no hay cámara -->
        <div class="d-flex flex-column align-center justify-center ga-4 flex-1-1">
          <v-fade-transition mode="out-in">
            <estado-vacio
              v-if="estado === 'sinCamara'"
              key="sin-camara"
              icon="$sinCamara"
              :text="avisoCamara"
              title="Cámara no disponible"
            />

            <div v-else key="marco" class="d-flex flex-column align-center ga-4">
              <div class="lector__marco d-flex align-center justify-center">
                <v-progress-circular v-if="estado === 'iniciando'" aria-label="Cargando" color="primary" indeterminate />
              </div>

              <p class="text-body-medium text-center">{{ indicacion }}</p>
            </div>
          </v-fade-transition>

          <btn-secundario v-if="!manual" prepend-icon="$escribirCodigo" @click="abrirManual">Escribir código</btn-secundario>

          <!-- Código escrito a mano -->
          <v-expand-transition>
            <v-form v-if="manual" ref="form" class="lector__manual" @submit.prevent="enviarManual">
              <div class="d-flex align-start ga-2">
                <v-text-field
                  ref="campo"
                  v-model="codigoManual"
                  autocomplete="off"
                  label="Código"
                  maxlength="64"
                  :rules="[requerido, maximo(64), serie]"
                  spellcheck="false"
                />

                <btn-primario type="submit">Listo</btn-primario>
              </div>
            </v-form>
          </v-expand-transition>
        </div>
      </div>

      <!-- Hoja inferior con el resultado (con el tema de la app) -->
      <v-slide-y-reverse-transition>
        <v-sheet
          v-if="resultado || procesando"
          aria-label="Código leído"
          class="lector__hoja pa-4"
          role="dialog"
          rounded="t-xl"
          :theme="temaApp"
        >
          <div v-if="procesando && !resultado" class="d-flex align-center justify-center ga-2 pa-4">
            <v-progress-circular aria-hidden="true" color="primary" indeterminate size="24" />
            <span class="text-body-medium">Cargando</span>
          </div>

          <div v-else-if="resultado" class="d-flex flex-column ga-4">
            <div class="d-flex align-center ga-4">
              <avatar-usuario :color="color(resultado.tipo)">
                <v-icon :icon="`$${icono(resultado.tipo)}`" />
              </avatar-usuario>

              <div>
                <p class="text-body-small text-text-muted">{{ resultado.codigo }}</p>
                <p class="text-title-medium">{{ resultado.titulo }}</p>
              </div>
            </div>

            <p v-if="resultado.detalle" class="text-body-medium text-text-secondary">{{ resultado.detalle }}</p>

            <slot name="resultado" :resultado="resultado" />

            <div class="d-flex ga-2">
              <btn-secundario class="flex-1-1" @click="seguir">Seguir escaneando</btn-secundario>

              <slot name="accion" :resultado="resultado">
                <btn-primario class="flex-1-1" @click="abierto = false">Listo</btn-primario>
              </slot>
            </div>
          </div>
        </v-sheet>
      </v-slide-y-reverse-transition>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import type { IScannerControls } from '@zxing/browser'
  import type { DecodeHintType as TipoPista } from '@zxing/library'
  import type { VForm, VTextField } from 'vuetify/components'
  import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
  import { useTheme } from 'vuetify'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import { maximo, requerido, serie } from '@/utils/rules'

  export interface ResultadoLector {
    tipo: 'exito' | 'aviso' | 'error'
    codigo: string // lo que se leyó, con su tipo si se sabe ("QR · EQ-001-01")
    titulo: string
    detalle?: string
  }

  const props = withDefaults(defineProps<{
    titulo?: string
    indicacion: string
    procesando?: boolean // el que lo usa está resolviendo el código
  }>(), { titulo: 'Escanear código', procesando: false })

  const emit = defineEmits<{ leido: [codigo: string] }>()
  const abierto = defineModel<boolean>({ required: true })
  const resultado = defineModel<ResultadoLector | null>('resultado', { default: null })

  const theme = useTheme()
  const temaApp = computed(() => theme.global.name.value)

  const video = ref<HTMLVideoElement>()
  const estado = ref<'iniciando' | 'leyendo' | 'sinCamara'>('iniciando')
  const avisoCamara = ref('')
  const linterna = ref<boolean | null>(null) // null: el dispositivo no la soporta
  let controles: IScannerControls | null = null
  let turno = 0 // evita que una cámara que tardó en abrir quede encendida tras cerrar

  // Antirrebote: el mismo código seguido no se lee dos veces en 1.5 s.
  const ANTIRREBOTE = 1500
  let ultimo = { codigo: '', en: 0 }

  const ocupado = () => !!resultado.value || props.procesando

  function recibir (codigo: string, desdeCamara: boolean) {
    const c = codigo.trim()
    if (!c) {
      return
    }
    const ahora = Date.now()
    if (desdeCamara && (ocupado() || (c === ultimo.codigo && ahora - ultimo.en < ANTIRREBOTE))) {
      return
    }
    ultimo = { codigo: c, en: ahora }
    navigator.vibrate?.(60)
    emit('leido', c)
  }

  async function iniciar () {
    const mio = ++turno
    estado.value = 'iniciando'
    linterna.value = null
    // La cámara solo existe con HTTPS o localhost.
    if (!navigator.mediaDevices?.getUserMedia) {
      sinCamara('La cámara requiere una conexión segura. Escriba el código.')
      return
    }
    try {
      const [{ BrowserMultiFormatReader }, { BarcodeFormat, DecodeHintType }] = await Promise.all([
        import('@zxing/browser'),
        import('@zxing/library'),
      ])
      // El contenido del diálogo se monta al abrirse: se espera al <video>.
      for (let n = 0; !video.value && n < 30 && mio === turno; n++) {
        await new Promise(r => requestAnimationFrame(r))
      }
      if (mio !== turno || !video.value) {
        return
      }
      const hints = new Map<TipoPista, unknown>([[DecodeHintType.POSSIBLE_FORMATS, [
        BarcodeFormat.QR_CODE, BarcodeFormat.EAN_13, BarcodeFormat.EAN_8, BarcodeFormat.UPC_A,
        BarcodeFormat.UPC_E, BarcodeFormat.CODE_128, BarcodeFormat.CODE_39,
      ]]])
      const lector = new BrowserMultiFormatReader(hints, { delayBetweenScanAttempts: 150, delayBetweenScanSuccess: 300 })
      const c = await lector.decodeFromConstraints(
        { audio: false, video: { facingMode: { ideal: 'environment' } } },
        video.value,
        r => r && recibir(r.getText(), true),
      )
      if (mio !== turno) {
        c.stop() // se cerró mientras abría la cámara
        return
      }
      controles = c
      linterna.value = c.switchTorch ? false : null
      estado.value = 'leyendo'
    } catch (error_) {
      if (mio !== turno) {
        return
      }
      const nombre = error_ instanceof DOMException ? error_.name : ''
      sinCamara(nombre === 'NotAllowedError' || nombre === 'SecurityError'
        ? 'Sin permiso para usar la cámara. Permítalo en el navegador o escriba el código.'
        : (nombre === 'NotReadableError'
          ? 'La cámara está en uso por otra aplicación. Ciérrela o escriba el código.'
          : 'No se encontró una cámara en este dispositivo. Escriba el código.'))
    }
  }

  function sinCamara (texto: string) {
    estado.value = 'sinCamara'
    avisoCamara.value = texto
    abrirManual()
  }

  // Detiene la lectura y los tracks de la cámara.
  function detener () {
    turno++
    controles?.stop()
    controles = null
    const s = video.value?.srcObject
    if (s instanceof MediaStream) {
      for (const t of s.getTracks()) {
        t.stop()
      }
    }
    if (video.value) {
      video.value.srcObject = null
    }
    linterna.value = null
  }

  async function alternarLinterna () {
    if (!controles?.switchTorch || linterna.value === null) {
      return
    }
    const nuevo = !linterna.value
    try {
      await controles.switchTorch(nuevo)
      linterna.value = nuevo
    } catch {
      linterna.value = null // el dispositivo no la dejó encender
    }
  }

  // Código a mano
  const manual = ref(false)
  const codigoManual = ref('')
  const form = ref<VForm>()
  const campo = ref<VTextField>()

  async function abrirManual () {
    manual.value = true
    await nextTick()
    campo.value?.focus()
  }

  async function enviarManual () {
    const { valid } = await form.value!.validate()
    if (!valid) {
      return
    }
    const c = codigoManual.value
    codigoManual.value = ''
    form.value?.resetValidation()
    if (estado.value !== 'sinCamara') {
      manual.value = false // vuelve a leer con la cámara
    }
    recibir(c, false)
  }

  // Seguir escaneando: se quita el resultado y el mismo código espera otro 1.5 s.
  function seguir () {
    resultado.value = null
    ultimo = { codigo: ultimo.codigo, en: Date.now() }
    if (estado.value === 'sinCamara') {
      abrirManual()
    }
  }

  function color (t: ResultadoLector['tipo']) {
    return t === 'exito' ? 'success' : (t === 'aviso' ? 'warning' : 'error')
  }
  const icono = (t: ResultadoLector['tipo']) => (t === 'exito' ? 'success' : (t === 'aviso' ? 'warning' : 'error'))

  watch(abierto, a => {
    if (a) {
      resultado.value = null
      manual.value = false
      codigoManual.value = ''
      ultimo = { codigo: '', en: 0 }
      iniciar()
    } else {
      detener()
    }
  }, { immediate: true })

  onBeforeUnmount(detener)
</script>
