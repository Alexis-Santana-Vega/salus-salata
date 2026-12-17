<!--
  Reportes por periodo (RF-91; docs/09 › Línea de tiempo y reportes). Sin
  mock: sigue el estilo del dashboard y de las tablas existentes. Periodo por
  defecto el mes en curso (anterior / siguiente) o un rango propio. Un solo
  GET y un solo skeleton: métricas del periodo, uso por equipo (modelo y sus
  unidades), cirugías por hospital y por doctor (por estado; canceladas
  aparte) y cotización, gastos y ganancia por cirugía. Las tablas se
  desplazan a lo ancho en móvil.
-->
<template>
  <page-header titulo="Reportes" />

  <v-row>
    <!-- Periodo -->
    <v-col cols="12">
      <div class="d-flex flex-wrap align-center ga-2">
        <btn-icono aria-label="Mes anterior" icon="$diaAnterior" @click="moverMes(-1)" />
        <span class="text-title-medium">{{ textoPeriodo }}</span>
        <btn-icono aria-label="Mes siguiente" icon="$diaSiguiente" @click="moverMes(1)" />
        <btn-secundario v-if="!esMesActual" @click="irAMesActual">Mes en curso</btn-secundario>
        <v-spacer />

        <component :is="mobile ? VDialog : VMenu" v-model="rangoAbierto" v-bind="propsRango">
          <template #activator="{ props: activador }">
            <btn-secundario v-bind="activador" prepend-icon="$filtros">Rango</btn-secundario>
          </template>

          <v-card>
            <v-card-item>
              <v-card-title>Rango</v-card-title>

              <template #append>
                <btn-icono aria-label="Cerrar" icon="$close" @click="rangoAbierto = false" />
              </template>
            </v-card-item>

            <v-card-text>
              <v-form :id="idRango" ref="formRango" @submit.prevent="aplicar">
                <v-row>
                  <v-col cols="6">
                    <campo-fecha v-model="borrador.desde" label="Desde *" :rules="[requerido]" />
                  </v-col>

                  <v-col cols="6">
                    <campo-fecha
                      v-model="borrador.hasta"
                      label="Hasta *"
                      :rules="[requerido, fechaDesde(() => borrador.desde, 'No puede ser antes de “Desde”')]"
                    />
                  </v-col>
                </v-row>
              </v-form>
            </v-card-text>

            <v-card-actions>
              <v-spacer />
              <btn-secundario @click="rangoAbierto = false">Cancelar</btn-secundario>
              <btn-primario :form="idRango" type="submit">Aplicar</btn-primario>
            </v-card-actions>
          </v-card>
        </component>
      </div>
    </v-col>

    <v-col cols="12">
      <v-skeleton-loader v-if="cargando" type="card, table-tbody" />

      <v-fade-transition v-else mode="out-in">
        <estado-vacio
          v-if="error || !r"
          key="error"
          icon="$sinConexion"
          :text="error"
          title="No se pudieron cargar los reportes"
        >
          <template #actions>
            <btn-secundario prepend-icon="$reintentar" @click="cargar">Reintentar</btn-secundario>
          </template>
        </estado-vacio>

        <v-row v-else :key="`${r.desde}-${r.hasta}`">
          <!-- Métricas del periodo -->
          <v-col v-for="m in metricas" :key="m.etiqueta" cols="6" md="3">
            <tarjeta-metrica :color="m.color" :contexto="m.contexto" :etiqueta="m.etiqueta" :valor="m.valor" />
          </v-col>

          <!-- Uso por equipo -->
          <v-col cols="12">
            <v-card>
              <v-card-item title="Uso por equipo" />

              <estado-vacio v-if="r.usoEquipo.length === 0" icon="$vacio" sin-padding title="Sin equipos" />

              <v-table v-else>
                <thead>
                  <tr>
                    <th>Equipo</th>
                    <th class="text-end">Cirugías</th>
                    <th class="text-end">Usos</th>
                    <th class="text-end">Horas rentadas</th>
                  </tr>
                </thead>

                <tbody>
                  <template v-for="m in r.usoEquipo" :key="m.equipoId">
                    <tr>
                      <td class="text-title-small text-no-wrap">{{ m.clave }} · {{ m.nombre }}</td>
                      <td class="text-end">{{ entero(m.cirugias) }}</td>
                      <td class="text-end">{{ entero(m.usos) }}</td>
                      <td class="text-end text-no-wrap">{{ horas(m.horas) }}</td>
                    </tr>

                    <tr v-for="u in m.unidades" :key="u.unidadId">
                      <td class="text-body-small text-text-muted text-no-wrap">Unidad {{ u.clave }}</td>
                      <td />
                      <td class="text-end text-body-small">{{ entero(u.usos) }}</td>
                      <td class="text-end text-body-small text-no-wrap">{{ horas(u.horas) }}</td>
                    </tr>
                  </template>
                </tbody>
              </v-table>
            </v-card>
          </v-col>

          <!-- Cirugías por hospital y por doctor -->
          <v-col cols="12">
            <v-card>
              <v-card-item title="Cirugías por estado" />

              <v-tabs v-model="agrupar" aria-label="Agrupar cirugías">
                <v-tab text="Por hospital" value="hospital" />
                <v-tab text="Por doctor" value="doctor" />
              </v-tabs>

              <v-divider />

              <estado-vacio v-if="grupos.length === 0" icon="$vacio" sin-padding title="Sin cirugías en el periodo" />

              <v-table v-else>
                <thead>
                  <tr>
                    <th>{{ agrupar === 'hospital' ? 'Hospital' : 'Doctor' }}</th>
                    <th v-for="e in ESTADOS_TOTAL" :key="e.value" class="text-end text-no-wrap">{{ e.title }}</th>
                    <th class="text-end">Total</th>
                    <th class="text-end">Canceladas</th>
                  </tr>
                </thead>

                <tbody>
                  <tr v-for="g in grupos" :key="g.id">
                    <td class="text-title-small text-no-wrap">{{ g.nombre }}</td>
                    <td v-for="e in ESTADOS_TOTAL" :key="e.value" class="text-end">{{ entero(g.porEstado[e.value] ?? 0) }}</td>
                    <td class="text-end text-title-small">{{ entero(g.total) }}</td>
                    <td class="text-end text-text-muted">{{ entero(g.canceladas) }}</td>
                  </tr>
                </tbody>
              </v-table>
            </v-card>
          </v-col>

          <!-- Cotización, gastos y ganancia -->
          <v-col cols="12">
            <v-card>
              <v-card-item title="Cotización, gastos y ganancia" />

              <estado-vacio
                v-if="r.economico.porCirugia.length === 0"
                icon="$vacio"
                sin-padding
                title="Sin cirugías en el periodo"
              />

              <v-table v-else>
                <thead>
                  <tr>
                    <th>Cirugía</th>
                    <th>Fecha</th>
                    <th>Hospital</th>
                    <th>Estado</th>
                    <th class="text-end">Cotización</th>
                    <th class="text-end">Gastos</th>
                    <th class="text-end">Ganancia</th>
                  </tr>
                </thead>

                <tbody>
                  <tr v-for="c in r.economico.porCirugia" :key="c.cirugiaId">
                    <td class="text-no-wrap">
                      <btn-enlace :to="`/cirugias/${c.cirugiaId}`">{{ c.folio }}</btn-enlace>
                    </td>

                    <td class="text-no-wrap">{{ fecha(c.fecha) }}</td>
                    <td class="text-no-wrap">{{ c.hospital }}</td>
                    <td><v-chip :color="estado(c.estado).color" :text="estado(c.estado).title" /></td>
                    <td class="text-end text-no-wrap">{{ moneda(c.cotizacion) }}</td>
                    <td class="text-end text-no-wrap">{{ moneda(c.gastos) }}</td>

                    <td class="text-end text-no-wrap">
                      <span class="text-title-small">{{ moneda(c.ganancia) }}</span>
                      <p class="text-body-small text-text-muted">{{ c.tipo === 'NETA' ? 'Neta' : 'Estimada' }}</p>
                    </td>
                  </tr>

                  <tr>
                    <td class="text-title-small" colspan="4">Total del periodo</td>
                    <td class="text-end text-title-small text-no-wrap">{{ moneda(r.economico.cotizacion) }}</td>
                    <td class="text-end text-title-small text-no-wrap">{{ moneda(r.economico.gastos) }}</td>
                    <td class="text-end text-title-small text-no-wrap">{{ moneda(r.economico.ganancia) }}</td>
                  </tr>
                </tbody>
              </v-table>
            </v-card>
          </v-col>
        </v-row>
      </v-fade-transition>
    </v-col>
  </v-row>
