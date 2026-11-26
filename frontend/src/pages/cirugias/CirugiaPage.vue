<!--
  Ficha de cirugía (mock: Ficha / FichaMovil), solo lo de la Fase 2:
  información, hospital, equipo con su unidad, insumos y cotización inicial.
  Entrega y devolución: Fase 3. Gastos y resumen económico: Fase 7. Historial: Fase 9.
-->
<template>
  <error-pagina v-if="noEncontrado" codigo="404" />

  <template v-else>
    <v-breadcrumbs :items="[{ title: 'Cirugías', to: '/cirugias' }, { title: c?.folio ?? 'Ficha' }]" />

    <v-skeleton-loader v-if="cargando" type="heading, text, card, card" />

    <v-empty-state
      v-else-if="error || !c"
      icon="$sinConexion"
      :text="error"
      title="No pudimos cargar la cirugía"
    >
      <template #actions>
        <btn-primario @click="cargar">Reintentar</btn-primario>
      </template>
    </v-empty-state>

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
          </div>
        </template>
      </page-header>

      <v-row>
        <!-- Información -->
        <v-col cols="12" md="7">
          <v-card class="h-100">
            <v-card-item>
              <h2 class="text-title-large font-weight-semibold">Información de la cirugía</h2>
            </v-card-item>

            <v-list lines="two">
              <v-list-item v-for="d in informacion" :key="d.etiqueta">
                <v-list-item-subtitle>{{ d.etiqueta }}</v-list-item-subtitle>
                <v-list-item-title class="text-wrap">{{ d.valor }}</v-list-item-title>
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
                <h2 class="text-title-large font-weight-semibold">{{ c.hospital.nombre }}</h2>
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
                <h2 class="text-title-large font-weight-semibold">Equipo</h2>
                <v-chip color="primary" :text="unidades(c.equipos.length)" />
              </div>
            </v-card-item>

            <v-card-text v-if="c.equipos.length === 0">
              <p class="text-body-medium text-text-muted">Esta cirugía no lleva equipo.</p>
            </v-card-text>

            <v-table v-else>
              <thead>
                <tr>
                  <th>Unidad</th>
                  <th>Equipo</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="e in c.equipos" :key="e.id">
                  <td>
                    <span v-if="e.unidadClave" class="font-weight-medium">{{ e.unidadClave }}</span>
                    <v-chip v-else color="error" text="Sin unidad" />
                  </td>

                  <td>{{ e.nombre }} <span class="text-text-muted">· {{ e.clave }}</span></td>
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
                <h2 class="text-title-large font-weight-semibold">Insumos</h2>
                <v-chip color="primary" :text="piezas(totalPiezas)" />
              </div>
            </v-card-item>

            <v-card-text v-if="c.insumos.length === 0">
              <p class="text-body-medium text-text-muted">Esta cirugía no lleva insumos.</p>
            </v-card-text>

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
                  <td class="font-weight-semibold">Total</td>
                  <td class="text-end font-weight-semibold">{{ entero(totalPiezas) }}</td>
                </tr>
              </tbody>
            </v-table>
          </v-card>
        </v-col>

        <!-- Cotización inicial -->
        <v-col cols="12">
          <v-card>
            <v-card-item>
              <div class="d-flex flex-wrap align-center justify-space-between ga-2">
                <h2 class="text-title-large font-weight-semibold">Cotización inicial</h2>
                <span class="text-headline-small font-weight-semibold text-primary">{{ moneda(c.cotizacionInicial.total) }} MXN</span>
              </div>
            </v-card-item>

            <v-card-text v-if="c.cotizacionInicial.conceptos.length === 0">
              <p class="text-body-medium text-text-muted">Sin conceptos: la cirugía no lleva equipo ni insumos.</p>
            </v-card-text>

            <v-table v-else>
              <thead>
                <tr>
                  <th>Concepto</th>
                  <th>Cálculo</th>
                  <th class="text-end">Importe</th>
                </tr>
              </thead>

              <tbody>
                <tr v-for="(k, i) in c.cotizacionInicial.conceptos" :key="i">
                  <td>{{ k.descripcion }}</td>
                  <td class="text-text-secondary">{{ calculo(k, moneda, c.horasCobro) }}</td>
                  <td class="text-end">{{ moneda(k.importe) }}</td>
                </tr>

                <tr>
                  <td class="font-weight-semibold" colspan="2">Total</td>
                  <td class="text-end font-weight-semibold">{{ moneda(c.cotizacionInicial.total) }}</td>
                </tr>
              </tbody>
            </v-table>

            <v-card-text>
              <p class="text-body-small text-text-muted">
                Equipo: horas de la ventana × costo por hora. La inicial se calcula al programar con los insumos planeados; la final solo descuenta lo que regresó.
              </p>
            </v-card-text>
          </v-card>
        </v-col>
      </v-row>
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
  </template>
</template>

<script lang="ts" setup>
  import type { Direccion } from '@/utils/direccion'
  import { computed, ref, shallowRef, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { ApiError } from '@/services/api'
  import { calculo, type Cirugia, cirugias, estado, nombreDe } from '@/services/cirugias'
  import { nombrePuesto } from '@/services/tecnicos'
  import { useAvisosStore } from '@/stores/avisos'
  import { direccionCompleta } from '@/utils/direccion'
  import { duracion, entero, fechaHora, fechaLarga, hora, horario, moneda, piezas, unidades } from '@/utils/formato'

  const route = useRoute()
  const avisos = useAvisosStore()

  const c = shallowRef<Cirugia | null>(null)
  const cargando = ref(true)
  const error = ref('')
  const noEncontrado = ref(false)

  async function cargar () {
    const id = route.params.id as string
    cargando.value = true
    error.value = ''
    noEncontrado.value = false
    try {
      c.value = await cirugias.obtener(id)
    } catch (error_) {
      c.value = null
      if (error_ instanceof ApiError && error_.status === 404) {
        noEncontrado.value = true
      } else {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Intenta de nuevo.'
      }
    } finally {
      cargando.value = false
    }
  }

  watch(() => route.params.id, cargar, { immediate: true })

  const informacion = computed(() => {
    const x = c.value
    if (!x) {
      return []
    }
    const personal = x.personal.map(p => `${p.nombre} (${nombrePuesto(p.puesto).toLowerCase()})`).join(', ')
    const programo = [nombreDe(x.creadoPor), x.creadoEn ? fechaHora(x.creadoEn) : ''].filter(Boolean).join(' · ')
    return [
      { etiqueta: 'Procedimiento', valor: x.procedimiento.nombre },
      { etiqueta: 'Doctor', valor: `${x.doctor.nombre} · ${x.doctor.numero}` },
      { etiqueta: 'Fecha y horario de la cirugía', valor: `${fechaLarga(x.fecha)} · ${horario(x.inicio, x.fin)}` },
      { etiqueta: 'Entrega → devolución', valor: `${hora(x.entrega)} → ${hora(x.devolucion)} · ventana de ${duracion(x.minutosRenta)} · se cobran ${x.horasCobro} h` },
      { etiqueta: 'Personal', valor: personal || 'Sin personal asignado' },
      { etiqueta: 'Programada por', valor: programo || '—' },
    ]
  })

  const totalPiezas = computed(() => c.value?.insumos.reduce((s, n) => s + n.piezas, 0) ?? 0)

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
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Intenta de nuevo.')
    } finally {
      cancelando.value = false
      cancelarAbierto.value = false
    }
  }
</script>
