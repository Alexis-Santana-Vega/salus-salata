<!--
  Calendario de cirugías (mock: Agenda / AgendaMovil, PortalDoctor / PortalDoctorMovil).
  Móvil: lista agrupada por día. Mes: cuadrícula con chips por día. Día y
  Semana: cuadrícula por hora con un bloque por cirugía de la entrega a la
  devolución. Recibe las cirugías ya filtradas del periodo (usePeriodo); el
  contenido del bloque lo pone la página (slot "bloque").
-->
<template>
  <!-- Móvil: lista agrupada por día -->
  <v-list v-if="mobile" lines="two">
    <template v-for="g in porDia" :key="g.fecha">
      <v-list-subheader>{{ fechaLarga(g.fecha) }}</v-list-subheader>

      <v-list-item
        v-for="c in g.cirugias"
        :key="c.id"
        :subtitle="subtituloLista ? subtituloLista(c) : `${c.procedimiento} · ${c.hospital}`"
        :title="tituloLista ? tituloLista(c) : `${hora(c.entrega)} · ${c.folio}`"
        :to="ruta(c)"
      >
        <template #append>
          <v-chip :color="estado(c.estado).color" :text="estado(c.estado).title" />
        </template>
      </v-list-item>
    </template>
  </v-list>

  <!-- Mes: cuadrícula con chips por cirugía -->
  <v-card-text v-else-if="vista === 'mes'">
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
          <btn-enlace
            :aria-label="`Ver el ${fechaLarga(dia.fecha)}`"
            :class="{ 'text-title-small': dia.fecha === hoy }"
            :color="dia.fecha === hoy ? 'primary' : dia.delMes ? 'on-surface' : 'text-muted'"
            size="small"
            @click="emit('dia', dia.fecha)"
          >
            {{ Number(dia.fecha.slice(8)) }}
          </btn-enlace>

          <v-chip
            v-for="c in dia.cirugias.slice(0, MAX_CHIPS)"
            :key="c.id"
            :aria-label="descripcion(c)"
            class="text-truncate"
            :color="estado(c.estado).color"
            label
            :text="`${hora(c.entrega)} · ${c.folio}`"
            :title="`${c.folio} · ${c.procedimiento} · ${c.hospital}`"
            :to="ruta(c)"
          />

          <btn-enlace
            v-if="dia.cirugias.length > MAX_CHIPS"
            :aria-label="`Ver las ${dia.cirugias.length} cirugías del ${fechaLarga(dia.fecha)}`"
            size="small"
            @click="emit('dia', dia.fecha)"
          >
            +{{ dia.cirugias.length - MAX_CHIPS }}
          </btn-enlace>
        </celda-mes>
      </div>
    </div>
  </v-card-text>

  <!-- Día y Semana: cuadrícula por hora -->
  <v-card-text v-else class="overflow-x-auto">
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
            :class="{ 'text-primary text-title-small': col.fecha === hoy }"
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
                :to="ruta(b.c)"
              >
                <v-card-text class="d-flex flex-column">
                  <slot :c="b.c" name="bloque">
                    <strong class="text-truncate">{{ b.c.folio }} · {{ b.c.procedimiento }}</strong>
                    <span class="text-truncate">{{ b.c.hospital }}</span>
                    <span class="text-truncate">Cirugía {{ horario(b.c.inicio, b.c.fin) }}</span>
                  </slot>
                </v-card-text>
              </bloque-agenda>
            </v-sheet>
          </div>
        </div>
      </div>
    </v-sheet>
  </v-card-text>
</template>

<script lang="ts" setup generic="T extends CirugiaCalendario">
  import type { CirugiaCalendario, Vista } from '@/composables/usePeriodo'
  import { computed } from 'vue'
  import { useDisplay } from 'vuetify'
  import { estado } from '@/services/cirugias'
  import { diaNumero, fechaLarga, hora, horario, hoyISO, minutos, sumarDias } from '@/utils/formato'

  const props = defineProps<{
    vista: Vista
    desde: string // rango pedido (usePeriodo)
    hasta: string
    mes: string // AAAA-MM del mes visible (vista Mes)
    items: T[] // ya filtradas y ordenadas del periodo
    ruta: (c: T) => string
    descripcion: (c: T) => string // texto accesible del bloque o chip
    tituloLista?: (c: T) => string
    subtituloLista?: (c: T) => string
  }>()

  const emit = defineEmits<{ dia: [fecha: string] }>()

  const DIAS = ['lun', 'mar', 'mié', 'jue', 'vie', 'sáb', 'dom']
  const ALTO_HORA = 44 // px por hora en Día y Semana
  const MAX_CHIPS = 3 // cirugías visibles por día en Mes

  const { mobile } = useDisplay()
  const hoy = hoyISO()

  const delDia = (fecha: string) => props.items.filter(c => c.fecha === fecha)

  // Móvil: días con cirugías.
  const porDia = computed(() => [...new Set(props.items.map(c => c.fecha))]
    .map(fecha => ({ fecha, cirugias: delDia(fecha) })))

  // Mes: semanas de lunes a domingo.
  const semanasMes = computed(() => {
    const semanas: { fecha: string, delMes: boolean, cirugias: T[] }[][] = []
    for (let f = props.desde; f <= props.hasta; f = sumarDias(f, 7)) {
      semanas.push(Array.from({ length: 7 }, (_, i) => {
        const fecha = sumarDias(f, i)
        const delMes = fecha.slice(0, 7) === props.mes
        return { fecha, delMes, cirugias: delMes ? delDia(fecha) : [] }
      }))
    }
    return semanas
  })

  // Horas visibles: de 6:00 a 24:00, o desde antes si alguna entrega lo pide.
  const horas = computed(() => {
    let ini = 6
    for (const c of props.items) {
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
    const dias = props.vista === 'dia' ? [props.desde] : Array.from({ length: 7 }, (_, i) => sumarDias(props.desde, i))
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
</script>
