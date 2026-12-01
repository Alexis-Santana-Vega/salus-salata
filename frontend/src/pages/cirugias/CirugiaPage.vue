<!--
  Ficha de cirugía (mock: Ficha / FichaMovil): información, hospital, equipo
  con su unidad (y hora de entregado / devuelto), insumos (con retornadas y
  cobradas tras la devolución), entrega y devolución, y cotización inicial y
  final. La acción principal cambia según el estado (Fase 3); en móvil va fija
  abajo. Gastos y resumen económico: Fase 7. Historial: Fase 9.
-->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <template v-else>
    <v-skeleton-loader v-if="cargando" type="heading, text, card, card" />

    <estado-vacio
      v-else-if="error || !c"
      icon="$sinConexion"
      pagina
      :text="error"
      title="No se pudo cargar la cirugía"
    >
      <template #actions>
        <v-btn prepend-icon="$reintentar" @click="cargar">Reintentar</v-btn>
      </template>
    </estado-vacio>

    <template v-else>
      <page-header
        :subtitulo="`${c.doctor.nombre} · ${c.hospital.nombre} · ${fechaLarga(c.fecha)}, ${horario(c.inicio, c.fin)}`"
        :titulo="`${c.folio} · ${c.procedimiento.nombre}`"
      >
        <template #acciones>
          <div class="d-flex flex-column flex-sm-row align-sm-center ga-2">
            <v-chip :color="estado(c.estado).color" :text="estado(c.estado).title" />

            <template v-if="c.estado === 'PROGRAMADA'">
              <v-btn prepend-icon="$reprogramar" :to="`/cirugias/${c.id}/editar`">Reprogramar</v-btn>
              <v-btn color="error" prepend-icon="$cancelarCirugia" @click="cancelarAbierto = true">Cancelar cirugía</v-btn>
            </template>

            <btn-primario
              v-if="principal && !mobile"
              :disabled="trabajando"
              :loading="trabajando"
              :prepend-icon="principal.icono"
              @click="ejecutar"
            >
              {{ trabajando ? 'Cargando' : principal.texto }}
            </btn-primario>
          </div>
        </template>
      </page-header>

      <v-row>
        <!-- Información -->
        <v-col cols="12" md="7">
          <v-card class="h-100">
            <v-card-item>
              <h2 class="text-title-large">Información de la cirugía</h2>
            </v-card-item>

            <v-list lines="two">
              <v-list-item v-for="d in informacion" :key="d.etiqueta">
                <v-list-item-subtitle>{{ d.etiqueta }}</v-list-item-subtitle>
                <v-list-item-title class="text-wrap"><dato :valor="d.valor" /></v-list-item-title>
              </v-list-item>
            </v-list>
          </v-card>
        </v-col>

        <!-- Hospital -->
        <v-col cols="12" md="5">
          <v-card class="h-100">
            <v-card-item>
              <template #prepend>
                <v-avatar color="primary" icon="$hospital" variant="tonal" />
              </template>

              <div class="d-flex flex-wrap align-center ga-2">
                <h2 class="text-title-large">{{ c.hospital.nombre }}</h2>
                <v-chip :text="c.hospital.clave" />
              </div>
            </v-card-item>

            <v-list lines="two">
              <v-list-item prepend-icon="$ubicacion">
                <v-list-item-subtitle>Dirección</v-list-item-subtitle>
                <v-list-item-title class="text-wrap">{{ textoDireccion(c.hospital.direccion) || 'Sin dirección registrada' }}</v-list-item-title>
              </v-list-item>

              <v-list-item prepend-icon="$usuario">
                <v-list-item-subtitle>Contacto</v-list-item-subtitle>
                <v-list-item-title class="text-wrap">{{ textoContacto(c.hospital.contacto) || 'Sin contacto registrado' }}</v-list-item-title>
              </v-list-item>
            </v-list>
          </v-card>
        </v-col>

        <!-- Equipo -->
        <v-col cols="12" md="6">
          <v-card class="h-100">
            <v-card-item>
              <div class="d-flex flex-wrap align-center ga-2">
                <h2 class="text-title-large">Equipo</h2>
                <v-chip color="primary" :text="unidades(c.equipos.length)" />
              </div>
            </v-card-item>

            <v-card-text v-if="c.equipos.length === 0">
              <estado-vacio icon="$equipo" sin-padding title="Sin equipo" />
            </v-card-text>

            <v-table v-else>
              <thead>
                <tr>
                  <th>Unidad</th>
                  <th>Equipo</th>

                  <template v-if="conMovimientos">
                    <th>Entregado</th>
                    <th>Devuelto</th>
                  </template>
                </tr>
              </thead>

              <tbody>
                <tr v-for="e in c.equipos" :key="e.id">
                  <td>
                    <span v-if="e.unidadClave" class="text-title-small">{{ e.unidadClave }}</span>
                    <v-chip v-else color="error" text="Sin unidad" />
                  </td>

                  <td>{{ e.nombre }} <span class="text-text-muted">· {{ e.clave }}</span></td>

                  <template v-if="conMovimientos">
                    <td><dato vacio="Sin registro" :valor="e.entregadoEn ? horaDe(e.entregadoEn) : ''" /></td>
                    <td><dato vacio="Sin registro" :valor="e.devueltoEn ? horaDe(e.devueltoEn) : ''" /></td>
                  </template>
                </tr>
              </tbody>
            </v-table>
          </v-card>
        </v-col>

        <!-- Insumos -->
        <v-col cols="12" md="6">
          <v-card class="h-100">
            <v-card-item>
              <div class="d-flex flex-wrap align-center ga-2">
                <h2 class="text-title-large">Insumos</h2>
                <v-chip color="primary" :text="piezas(totalPiezas)" />
              </div>
            </v-card-item>

            <v-card-text v-if="c.insumos.length === 0">
              <estado-vacio icon="$insumos" sin-padding title="Sin insumos" />
            </v-card-text>

            <!-- Con la devolución confirmada: llevadas, retornadas y las que se cobran -->
            <v-table v-else-if="conDevolucion">
              <thead>
                <tr>
                  <th>Insumo</th>
                  <th class="text-end">Llevadas</th>
                  <th class="text-end">Retornadas</th>
                  <th class="text-end">Se cobran</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="n in c.insumos" :key="n.insumoId">
                  <td>{{ n.descripcion }} <span class="text-text-muted">· {{ n.clave }}</span></td>
                  <td class="text-end">{{ entero(n.piezas) }}</td>
                  <td class="text-end">{{ entero(n.retornados ?? 0) }}</td>
                  <td class="text-end text-title-small">{{ entero(consumidas(n)) }}</td>
                </tr>

                <tr>
                  <td class="text-title-small">Total</td>
                  <td class="text-end text-title-small">{{ entero(totalPiezas) }}</td>
                  <td class="text-end text-title-small">{{ entero(totalRetornadas) }}</td>
                  <td class="text-end text-title-small">{{ entero(totalPiezas - totalRetornadas) }}</td>
                </tr>
              </tbody>
            </v-table>

            <v-table v-else>
              <thead>
                <tr>
                  <th>Insumo</th>
                  <th class="text-end">Piezas</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="n in c.insumos" :key="n.insumoId">
                  <td>{{ n.descripcion }} <span class="text-text-muted">· {{ n.clave }}</span></td>
                  <td class="text-end">{{ entero(n.piezas) }}</td>
                </tr>

                <tr>
                  <td class="text-title-small">Total</td>
                  <td class="text-end text-title-small">{{ entero(totalPiezas) }}</td>
                </tr>
              </tbody>
            </v-table>
          </v-card>
        </v-col>

        <!-- Entrega y devolución: se revisan en su propia vista -->
        <v-col v-if="pasos.length > 0" cols="12" md="5">
          <v-card class="h-100">
            <v-card-item>
              <h2 class="text-title-large">Entrega y devolución</h2>
              <p class="text-body-small text-text-muted">Se revisan en su propia vista.</p>
            </v-card-item>

            <v-card-text class="d-flex flex-column ga-4">
              <v-alert
                v-for="p in pasos"
                :key="p.etapa"
                :color="p.color"
                :icon="p.icono"
                :title="p.titulo"
                :variant="p.variante"
              >
                <div class="d-flex flex-column ga-2">
                  <p class="text-body-medium">{{ p.linea }}</p>
                  <p v-if="p.detalle" class="text-body-small">{{ p.detalle }}</p>

                  <div v-if="p.ver">
                    <v-btn :color="p.color" prepend-icon="$revision" :to="`/entregas/${c.id}/${p.etapa}`">Ver lo revisado</v-btn>
                  </div>

                  <btn-primario
                    v-if="p.listo && principal"
                    block
                    :disabled="trabajando"
                    :loading="trabajando"
                    :prepend-icon="principal.icono"
                    @click="ejecutar"
                  >
                    {{ trabajando ? 'Cargando' : principal.texto }}
                  </btn-primario>
                </div>
              </v-alert>
            </v-card-text>
          </v-card>
        </v-col>

        <!-- Cotización inicial (y final tras la devolución) -->
        <v-col cols="12" :md="pasos.length > 0 ? 7 : 12">
          <v-card class="h-100">
            <v-card-item>
              <div class="d-flex flex-wrap align-center justify-space-between ga-2">
                <h2 class="text-title-large">{{ final ? 'Cotización' : 'Cotización inicial' }}</h2>

                <div v-if="final" class="d-flex flex-wrap align-center ga-4">
                  <span class="text-body-medium text-text-muted">Inicial {{ moneda(c.cotizacionInicial.total) }}</span>
                  <span class="text-headline-small text-primary">Final {{ moneda(final.total) }} MXN</span>
                </div>

                <span v-else class="text-headline-small text-primary">{{ moneda(c.cotizacionInicial.total) }} MXN</span>
              </div>
            </v-card-item>

            <v-card-text v-if="filasCotizacion.length === 0">
              <estado-vacio icon="$vacio" sin-padding title="Sin conceptos" />
            </v-card-text>

            <v-table v-else>
              <thead>
                <tr>
                  <th>Concepto</th>
                  <th>Cálculo</th>
                  <th class="text-end">{{ final ? 'Inicial' : 'Importe' }}</th>
                  <th v-if="final" class="text-end">Final</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="f in filasCotizacion" :key="f.clave">
                  <td>{{ f.descripcion }}</td>
                  <td class="text-text-secondary">{{ f.calculo }}</td>
                  <td class="text-end"><dato vacio="Sin monto" :valor="f.inicial === null ? '' : moneda(f.inicial)" /></td>
                  <td v-if="final" class="text-end"><dato vacio="Sin monto" :valor="f.final === null ? '' : moneda(f.final)" /></td>
                </tr>

                <tr>
                  <td class="text-title-small" colspan="2">Total</td>
                  <td class="text-end text-title-small">{{ moneda(c.cotizacionInicial.total) }}</td>
                  <td v-if="final" class="text-end text-title-small">{{ moneda(final.total) }}</td>
                </tr>
              </tbody>
            </v-table>

            <v-card-text>
              <p class="text-body-small text-text-muted">
                Equipo: horas de la ventana × costo por hora. La inicial se calcula al programar con los insumos planeados; la final solo descuenta lo que regresó.
              </p>
            </v-card-text>

            <v-card-actions>
              <imprimir-cotizacion :cirugia="c" />
            </v-card-actions>
          </v-card>
        </v-col>

        <!-- Gastos ligados y resumen económico (Fase 7) -->
        <v-col cols="12" md="7">
          <gastos-cirugia :cirugia="c" @cambio="recargar" />
        </v-col>

        <v-col v-if="c.economico" cols="12" md="5">
          <resumen-economico :economico="c.economico" />
        </v-col>

        <!-- Historial de cambios (Fase 9) -->
        <v-col cols="12">
          <historial-cirugia :cirugia="c" />
        </v-col>
      </v-row>

      <!-- Móvil: acción principal fija abajo -->
      <v-footer v-if="mobile && principal" app border="t">
        <btn-primario
          block
          :disabled="trabajando"
          :loading="trabajando"
          :prepend-icon="principal.icono"
          @click="ejecutar"
        >
          {{ trabajando ? 'Cargando' : principal.texto }}
        </btn-primario>
      </v-footer>
    </template>

    <!-- Cancelar: confirmación -->
    <v-dialog v-model="cancelarAbierto" :persistent="cancelando">
      <v-card>
        <v-card-item>
          <template #prepend>
            <v-avatar color="error" icon="$cancelarCirugia" variant="tonal" />
          </template>

          <v-card-title>¿Cancelar la cirugía?</v-card-title>
        </v-card-item>

        <v-card-text>
          <p class="text-body-medium text-text-secondary">
            {{ c?.folio }} quedará cancelada y sus unidades se liberan para otras cirugías. No se puede deshacer.
          </p>
        </v-card-text>

        <v-card-actions>
          <v-spacer />
          <v-btn :disabled="cancelando" @click="cancelarAbierto = false">Volver</v-btn>

          <btn-peligro :disabled="cancelando" :loading="cancelando" @click="cancelar">
            {{ cancelando ? 'Cargando' : 'Cancelar cirugía' }}
          </btn-peligro>
        </v-card-actions>
      </v-card>
    </v-dialog>

    <!-- Cerrar: confirmación -->
    <v-dialog v-model="cerrarAbierto" :persistent="trabajando">
      <v-card>
        <v-card-item>
          <template #prepend>
            <v-avatar color="success" icon="$cerrarCirugia" variant="tonal" />
          </template>

          <v-card-title>¿Cerrar la cirugía?</v-card-title>
        </v-card-item>

        <v-card-text>
          <p class="text-body-medium text-text-secondary">
            {{ c?.folio }} quedará cerrada con su cotización final y cada unidad suma un uso. No se puede deshacer.
          </p>
        </v-card-text>

        <v-card-actions>
          <v-spacer />
          <v-btn :disabled="trabajando" @click="cerrarAbierto = false">Volver</v-btn>

          <btn-primario :disabled="trabajando" :loading="trabajando" @click="cerrar">
            {{ trabajando ? 'Cargando' : 'Cerrar cirugía' }}
          </btn-primario>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </template>