</template>

<script lang="ts" setup>
  import type { Reporte } from '@/services/reportes'
  import type { VForm } from 'vuetify/components'
  import { computed, reactive, ref, shallowRef, useId, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import { VDialog, VMenu } from 'vuetify/components'
  import CampoFecha from '@/components/CampoFecha.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import TarjetaMetrica from '@/components/TarjetaMetrica.vue'
  import { ApiError } from '@/services/api'
  import { estado, ESTADOS } from '@/services/cirugias'
  import { reportes } from '@/services/reportes'
  import { entero, fecha, finDeMes, hoyISO, mesAnio, moneda, periodo } from '@/utils/formato'
  import { fechaDesde, requerido } from '@/utils/rules'

  const { mobile } = useDisplay()
  const ESTADOS_TOTAL = ESTADOS.filter(e => e.value !== 'CANCELADA')

  // Periodo: por defecto el mes en curso; con "Rango", uno propio.
  const hoy = hoyISO()
  const mesDe = (iso: string) => ({ desde: `${iso.slice(0, 7)}-01`, hasta: finDeMes(iso) })
  const filtros = reactive(mesDe(hoy))
  const borrador = reactive(mesDe(hoy))

  const esMes = computed(() => {
    const m = mesDe(filtros.desde)
    return filtros.desde === m.desde && filtros.hasta === m.hasta
  })
  const esMesActual = computed(() => esMes.value && filtros.desde === mesDe(hoy).desde)
  const textoPeriodo = computed(() => (esMes.value ? mesAnio(filtros.desde) : periodo(filtros.desde, filtros.hasta)))

  function moverMes (paso: number) {
    const d = new Date(`${filtros.desde.slice(0, 7)}-01T00:00:00Z`)
    d.setUTCMonth(d.getUTCMonth() + paso)
    Object.assign(filtros, mesDe(d.toISOString().slice(0, 10)))
  }

  function irAMesActual () {
    Object.assign(filtros, mesDe(hoy))
  }

  const rangoAbierto = ref(false)
  const formRango = ref<VForm>()
  const idRango = `rango-${useId()}`
  const propsRango = computed(() => (mobile.value
    ? { fullscreen: true }
    : { closeOnContentClick: false, location: 'bottom end' as const, width: 400 }))

  watch(rangoAbierto, abierto => {
    if (abierto) {
      Object.assign(borrador, filtros)
    }
  })

  async function aplicar () {
    const { valid } = await formRango.value!.validate()
    if (!valid) {
      return
    }
    Object.assign(filtros, borrador)
    rangoAbierto.value = false
  }

  // Reporte
  const r = shallowRef<Reporte | null>(null)
  const cargando = ref(true)
  const error = ref('')
  let turno = 0

  async function cargar () {
    const mio = ++turno
    cargando.value = true
    error.value = ''
    try {
      const x = await reportes.resumen(filtros.desde, filtros.hasta)
      if (mio === turno) {
        r.value = x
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
  watch(() => [filtros.desde, filtros.hasta], cargar, { immediate: true })

  const horas = (h: number) => `${entero(h)} h`

  const metricas = computed(() => {
    if (!r.value) {
      return []
    }
    const c = r.value.cirugias
    const e = r.value.economico
    return [
      { etiqueta: 'Cirugías', valor: entero(c.total), color: 'primary', contexto: `${entero(c.canceladas)} ${c.canceladas === 1 ? 'cancelada' : 'canceladas'}` },
      { etiqueta: 'Cotización', valor: moneda(e.cotizacion), color: 'info', contexto: `${entero(e.netas)} finales · ${entero(e.estimadas)} iniciales` },
      { etiqueta: 'Gastos', valor: moneda(e.gastos), color: 'warning', contexto: `${moneda(e.cobrables)} cobrables` },
      { etiqueta: 'Ganancia', valor: moneda(e.ganancia), color: 'success', contexto: e.estimadas > 0 ? 'estimada' : 'neta' },
    ]
  })

  const agrupar = ref<'hospital' | 'doctor'>('hospital')
  const grupos = computed(() => (agrupar.value === 'hospital' ? r.value?.porHospital : r.value?.porDoctor) ?? [])
</script>
