<!--
  Revisión de una entrega o devolución a pantalla completa (mock: Entrega /
  EntregaMovil, vista de revisión). Check manual por elemento o por escaneo
  (web: campo para el lector USB; móvil: la cámara con LectorCodigos); el
  personal solo con check. Cada cambio se guarda al momento, así se retoma en
  otro dispositivo. Devolución: piezas que retornan por insumo (0…llevadas).
  Confirma con todo revisado y quién recibe / entrega en el hospital.
  Ya confirmada: solo lectura. Móvil: acción fija abajo.
-->
<template>
  <v-skeleton-loader v-if="cargando" type="heading, text, list-item-two-line@5, actions" />

  <estado-vacio
    v-else-if="noIniciada"
    icon="$revision"
    pagina
    :text="`Esta ${nombreEtapa.toLowerCase()} todavía no se inicia. Iníciela desde la lista del día o desde la ficha de la cirugía.`"
    :title="`${nombreEtapa} sin iniciar`"
  >
    <template #actions>
      <btn-secundario to="/entregas">Ir a entregas y devoluciones</btn-secundario>
    </template>
  </estado-vacio>

  <estado-vacio
    v-else-if="error || !r"
    icon="$sinConexion"
    pagina
    :text="error"
    title="No se pudo cargar la revisión"
  >
    <template #actions>
      <btn-secundario prepend-icon="$reintentar" @click="cargar">Reintentar</btn-secundario>
    </template>
  </estado-vacio>

  <template v-else>
    <!-- Encabezado: volver + tipo y folio -->
    <v-row>
      <v-col class="d-flex align-center ga-2" cols="12">
        <btn-icono aria-label="Volver a entregas y devoluciones" icon="$volver" @click="volver" />

        <div>
          <p class="text-body-small text-text-muted">Entregas y devoluciones</p>
          <h1 :class="mobile ? 'text-title-large' : 'text-headline-small'">{{ nombreEtapa }} · {{ r.folio }}</h1>
        </div>
      </v-col>

      <v-col cols="12">
        <v-card>
          <v-card-item>
            <v-row align="center">
              <v-col cols="12" sm>
                <h2 class="text-title-large">{{ r.procedimiento }} · {{ r.hospital.nombre }}</h2>

                <p class="text-body-medium text-text-muted">
                  {{ fechaLarga(r.fecha) }}, {{ hora(r.hora) }} ·
                  <router-link class="text-primary" :to="`/cirugias/${r.cirugiaId}`">ver ficha</router-link>
                </p>
              </v-col>

              <v-col cols="12" sm="4">
                <div class="d-flex justify-space-between text-body-medium">
                  <span class="text-text-muted">Revisado</span>
                  <strong class="text-primary">{{ revisados }} de {{ total }}</strong>
                </div>

                <v-progress-linear :aria-label="`Revisado ${revisados} de ${total}`" :model-value="total ? (revisados / total) * 100 : 0" />
              </v-col>
            </v-row>
          </v-card-item>

          <v-expand-transition>
            <v-card-text v-if="confirmada">
              <v-alert
                color="success"
                icon="$success"
                :text="r.persona ? `${esDevolucion ? 'Entregó' : 'Recibió'} ${r.persona} en el hospital.` : undefined"
                :title="`${nombreEtapa} confirmada · ${r.confirmadaEn ? horaDe(r.confirmadaEn) : ''}`"
              />
            </v-card-text>
          </v-expand-transition>

          <!-- Escaneo: lector USB o teclado (web) o cámara (móvil); no si ya se confirmó -->
          <v-expand-transition>
            <v-card-text v-if="abierta && hayCodigos">
              <v-row>
                <v-col v-if="mobile" cols="12">
                  <btn-escanear @click="lectorAbierto = true">Escanear códigos</btn-escanear>
                </v-col>

                <v-col v-else cols="12">
                  <v-form ref="formCodigo" class="d-flex align-start ga-2" @submit.prevent="registrarCodigo">
                    <campo-escaneo
                      ref="campoCodigo"
                      v-model="codigo"
                      label="Código"
                      maxlength="64"
                      placeholder="Escanee con el lector USB o escriba el código"
                      :rules="[maximo(64), serie]"
                      @keydown.enter.prevent="registrarCodigo"
                    />

                    <btn-primario type="submit">Registrar</btn-primario>
                  </v-form>
                </v-col>

                <v-expand-transition>
                  <v-col v-if="aviso && !mobile" cols="12">
                    <v-alert
                      :key="aviso.n"
                      closable
                      :color="colorAviso(aviso.r.tipo)"
                      :icon="`$${colorAviso(aviso.r.tipo)}`"
                      role="status"
                      :text="aviso.texto"
                      @click:close="aviso = null"
                    />
                  </v-col>
                </v-expand-transition>
              </v-row>
            </v-card-text>
          </v-expand-transition>

          <v-divider />

          <v-form ref="form" @submit.prevent="confirmar">
            <v-list lines="two">
              <template v-for="g in grupos" :key="g.titulo">
                <v-list-subheader>{{ g.titulo }}</v-list-subheader>

                <v-list-item v-for="i in g.items" :key="i.id">
                  <v-list-item-title class="text-wrap text-title-small">{{ i.nombre }}</v-list-item-title>
                  <v-list-item-subtitle class="text-wrap">{{ subtitulo(i) }}</v-list-item-subtitle>

                  <!-- Devolución: piezas que retornan (tope en las llevadas) -->
                  <div v-if="esDevolucion && i.tipo === 'INSUMO'" class="d-flex flex-wrap align-center ga-2 text-body-medium text-text-secondary">
                    <span>Retornó</span>

                    <btn-icono
                      :aria-label="`Uno menos de ${i.nombre}`"
                      :disabled="!abierta || retornados(i) <= 0"
                      icon="$minus"
                      @click="cambiarRetornados(i, -1)"
                    />

                    <strong class="text-high-emphasis">{{ retornados(i) }}</strong>

                    <btn-icono
                      :aria-label="`Uno más de ${i.nombre}`"
                      :disabled="!abierta || retornados(i) >= i.llevados"
                      icon="$plus"
                      @click="cambiarRetornados(i, 1)"
                    />

                    <span>de {{ i.llevados }} · se cobran <strong class="text-success">{{ i.llevados - retornados(i) }}</strong></span>
                  </div>

                  <template #append>
                    <div class="d-flex align-center ga-4">
                      <span v-if="!esDevolucion && i.tipo === 'INSUMO'" class="text-body-medium text-text-secondary">
                        Llevar <strong class="text-high-emphasis">{{ i.llevados }}</strong>
                      </span>

                      <btn-check
                        :aria-label="`${i.revisado ? 'Revisado' : 'Marcar'}: ${i.nombre}`"
                        :aria-pressed="i.revisado"
                        :disabled="!abierta"
                        :variant="i.revisado ? 'flat' : 'outlined'"
                        @click="alternar(i)"
                      />
                    </div>
                  </template>
                </v-list-item>
              </template>
            </v-list>

            <v-card-text>
              <v-row>
                <v-col v-if="esDevolucion" cols="12">
                  <v-alert color="success" icon="$insumos">
                    Regresan al stock <strong>{{ totales.retornan }}</strong> · Se cobran (consumidas) <strong>{{ totales.consumidas }}</strong>
                  </v-alert>
                </v-col>

                <v-col cols="12" md="6">
                  <v-combobox
                    v-model="persona"
                    :error-messages="errorPersona"
                    :items="r.hospital.contactos"
                    :label="`${esDevolucion ? 'Entrega' : 'Recibe'} en el hospital *`"
                    maxlength="120"
                    :readonly="!abierta"
                    :rules="[requerido, nombrePersona, maximo(120)]"
                    @update:model-value="errorPersona = ''"
                  />
                </v-col>
              </v-row>
            </v-card-text>
          </v-form>

          <!-- Web: pie con el avance y las acciones -->
          <template v-if="!mobile">
            <v-divider />

            <v-card-actions>
              <span class="text-body-small text-text-muted">{{ nota }}</span>
              <v-spacer />
              <btn-secundario :disabled="enviando" @click="volver">Volver</btn-secundario>

              <btn-primario
                v-if="abierta"
                :disabled="faltan > 0 || enviando"
                :loading="enviando"
                @click="confirmar"
              >
                {{ enviando ? 'Cargando' : `Confirmar ${nombreEtapa.toLowerCase()}` }}
              </btn-primario>
            </v-card-actions>
          </template>
        </v-card>
      </v-col>
    </v-row>

    <!-- Móvil: acción fija abajo -->
    <v-footer v-if="mobile" app border="t">
      <div class="d-flex flex-column align-center ga-2 w-100">
        <span class="text-body-small text-text-muted">{{ nota }}</span>

        <btn-primario
          v-if="abierta"
          block
          :disabled="faltan > 0 || enviando"
          :loading="enviando"
          @click="confirmar"
        >
          {{ enviando ? 'Cargando' : `Confirmar ${nombreEtapa.toLowerCase()}` }}
        </btn-primario>

        <btn-secundario v-else block @click="volver">Volver</btn-secundario>
      </div>
    </v-footer>

    <lector-codigos
      v-if="mobile && abierta && hayCodigos"
      v-model="lectorAbierto"
      v-model:resultado="resultadoLector"
      :indicacion="`Apunte al código de la unidad o del insumo para marcarlo en la ${nombreEtapa.toLowerCase()} de ${r.folio}.`"
      :procesando="leyendo"
      @leido="leerConCamara"
    />
  </template>
