<!--
  Entregas y devoluciones del día (mock: Entrega, vista de lista). Selector de
  día (anterior / hoy / siguiente y fecha, en la URL), filas por hora con su
  tipo y situación, y el botón según el momento. Si se ve hoy, las atrasadas
  van arriba en su propia sección. Web: lista; móvil: tarjetas.
-->
<template>
  <page-header subtitulo="Movimientos del día" titulo="Entregas y devoluciones" />

  <v-row>
    <v-col cols="12">
      <v-card>
        <v-card-text>
          <div class="d-flex flex-wrap align-center ga-2">
            <div class="d-flex align-center ga-2">
              <btn-icono aria-label="Día anterior" icon="$diaAnterior" @click="irA(sumarDias(fecha, -1))" />
              <btn-secundario :disabled="esHoy" @click="irA(hoyISO())">Hoy</btn-secundario>
              <btn-icono aria-label="Día siguiente" icon="$diaSiguiente" @click="irA(sumarDias(fecha, 1))" />
            </div>

            <campo-fecha
              :counter="false"
              label="Día"
              :model-value="fecha"
              :rules="[requerido]"
              @update:model-value="elegirFecha"
            />
          </div>
        </v-card-text>

        <!-- Carga inicial y al cambiar de día: un solo skeleton -->
        <v-skeleton-loader v-if="cargando" :type="mobile ? 'list-item-three-line@4' : 'list-item-two-line@5'" />

        <v-fade-transition v-else mode="out-in">
          <estado-vacio
            v-if="error"
            key="error"
            icon="$sinConexion"
            :text="error"
            title="No se pudieron cargar las entregas y devoluciones"
          >
            <template #actions>
              <btn-secundario prepend-icon="$reintentar" @click="cargar">Reintentar</btn-secundario>
            </template>
          </estado-vacio>

          <estado-vacio
            v-else-if="grupos.length === 0"
            key="vacio"
            icon="$entregas"
            :text="`No hay entregas ni devoluciones para el ${fechaLarga(fecha)}.`"
            title="Sin movimientos este día"
          />

          <div v-else :key="fecha">
            <template v-for="g in grupos" :key="g.titulo">
              <v-list-subheader>{{ g.titulo }}</v-list-subheader>

              <!-- Móvil: tarjetas -->
              <v-card-text v-if="mobile" class="d-flex flex-column ga-2">
                <v-card v-for="m in g.items" :key="clave(m)">
                  <v-card-item>
                    <div class="d-flex flex-wrap align-center ga-2">
                      <span class="text-title-medium">{{ hora(m.hora) }}</span>
                      <v-chip :color="TIPOS[m.tipo].color" :text="TIPOS[m.tipo].title" />
                      <v-chip v-if="m.atrasada" color="error" prepend-icon="$atrasada" text="Atrasada" />
                    </div>

                    <v-card-title class="text-wrap text-title-small">{{ m.folio }} · {{ m.procedimiento }}</v-card-title>
                    <v-card-subtitle class="text-wrap">{{ subtitulo(m) }}</v-card-subtitle>
                  </v-card-item>

                  <v-card-actions>
                    <btn-primario
                      v-if="accion(m).primario"
                      block
                      :disabled="accion(m).deshabilitado || iniciando !== ''"
                      :loading="iniciando === clave(m)"
                      @click="abrir(m)"
                    >
                      {{ iniciando === clave(m) ? 'Cargando' : accion(m).texto }}
                    </btn-primario>

                    <btn-secundario v-else block @click="abrir(m)">{{ accion(m).texto }}</btn-secundario>
                  </v-card-actions>
                </v-card>
              </v-card-text>

              <!-- Web: filas por hora -->
              <v-list v-else lines="two">
                <v-list-item v-for="m in g.items" :key="clave(m)">
                  <template #prepend>
                    <div class="d-flex align-center ga-4">
                      <span class="text-title-medium">{{ hora(m.hora) }}</span>
                      <v-chip :color="TIPOS[m.tipo].color" :text="TIPOS[m.tipo].title" />
                    </div>
                  </template>

                  <v-list-item-title class="text-wrap text-title-small">{{ m.folio }} · {{ m.procedimiento }}</v-list-item-title>

                  <v-list-item-subtitle class="text-wrap">
                    <v-chip v-if="m.atrasada" color="error" prepend-icon="$atrasada" text="Atrasada" />
                    {{ subtitulo(m) }}
                  </v-list-item-subtitle>

                  <template #append>
                    <btn-primario
                      v-if="accion(m).primario"
                      :disabled="accion(m).deshabilitado || iniciando !== ''"
                      :loading="iniciando === clave(m)"
                      @click="abrir(m)"
                    >
                      {{ iniciando === clave(m) ? 'Cargando' : accion(m).texto }}
                    </btn-primario>

                    <btn-secundario v-else @click="abrir(m)">{{ accion(m).texto }}</btn-secundario>
                  </template>
                </v-list-item>
              </v-list>
            </template>
          </div>
        </v-fade-transition>
      </v-card>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import { computed, ref, shallowRef, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoFecha from '@/components/CampoFecha.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { ApiError } from '@/services/api'
  import { entregas, etapaDe, type MovimientoDia, SITUACIONES, TIPOS } from '@/services/entregas'
  import { useAvisosStore } from '@/stores/avisos'
  import { fecha as fechaCorta, fechaLarga, hora, hoyISO, sumarDias } from '@/utils/formato'
  import { requerido } from '@/utils/rules'

  const route = useRoute()
  const router = useRouter()
  const avisos = useAvisosStore()
  const { mobile } = useDisplay()

  // Día en la URL (?fecha=AAAA-MM-DD) para volver al mismo día desde la revisión.
  const ISO = /^\d{4}-\d{2}-\d{2}$/
  const fecha = computed(() => {
    const q = route.query.fecha
    return typeof q === 'string' && ISO.test(q) ? q : hoyISO()
  })
  const esHoy = computed(() => fecha.value === hoyISO())

  function irA (f: string) {
    router.replace({ query: { ...route.query, fecha: f } })
  }

  function elegirFecha (v: string) {
    if (ISO.test(v)) {
      irA(v)
    }
  }

  const items = shallowRef<MovimientoDia[]>([])
  const cargando = ref(true)
  const error = ref('')
  let turno = 0 // descarta respuestas de un día que ya no se ve

  async function cargar () {
    const mio = ++turno
    cargando.value = true
    error.value = ''
    try {
      const x = await entregas.delDia(fecha.value)
      if (mio === turno) {
        items.value = x
      }
    } catch (error_) {
      if (mio === turno) {
        items.value = []
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      if (mio === turno) {
        cargando.value = false
      }
    }
  }

  watch(fecha, cargar, { immediate: true })

  // Hoy: las atrasadas arriba en su propia sección; luego las del día (el back
  // ya las manda por fecha y hora).
  const grupos = computed(() => {
    const atrasadas = items.value.filter(m => m.atrasada)
    const delDia = items.value.filter(m => !m.atrasada)
    return [
      { titulo: 'Atrasadas', items: atrasadas },
      { titulo: fechaLarga(fecha.value), items: delDia },
    ].filter(g => g.items.length > 0)
  })

  const clave = (m: MovimientoDia) => `${m.tipo}-${m.cirugiaId}`

  // "Hospital Angeles · En curso · 3 de 9"; las atrasadas dicen de qué día son.
  function subtitulo (m: MovimientoDia) {
    const partes = [m.hospital]
    if (m.atrasada && m.fecha !== fecha.value) {
      partes.push(fechaCorta(m.fecha))
    }
    if (esperaEntrega(m)) {
      partes.push('Se habilita al confirmar la entrega')
    } else {
      partes.push(SITUACIONES[m.situacion] ?? m.situacion)
    }
    if (m.situacion === 'EN_CURSO') {
      partes.push(`${m.revisados} de ${m.total}`)
    }
    return partes.join(' · ')
  }

  // La devolución solo se inicia con la entrega confirmada (En hospital).
  function esperaEntrega (m: MovimientoDia) {
    return m.tipo === 'DEVOLUCION' && m.situacion === 'PENDIENTE' && m.estado !== 'EN_HOSPITAL'
  }

  function accion (m: MovimientoDia) {
    switch (m.situacion) {
      case 'PENDIENTE': {
        return { texto: m.tipo === 'ENTREGA' ? 'Iniciar entrega' : 'Iniciar devolución', primario: true, deshabilitado: esperaEntrega(m) }
      }
      case 'EN_CURSO': {
        return { texto: 'Continuar', primario: true, deshabilitado: false }
      }
      default: {
        return { texto: 'Ver revisión', primario: false, deshabilitado: false }
      }
    }
  }

  // Pendiente: se inicia (sale del almacén / se abre la devolución) y se abre.
  const iniciando = ref('')

  async function abrir (m: MovimientoDia) {
    const etapa = etapaDe(m.tipo)
    const destino = `/entregas/${m.cirugiaId}/${etapa}`
    if (m.situacion !== 'PENDIENTE') {
      router.push(destino)
      return
    }
    iniciando.value = clave(m)
    try {
      await entregas.iniciar(m.cirugiaId, etapa)
      router.push(destino)
    } catch (error_) {
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.')
      cargar() // pudo cambiar en otro dispositivo
    } finally {
      iniciando.value = ''
    }
  }
</script>
