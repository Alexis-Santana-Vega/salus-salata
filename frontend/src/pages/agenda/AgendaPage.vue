<!--
  Agenda de cirugías (mock: Agenda / AgendaMovil; docs/09 › Dashboard y agenda).
  Vistas Día, Semana y Mes con anterior / hoy / siguiente y filtros por
  hospital, doctor y equipo; la vista, la fecha y los filtros viven en la query
  de la URL para volver igual (usePeriodo). La cuadrícula y la lista móvil son
  CalendarioCirugias. Clic en una cirugía abre su ficha.
-->
<template>
  <page-header :subtitulo="textoPeriodo" :titulo="mobile ? 'Agenda' : 'Programación de cirugías'">
    <template #acciones>
      <btn-primario prepend-icon="$agregar" to="/cirugias/programar">Programar cirugía</btn-primario>
    </template>
  </page-header>

  <v-row>
    <v-col cols="12">
      <v-card>
        <v-card-text class="d-flex flex-column ga-4">
          <!-- Periodo y vista -->
          <div class="d-flex flex-wrap align-center ga-2">
            <btn-icono :aria-label="`${NOMBRE_VISTA[vista]} anterior`" icon="$diaAnterior" @click="mover(-1)" />
            <btn-secundario :disabled="esHoy" @click="irA({ fecha: undefined })">Hoy</btn-secundario>
            <btn-icono :aria-label="`${NOMBRE_VISTA[vista]} siguiente`" icon="$diaSiguiente" @click="mover(1)" />
            <v-spacer />

            <v-btn-toggle v-model="vistaElegida" aria-label="Vista de la agenda">
              <v-btn v-for="v in VISTAS" :key="v" :text="NOMBRE_VISTA[v]" :value="v" />
            </v-btn-toggle>

            <btn-secundario v-if="mobile" prepend-icon="$filtros" @click="verFiltros = !verFiltros">
              Filtros
              <v-badge v-if="numFiltros > 0" color="primary" :content="numFiltros" inline />
            </btn-secundario>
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
          <estado-vacio
            v-if="error"
            key="error"
            icon="$sinConexion"
            :text="error"
            title="No se pudo cargar la agenda"
          >
            <template #actions>
              <btn-secundario prepend-icon="$reintentar" @click="cargar">Reintentar</btn-secundario>
            </template>
          </estado-vacio>

          <estado-vacio
            v-else-if="visibles.length === 0"
            key="vacio"
            :icon="numFiltros > 0 ? '$sinResultados' : '$vacio'"
            :text="numFiltros > 0 ? 'Pruebe con otros filtros o con otro periodo.' : 'Cambie de periodo o programe una cirugía.'"
            :title="numFiltros > 0 ? 'Sin cirugías con esos filtros' : `Sin cirugías ${VACIO_PERIODO[vista]}`"
          >
            <template #actions>
              <btn-secundario v-if="numFiltros > 0" prepend-icon="$limpiar" @click="limpiarFiltros">Limpiar filtros</btn-secundario>
              <btn-secundario v-else prepend-icon="$agregar" to="/cirugias/programar">Programar cirugía</btn-secundario>
            </template>
          </estado-vacio>

          <div v-else :key="vista">
            <calendario-cirugias
              :descripcion="descripcion"
              :desde="rango.desde"
              :hasta="rango.hasta"
              :items="visibles"
              :mes="fechaRef.slice(0, 7)"
              :ruta="c => `/cirugias/${c.id}`"
              :vista="vista"
              @dia="fecha => irA({ vista: 'dia', fecha })"
            >
              <template #bloque="{ c }">
                <strong class="text-truncate">{{ c.folio }} · {{ c.procedimiento }}</strong>
                <span class="text-truncate">{{ c.doctor }} · {{ c.hospital }}</span>
                <span class="text-truncate">Cirugía {{ horario(c.inicio, c.fin) }}</span>
                <span v-if="c.equipos.length > 0" class="text-truncate">{{ c.equipos.map(e => `${e.clave} ${e.nombre}`).join(', ') }}</span>
                <span v-if="c.personal.length > 0" class="text-truncate">{{ c.personal.join(' / ') }}</span>
                <span class="text-truncate">Entrega {{ hora(c.entrega) }} · Devolución {{ hora(c.devolucion) }}</span>
              </template>
            </calendario-cirugias>
          </div>
        </v-fade-transition>
      </v-card>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import { computed, ref, shallowRef, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import CalendarioCirugias from '@/components/CalendarioCirugias.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { useOpciones } from '@/composables/useOpciones'
  import { NOMBRE_VISTA, usePeriodo, VACIO_PERIODO, type Vista } from '@/composables/usePeriodo'
  import { agenda, type CirugiaAgenda } from '@/services/agenda'
  import { ApiError } from '@/services/api'
  import { estado } from '@/services/cirugias'
  import { doctores as apiDoctores } from '@/services/doctores'
  import { equipos as apiEquipos } from '@/services/equipos'
  import { hospitales as apiHospitales } from '@/services/hospitales'
  import { hora, horario } from '@/utils/formato'
  import { enLista } from '@/utils/rules'

  type ClaveFiltro = 'hospitalId' | 'doctorId' | 'equipoId'

  const VISTAS: Vista[] = ['dia', 'semana', 'mes']

  const { mobile } = useDisplay()
  const { texto, vista, vistaElegida, fechaRef, rango, esHoy, textoPeriodo, irA, mover, delPeriodo } = usePeriodo(VISTAS)

  const hospitales = useOpciones(apiHospitales.listar, 'nombre', h => ({ value: h.id, title: h.nombre, subtitle: h.clave }))
  const doctores = useOpciones(apiDoctores.listar, 'nombre', d => ({ value: d.id, title: d.nombre, subtitle: d.numero }))
  const equipos = useOpciones(apiEquipos.listar, 'nombre', e => ({ value: e.id, title: e.nombre, subtitle: e.clave }))

  const filtrosDef: { clave: ClaveFiltro, etiqueta: string, sinDatos: string, opciones: typeof hospitales }[] = [
    { clave: 'hospitalId', etiqueta: 'Hospital', sinDatos: 'No hay hospitales con ese nombre', opciones: hospitales },
    { clave: 'doctorId', etiqueta: 'Doctor', sinDatos: 'No hay doctores con ese nombre', opciones: doctores },
    { clave: 'equipoId', etiqueta: 'Equipo', sinDatos: 'No hay equipos con ese nombre', opciones: equipos },
  ]

  const filtros = computed<Record<ClaveFiltro, string | null>>(() => ({
    hospitalId: texto('hospitalId'),
    doctorId: texto('doctorId'),
    equipoId: texto('equipoId'),
  }))

  const numFiltros = computed(() => Object.values(filtros.value).filter(Boolean).length)
  const verFiltros = ref(false)

  function limpiarFiltros () {
    irA({ hospitalId: undefined, doctorId: undefined, equipoId: undefined })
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
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      if (mio === turno) {
        cargando.value = false
      }
    }
  }

  watch([rango, filtros], () => cargar(), { immediate: true, deep: true })

  const visibles = computed(() => delPeriodo(items.value))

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
