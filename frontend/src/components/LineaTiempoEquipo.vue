<!--
  Línea de tiempo del equipo (RF-21; docs/09 › Línea de tiempo y reportes).
  Una fila por unidad y una columna por día del periodo (semana o mes, con
  anterior / hoy / siguiente en la query de la URL, usePeriodo). Cada cirugía
  no cancelada es una barra de su ventana entrega → devolución con su folio y
  el color de su estado; clic abre su ficha. Mantenimiento y fuera de servicio
  son una franja detrás de las barras; los mantenimientos registrados, una
  marca en su día. En móvil la cuadrícula se desplaza a lo ancho.
-->
<template>
  <v-card>
    <v-card-item title="Línea de tiempo" />

    <v-card-text class="d-flex flex-wrap align-center ga-2">
      <btn-icono :aria-label="`${NOMBRE_VISTA[vista]} anterior`" icon="$diaAnterior" @click="mover(-1)" />
      <btn-secundario :disabled="esHoy" @click="irA({ fecha: undefined })">Hoy</btn-secundario>
      <btn-icono :aria-label="`${NOMBRE_VISTA[vista]} siguiente`" icon="$diaSiguiente" @click="mover(1)" />
      <span class="text-title-small">{{ textoPeriodo }}</span>
      <v-spacer />

      <v-btn-toggle v-model="vistaElegida" aria-label="Periodo de la línea de tiempo">
        <v-btn v-for="v in VISTAS" :key="v" :text="NOMBRE_VISTA[v]" :value="v" />
      </v-btn-toggle>
    </v-card-text>

    <v-skeleton-loader v-if="cargando" type="table-tbody" />

    <v-fade-transition v-else mode="out-in">
      <estado-vacio
        v-if="error"
        key="error"
        icon="$sinConexion"
        sin-padding
        :text="error"
        title="No se pudo cargar la línea de tiempo"
      >
        <template #actions>
          <btn-secundario prepend-icon="$reintentar" @click="cargar">Reintentar</btn-secundario>
        </template>
      </estado-vacio>

      <estado-vacio
        v-else-if="!linea || linea.unidades.length === 0"
        key="vacio"
        icon="$vacio"
        sin-padding
        title="Sin unidades"
      />

      <div v-else key="linea">
        <v-card-text class="overflow-x-auto">
          <v-sheet :min-width="ANCHO_CLAVE + dias.length * (vista === 'mes' ? 36 : (mobile ? 52 : 96))">
            <!-- Días -->
            <div class="d-flex border-b">
              <v-sheet class="flex-0-0" :width="ANCHO_CLAVE" />

              <v-sheet
                v-for="d in dias"
                :key="d"
                class="flex-1-1-0 d-flex align-center justify-center text-label-medium border-s"
                :class="{ 'text-primary text-title-small': d === hoy }"
                height="40"
              >
                {{ vista === 'mes' ? Number(d.slice(8)) : diaNumero(d) }}
              </v-sheet>
            </div>

            <!-- Unidades -->
            <div v-for="u in filas" :key="u.id" class="d-flex border-b">
              <v-sheet class="flex-0-0 d-flex align-center text-title-small" :height="ALTO_FILA" :width="ANCHO_CLAVE">
                {{ u.clave }}
              </v-sheet>

              <div class="flex-1-1-0 position-relative">
                <!-- Rejilla de días -->
                <div class="d-flex h-100">
                  <v-sheet v-for="d in dias" :key="d" class="flex-1-1-0 border-s" :height="ALTO_FILA" />
                </div>

                <!-- Mantenimiento o fuera de servicio -->
                <franja-servicio
                  v-if="u.franja"
                  :aria-label="u.franja.texto"
                  class="position-absolute"
                  :color="u.franja.color"
                  :style="u.franja.posicion"
                  :title="u.franja.texto"
                >
                  <v-card-text>{{ u.franja.etiqueta }}</v-card-text>
                </franja-servicio>

                <!-- Mantenimientos registrados -->
                <v-icon
                  v-for="m in u.marcas"
                  :key="m.id"
                  :aria-label="m.texto"
                  class="position-absolute"
                  color="warning"
                  icon="$enviarMantenimiento"
                  size="small"
                  :style="m.posicion"
                  :title="m.texto"
                />

                <!-- Rentas -->
                <barra-renta
                  v-for="b in u.barras"
                  :key="b.r.cirugiaId"
                  :aria-label="b.texto"
                  class="position-absolute"
                  :color="estado(b.r.estado).color"
                  :style="b.posicion"
                  :title="b.texto"
                  :to="`/cirugias/${b.r.cirugiaId}`"
                >
                  <v-card-text>{{ b.r.folio }}</v-card-text>
                </barra-renta>
              </div>
            </div>
          </v-sheet>
        </v-card-text>

        <!-- Leyenda -->
        <v-card-text class="d-flex flex-wrap ga-2">
          <v-chip v-for="e in LEYENDA" :key="e.value" :color="e.color" :text="e.title" />
          <v-chip color="warning" prepend-icon="$enviarMantenimiento" text="Mantenimiento" />
          <v-chip color="error" prepend-icon="$fueraServicio" text="Fuera de servicio" />
        </v-card-text>
      </div>
    </v-fade-transition>
  </v-card>
</template>

