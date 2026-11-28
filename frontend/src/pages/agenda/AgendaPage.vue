<!--
  Agenda de cirugías (mock: Agenda / AgendaMovil; docs/09 › Dashboard y agenda).
  Vistas Día, Semana y Mes con anterior / hoy / siguiente y filtros por
  hospital, doctor y equipo; la vista, la fecha y los filtros viven en la query
  de la URL para volver igual. Día y Semana: cuadrícula por hora con un bloque
  por cirugía de la entrega a la devolución. Mes: chips por día. Móvil: lista
  agrupada por día. Clic en una cirugía abre su ficha.
-->
<template>
  <page-header :subtitulo="textoPeriodo" :titulo="mobile ? 'Agenda' : 'Programación de cirugías'">
    <template #acciones>
      <btn-primario :block="mobile" prepend-icon="$agregar" size="large" to="/cirugias/programar">Programar cirugía</btn-primario>
    </template>
  </page-header>

  <v-row>
    <v-col cols="12">
      <v-card>
        <v-card-text class="d-flex flex-column ga-4">
          <!-- Periodo y vista -->
          <div class="d-flex flex-wrap align-center ga-2">
            <btn-icono :aria-label="`${NOMBRE_PASO[vista]} anterior`" icon="$diaAnterior" @click="mover(-1)" />
            <v-btn :disabled="esHoy" @click="irA({ fecha: undefined })">Hoy</v-btn>
            <btn-icono :aria-label="`${NOMBRE_PASO[vista]} siguiente`" icon="$diaSiguiente" @click="mover(1)" />
            <v-spacer />

            <v-btn-toggle v-model="vistaElegida" aria-label="Vista de la agenda">
              <v-btn v-for="v in VISTAS" :key="v.value" :text="v.title" :value="v.value" />
            </v-btn-toggle>

            <v-btn v-if="mobile" prepend-icon="$filtros" @click="verFiltros = !verFiltros">
              Filtros
              <v-badge v-if="numFiltros > 0" color="primary" :content="numFiltros" inline />
            </v-btn>
          </div>

          <!-- Filtros: en línea en web; en móvil se despliegan con "Filtros" -->
          <v-expand-transition>
            <v-row v-show="!mobile || verFiltros">
              <v-col v-for="f in filtrosDef" :key="f.clave" cols="12" md="4">
                <v-autocomplete
                  clearable
                  :items="f.opciones.opciones.value"
                  :label="f.etiqueta"
                  :loading="f.opciones.cargando.value"
                  :model-value="filtros[f.clave]"
                  :no-data-text="f.sinDatos"
                  persistent-placeholder
                  placeholder="Todos"
                  :rules="[enLista(f.opciones.opciones.value)]"
                  @update:model-value="(v: string | null) => irA({ [f.clave]: v || undefined })"
                />
              </v-col>
            </v-row>
          </v-expand-transition>
        </v-card-text>

        <!-- Al cambiar de periodo o filtro: un solo skeleton -->
        <v-skeleton-loader v-if="cargando" :type="mobile ? 'list-item-two-line@5' : 'table-tbody'" />

        <v-fade-transition v-else mode="out-in">
          <v-empty-state
            v-if="error"
            key="error"
            icon="$sinConexion"
            :text="error"
            title="No pudimos cargar la agenda"
          >
            <template #actions>
              <btn-primario @click="cargar">Reintentar</btn-primario>
            </template>
          </v-empty-state>

          <v-empty-state
            v-else-if="visibles.length === 0"
            key="vacio"
            :icon="numFiltros > 0 ? '$sinResultados' : '$vacio'"
            :text="numFiltros > 0 ? 'Prueba con otros filtros o con otro periodo.' : 'Cambia de periodo o programa una cirugía.'"
            :title="numFiltros > 0 ? 'Sin cirugías con esos filtros' : `Sin cirugías ${VACIO_PERIODO[vista]}`"
          >
            <template #actions>
              <v-btn v-if="numFiltros > 0" prepend-icon="$limpiar" @click="limpiarFiltros">Limpiar filtros</v-btn>
              <btn-primario v-else prepend-icon="$agregar" to="/cirugias/programar">Programar cirugía</btn-primario>
            </template>
          </v-empty-state>

          <!-- Móvil: lista agrupada por día -->
          <v-list v-else-if="mobile" key="movil" lines="two">
            <template v-for="g in porDia" :key="g.fecha">
              <v-list-subheader>{{ fechaLarga(g.fecha) }}</v-list-subheader>

              <v-list-item
                v-for="c in g.cirugias"
                :key="c.id"
                :subtitle="`${c.procedimiento} · ${c.hospital}`"
                :title="`${hora(c.entrega)} · ${c.folio}`"
                :to="`/cirugias/${c.id}`"
              >
                <template #append>
                  <v-chip :color="estado(c.estado).color" :text="estado(c.estado).title" />
                </template>
              </v-list-item>
            </template>
          </v-list>

          <!-- Mes: cuadrícula con chips por cirugía -->
          <v-card-text v-else-if="vista === 'mes'" key="mes">
            <div class="border-s border-t">
              <div class="d-flex">
                <v-sheet
                  v-for="d in DIAS"
                  :key="d"
                  class="flex-1-1-0 d-flex align-center justify-center border-e border-b text-label-large"
                  height="40"
                >
                  {{ d }}
                </v-sheet>
              </div>

              <div v-for="(semana, i) in semanasMes" :key="i" class="d-flex">
                <celda-mes v-for="dia in semana" :key="dia.fecha" class="flex-1-1-0">
                  <v-btn
                    :aria-label="`Ver el ${fechaLarga(dia.fecha)}`"
                    :class="{ 'font-weight-bold': dia.fecha === hoy }"
                    :color="dia.fecha === hoy ? 'primary' : dia.delMes ? 'on-surface' : 'text-muted'"
                    size="small"
                    @click="irA({ vista: 'dia', fecha: dia.fecha })"
                  >
                    {{ Number(dia.fecha.slice(8)) }}
                  </v-btn>

                  <v-chip
                    v-for="c in dia.cirugias.slice(0, MAX_CHIPS)"
                    :key="c.id"
                    :aria-label="`${c.folio} · ${c.procedimiento}, entrega ${hora(c.entrega)}`"
                    class="text-truncate"
                    :color="estado(c.estado).color"
                    label
                    :text="`${hora(c.entrega)} · ${c.folio}`"
                    :title="`${c.folio} · ${c.procedimiento} · ${c.hospital}`"
                    :to="`/cirugias/${c.id}`"
                  />

                  <v-btn
                    v-if="dia.cirugias.length > MAX_CHIPS"
                    :aria-label="`Ver las ${dia.cirugias.length} cirugías del ${fechaLarga(dia.fecha)}`"
                    size="small"
                    @click="irA({ vista: 'dia', fecha: dia.fecha })"
                  >
                    +{{ dia.cirugias.length - MAX_CHIPS }}
                  </v-btn>
                </celda-mes>
              </div>
            </div>
          </v-card-text>

          <!-- Día y Semana: cuadrícula por hora -->
          <v-card-text v-else key="horas" class="overflow-x-auto">
            <v-sheet class="d-flex ga-2" :min-width="vista === 'semana' ? 860 : undefined">
              <!-- Horas -->
              <div aria-hidden="true" class="d-flex flex-column">
                <v-sheet height="40" width="44" />

                <v-sheet
                  v-for="h in horas"
                  :key="h"
                  class="text-label-small text-text-muted text-end"
                  :height="ALTO_HORA"
                  width="44"
                >
                  {{ h }}:00
                </v-sheet>
              </div>

              <!-- Columnas de días -->
              <div class="d-flex flex-1-1-0 border-s">
                <div v-for="col in columnas" :key="col.fecha" class="flex-1-1-0 border-e">
                  <v-sheet
                    class="d-flex align-center justify-center border-b text-label-large"
                    :class="{ 'text-primary font-weight-bold': col.fecha === hoy }"
                    height="40"
                  >
                    {{ vista === 'dia' ? fechaLarga(col.fecha) : diaNumero(col.fecha) }}
                  </v-sheet>

                  <div class="position-relative">
                    <v-sheet v-for="h in horas" :key="h" class="border-b" :height="ALTO_HORA" />

                    <v-sheet
                      v-for="b in col.bloques"
                      :key="b.c.id"
                      class="position-absolute"
                      rounded="lg"
                      :style="b.posicion"
                    >
                      <bloque-agenda
                        :aria-label="descripcion(b.c)"
                        class="h-100 overflow-hidden"
                        :color="estado(b.c.estado).color"
                        :to="`/cirugias/${b.c.id}`"
                      >
                        <v-card-text class="d-flex flex-column">
                          <strong class="text-truncate">{{ b.c.folio }} · {{ b.c.procedimiento }}</strong>
                          <span class="text-truncate">{{ b.c.doctor }} · {{ b.c.hospital }}</span>
                          <span class="text-truncate">Cirugía {{ horario(b.c.inicio, b.c.fin) }}</span>
                          <span v-if="b.c.equipos.length > 0" class="text-truncate">{{ b.c.equipos.map(e => `${e.clave} ${e.nombre}`).join(', ') }}</span>
                          <span v-if="b.c.personal.length > 0" class="text-truncate">{{ b.c.personal.join(' / ') }}</span>
                          <span class="text-truncate">Entrega {{ hora(b.c.entrega) }} · Devolución {{ hora(b.c.devolucion) }}</span>
                        </v-card-text>
                      </bloque-agenda>
                    </v-sheet>
                  </div>
                </div>
              </div>
            </v-sheet>
          </v-card-text>
        </v-fade-transition>
      </v-card>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import type { LocationQueryRaw } from 'vue-router'
  import { computed, ref, shallowRef, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import PageHeader from '@/components/PageHeader.vue'
  import { useOpciones } from '@/composables/useOpciones'
  import { agenda, type CirugiaAgenda } from '@/services/agenda'
  import { ApiError } from '@/services/api'
  import { estado } from '@/services/cirugias'
  import { doctores as apiDoctores } from '@/services/doctores'
  import { equipos as apiEquipos } from '@/services/equipos'
  import { hospitales as apiHospitales } from '@/services/hospitales'
  import {
    diaNumero, fechaLarga, finDeMes, hora, horario, hoyISO, lunesDe, mesAnio, minutos, periodo, sumarDias,
  } from '@/utils/formato'
  import { enLista } from '@/utils/rules'

  type Vista = 'dia' | 'semana' | 'mes'
  type ClaveFiltro = 'hospitalId' | 'doctorId' | 'equipoId'

  const VISTAS: { value: Vista, title: string }[] = [
    { value: 'dia', title: 'Día' },
    { value: 'semana', title: 'Semana' },
    { value: 'mes', title: 'Mes' },
  ]
  const NOMBRE_PASO: Record<Vista, string> = { dia: 'Día', semana: 'Semana', mes: 'Mes' }
  const VACIO_PERIODO: Record<Vista, string> = { dia: 'este día', semana: 'esta semana', mes: 'este mes' }
  const DIAS = ['lun', 'mar', 'mié', 'jue', 'vie', 'sáb', 'dom']
  const ALTO_HORA = 44 // px por hora en Día y Semana
  const MAX_CHIPS = 3 // cirugías visibles por día en Mes

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const hoy = hoyISO()

  const hospitales = useOpciones(apiHospitales.listar, 'nombre', h => ({ value: h.id, title: h.nombre, subtitle: h.clave }))
  const doctores = useOpciones(apiDoctores.listar, 'nombre', d => ({ value: d.id, title: d.nombre, subtitle: d.numero }))
  const equipos = useOpciones(apiEquipos.listar, 'nombre', e => ({ value: e.id, title: e.nombre, subtitle: e.clave }))

  const filtrosDef: { clave: ClaveFiltro, etiqueta: string, sinDatos: string, opciones: typeof hospitales }[] = [
    { clave: 'hospitalId', etiqueta: 'Hospital', sinDatos: 'No hay hospitales con ese nombre', opciones: hospitales },
    { clave: 'doctorId', etiqueta: 'Doctor', sinDatos: 'No hay doctores con ese nombre', opciones: doctores },
    { clave: 'equipoId', etiqueta: 'Equipo', sinDatos: 'No hay equipos con ese nombre', opciones: equipos },
  ]

  // Estado en la query: ?vista=semana&fecha=AAAA-MM-DD&hospitalId=…
  function texto (k: string) {
    const v = route.query[k]
    return typeof v === 'string' && v !== '' ? v : null
  }

  const vista = computed<Vista>(() => {
    const v = texto('vista')
    return v === 'dia' || v === 'mes' ? v : 'semana'
  })

  const fechaRef = computed(() => {
    const f = texto('fecha')
    return f && /^\d{4}-\d{2}-\d{2}$/.test(f) && !Number.isNaN(Date.parse(f)) ? f : hoy
  })

  const filtros = computed<Record<ClaveFiltro, string | null>>(() => ({
    hospitalId: texto('hospitalId'),
    doctorId: texto('doctorId'),
    equipoId: texto('equipoId'),
  }))

  const numFiltros = computed(() => Object.values(filtros.value).filter(Boolean).length)
  const verFiltros = ref(false)

  // Cambia la query sin apilar historial; undefined quita la clave.
  function irA (cambios: LocationQueryRaw) {
    const query: LocationQueryRaw = { ...route.query, ...cambios }
    for (const k of Object.keys(query)) {
      if ([undefined, null, ''].includes(query[k] as string | null | undefined)) {
        delete query[k]
      }
    }
    router.replace({ query })
  }

  const vistaElegida = computed({
    get: () => vista.value,
    set: (v: Vista) => irA({ vista: v === 'semana' ? undefined : v }),
  })

  function limpiarFiltros () {
    irA({ hospitalId: undefined, doctorId: undefined, equipoId: undefined })
  }

  // Rango que se pide al back. Mes: del lunes de la primera semana al domingo
  // de la última (máximo 42 días).
  const rango = computed(() => {
    const f = fechaRef.value
    if (vista.value === 'dia') {
      return { desde: f, hasta: f }
    }
    if (vista.value === 'semana') {
      const desde = lunesDe(f)
      return { desde, hasta: sumarDias(desde, 6) }
    }
    return { desde: lunesDe(`${f.slice(0, 7)}-01`), hasta: sumarDias(lunesDe(finDeMes(f)), 6) }
  })

  const esHoy = computed(() => hoy >= rango.value.desde && hoy <= rango.value.hasta
    && (vista.value !== 'mes' || hoy.slice(0, 7) === fechaRef.value.slice(0, 7)))

  const textoPeriodo = computed(() => {
    if (vista.value === 'dia') {
      return fechaLarga(rango.value.desde)
    }
    if (vista.value === 'semana') {
      return periodo(rango.value.desde, rango.value.hasta)
    }
    return mesAnio(fechaRef.value)
  })

  function mover (paso: number) {
    const f = fechaRef.value
    if (vista.value === 'mes') {
      const d = new Date(`${f.slice(0, 7)}-01T00:00:00Z`)
      d.setUTCMonth(d.getUTCMonth() + paso)
      irA({ fecha: d.toISOString().slice(0, 10) })
      return
    }
    irA({ fecha: sumarDias(f, paso * (vista.value === 'dia' ? 1 : 7)) })
  }

  // Carga: solo cuenta la respuesta de la última petición.
  const items = shallowRef<CirugiaAgenda[]>([])
  const cargando = ref(true)
  const error = ref('')
  let turno = 0

  async function cargar () {
    const mio = ++turno
    cargando.value = true
    error.value = ''
    try {
      const r = await agenda.listar({ ...rango.value, ...filtros.value })
      if (mio === turno) {
        items.value = r
      }
    } catch (error_) {
      if (mio === turno) {
        items.value = []
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Intenta de nuevo.'
      }
    } finally {
      if (mio === turno) {
        cargando.value = false
      }
    }
  }

  watch([rango, filtros], () => cargar(), { immediate: true, deep: true })

  // Cirugías del periodo visible (en Mes, solo las del mes), por entrega.
  const visibles = computed(() => {
    const xs = items.value.filter(c => vista.value !== 'mes' || c.fecha.slice(0, 7) === fechaRef.value.slice(0, 7))
    xs.sort((a, b) => (a.fecha + a.entrega).localeCompare(b.fecha + b.entrega))
    return xs
  })

  const delDia = (fecha: string) => visibles.value.filter(c => c.fecha === fecha)

  // Móvil: días con cirugías.
  const porDia = computed(() => [...new Set(visibles.value.map(c => c.fecha))]
    .map(fecha => ({ fecha, cirugias: delDia(fecha) })))

  // Mes: semanas de lunes a domingo.
  const semanasMes = computed(() => {
    const mes = fechaRef.value.slice(0, 7)
    const semanas: { fecha: string, delMes: boolean, cirugias: CirugiaAgenda[] }[][] = []
    for (let f = rango.value.desde; f <= rango.value.hasta; f = sumarDias(f, 7)) {
      semanas.push(Array.from({ length: 7 }, (_, i) => {
        const fecha = sumarDias(f, i)
        const delMes = fecha.slice(0, 7) === mes
        return { fecha, delMes, cirugias: delMes ? delDia(fecha) : [] }
      }))
    }
    return semanas
  })

  // Horas visibles: de 6:00 a 24:00, o desde antes si alguna entrega lo pide.
  const horas = computed(() => {
    let ini = 6
    for (const c of visibles.value) {
      const e = minutos(c.entrega)
      if (e != null) {
        ini = Math.min(ini, Math.floor(e / 60))
      }
    }
    return Array.from({ length: 24 - ini }, (_, i) => ini + i)
  })

  // Columnas de Día / Semana con sus bloques. Las cirugías que se enciman en
  // el mismo día se reparten en carriles lado a lado.
  const columnas = computed(() => {
    const dias = vista.value === 'dia' ? [rango.value.desde] : Array.from({ length: 7 }, (_, i) => sumarDias(rango.value.desde, i))
    const inicio = horas.value[0]! * 60
    const finDia = 24 * 60
    return dias.map(fecha => {
      const carriles: number[] = [] // fin (min) de la última cirugía en cada carril
      const tramos = delDia(fecha).map(c => {
        const ent = minutos(c.entrega) ?? inicio
        const dev = minutos(c.devolucion)
        const fin = dev != null && dev > ent ? dev : finDia
        let carril = carriles.findIndex(f => f <= ent)
        if (carril === -1) {
          carril = carriles.length
          carriles.push(fin)
        } else {
          carriles[carril] = fin
        }
        return { c, ent, fin, carril }
      })
      const n = Math.max(1, carriles.length)
      const bloques = tramos.map(t => ({
        c: t.c,
        posicion: {
          top: `${(t.ent - inicio) / 60 * ALTO_HORA}px`,
          height: `${Math.max(ALTO_HORA / 2, (t.fin - t.ent) / 60 * ALTO_HORA) - 2}px`,
          left: `calc(${t.carril * 100 / n}% + 2px)`,
          width: `calc(${100 / n}% - 4px)`,
        },
      }))
      return { fecha, bloques }
    })
  })

  function descripcion (c: CirugiaAgenda) {
    return [
      `${c.folio} · ${c.procedimiento}`,
      `${c.doctor} · ${c.hospital}`,
      `Cirugía ${horario(c.inicio, c.fin)}`,
      `Entrega ${hora(c.entrega)} · Devolución ${hora(c.devolucion)}`,
      estado(c.estado).title,
    ].join(' · ')
  }
</script>