</template>

<script lang="ts" setup>
  import type { ResultadoLector } from '@/components/LectorCodigos.vue'
  import type { VForm, VTextField } from 'vuetify/components'
  import { computed, defineAsyncComponent, nextTick, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import { ApiError } from '@/services/api'
  import { entregas, type Etapa, type ItemRevision, type Revision } from '@/services/entregas'
  import { nombrePuesto } from '@/services/tecnicos'
  import { useAvisosStore } from '@/stores/avisos'
  import { fechaLarga, hora, horaDe } from '@/utils/formato'
  import { maximo, nombrePersona, requerido, serie } from '@/utils/rules'

  // El lector de la cámara solo se carga en móvil.
  const LectorCodigos = defineAsyncComponent(() => import('@/components/LectorCodigos.vue'))

  const route = useRoute()
  const router = useRouter()
  const avisos = useAvisosStore()
  const { mobile } = useDisplay()

  const cirugiaId = computed(() => route.params.cirugiaId as string)
  const etapa = computed(() => route.params.etapa as Etapa)
  const esDevolucion = computed(() => etapa.value === 'devolucion')
  const nombreEtapa = computed(() => (esDevolucion.value ? 'Devolución' : 'Entrega'))

  const r = ref<Revision | null>(null)
  const cargando = ref(true)
  const error = ref('')
  const noIniciada = ref(false)
  const persona = ref<string | null>('')
  const errorPersona = ref('')

  // Lo último que confirmó el servidor de cada elemento: si un guardado
  // falla, el elemento vuelve a este valor.
  const confirmado = new Map<string, { revisado: boolean, retornados: number | null }>()
  const pendientes = new Map<string, number>() // guardados en curso por elemento

  async function cargar () {
    cargando.value = true
    error.value = ''
    noIniciada.value = false
    try {
      const x = await entregas.revision(cirugiaId.value, etapa.value)
      r.value = x
      persona.value = x.persona ?? ''
      confirmado.clear()
      for (const i of x.items) {
        confirmado.set(i.id, { revisado: i.revisado, retornados: i.retornados })
      }
    } catch (error_) {
      r.value = null
      if (error_ instanceof ApiError && error_.status === 404) {
        noIniciada.value = true
      } else {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      cargando.value = false
    }
  }

  watch(() => [route.params.cirugiaId, route.params.etapa], cargar, { immediate: true })

  const confirmada = computed(() => !!r.value?.confirmadaEn)
  const abierta = computed(() => !!r.value && !r.value.confirmadaEn)
  const items = computed(() => r.value?.items ?? [])
  const total = computed(() => items.value.length)
  const revisados = computed(() => items.value.filter(i => i.revisado).length)
  const faltan = computed(() => total.value - revisados.value)

  const nota = computed(() => {
    if (confirmada.value) {
      return `${nombreEtapa.value} confirmada. Ya aparece en la ficha de la cirugía.`
    }
    if (faltan.value === 0) {
      return 'Todo revisado'
    }
    return faltan.value === 1 ? 'Falta 1 elemento por revisar' : `Faltan ${faltan.value} elementos por revisar`
  })

  // Equipo por unidad, insumos y personal (este solo en la entrega).
  const grupos = computed(() => [
    { titulo: 'Equipo · por unidad', items: items.value.filter(i => i.tipo === 'EQUIPO') },
    { titulo: 'Insumos', items: items.value.filter(i => i.tipo === 'INSUMO') },
    { titulo: 'Personal', items: esDevolucion.value ? [] : items.value.filter(i => i.tipo === 'PERSONAL') },
  ].filter(g => g.items.length > 0))

  const retornados = (i: ItemRevision) => i.retornados ?? 0

  const totales = computed(() => {
    const insumos = items.value.filter(i => i.tipo === 'INSUMO')
    const retornan = insumos.reduce((s, i) => s + retornados(i), 0)
    return { retornan, consumidas: insumos.reduce((s, i) => s + i.llevados, 0) - retornan }
  })

  function subtitulo (i: ItemRevision) {
    if (i.tipo === 'PERSONAL') {
      return i.detalle ? nombrePuesto(i.detalle) : (i.revisado ? 'Revisado' : 'Pendiente')
    }
    const partes = [i.clave, i.detalle].filter(Boolean) as string[]
    if (i.tipo === 'INSUMO' && esDevolucion.value) {
      partes.push(`llevadas ${i.llevados}`)
    }
    // Revisado: "escaneado h:mm" o "revisado h:mm" (unidad que regresó: "regresó h:mm").
    if (i.revisado) {
      const hecho = i.metodo === 'ESCANEO' ? 'escaneado' : (esDevolucion.value && i.tipo === 'EQUIPO' ? 'regresó' : 'revisado')
      partes.push([hecho, i.revisadoEn ? horaDe(i.revisadoEn) : ''].filter(Boolean).join(' '))
    } else if (i.tipo === 'EQUIPO') {
      partes.push('pendiente')
    }
    return partes.join(' · ')
  }

  // Escaneo (docs/09 › Lector de códigos): unidades e insumos; el personal no tiene código.
  const hayCodigos = computed(() => items.value.some(i => i.tipo !== 'PERSONAL'))

  // Marca el elemento del código leído y devuelve el resultado para el aviso.
  async function escanear (c: string): Promise<ResultadoLector> {
    const etapaTexto = nombreEtapa.value.toLowerCase()
    try {
      const { item, yaRevisado } = await entregas.escanear(cirugiaId.value, etapa.value, c)
      const i = items.value.find(x => x.id === item.id)
      if (i) {
        i.revisado = item.revisado
        i.revisadoEn = item.revisadoEn
        i.metodo = item.metodo
        confirmado.set(i.id, { revisado: item.revisado, retornados: i.retornados })
      }
      const titulo = item.nombre
      if (yaRevisado) {
        return { tipo: 'aviso', codigo: c, titulo, detalle: `${c} ya estaba revisado.` }
      }
      const cuando = item.revisadoEn ? ` a las ${horaDe(item.revisadoEn)}` : ''
      return { tipo: 'exito', codigo: c, titulo, detalle: `Pertenece a ${r.value?.folio ?? ''}. Revisado por escaneo${cuando}.` }
    } catch (error_) {
      if (error_ instanceof ApiError && error_.code === 'CODIGO_AJENO') {
        return {
          tipo: 'error',
          codigo: c,
          titulo: 'Código ajeno',
          detalle: `El código ${c} no pertenece a esta ${etapaTexto}. Revise la etiqueta o escríbalo de nuevo.`,
        }
      }
      if (error_ instanceof ApiError && error_.status === 409) {
        cargar() // se confirmó en otro dispositivo: se ve lo vigente (sin lector)
      }
      return { tipo: 'error', codigo: c, titulo: 'No se registró', detalle: error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.' }
    }
  }

  const colorAviso = (t: ResultadoLector['tipo']) => (t === 'exito' ? 'success' : (t === 'aviso' ? 'warning' : 'error'))

  // Web: lector USB o teclado. Enter registra; el campo se limpia y conserva el foco.
  const codigo = ref('')
  const formCodigo = ref<VForm>()
  const campoCodigo = ref<VTextField>()
  const aviso = ref<{ n: number, r: ResultadoLector, texto: string } | null>(null)
  let nAviso = 0

  async function registrarCodigo () {
    const c = codigo.value.trim()
    const { valid } = await formCodigo.value!.validate()
    if (!c || !valid) {
      return
    }
    codigo.value = ''
    formCodigo.value?.resetValidation()
    await nextTick()
    campoCodigo.value?.focus()
    const x = await escanear(c)
    const texto = x.tipo === 'exito' ? `${c} · ${x.titulo}: revisado por escaneo.` : (x.detalle ?? x.titulo)
    aviso.value = { n: ++nAviso, r: x, texto }
  }

  // Móvil: cámara a pantalla completa con el resultado en la hoja inferior.
  const lectorAbierto = ref(false)
  const resultadoLector = ref<ResultadoLector | null>(null)
  const leyendo = ref(false)

  async function leerConCamara (c: string) {
    leyendo.value = true
    try {
      resultadoLector.value = await escanear(c)
    } finally {
      leyendo.value = false
    }
  }

  // Guardado al momento, optimista: se pinta el cambio y, si el servidor lo
  // rechaza, se regresa al último valor confirmado (solo si no hay otro
  // guardado más nuevo del mismo elemento en curso).
  async function guardar (i: ItemRevision) {
    if (!r.value) {
      return
    }
    const n = (pendientes.get(i.id) ?? 0) + 1
    pendientes.set(i.id, n)
    const cambios = esDevolucion.value && i.tipo === 'INSUMO'
      ? { revisado: i.revisado, retornados: retornados(i) }
      : { revisado: i.revisado }
    try {
      const x = await entregas.marcar(cirugiaId.value, etapa.value, i.id, cambios)
      confirmado.set(i.id, { revisado: x?.revisado ?? cambios.revisado, retornados: x?.retornados ?? i.retornados })
      if (pendientes.get(i.id) === n && x) {
        i.revisado = x.revisado
        i.revisadoEn = x.revisadoEn
        i.metodo = x.metodo
        i.retornados = x.retornados
      }
    } catch (error_) {
      if (pendientes.get(i.id) === n) {
        const antes = confirmado.get(i.id)
        if (antes) {
          i.revisado = antes.revisado
          i.retornados = antes.retornados
        }
      }
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'No se pudo guardar el cambio. Reintente.')
      // La etapa ya no está abierta (se confirmó en otro dispositivo): se recarga.
      if (error_ instanceof ApiError && error_.status === 409) {
        cargar()
      }
    }
  }

  function alternar (i: ItemRevision) {
    if (!abierta.value) {
      return
    }
    i.revisado = !i.revisado
    guardar(i)
  }

  function cambiarRetornados (i: ItemRevision, delta: number) {
    const v = retornados(i) + delta
    if (!abierta.value || v < 0 || v > i.llevados) {
      return
    }
    i.retornados = v
    guardar(i)
  }

  // Confirmar: todo revisado y quién recibe / entrega en el hospital.
  const form = ref<VForm>()
  const enviando = ref(false)

  async function confirmar () {
    if (!r.value || !abierta.value || faltan.value > 0 || enviando.value) {
      return
    }
    const { valid } = await form.value!.validate()
    if (!valid) {
      return
    }
    enviando.value = true
    try {
      const c = await entregas.confirmar(cirugiaId.value, etapa.value, (persona.value ?? '').trim())
      avisos.exito(`${nombreEtapa.value} de ${c.folio || r.value.folio} confirmada`)
      aLaLista()
    } catch (error_) {
      if (error_ instanceof ApiError && error_.status === 422) {
        errorPersona.value = error_.detalles.find(d => d.field === 'recibe' || d.field === 'entrega')?.message ?? error_.mensaje
      } else {
        avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.')
        if (error_ instanceof ApiError && error_.status === 409) {
          cargar() // faltan elementos o cambió el estado: se ve lo vigente
        }
      }
    } finally {
      enviando.value = false
    }
  }

  // Lo marcado ya está guardado: volver no pierde nada.
  const atras = () => (window.history.state?.back ?? '') as string

  function volver () {
    if (atras()) {
      router.back()
    } else {
      router.push('/entregas')
    }
  }

  function aLaLista () {
    if (atras().startsWith('/entregas')) {
      router.back()
    } else {
      router.replace(r.value ? { path: '/entregas', query: { fecha: r.value.fecha } } : '/entregas')
    }
  }
</script>
