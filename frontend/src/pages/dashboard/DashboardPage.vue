<!--
  Dashboard de Sysadmin y Admin (mock: Main / MainMovil / MainOscuro; docs/09 ›
  Dashboard y agenda). Cuatro indicadores que llevan a su módulo, próximas
  cirugías (tabla en web, tarjetas en móvil) y alertas. Un solo skeleton.
-->
<template>
  <page-header :subtitulo="`Semana del ${periodo(semana.desde, semana.hasta)}`" titulo="Dashboard">
    <template #acciones>
      <btn-primario :block="mobile" prepend-icon="$agregar" size="large" to="/cirugias/programar">Programar cirugía</btn-primario>
    </template>
  </page-header>

  <v-skeleton-loader v-if="!listo" type="image, table-tbody" />

  <v-fade-transition v-else mode="out-in">
    <v-empty-state
      v-if="error || !datos"
      key="error"
      icon="$sinConexion"
      :text="error"
      title="No pudimos cargar el dashboard"
    >
      <template #actions>
        <btn-primario :disabled="cargando" :loading="cargando" @click="cargar">
          {{ cargando ? 'Cargando' : 'Reintentar' }}
        </btn-primario>
      </template>
    </v-empty-state>

    <v-row v-else key="dashboard">
      <!-- Indicadores -->
      <v-col cols="12" lg="3" sm="6">
        <tarjeta-indicador etiqueta="Equipos por estado" icono="$disponibilidad" to="/disponibilidad">
          <grafica-dona etiqueta-total="equipos" :segmentos="segmentosEquipo" :total="datos.equipos.total" />
        </tarjeta-indicador>
      </v-col>

      <v-col cols="12" lg="3" sm="6">
        <tarjeta-indicador
          :contexto="contextoSemana"
          etiqueta="Cirugías esta semana"
          icono="$cirugias"
          to="/agenda"
          :valor="datos.cirugiasSemana.total"
        >
          <grafica-barras :barras="barrasSemana" :descripcion="descripcionSemana" />
        </tarjeta-indicador>
      </v-col>

      <v-col cols="12" lg="3" sm="6">
        <tarjeta-indicador
          :contexto="datos.ciclo.unidades.length === 0 ? 'Todo en verde' : undefined"
          etiqueta="Ciclo de mantenimiento"
          icono="$equipo"
          :to="datos.ciclo.unidades.length === 0 ? '/equipos' : undefined"
          unidad="en amarillo o rojo"
          :valor="datos.ciclo.alerta"
        >
          <template #lista>
            <v-list v-if="datos.ciclo.unidades.length > 0" aria-label="Unidades por ciclo">
              <v-list-item
                v-for="u in datos.ciclo.unidades"
                :key="u.unidadId"
                :aria-label="`${u.clave} ${u.equipo}: ${u.cicloUsos} de ${u.cicloMax} usos`"
                :to="`/equipos/${u.equipoId}`"
              >
                <div class="d-flex flex-column ga-1 text-body-small">
                  <div class="d-flex justify-space-between ga-2">
                    <span class="text-truncate">{{ u.clave }} {{ u.equipo }}<template v-if="u.purga"> · purga {{ u.purga.desde }}/{{ u.purga.cada }}</template></span>
                    <strong class="text-no-wrap">{{ u.cicloUsos }} / {{ u.cicloMax }}</strong>
                  </div>

                  <v-progress-linear :color="colorSemaforo(u.semaforo)" :model-value="avanceCiclo(u.cicloUsos, u.cicloMax)" />
                </div>
              </v-list-item>
            </v-list>
          </template>
        </tarjeta-indicador>
      </v-col>

      <v-col cols="12" lg="3" sm="6">
        <tarjeta-indicador
          :contexto="datos.insumos.lista.length === 0 ? 'Aún no hay insumos' : undefined"
          etiqueta="Stock de insumos"
          icono="$insumos"
          to="/insumos"
          unidad="bajo mínimo"
          :valor="datos.insumos.bajoMinimo"
        >
          <grafica-barras v-if="barrasInsumos.length > 0" :barras="barrasInsumos" :descripcion="descripcionInsumos" />
        </tarjeta-indicador>
      </v-col>

      <!-- Próximas cirugías -->
      <v-col cols="12" lg="8">
        <v-card class="h-100">
          <v-card-item title="Próximas cirugías">
            <template #append>
              <v-btn to="/agenda">Ver agenda</v-btn>
            </template>
          </v-card-item>

          <v-card-text v-if="datos.proximas.length === 0" class="text-body-medium text-text-muted">
            No hay cirugías programadas por entregar.
          </v-card-text>

          <!-- Móvil: tarjetas -->
          <v-card-text v-else-if="mobile" class="d-flex flex-column ga-2">
            <v-card v-for="c in datos.proximas" :key="c.id" :to="`/cirugias/${c.id}`">
              <v-card-text class="d-flex flex-column ga-1">
                <div class="d-flex justify-space-between align-center ga-2">
                  <span class="text-label-small text-uppercase text-primary">{{ diaCorto(c.fecha) }} · {{ horario(c.entrega, c.devolucion) }}</span>
                  <v-chip :color="estado(c.estado).color" :text="estado(c.estado).title" />
                </div>

                <span class="text-title-medium font-weight-semibold">{{ c.folio }} · {{ c.procedimiento }}</span>
                <span class="text-body-medium text-text-secondary">{{ c.doctor }} · {{ c.hospital }}</span>
              </v-card-text>
            </v-card>
          </v-card-text>

          <!-- Web: tabla -->
          <v-data-table
            v-else
            :headers="columnas"
            hide-default-footer
            hover
            :items="datos.proximas"
            :items-per-page="-1"
            @click:row="(_: unknown, { item }: { item: Proxima }) => router.push(`/cirugias/${item.id}`)"
          >
            <template #[`item.folio`]="{ item }">
              <router-link class="font-weight-medium text-primary" :to="`/cirugias/${item.id}`" @click.stop>{{ item.folio }}</router-link>
            </template>

            <template #[`item.ventana`]="{ item }">{{ diaCorto(item.fecha) }} · {{ horario(item.entrega, item.devolucion) }}</template>
            <template #[`item.estado`]="{ item }"><v-chip :color="estado(item.estado).color" :text="estado(item.estado).title" /></template>
          </v-data-table>
        </v-card>
      </v-col>

      <!-- Alertas -->
      <v-col cols="12" lg="4">
        <v-card class="h-100">
          <v-card-item title="Alertas" />

          <v-card-text class="d-flex flex-column ga-2">
            <v-alert v-for="a in alertas" :key="a.clave" :color="a.color" :icon="a.icono">
              <strong>{{ a.titulo }}</strong> {{ a.texto }}
            </v-alert>

            <v-alert v-if="alertas.length === 0" color="success" icon="$success" text="Sin alertas: insumos sobre el mínimo, sin purgas pendientes ni equipos en rojo." />
          </v-card-text>
        </v-card>
      </v-col>
    </v-row>
  </v-fade-transition>