<script lang="ts" setup>
  import type { LineaTiempo, RentaLinea, UnidadLinea } from '@/services/reportes'
  import { computed, ref, shallowRef, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import { NOMBRE_VISTA, usePeriodo, type Vista } from '@/composables/usePeriodo'
  import { ApiError } from '@/services/api'
  import { estado, ESTADOS } from '@/services/cirugias'
  import { tipoMantenimiento } from '@/services/equipos'
  import { reportes } from '@/services/reportes'
  import { diaNumero, fecha, finDeMes, hora, horario, sumarDias } from '@/utils/formato'

  const props = defineProps<{ equipoId: string }>()

  const VISTAS: Vista[] = ['semana', 'mes']
  const ANCHO_CLAVE = 104 // px de la columna de la unidad
  const { mobile } = useDisplay()
  const ALTO_FILA = 44 // px por unidad
  const MIN = 60 * 1000
  const LEYENDA = ESTADOS.filter(e => e.value !== 'CANCELADA')

  const { hoy, vista, vistaElegida, fechaRef, rango, esHoy, textoPeriodo, irA, mover } = usePeriodo(VISTAS)

  // Semana: lunes a domingo (usePeriodo). Mes: solo los días del mes.
  const periodo = computed(() => vista.value === 'mes'
    ? { desde: `${fechaRef.value.slice(0, 7)}-01`, hasta: finDeMes(fechaRef.value) }
    : rango.value)

  const dias = computed(() => {
    const out: string[] = []
    for (let d = periodo.value.desde; d <= periodo.value.hasta; d = sumarDias(d, 1)) {
      out.push(d)
    }
    return out
  })

  const linea = shallowRef<LineaTiempo | null>(null)
  const cargando = ref(true)
  const error = ref('')
  let turno = 0

  async function cargar () {
    const mio = ++turno
    cargando.value = true
    error.value = ''
    try {
      const r = await reportes.lineaTiempo(props.equipoId, periodo.value.desde, periodo.value.hasta)
      if (mio === turno) {
        linea.value = r
      }
    } catch (error_) {
      if (mio === turno) {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      if (mio === turno) {
        cargando.value = false
      }
    }
  }
  watch(() => [props.equipoId, periodo.value.desde, periodo.value.hasta], cargar, { immediate: true })

  // Fechas de México "AAAA-MM-DD" o "AAAA-MM-DDTHH:MM" a minutos desde el
  // inicio del periodo (las dos se leen como UTC: solo importa la diferencia).
  const instante = (s: string) => Date.parse(s.length === 10 ? `${s}T00:00:00Z` : `${s}:00Z`)
  const inicio = computed(() => instante(periodo.value.desde))
  const total = computed(() => dias.value.length * 24 * 60)

  // left y width en % del periodo, recortados a sus bordes.
  function tramo (desde: number, hasta: number) {
    const a = Math.max(0, (desde - inicio.value) / MIN)
    const b = Math.min(total.value, (hasta - inicio.value) / MIN)
    return { left: `${a * 100 / total.value}%`, width: `${Math.max(0, b - a) * 100 / total.value}%` }
  }

  function franja (u: UnidadLinea) {
    const s = u.servicio
    if (s.estado === 'ACTIVA') {
      return null
    }
    const desde = s.desde ? instante(s.desde) : inicio.value
    let hasta = inicio.value + total.value * MIN
    let texto = s.desde ? `Fuera de servicio desde ${fecha(s.desde)}` : 'Fuera de servicio'
    if (s.estado === 'MANTENIMIENTO') {
      // Hasta el fin del regreso estimado, o de hoy si ya pasó (docs/09 §12).
      const fin = s.regreso && s.regreso >= hoy ? s.regreso : hoy
      hasta = instante(sumarDias(fin, 1))
      texto = [
        s.desde ? `En mantenimiento desde ${fecha(s.desde)}` : 'En mantenimiento',
        s.regreso ? `regreso estimado ${fecha(s.regreso)}` : '',
      ].filter(Boolean).join(' · ')
    }
    if (hasta <= inicio.value || desde >= inicio.value + total.value * MIN) {
      return null
    }
    return {
      color: s.estado === 'FUERA' ? 'error' : 'warning',
      etiqueta: s.estado === 'FUERA' ? 'Fuera de servicio' : 'Mantenimiento',
      texto: s.motivo ? `${texto} · ${s.motivo}` : texto,
      posicion: { top: '4px', bottom: '4px', ...tramo(desde, hasta) },
    }
  }

  // "CIR-001-26 · Programada · Hospital · 5 nov 2026 9:00 – 14:00".
  function textoRenta (r: RentaLinea) {
    const [fe, he] = [r.entrega.slice(0, 10), r.entrega.slice(11)]
    const [fd, hd] = [r.devolucion.slice(0, 10), r.devolucion.slice(11)]
    const ventana = fe === fd ? `${fecha(fe)} ${horario(he, hd)}` : `${fecha(fe)} ${hora(he)} – ${fecha(fd)} ${hora(hd)}`
    return `${r.folio} · ${estado(r.estado).title} · ${r.hospital} · ${ventana}`
  }

  const filas = computed(() => (linea.value?.unidades ?? []).map(u => ({
    id: u.id,
    clave: u.clave,
    franja: franja(u),
    marcas: u.mantenimientos.map(m => {
      const centro = (instante(m.fecha) - inicio.value) / MIN + 12 * 60
      return {
        id: m.id,
        texto: `${tipoMantenimiento(m.tipo)} · ${fecha(m.fecha)}`,
        posicion: { left: `calc(${centro * 100 / total.value}% - 8px)`, bottom: '2px' },
      }
    }),
    barras: u.rentas.map(r => {
      const t = tramo(instante(r.entrega), instante(r.devolucion))
      // Una ventana de pocas horas se ve aunque el mes sea largo.
      return { r, texto: textoRenta(r), posicion: { top: '8px', bottom: '8px', left: t.left, width: `max(${t.width}, 24px)` } }
    }),
  })))
</script>