</template>

<script lang="ts" setup>
  import type { Direccion } from '@/utils/direccion'
  import { computed, ref, shallowRef, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import GastosCirugia from '@/components/cirugia/GastosCirugia.vue'
  import HistorialCirugia from '@/components/cirugia/HistorialCirugia.vue'
  import ImprimirCotizacion from '@/components/cirugia/ImprimirCotizacion.vue'
  import ResumenEconomico from '@/components/cirugia/ResumenEconomico.vue'
  import Dato from '@/components/Dato.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { ApiError, type CodigoError, codigoPagina } from '@/services/api'
  import { calculo, type Cirugia, cirugias, type Concepto, estado, nombreDe, type RefCatalogo } from '@/services/cirugias'
  import { entregas, type Etapa } from '@/services/entregas'
  import { nombrePuesto } from '@/services/tecnicos'
  import { useAvisosStore } from '@/stores/avisos'
  import { direccionCompleta } from '@/utils/direccion'
  import { duracion, entero, fechaHora, fechaLarga, hora, horaDe, horario, moneda, piezas, unidades } from '@/utils/formato'

  const route = useRoute()
  const router = useRouter()
  const avisos = useAvisosStore()
  const { mobile } = useDisplay()

  const c = shallowRef<Cirugia | null>(null)
  const cargando = ref(true)
  const error = ref('')
  const codigoError = ref<CodigoError | null>(null) // 404/403/500/503 al cargar

  async function cargar () {
    const id = route.params.id as string
    cargando.value = true
    error.value = ''
    codigoError.value = null
    try {
      c.value = await cirugias.obtener(id)
    } catch (error_) {
      c.value = null
      codigoError.value = codigoPagina(error_)
      if (!codigoError.value) {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      cargando.value = false
    }
  }

  watch(() => route.params.id, cargar, { immediate: true })

  // Tras registrar, editar o borrar un gasto: cotización y resumen al día sin
  // volver al skeleton.
  async function recargar () {
    try {
      c.value = await cirugias.obtener(route.params.id as string)
    } catch (error_) {
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.')
    }
  }

  const informacion = computed(() => {
    const x = c.value
    if (!x) {
      return []
    }
    const personal = x.personal.map(p => `${p.nombre} (${nombrePuesto(p.puesto).toLowerCase()})`).join(', ')
    const programo = [nombreDe(x.creadoPor), x.creadoEn ? fechaHora(x.creadoEn) : ''].filter(Boolean).join(' · ')
    const filas = [
      { etiqueta: 'Procedimiento', valor: x.procedimiento.nombre },
      { etiqueta: 'Doctor', valor: `${x.doctor.nombre} · ${x.doctor.numero}` },
      { etiqueta: 'Fecha y horario de la cirugía', valor: `${fechaLarga(x.fecha)} · ${horario(x.inicio, x.fin)}` },
      { etiqueta: 'Entrega → devolución', valor: `${hora(x.entrega)} → ${hora(x.devolucion)} · ventana de ${duracion(x.minutosRenta)} · se cobran ${x.horasCobro} h` },
      { etiqueta: 'Personal', valor: personal || 'Sin personal asignado' },
      { etiqueta: 'Programada por', valor: programo },
    ]
    if (x.cerradaEn) {
      filas.push({ etiqueta: 'Cerrada', valor: fechaHora(x.cerradaEn) })
    }
    return filas
  })

  const totalPiezas = computed(() => c.value?.insumos.reduce((s, n) => s + n.piezas, 0) ?? 0)

  // Equipo: columnas de entregado / devuelto en cuanto alguna unidad tenga hora.
  const conMovimientos = computed(() => c.value?.equipos.some(e => e.entregadoEn || e.devueltoEn) ?? false)

  // Insumos: retornadas y las que se cobran con la devolución confirmada.
  type Insumo = Cirugia['insumos'][number]
  const conDevolucion = computed(() => c.value?.insumos.some(n => n.retornados != null) ?? false)
  const consumidas = (n: Insumo) => n.consumidos ?? n.piezas - (n.retornados ?? 0)
  const totalRetornadas = computed(() => c.value?.insumos.reduce((s, n) => s + (n.retornados ?? 0), 0) ?? 0)

  // Cotización: un renglón por concepto con su importe inicial y final.
  const final = computed(() => c.value?.cotizacionFinal ?? null)

  const filasCotizacion = computed(() => {
    const x = c.value
    if (!x) {
      return []
    }
    // Los gastos cobrables (GASTO) no traen id: dos con el mismo concepto se
    // distinguen por su orden.
    const claves = (xs: Concepto[]) => {
      const vistos = new Map<string, number>()
      return xs.map(k => {
        const base = `${k.tipo}:${k.equipoId ?? k.insumoId ?? k.descripcion}`
        const n = vistos.get(base) ?? 0
        vistos.set(base, n + 1)
        return `${base}#${n}`
      })
    }
    const conceptosFinal = final.value?.conceptos ?? []
    const clavesFinal = claves(conceptosFinal)
    const finales = new Map(conceptosFinal.map((k, i) => [clavesFinal[i]!, k]))
    const clavesInicial = claves(x.cotizacionInicial.conceptos)
    const filas = x.cotizacionInicial.conceptos.map((k, i) => {
      const clave = clavesInicial[i]!
      const f = finales.get(clave)
      finales.delete(clave)
      // Insumo que regresó: "3 − 1 retornadas = 2 piezas × $350.00".
      const texto = f && k.unidad === 'PIEZA' && f.cantidad !== k.cantidad
        ? `${k.cantidad} − ${k.cantidad - f.cantidad} retornadas = ${calculo(f, moneda, x.horasCobro)}`
        : calculo(k, moneda, x.horasCobro)
      return { clave, descripcion: k.descripcion, calculo: texto, inicial: k.importe as number | null, final: f ? f.importe : null }
    })
    for (const [k, f] of finales) {
      filas.push({ clave: k, descripcion: f.descripcion, calculo: calculo(f, moneda, x.horasCobro), inicial: null, final: f.importe })
    }
    return filas
  })

  // Entrega y devolución: estado de cada paso, quién y a qué hora.
  const ORDEN = ['PROGRAMADA', 'EN_ENTREGA', 'EN_HOSPITAL', 'DEVUELTA', 'CERRADA']

  interface Paso {
    etapa: Etapa
    titulo: string
    linea: string
    detalle: string
    color: string
    icono: string
    variante: 'tonal' | 'outlined'
    ver: boolean // enlace a lo revisado
    listo: boolean // es el momento: lleva la acción principal
  }

  const pasos = computed<Paso[]>(() => {
    const x = c.value
    if (!x) {
      return []
    }
    const n = ORDEN.indexOf(x.estado)
    const e = x.momentoEntrega
    const d = x.momentoDevolucion
    if (n === -1 && !e?.iniciadaEn) {
      return [] // cancelada sin haber salido
    }
    const contenido = [
      x.equipos.length > 0 ? unidades(x.equipos.length) : '',
      x.insumos.length > 0 ? piezas(totalPiezas.value) : '',
      x.personal.length > 0 ? `${x.personal.length} ${x.personal.length === 1 ? 'persona' : 'personas'}` : '',
    ].filter(Boolean).join(', ')
    const quien = (en: string | null, por: RefCatalogo) => [en ? fechaHora(en) : '', nombreDe(por)].filter(Boolean).join(' · ')
    const listo = { color: 'info', icono: '$entregas', variante: 'tonal' as const, ver: false, listo: true }
    const espera = { color: 'text-muted', icono: '$atrasada', variante: 'outlined' as const, ver: false, listo: false }
    const hecho = { color: 'success', icono: '$success', variante: 'tonal' as const, ver: true, listo: false }

    let entrega: Paso
    if (e?.confirmadaEn || n >= 2) {
      entrega = {
        etapa: 'entrega', titulo: 'Entrega confirmada', ...hecho,
        linea: quien(e?.confirmadaEn ?? null, e?.confirmadaPor) || 'Confirmada',
        detalle: [e?.persona ? `Recibió ${e.persona}` : '', contenido].filter(Boolean).join(' · '),
      }
    } else if (n === 1) {
      entrega = {
        etapa: 'entrega', titulo: 'Entrega en curso', ...listo, ver: true,
        linea: e?.iniciadaEn ? `Iniciada ${quien(e.iniciadaEn, e.iniciadaPor)}` : 'El material salió del almacén',
        detalle: `${contenido} por revisar`,
      }
    } else if (n === 0) {
      entrega = {
        etapa: 'entrega', titulo: `Entrega · ${hora(x.entrega)}`, ...listo,
        linea: fechaLarga(x.fecha),
        detalle: contenido ? `${contenido} por revisar` : '',
      }
    } else {
      entrega = { etapa: 'entrega', titulo: 'Entrega', ...espera, linea: 'Sin entrega', detalle: '' }
    }

    let devolucion: Paso
    if (d?.confirmadaEn || n >= 3) {
      const r = totalRetornadas.value
      devolucion = {
        etapa: 'devolucion', titulo: 'Devolución confirmada', ...hecho, icono: '$devolucion',
        linea: quien(d?.confirmadaEn ?? null, d?.confirmadaPor) || 'Confirmada',
        detalle: [
          d?.persona ? `Entregó ${d.persona}` : '',
          conDevolucion.value ? `${piezas(r)} al stock · se cobran ${entero(totalPiezas.value - r)}` : '',
        ].filter(Boolean).join(' · '),
      }
    } else if (n === 2) {
      devolucion = {
        etapa: 'devolucion', titulo: `Devolución · ${hora(x.devolucion)}`, ...listo, icono: '$devolucion', ver: !!d?.iniciadaEn,
        linea: d?.iniciadaEn ? `Iniciada ${quien(d.iniciadaEn, d.iniciadaPor)}` : 'Es momento de recoger el material',
        detalle: 'Cuenta lo que regresa de cada insumo',
      }
    } else {
      devolucion = {
        etapa: 'devolucion', titulo: `Devolución · ${hora(x.devolucion)}`, ...espera,
        linea: n === -1 ? 'Sin devolución' : 'Se habilita al confirmar la entrega',
        detalle: '',
      }
    }
    return [entrega, devolucion]
  })

  // Acción principal según el estado (en la cabecera; en móvil, fija abajo).
  const principal = computed(() => {
    const x = c.value
    switch (x?.estado) {
      case 'PROGRAMADA': {
        return { texto: 'Iniciar entrega', icono: '$entregas' }
      }
      case 'EN_ENTREGA': {
        return { texto: 'Continuar entrega', icono: '$entregas' }
      }
      case 'EN_HOSPITAL': {
        return { texto: x.momentoDevolucion?.iniciadaEn ? 'Continuar devolución' : 'Iniciar devolución', icono: '$devolucion' }
      }
      case 'DEVUELTA': {
        return { texto: 'Cerrar cirugía', icono: '$cerrarCirugia' }
      }
      default: {
        return null
      }
    }
  })

  const trabajando = ref(false)
  const cerrarAbierto = ref(false)

  function ejecutar () {
    switch (c.value?.estado) {
      case 'PROGRAMADA': {
        abrirEtapa('entrega', true)
        break
      }
      case 'EN_ENTREGA': {
        abrirEtapa('entrega', false)
        break
      }
      case 'EN_HOSPITAL': {
        abrirEtapa('devolucion', true)
        break
      }
      case 'DEVUELTA': {
        cerrarAbierto.value = true
        break
      }
    }
  }

  // Inicia la etapa (si toca) y lleva a su revisión. La devolución se
  // continúa si ya estaba iniciada.
  async function abrirEtapa (etapa: Etapa, iniciar: boolean) {
    const x = c.value
    if (!x) {
      return
    }
    const destino = `/entregas/${x.id}/${etapa}`
    if (!iniciar) {
      router.push(destino)
      return
    }
    trabajando.value = true
    try {
      if (etapa === 'devolucion') {
        const yaIniciada = await entregas.revision(x.id, etapa).then(() => true, (error_: unknown) => {
          if (error_ instanceof ApiError && error_.status === 404) {
            return false
          }
          throw error_
        })
        if (yaIniciada) {
          router.push(destino)
          return
        }
      }
      await entregas.iniciar(x.id, etapa)
      router.push(destino)
    } catch (error_) {
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.')
      if (error_ instanceof ApiError && error_.status === 409) {
        cargar() // el estado cambió en otro lado
      }
    } finally {
      trabajando.value = false
    }
  }

  async function cerrar () {
    if (!c.value) {
      return
    }
    trabajando.value = true
    try {
      c.value = await entregas.cerrar(c.value.id)
      avisos.exito(`Cirugía ${c.value.folio} cerrada`)
    } catch (error_) {
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.')
    } finally {
      trabajando.value = false
      cerrarAbierto.value = false
    }
  }

  // La API puede mandar la dirección y el contacto ya como texto o como objeto.
  function textoDireccion (d: unknown) {
    if (!d) {
      return ''
    }
    return typeof d === 'string' ? d : direccionCompleta(d as Direccion)
  }

  function textoContacto (k: unknown) {
    if (!k) {
      return ''
    }
    if (typeof k === 'string') {
      return k
    }
    const o = k as { nombre?: string, puesto?: string, telefono?: string }
    return [o.nombre, o.puesto, o.telefono].filter(Boolean).join(' · ')
  }

  // Cancelar (solo desde PROGRAMADA; el back lo vuelve a revisar).
  const cancelarAbierto = ref(false)
  const cancelando = ref(false)

  async function cancelar () {
    if (!c.value) {
      return
    }
    cancelando.value = true
    try {
      c.value = await cirugias.cancelar(c.value.id)
      avisos.exito(`Cirugía ${c.value.folio} cancelada`)
    } catch (error_) {
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.')
    } finally {
      cancelando.value = false
      cancelarAbierto.value = false
    }
  }
</script>
