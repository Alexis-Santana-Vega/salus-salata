<!--
  Ficha de equipo (mock: Equipo / EquipoMovil; docs/09 › Mantenimiento y
  semáforo). Resumen por estado, unidades con su ciclo (semáforo), usos y
  próxima reserva; al elegir una unidad, su vida (historial de uso y de
  mantenimiento), sus acciones de servicio y su etiqueta QR (una o todas).
-->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <template v-else>
    <!-- Primera carga: un solo skeleton para la ficha -->
    <v-skeleton-loader v-if="!listo" type="heading, paragraph, table-tbody" />

    <v-fade-transition v-else mode="out-in">
      <estado-vacio
        v-if="error || !f"
        key="error"
        icon="$sinConexion"
        :text="error"
        title="No se pudo cargar el equipo"
      >
        <template #actions>
          <btn-secundario :disabled="cargando" :loading="cargando" prepend-icon="$reintentar" @click="cargar">
            {{ cargando ? 'Cargando' : 'Reintentar' }}
          </btn-secundario>
        </template>
      </estado-vacio>

      <div v-else key="ficha">
        <page-header :subtitulo="`Modelo ${f.equipo.clave} · ${f.equipo.marcaModelo} · ${unidades(f.equipo.numUnidades)}`" :titulo="f.equipo.nombre">
          <template #acciones>
            <btn-secundario prepend-icon="$editar" :to="`/equipos/${f.equipo.id}/editar`">Editar modelo</btn-secundario>

            <btn-secundario
              v-if="f.unidades.length > 0"

              :disabled="!!imprimiendo"
              :loading="imprimiendo === 'todas'"
              prepend-icon="$imprimir"
              @click="imprimirQr(f.unidades, 'todas')"
            >
              {{ imprimiendo === 'todas' ? 'Cargando' : 'Imprimir QR de todas' }}
            </btn-secundario>

            <btn-primario prepend-icon="$agregar" :to="`/equipos/${f.equipo.id}/editar?agregar`">Agregar unidades</btn-primario>
          </template>
        </page-header>

        <v-row>
          <!-- Resumen por estado -->
          <v-col v-for="m in metricas" :key="m.etiqueta" cols="6" md>
            <tarjeta-metrica :color="m.color" :contexto="m.contexto" :etiqueta="m.etiqueta" :valor="m.valor" />
          </v-col>

          <!-- Unidades -->
          <v-col cols="12">
            <v-card>
              <v-card-item title="Unidades" />

              <estado-vacio
                v-if="f.unidades.length === 0"
                icon="$vacio"
                text="Agregue unidades al modelo."
                title="Este equipo aún no tiene unidades"
              >
                <template #actions>
                  <btn-secundario prepend-icon="$agregar" :to="`/equipos/${f.equipo.id}/editar?agregar`">Agregar unidades</btn-secundario>
                </template>
              </estado-vacio>

              <!-- Móvil: tarjetas -->
              <v-card-text v-else-if="mobile" class="d-flex flex-column ga-2">
                <v-card
                  v-for="x in f.unidades"
                  :key="x.id"
                  :aria-pressed="x.id === seleccionId"
                  :color="x.id === seleccionId ? 'primary' : undefined"
                  :variant="x.id === seleccionId ? 'tonal' : undefined"
                  @click="elegir(x.id)"
                >
                  <v-card-item :subtitle="donde(x)" :title="x.clave">
                    <template #append>
                      <v-chip :color="estadoUnidad(x.estado).color" :text="estadoUnidad(x.estado).title" />
                    </template>
                  </v-card-item>

                  <v-card-text class="d-flex align-center ga-2">
                    <v-progress-linear
                      :aria-label="`Ciclo ${x.ciclo.usos} de ${x.ciclo.max}`"
                      :color="colorSemaforo(x.ciclo.semaforo)"
                      :model-value="avanceCiclo(x.ciclo.usos, x.ciclo.max)"
                    />

                    <span class="text-label-medium">{{ x.ciclo.usos }}/{{ x.ciclo.max }}</span>
                  </v-card-text>
                </v-card>
              </v-card-text>

              <!-- Web: tabla -->
              <v-data-table
                v-else
                v-model="seleccionTabla"
                :headers="columnas"
                hide-default-footer
                hover
                item-value="id"
                :items="f.unidades"
                :items-per-page="-1"
                select-strategy="single"
                show-select
                @click:row="(_: Event, fila: { item: UnidadFicha }) => elegir(fila.item.id)"
              >
                <template #[`item.clave`]="{ item }">{{ item.clave }}</template>
                <template #[`item.numSerie`]="{ item }"><dato vacio="" :valor="item.numSerie" /></template>
                <template #[`item.estado`]="{ item }"><v-chip :color="estadoUnidad(item.estado).color" :text="estadoUnidad(item.estado).title" /></template>
                <template #[`item.donde`]="{ item }">{{ donde(item) }}</template>

                <template #[`item.ciclo`]="{ item }">
                  <div class="d-flex align-center ga-2">
                    <v-progress-linear
                      :aria-label="`Ciclo ${item.ciclo.usos} de ${item.ciclo.max}`"
                      :color="colorSemaforo(item.ciclo.semaforo)"
                      :model-value="avanceCiclo(item.ciclo.usos, item.ciclo.max)"
                    />

                    <span class="text-label-medium text-no-wrap">{{ item.ciclo.usos }} / {{ item.ciclo.max }}</span>
                  </div>
                </template>

                <template #[`item.usos`]="{ item }">{{ entero(item.usos) }}</template>

                <template #[`item.reserva`]="{ item }">
                  <btn-enlace v-if="item.proximaReserva" :to="`/cirugias/${item.proximaReserva.cirugiaId}`" @click.stop>
                    {{ reserva(item) }}
                  </btn-enlace>

                  <dato v-else vacio="Sin reserva" />
                </template>
              </v-data-table>
            </v-card>
          </v-col>

          <!-- Unidad elegida -->
          <v-col v-if="u" id="unidad-elegida" cols="12" md="8">
            <v-card>
              <v-card-item :title="`Unidad ${u.clave}`">
                <template #append>
                  <v-chip :color="estadoUnidad(u.estado).color" :text="estadoUnidad(u.estado).title" />
                </template>
              </v-card-item>

              <v-card-text class="d-flex flex-column ga-4">
                <v-alert
                  v-if="u.servicio.estado !== 'ACTIVA'"
                  :color="u.servicio.estado === 'FUERA' ? 'error' : 'warning'"
                  :icon="u.servicio.estado === 'FUERA' ? '$fueraServicio' : '$enviarMantenimiento'"
                  :text="u.servicio.motivo ? `Motivo: ${u.servicio.motivo}` : undefined"
                  :title="textoServicio(u)"
                />

                <v-row>
                  <v-col cols="12" sm="6">
                    <div class="d-flex justify-space-between ga-2">
                      <span class="text-title-small">Ciclo actual</span>
                      <span class="text-body-medium text-text-muted">{{ u.ciclo.usos }} / {{ u.ciclo.max }}</span>
                    </div>

                    <v-progress-linear
                      :aria-label="`Ciclo ${u.ciclo.usos} de ${u.ciclo.max}`"
                      :color="colorSemaforo(u.ciclo.semaforo)"
                      :model-value="avanceCiclo(u.ciclo.usos, u.ciclo.max)"
                    />
                  </v-col>

                  <v-col v-for="d in datosUnidad" :key="d.etiqueta" cols="6" sm="3">
                    <p class="text-body-small text-text-muted">{{ d.etiqueta }}</p>
                    <p class="text-title-small"><dato :valor="d.valor" /></p>
                  </v-col>

                  <v-col v-if="u.purga" class="d-flex flex-wrap align-center ga-2" cols="12">
                    <span class="text-body-medium">Purga: <strong>{{ u.purga.desde }} de {{ u.purga.cada }} usos</strong></span>
                    <v-chip v-if="u.purga.pendiente" color="warning" prepend-icon="$purga" text="Purga pendiente" />
                  </v-col>
                </v-row>
              </v-card-text>

              <!-- Acciones de servicio -->
              <v-card-actions class="flex-wrap">
                <template v-if="u.servicio.estado !== 'FUERA'">
                  <btn-secundario :disabled="regresando" prepend-icon="$registrarMantenimiento" @click="abrir('registrar')">Registrar mantenimiento</btn-secundario>
                </template>

                <template v-if="u.servicio.estado === 'ACTIVA'">
                  <btn-secundario v-if="f.equipo.requierePurga" prepend-icon="$purga" @click="abrir('purga')">Purgar ahora</btn-secundario>
                  <btn-secundario prepend-icon="$enviarMantenimiento" @click="abrir('envio')">Enviar a mantenimiento</btn-secundario>
                  <btn-secundario color="error" prepend-icon="$fueraServicio" @click="abrir('fuera')">Fuera de servicio</btn-secundario>
                </template>

                <btn-secundario
                  v-else
                  :disabled="regresando"
                  :loading="regresando"
                  prepend-icon="$regresarServicio"
                  @click="regresar"
                >
                  {{ regresando ? 'Cargando' : 'Regresar a servicio' }}
                </btn-secundario>

                <btn-secundario
                  :disabled="!!imprimiendo"
                  :loading="imprimiendo === 'una'"
                  prepend-icon="$qr"
                  @click="imprimirQr([u], 'una')"
                >
                  {{ imprimiendo === 'una' ? 'Cargando' : 'Imprimir QR' }}
                </btn-secundario>
              </v-card-actions>

              <v-divider />

              <!-- Historiales -->
              <v-tabs v-model="pestana" aria-label="Historiales de la unidad">
                <v-tab text="Historial de uso" value="uso" />
                <v-tab text="Historial de mantenimiento" value="mantenimiento" />
              </v-tabs>

              <v-divider />

              <v-tabs-window v-model="pestana">
                <v-tabs-window-item value="uso">
                  <v-skeleton-loader v-if="cargandoUsos" type="list-item-two-line@3" />

                  <estado-vacio v-else-if="errorUsos" icon="$sinConexion" :text="errorUsos" title="No se pudo cargar la información">
                    <btn-secundario prepend-icon="$reintentar" @click="cargarHistoriales">Reintentar</btn-secundario>
                  </estado-vacio>

                  <estado-vacio v-else-if="usos.length === 0" icon="$cirugias" title="Sin cirugías" />

                  <v-list v-else lines="two">
                    <v-list-item
                      v-for="h in usos"
                      :key="h.cirugiaId"
                      :subtitle="[fechaCorta(h.fecha), nombreRef(h.doctor), `${entero(h.horas)} h`].filter(Boolean).join(' · ')"
                      :title="[h.folio, nombreRef(h.hospital)].filter(Boolean).join(' · ')"
                      :to="`/cirugias/${h.cirugiaId}`"
                    >
                      <template #append>
                        <v-chip :color="estadoCirugia(h.estado).color" :text="estadoCirugia(h.estado).title" />
                      </template>
                    </v-list-item>
                  </v-list>
                </v-tabs-window-item>

                <v-tabs-window-item value="mantenimiento">
                  <v-skeleton-loader v-if="cargandoMantenimientos" type="list-item-three-line@3" />

                  <estado-vacio v-else-if="errorMantenimientos" icon="$sinConexion" :text="errorMantenimientos" title="No se pudo cargar la información">
                    <btn-secundario prepend-icon="$reintentar" @click="cargarHistoriales">Reintentar</btn-secundario>
                  </estado-vacio>

                  <estado-vacio v-else-if="mantenimientos.length === 0" icon="$enviarMantenimiento" title="Sin mantenimientos" />

                  <v-list v-else lines="three">
                    <v-list-item
                      v-for="m in mantenimientos"
                      :key="m.id"
                      :subtitle="detalleMantenimiento(m)"
                      :title="`${tipoMantenimiento(m.tipo)} · ${fechaCorta(m.fecha)}`"
                    >
                      <template v-if="m.costo != null" #append>
                        <span class="text-body-medium">{{ moneda(m.costo) }}</span>
                      </template>
                    </v-list-item>
                  </v-list>
                </v-tabs-window-item>
              </v-tabs-window>
            </v-card>
          </v-col>

          <!-- Modelo -->
          <v-col cols="12" :md="u ? 4 : 12">
            <v-card>
              <v-card-item title="Modelo" />

              <v-card-text>
                <v-row>
                  <v-col v-for="d in datosModelo" :key="d.etiqueta" cols="12">
                    <p class="text-body-small text-text-muted">{{ d.etiqueta }}</p>
                    <p class="text-body-medium text-pre-wrap"><dato :valor="d.valor" /></p>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>

          <!-- Línea de tiempo por unidad (petición propia, con su skeleton) -->
          <v-col v-if="f.unidades.length > 0" cols="12">
            <linea-tiempo-equipo :equipo-id="f.equipo.id" />
          </v-col>
        </v-row>

        <dialogo-unidad
          v-if="u"
          v-model="dialogoAbierto"
          :equipo="f.equipo"
          :modo="modo"
          :unidad="u"
          @hecho="recargar"
        />

        <etiquetas-qr ref="etiquetas" />
      </div>
    </v-fade-transition>
  </template>
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import { computed, nextTick, onMounted, ref, shallowRef, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import { useDisplay, useGoTo } from 'vuetify'
  import Dato from '@/components/Dato.vue'
  import DialogoUnidad from '@/components/DialogoUnidad.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import EtiquetasQr from '@/components/EtiquetasQr.vue'
  import LineaTiempoEquipo from '@/components/LineaTiempoEquipo.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import TarjetaMetrica from '@/components/TarjetaMetrica.vue'
  import { ApiError, type CodigoError, codigoPagina } from '@/services/api'
  import { estado as estadoCirugia } from '@/services/cirugias'
  import { dondeEsta, estadoUnidad } from '@/services/disponibilidad'
  import {
    avanceCiclo, colorSemaforo, type Ficha, mantenimiento, type Mantenimiento, type ModoDialogo, nombreRef,
    tipoMantenimiento, type UnidadFicha, type UsoUnidad,
  } from '@/services/equipos'
  import { useAvisosStore } from '@/stores/avisos'
  import { entero, fecha, fechaHora, moneda, unidades } from '@/utils/formato'

  const route = useRoute()
  const { mobile } = useDisplay()
  const goTo = useGoTo()
  const avisos = useAvisosStore()
  const id = computed(() => route.params.id as string)

  const columnas: DataTableHeader<UnidadFicha>[] = [
    { key: 'clave', title: 'Unidad', sortable: true },
    { key: 'numSerie', title: 'Serie', sortable: false },
    { key: 'estado', title: 'Estado', sortable: false },
    { key: 'donde', title: 'Dónde está', sortable: false },
    { key: 'ciclo', title: 'Ciclo', sortable: false, minWidth: 160 },
    { key: 'usos', title: 'Usos totales', sortable: true, align: 'end' },
    { key: 'reserva', title: 'Próxima reserva', sortable: false },
  ]

  // Ficha
  const f = shallowRef<Ficha | null>(null)
  const cargando = ref(false)
  const listo = ref(false)
  const error = ref('')
  const codigoError = ref<CodigoError | null>(null) // 404/403/500/503 al cargar
  const proveedor = ref('') // nombre del proveedor del modelo

  async function cargar () {
    cargando.value = true
    error.value = ''
    codigoError.value = null
    try {
      const ficha = await mantenimiento.ficha(id.value)
      f.value = ficha
      proveedor.value = ficha.equipo.proveedor?.nombre ?? 'Sin proveedor'
      // Se conserva la unidad elegida si sigue; si no, la primera.
      if (!f.value.unidades.some(x => x.id === seleccionId.value)) {
        seleccionId.value = f.value.unidades[0]?.id ?? null
      }
    } catch (error_) {
      codigoError.value = codigoPagina(error_)
      if (!codigoError.value) {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      cargando.value = false
      listo.value = true
    }
  }
  onMounted(cargar)

  // Fechas de negocio ("AAAA-MM-DD") o instantes: se toma solo el día.
  const fechaCorta = (s: string | null | undefined) => (s ? fecha(s.slice(0, 10)) : '')

  function claves (estados: string[]) {
    return (f.value?.unidades ?? []).filter(x => estados.includes(x.estado)).map(x => x.clave)
  }
  // Contexto de la métrica: las claves si son pocas.
  const contexto = (c: string[], porDefecto: string) => (c.length > 0 && c.length <= 2 ? c.join(', ') : porDefecto)

  const metricas = computed(() => {
    if (!f.value) {
      return []
    }
    const r = f.value.resumen
    const lista: { etiqueta: string, valor: number | string, color: string, contexto: string }[] = [
      { etiqueta: 'Disponibles', valor: r.disponibles, color: 'success', contexto: contexto(claves(['DISPONIBLE', 'RESERVADO']), 'en almacén') },
      { etiqueta: 'En uso', valor: r.enUso, color: 'info', contexto: contexto(claves(['EN_TRANSITO', 'EN_HOSPITAL']), 'en tránsito o en hospital') },
      { etiqueta: 'Mantenimiento', valor: r.mantenimiento, color: 'warning', contexto: contexto(claves(['MANTENIMIENTO']), 'en servicio técnico') },
    ]
    if (r.fuera > 0) {
      lista.push({ etiqueta: 'Fuera de servicio', valor: r.fuera, color: 'error', contexto: contexto(claves(['FUERA']), 'no se asignan') })
    }
    lista.push({
      etiqueta: 'Costo de renta',
      valor: moneda(f.value.equipo.costoHora),
      color: 'surface-variant',
      contexto: f.value.equipo.numUnidades > 1 ? `por hora · igual en las ${f.value.equipo.numUnidades}` : 'por hora',
    })
    return lista
  })

  function donde (x: UnidadFicha) {
    const lugar = dondeEsta(x.estado, x.hospital)
    return x.cirugiaActual ? `${lugar} · ${x.cirugiaActual.folio}` : lugar
  }
  const reserva = (x: UnidadFicha) => (x.proximaReserva ? `${x.proximaReserva.folio} · ${fechaHora(x.proximaReserva.entrega)}` : '')

  // Unidad elegida
  const seleccionId = ref<string | null>(null)
  const u = computed(() => f.value?.unidades.find(x => x.id === seleccionId.value) ?? null)
  const seleccionTabla = computed({
    get: () => (seleccionId.value ? [seleccionId.value] : []),
    set: (v: string[]) => {
      if (v[0]) {
        seleccionId.value = v[0]
      }
    },
  })

  async function elegir (unidadId: string) {
    seleccionId.value = unidadId
    if (mobile.value) {
      await nextTick()
      goTo('#unidad-elegida')
    }
  }

  function textoServicio (x: UnidadFicha) {
    const s = x.servicio
    if (s.estado === 'MANTENIMIENTO') {
      return [
        s.desde ? `En mantenimiento desde ${fechaCorta(s.desde)}` : 'En mantenimiento',
        s.regresoEstimado ? `regreso estimado ${fechaCorta(s.regresoEstimado)}` : '',
      ].filter(Boolean).join(' · ')
    }
    return s.desde ? `Fuera de servicio desde ${fechaCorta(s.desde)}` : 'Fuera de servicio'
  }

  const datosUnidad = computed(() => {
    const x = u.value
    if (!x) {
      return []
    }
    const m = x.ultimoMantenimiento
    return [
      { etiqueta: 'Dónde está', valor: donde(x) },
      { etiqueta: 'Último mantenimiento', valor: m ? `${tipoMantenimiento(m.tipo)} · ${fechaCorta(m.fecha)} · uso n.º ${entero(m.usoNumero)}` : 'Sin mantenimientos' },
      { etiqueta: 'Serie', valor: x.numSerie },
      { etiqueta: 'Usos totales', valor: entero(x.usos) },
      { etiqueta: 'Alta', valor: fechaCorta(x.fechaAlta) },
      { etiqueta: 'Próxima reserva', valor: reserva(x) || 'Sin reservas' },
    ]
  })

  const datosModelo = computed(() => {
    const e = f.value?.equipo
    if (!e) {
      return []
    }
    return [
      { etiqueta: 'Marca / modelo', valor: e.marcaModelo },
      ...(proveedor.value ? [{ etiqueta: 'Proveedor', valor: proveedor.value }] : []),
      { etiqueta: 'Costo de renta', valor: `${moneda(e.costoHora)} por hora` },
      { etiqueta: 'Límite de ciclo', valor: `${entero(e.cicloMax)} usos por unidad` },
      { etiqueta: 'Purga', valor: e.requierePurga && e.purgaCada ? `Cada ${entero(e.purgaCada)} usos` : 'No requiere' },
      { etiqueta: 'Notas', valor: e.notas || 'Sin notas' },
    ]
  })

  // Historiales de la unidad elegida: peticiones propias, cada una con su skeleton.
  const pestana = ref('uso')
  const usos = shallowRef<UsoUnidad[]>([])
  const cargandoUsos = ref(false)
  const errorUsos = ref('')
  const mantenimientos = shallowRef<Mantenimiento[]>([])
  const cargandoMantenimientos = ref(false)
  const errorMantenimientos = ref('')
  let turno = 0

  async function cargarHistoriales () {
    const unidadId = seleccionId.value
    const mio = ++turno
    if (!unidadId) {
      usos.value = []
      mantenimientos.value = []
      return
    }
    cargandoUsos.value = true
    cargandoMantenimientos.value = true
    errorUsos.value = ''
    errorMantenimientos.value = ''
    const amigable = (e: unknown) => (e instanceof ApiError ? e.mensaje : 'Algo salió mal. Reintente.')
    await Promise.all([
      mantenimiento.usos(unidadId)
        .then(r => mio === turno && (usos.value = r))
        .catch(error_ => mio === turno && (errorUsos.value = amigable(error_)))
        .finally(() => mio === turno && (cargandoUsos.value = false)),
      mantenimiento.historial(unidadId)
        .then(r => mio === turno && (mantenimientos.value = r))
        .catch(error_ => mio === turno && (errorMantenimientos.value = amigable(error_)))
        .finally(() => mio === turno && (cargandoMantenimientos.value = false)),
    ])
  }
  watch(seleccionId, cargarHistoriales)

  function detalleMantenimiento (m: Mantenimiento) {
    return [`Uso n.º ${entero(m.usoNumero)}`, m.responsable, m.notas].filter(Boolean).join(' · ')
  }

  // Acciones de servicio
  const dialogoAbierto = ref(false)
  const modo = ref<ModoDialogo>('registrar')

  function abrir (m: ModoDialogo) {
    modo.value = m
    dialogoAbierto.value = true
  }

  async function recargar () {
    await cargar()
    await cargarHistoriales()
  }

  // Etiquetas QR (contenido: la clave) de una unidad o de todas, listas para imprimir.
  const etiquetas = ref<InstanceType<typeof EtiquetasQr>>()
  const imprimiendo = ref<'una' | 'todas' | null>(null)

  async function imprimirQr (lista: UnidadFicha[], cuales: 'una' | 'todas') {
    if (!f.value || imprimiendo.value) {
      return
    }
    imprimiendo.value = cuales
    try {
      await etiquetas.value?.imprimir(lista.map(x => ({ clave: x.clave, nombre: f.value!.equipo.nombre, serie: x.numSerie })))
    } catch {
      avisos.error('No se pudieron generar las etiquetas. Reintente.')
    } finally {
      imprimiendo.value = null
    }
  }

  const regresando = ref(false)
  async function regresar () {
    if (!u.value) {
      return
    }
    regresando.value = true
    try {
      await mantenimiento.regresar(u.value.id)
      avisos.exito(`${u.value.clave} regresó a servicio`)
      await recargar()
    } catch (error_) {
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.')
    } finally {
      regresando.value = false
    }
  }
</script>
