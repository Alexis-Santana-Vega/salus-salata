<!--
  Ficha de insumo (mock: FichaInsumo / FichaInsumoMovil). Datos, stock contra
  el mínimo con su barra y movimientos con saldo, paginados por cursor
  ("Cargar más"). Acciones: editar, ajuste y registrar entrada.
-->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <template v-else>
    <!-- Primera carga: un solo skeleton para la ficha -->
    <v-skeleton-loader v-if="!listo" type="heading, paragraph, table-tbody" />

    <v-fade-transition v-else mode="out-in">
      <estado-vacio
        v-if="error || !i"
        key="error"
        icon="$sinConexion"
        pagina
        :text="error"
        title="No se pudo cargar el insumo"
      >
        <template #actions>
          <btn-secundario :disabled="cargando" :loading="cargando" prepend-icon="$reintentar" @click="cargar">
            {{ cargando ? 'Cargando' : 'Reintentar' }}
          </btn-secundario>
        </template>
      </estado-vacio>

      <div v-else key="ficha">
        <page-header :subtitulo="`${i.clave} · ${estadoStock(i.estado).title}`" :titulo="i.descripcion">
          <template #acciones>
            <btn-secundario prepend-icon="$editar" :to="`/insumos/${i.id}/editar`">Editar</btn-secundario>
            <btn-secundario prepend-icon="$ajuste" @click="abrir('ajuste')">Ajuste</btn-secundario>
            <btn-primario prepend-icon="$entrada" @click="abrir('entrada')">Registrar entrada</btn-primario>
          </template>
        </page-header>

        <v-row>
          <!-- Stock -->
          <v-col cols="12" md="6">
            <v-card class="h-100">
              <v-card-item title="Stock">
                <template #append>
                  <v-chip :color="estadoStock(i.estado).color" :text="estadoStock(i.estado).title" />
                </template>
              </v-card-item>

              <v-card-text class="d-flex flex-column ga-4">
                <v-row>
                  <v-col v-for="d in cifras" :key="d.etiqueta" cols="6" sm="3">
                    <p class="text-body-small text-text-muted">{{ d.etiqueta }}</p>
                    <p class="text-title-medium"><dato :valor="d.valor" /></p>
                  </v-col>
                </v-row>

                <div class="d-flex flex-column ga-2">
                  <div class="d-flex justify-space-between align-baseline ga-2">
                    <span class="text-title-small">Stock actual</span>
                    <span class="text-body-medium text-text-muted">{{ `${entero(i.stockActual)} de ${entero(i.stockMinimo)} mínimo` }}</span>
                  </div>

                  <v-progress-linear
                    :aria-label="`Stock actual ${i.stockActual} de ${i.stockMinimo} mínimo`"
                    :color="estadoStock(i.estado).color"
                    :model-value="avance"
                  />
                </div>

                <v-expand-transition>
                  <v-alert
                    v-if="i.estado !== 'OK'"
                    :color="i.estado === 'SIN' ? 'error' : 'warning'"
                    icon="$warning"
                    :text="i.estado === 'SIN' ? 'Sin stock. Reponer antes de la próxima cirugía que lo requiera.' : 'Bajo el mínimo. Reponer antes de la próxima cirugía que lo requiera.'"
                  />
                </v-expand-transition>
              </v-card-text>
            </v-card>
          </v-col>

          <!-- Datos -->
          <v-col cols="12" md="6">
            <v-card class="h-100">
              <v-card-item title="Datos del insumo" />

              <v-card-text>
                <v-row>
                  <v-col v-for="d in datos" :key="d.etiqueta" :cols="d.ancho ? 12 : 6">
                    <p class="text-body-small text-text-muted">{{ d.etiqueta }}</p>
                    <p class="text-body-medium text-pre-wrap"><dato :valor="d.valor" /></p>
                  </v-col>
                </v-row>
              </v-card-text>
            </v-card>
          </v-col>

          <!-- Movimientos con saldo -->
          <v-col cols="12">
            <v-card>
              <v-card-item title="Movimientos" />

              <v-skeleton-loader v-if="!movListos || (cargandoMov && !cargandoMas)" :type="mobile ? 'list-item-two-line@3' : 'table-tbody'" />

              <v-fade-transition v-else mode="out-in">
                <estado-vacio
                  v-if="errorMov && movs.length === 0"
                  key="error"
                  icon="$sinConexion"
                  :text="errorMov"
                  title="No se pudo cargar la información"
                >
                  <btn-secundario prepend-icon="$reintentar" @click="cargarMovimientos()">Reintentar</btn-secundario>
                </estado-vacio>

                <estado-vacio v-else-if="movs.length === 0" key="vacio" icon="$vacio" title="Sin movimientos" />

                <!-- Móvil: lista -->
                <v-list v-else-if="mobile" key="movil" lines="two">
                  <v-list-item
                    v-for="m in movs"
                    :key="m.id"
                    :subtitle="[m.usuario, fechaHora(m.fecha), m.folio, notaMovimiento(m)].filter(Boolean).join(' · ')"
                    :title="tipoMovimiento(m).title"
                    :to="m.cirugiaId ? `/cirugias/${m.cirugiaId}` : undefined"
                  >
                    <template #append>
                      <div class="d-flex flex-column align-end">
                        <span class="text-title-small">{{ conSigno(m.cantidad) }}</span>
                        <span class="text-body-small text-text-muted">{{ `saldo ${entero(m.saldo)}` }}</span>
                      </div>
                    </template>
                  </v-list-item>
                </v-list>

                <!-- Web: tabla -->
                <v-data-table
                  v-else
                  key="tabla"
                  :headers="columnas"
                  hide-default-footer
                  :items="movs"
                  :items-per-page="-1"
                >
                  <template #[`item.fecha`]="{ item }">{{ fechaHora(item.fecha) }}</template>

                  <template #[`item.tipo`]="{ item }">
                    <v-chip :color="tipoMovimiento(item).color" :text="tipoMovimiento(item).title" />
                  </template>

                  <template #[`item.cantidad`]="{ item }">{{ conSigno(item.cantidad) }}</template>
                  <template #[`item.saldo`]="{ item }">{{ entero(item.saldo) }}</template>

                  <template #[`item.folio`]="{ item }">
                    <router-link v-if="item.cirugiaId && item.folio" class="text-primary" :to="`/cirugias/${item.cirugiaId}`">{{ item.folio }}</router-link>
                    <dato v-else vacio="Sin folio" />
                  </template>

                  <template #[`item.nota`]="{ item }"><dato vacio="" :valor="notaMovimiento(item)" /></template>
                </v-data-table>
              </v-fade-transition>

              <!-- Cargar más: skeleton de filas mientras llega la siguiente página -->
              <v-skeleton-loader v-if="cargandoMas" :type="mobile ? 'list-item-two-line@2' : 'table-row@3'" />

              <v-expand-transition>
                <v-card-actions v-if="movListos && (cargandoMas || (cursor && !cargandoMov))" class="justify-center">
                  <btn-secundario :disabled="cargandoMas" :loading="cargandoMas" @click="cargarMovimientos(true)">
                    {{ cargandoMas ? 'Cargando' : 'Cargar más' }}
                  </btn-secundario>
                </v-card-actions>
              </v-expand-transition>
            </v-card>
          </v-col>
        </v-row>

        <dialogo-movimiento-insumo v-model="dialogoAbierto" :insumo="i" :modo="modo" @hecho="alMover" />
      </div>
    </v-fade-transition>
  </template>
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import { computed, onMounted, ref, shallowRef } from 'vue'
  import { useRoute } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import Dato from '@/components/Dato.vue'
  import DialogoMovimientoInsumo from '@/components/DialogoMovimientoInsumo.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import { ApiError, type CodigoError, codigoPagina } from '@/services/api'
  import {
    conSigno, estadoStock, type Insumo, insumos, type Movimiento, movimientos, nombreUnidad,
    notaMovimiento, tipoMovimiento,
  } from '@/services/insumos'
  import { useAvisosStore } from '@/stores/avisos'
  import { entero, fechaHora, moneda } from '@/utils/formato'

  const route = useRoute()
  const { mobile } = useDisplay()
  const avisos = useAvisosStore()
  const id = computed(() => route.params.id as string)
  const amigable = (e: unknown) => (e instanceof ApiError ? e.mensaje : 'Algo salió mal. Reintente.')

  // Insumo
  const i = shallowRef<Insumo | null>(null)
  const cargando = ref(false)
  const listo = ref(false)
  const error = ref('')
  const codigoError = ref<CodigoError | null>(null) // 404/403/500/503 al cargar

  async function cargar () {
    cargando.value = true
    error.value = ''
    codigoError.value = null
    try {
      i.value = await insumos.obtener(id.value)
    } catch (error_) {
      codigoError.value = codigoPagina(error_)
      if (!codigoError.value) {
        error.value = amigable(error_)
      }
    } finally {
      cargando.value = false
      listo.value = true
    }
  }

  const cifras = computed(() => {
    const x = i.value
    if (!x) {
      return []
    }
    const lista = [
      { etiqueta: 'Entradas', valor: entero(x.entradas) },
      { etiqueta: 'Usadas', valor: entero(x.usadas) },
      { etiqueta: 'Stock mínimo', valor: entero(x.stockMinimo) },
    ]
    if (x.apartado > 0) {
      lista.push({ etiqueta: 'Apartadas', valor: entero(x.apartado) })
    }
    return lista
  })

  // Barra del stock contra el mínimo (llena si alcanza o no hay mínimo).
  const avance = computed(() => {
    const x = i.value
    if (!x) {
      return 0
    }
    return x.stockMinimo > 0 ? Math.min(100, Math.round(x.stockActual / x.stockMinimo * 100)) : 100
  })

  const datos = computed(() => {
    const x = i.value
    if (!x) {
      return []
    }
    return [
      { etiqueta: 'Clave', valor: x.clave },
      { etiqueta: 'Tipo de material', valor: x.tipoMaterial?.nombre ?? 'Sin tipo' },
      { etiqueta: 'Unidad', valor: nombreUnidad(x.unidad) },
      { etiqueta: 'Precio unitario', valor: moneda(x.precio) },
      { etiqueta: 'Proveedor', valor: x.proveedor?.nombre ?? 'Sin proveedor' },
      { etiqueta: 'Código de barras', valor: x.codigoBarras },
      { etiqueta: 'Notas', valor: x.notas || 'Sin notas', ancho: true },
    ]
  })

  // Movimientos por cursor (los más recientes primero).
  const columnas: DataTableHeader<Movimiento>[] = [
    { key: 'fecha', title: 'Fecha', sortable: false, nowrap: true },
    { key: 'tipo', title: 'Tipo', sortable: false, nowrap: true },
    { key: 'cantidad', title: 'Cantidad', sortable: false, align: 'end' },
    { key: 'saldo', title: 'Saldo', sortable: false, align: 'end' },
    { key: 'folio', title: 'Cirugía', sortable: false, nowrap: true },
    { key: 'usuario', title: 'Usuario', sortable: false },
    { key: 'nota', title: 'Nota', sortable: false },
  ]

  const movs = shallowRef<Movimiento[]>([])
  const cursor = ref<string | null>(null)
  const cargandoMov = ref(false)
  const cargandoMas = ref(false)
  const movListos = ref(false)
  const errorMov = ref('')
  let turno = 0

  async function cargarMovimientos (mas = false) {
    const mio = ++turno
    cargandoMov.value = true
    cargandoMas.value = mas
    errorMov.value = ''
    try {
      const r = await movimientos.delInsumo(id.value, mas ? cursor.value : null)
      if (mio !== turno) {
        return
      }
      movs.value = mas ? [...movs.value, ...r.data] : r.data
      cursor.value = r.meta.nextCursor
    } catch (error_) {
      if (mio !== turno) {
        return
      }
      if (mas) {
        avisos.error(amigable(error_))
      } else {
        movs.value = []
        cursor.value = null
        errorMov.value = amigable(error_)
      }
    } finally {
      if (mio === turno) {
        cargandoMov.value = false
        cargandoMas.value = false
        movListos.value = true
      }
    }
  }

  onMounted(() => {
    cargar()
    cargarMovimientos()
  })

  // Entrada y ajuste
  const dialogoAbierto = ref(false)
  const modo = ref<'entrada' | 'ajuste'>('entrada')

  function abrir (m: 'entrada' | 'ajuste') {
    modo.value = m
    dialogoAbierto.value = true
  }

  function alMover (x: Insumo) {
    i.value = x
    cargarMovimientos()
  }
</script>