</template>

<script lang="ts" setup>
  import type { Barra } from '@/components/GraficaBarras.vue'
  import type { Segmento } from '@/components/GraficaDona.vue'
  import type { DataTableHeader } from 'vuetify'
  import { computed, onMounted, ref, shallowRef } from 'vue'
  import { useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import GraficaBarras from '@/components/GraficaBarras.vue'
  import GraficaDona from '@/components/GraficaDona.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import TarjetaIndicador from '@/components/TarjetaIndicador.vue'
  import { ApiError } from '@/services/api'
  import { estado } from '@/services/cirugias'
  import { bajoMinimo, type Dashboard, dashboard, type Proxima } from '@/services/dashboard'
  import { ESTADOS_UNIDAD } from '@/services/disponibilidad'
  import { avanceCiclo, colorSemaforo } from '@/services/equipos'
  import { diaCorto, diaNumero, entero, horario, hoyISO, lunesDe, periodo, sumarDias, unirY } from '@/utils/formato'

  const router = useRouter()
  const { mobile } = useDisplay()

  const columnas: DataTableHeader<Proxima>[] = [
    { key: 'folio', title: 'Folio', sortable: false, nowrap: true },
    { key: 'procedimiento', title: 'Procedimiento', sortable: false },
    { key: 'doctor', title: 'Doctor', sortable: false, nowrap: true },
    { key: 'hospital', title: 'Hospital', sortable: false, nowrap: true },
    { key: 'ventana', title: 'Entrega → Devolución', sortable: false, nowrap: true },
    { key: 'estado', title: 'Estado', sortable: false, nowrap: true },
  ]

  const datos = shallowRef<Dashboard | null>(null)
  const cargando = ref(false)
  const listo = ref(false)
  const error = ref('')

  // Semana actual (lunes a domingo); la del back manda en cuanto llega.
  const semana = computed(() => {
    if (datos.value?.semana) {
      return datos.value.semana
    }
    const desde = lunesDe(hoyISO())
    return { desde, hasta: sumarDias(desde, 6) }
  })

  // Equipos por estado: los mismos estados y colores del tablero.
  const segmentosEquipo = computed<Segmento[]>(() => ESTADOS_UNIDAD.map(e => ({
    etiqueta: e.plural,
    valor: datos.value?.equipos.porEstado[e.value] ?? 0,
    color: e.color,
  })))

  // Cirugías de la semana: siempre los 7 días, aunque el back mande menos.
  const diasSemana = computed(() => {
    const porDia = new Map((datos.value?.cirugiasSemana.porDia ?? []).map(d => [d.fecha, d]))
    return Array.from({ length: 7 }, (_, i) => {
      const fecha = sumarDias(semana.value.desde, i)
      return porDia.get(fecha) ?? { fecha, total: 0, folios: [] }
    })
  })

  const INICIALES = ['L', 'M', 'M', 'J', 'V', 'S', 'D']

  const barrasSemana = computed<Barra[]>(() => diasSemana.value.map((d, i) => ({
    etiqueta: INICIALES[i]!,
    valor: d.total,
    color: 'brand',
    detalle: `${diaNumero(d.fecha)}: ${d.total}${d.folios.length > 0 ? ` (${d.folios.join(', ')})` : ''}`,
  })))

  const descripcionSemana = computed(() => diasSemana.value.map(d => `${diaNumero(d.fecha)}: ${d.total}`).join(', '))

  // "Hospital Angeles · jue y vie"
  const contextoSemana = computed(() => {
    const s = datos.value?.cirugiasSemana
    if (!s || s.total === 0) {
      return 'Sin cirugías esta semana'
    }
    const dias = diasSemana.value.filter(d => d.total > 0).map(d => diaNumero(d.fecha).split(' ', 1)[0]!)
    return [s.hospitales.join(', '), unirY(dias)].filter(Boolean).join(' · ')
  })

  // Stock de insumos: bajo mínimo en color de advertencia.
  const barrasInsumos = computed<Barra[]>(() => (datos.value?.insumos.lista ?? []).map(i => ({
    etiqueta: i.clave,
    valor: i.stockActual,
    color: bajoMinimo(i) ? 'warning' : 'brand',
    detalle: `${i.clave} ${i.descripcion}: ${entero(i.stockActual)} (mínimo ${entero(i.stockMinimo)})`,
  })))

  const descripcionInsumos = computed(() => (datos.value?.insumos.lista ?? [])
    .map(i => `${i.clave}: ${entero(i.stockActual)}${bajoMinimo(i) ? ', bajo mínimo' : ''}`)
    .join('; '))

  // Alertas: insumos bajo mínimo, purgas pendientes y unidades en rojo.
  const alertas = computed(() => {
    const d = datos.value
    if (!d) {
      return []
    }
    const lista: { clave: string, color: string, icono: string, titulo: string, texto: string }[] = []
    const bajos = d.insumos.lista.filter(i => bajoMinimo(i))
    if (d.insumos.bajoMinimo > 0) {
      const n = d.insumos.bajoMinimo
      lista.push({
        clave: 'insumos',
        color: 'warning',
        icono: '$warning',
        titulo: `${n} ${n === 1 ? 'insumo' : 'insumos'} bajo mínimo:`,
        texto: `${unirY(bajos.map(i => `${i.descripcion} (${entero(i.stockActual)} de ${entero(i.stockMinimo)} mínimo)`))}.`,
      })
    }
    for (const p of d.purgasPendientes) {
      lista.push({
        clave: `purga-${p.unidadId}`,
        color: 'warning',
        icono: '$purga',
        titulo: `${p.clave} ${p.equipo}:`,
        texto: `purga pendiente (${p.desde} de ${p.cada} usos).`,
      })
    }
    for (const u of d.ciclo.unidades.filter(x => x.semaforo === 'ROJO')) {
      lista.push({
        clave: `rojo-${u.unidadId}`,
        color: 'error',
        icono: '$error',
        titulo: `${u.clave} ${u.equipo}:`,
        texto: `ciclo en rojo (${u.cicloUsos} de ${u.cicloMax} usos).`,
      })
    }
    return lista
  })

  async function cargar () {
    cargando.value = true
    error.value = ''
    try {
      datos.value = await dashboard.obtener()
    } catch (error_) {
      datos.value = null
      error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Intenta de nuevo.'
    } finally {
      cargando.value = false
      listo.value = true
    }
  }

  onMounted(cargar)
</script>
