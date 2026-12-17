<!--
  Ficha de hospital (mock: FichaHospital / FichaHospitalMovil; docs/09 §20).
  Mosaicos (cirugías del mes, equipo ahí ahora, doctores que operan), foto y
  datos con "Abrir mapa", contactos y cirugías del hospital (por cursor).
  Móvil: foto arriba, mosaicos en 3 columnas y "Programar cirugía aquí" fijo abajo.
-->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <template v-else>
    <!-- Primera carga: un solo skeleton para la ficha -->
    <v-skeleton-loader v-if="!listo" type="heading, paragraph, image, table-tbody" />

    <v-fade-transition v-else mode="out-in">
      <estado-vacio
        v-if="error || !f"
        key="error"
        icon="$sinConexion"
        :text="error"
        title="No se pudo cargar el hospital"
      >
        <template #actions>
          <btn-secundario :disabled="cargando" :loading="cargando" prepend-icon="$reintentar" @click="cargar">
            {{ cargando ? 'Cargando' : 'Reintentar' }}
          </btn-secundario>
        </template>
      </estado-vacio>

      <div v-else key="ficha">
        <page-header :subtitulo="subtitulo" :titulo="h!.nombre">
          <template #acciones>
            <btn-secundario prepend-icon="$editar" :to="`/catalogos/hospitales/${h!.id}/editar`">Editar</btn-secundario>
            <btn-primario v-if="!mobile" prepend-icon="$agregar" :to="programar">Programar cirugía aquí</btn-primario>
          </template>
        </page-header>

        <v-row>
          <!-- Móvil: la foto va arriba de los mosaicos -->
          <v-col v-if="mobile" cols="12">
            <v-card>
              <foto-hospital :cargando="cargandoFoto" :foto="foto" />
            </v-card>
          </v-col>

          <!-- Mosaicos -->
          <v-col v-for="m in mosaicos" :key="m.etiqueta" cols="4">
            <tarjeta-metrica :color="m.color" :contexto="mobile ? undefined : m.contexto" :etiqueta="m.etiqueta" :valor="m.valor" />
          </v-col>

          <!-- Foto y datos -->
          <v-col cols="12" md="8">
            <v-card class="h-100">
              <v-row no-gutters>
                <v-col v-if="!mobile" cols="12" sm="5">
                  <foto-hospital :cargando="cargandoFoto" :foto="foto" />
                </v-col>

                <v-col cols="12" :sm="mobile ? 12 : 7">
                  <v-card-item title="Datos" />

                  <v-card-text>
                    <v-row>
                      <v-col v-for="d in datos" :key="d.etiqueta" cols="12">
                        <p class="text-body-small text-text-muted">{{ d.etiqueta }}</p>

                        <p class="text-body-medium">
                          <a v-if="d.href && d.valor" :href="d.href">{{ d.valor }}</a>
                          <dato v-else :vacio="d.vacio" :valor="d.valor" />
                        </p>
                      </v-col>

                      <v-col cols="12">
                        <p class="text-body-small text-text-muted">Ubicación</p>

                        <div class="d-flex flex-wrap align-center ga-2">
                          <dato class="text-body-medium" vacio="Sin coordenadas" :valor="coordenadas" />

                          <btn-secundario
                            v-if="mapa"
                            :href="mapa"
                            prepend-icon="$mapa"
                            rel="noopener noreferrer"
                            target="_blank"
                          >
                            Abrir mapa
                          </btn-secundario>
                        </div>
                      </v-col>
                    </v-row>
                  </v-card-text>
                </v-col>
              </v-row>
            </v-card>
          </v-col>

          <!-- Contactos -->
          <v-col cols="12" md="4">
            <v-card class="h-100">
              <v-card-item title="Contactos" />

              <estado-vacio v-if="h!.contactos.length === 0" icon="$usuarios" sin-padding title="Sin contactos" />

              <v-list v-else lines="two">
                <v-list-item
                  v-for="(c, i) in h!.contactos"
                  :key="i"
                  :subtitle="[c.puesto, c.telefono].filter(Boolean).join(' · ') || 'Sin puesto ni teléfono'"
                  :title="c.nombre"
                >
                  <template #prepend>
                    <avatar-usuario size="40">{{ iniciales(c.nombre) }}</avatar-usuario>
                  </template>

                  <template v-if="mobile && c.telefono" #append>
                    <btn-icono :aria-label="`Llamar a ${c.nombre}`" :href="`tel:${c.telefono.replace(/[^\d+]/g, '')}`" icon="$telefono" />
                  </template>
                </v-list-item>
              </v-list>
            </v-card>
          </v-col>

          <!-- Cirugías -->
          <v-col cols="12">
            <v-card>
              <v-card-item :title="mobile ? 'Cirugías' : 'Cirugías en este hospital'">
                <template #append>
                  <btn-secundario :to="`/agenda?hospitalId=${h!.id}`">Ver en agenda</btn-secundario>
                </template>
              </v-card-item>

              <estado-vacio v-if="cirugias.length === 0" icon="$cirugias" sin-padding title="Sin cirugías" />

              <!-- Móvil: lista -->
              <v-list v-else-if="mobile" lines="two">
                <v-list-item
                  v-for="c in cirugias"
                  :key="c.id"
                  :subtitle="`${cuando(c)} · ${c.doctor.nombre}`"
                  :title="`${c.folio} · ${c.procedimiento}`"
                  :to="`/cirugias/${c.id}`"
                >
                  <template #append>
                    <v-chip :color="estadoCirugia(c.estado).color" :text="estadoCirugia(c.estado).title" />
                  </template>
                </v-list-item>
              </v-list>

              <!-- Web: tabla -->
              <v-data-table
                v-else
                :headers="columnas"
                hide-default-footer
                hover
                :items="cirugias"
                :items-per-page="-1"
                @click:row="(_: Event, fila: { item: CirugiaDeHospital }) => router.push(`/cirugias/${fila.item.id}`)"
              >
                <template #[`item.folio`]="{ item }">{{ item.folio }}</template>
                <template #[`item.doctor`]="{ item }">{{ item.doctor.nombre }}</template>
                <template #[`item.fecha`]="{ item }"><span class="text-no-wrap">{{ cuando(item) }}</span></template>
                <template #[`item.equipos`]="{ item }"><dato vacio="Sin equipo" :valor="item.equipos.join(', ')" /></template>
                <template #[`item.estado`]="{ item }"><v-chip :color="estadoCirugia(item.estado).color" :text="estadoCirugia(item.estado).title" /></template>
              </v-data-table>

              <v-card-actions v-if="siguiente">
                <btn-secundario :disabled="cargandoMas" :loading="cargandoMas" prepend-icon="$expand" @click="cargarMas">
                  {{ cargandoMas ? 'Cargando' : 'Ver más' }}
                </btn-secundario>
              </v-card-actions>
            </v-card>
          </v-col>
        </v-row>

        <!-- Móvil: acción principal fija abajo -->
        <v-footer v-if="mobile" app border="t">
          <btn-primario block prepend-icon="$agregar" :to="programar">Programar cirugía aquí</btn-primario>
        </v-footer>
      </div>
    </v-fade-transition>
  </template>
</template>

<script lang="ts" setup>
  import type { DataTableHeader } from 'vuetify'
  import { computed, onMounted, ref, shallowRef } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import Dato from '@/components/Dato.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import FotoHospital from '@/components/FotoHospital.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import TarjetaMetrica from '@/components/TarjetaMetrica.vue'
  import { ApiError, type CodigoError, codigoPagina } from '@/services/api'
  import { estado as estadoCirugia } from '@/services/cirugias'
  import { estadoUnidad } from '@/services/disponibilidad'
  import {
    type CirugiaDeHospital, ficha, type FichaHospital, fotoDataUrl, ligaMapa, masCirugias,
  } from '@/services/hospitales'
  import { useAvisosStore } from '@/stores/avisos'
  import { diaCorto, hora } from '@/utils/formato'

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const avisos = useAvisosStore()
  const id = computed(() => route.params.id as string)

  const columnas: DataTableHeader<CirugiaDeHospital>[] = [
    { key: 'folio', title: 'Folio', sortable: false },
    { key: 'procedimiento', title: 'Procedimiento', sortable: false },
    { key: 'doctor', title: 'Doctor', sortable: false },
    { key: 'fecha', title: 'Fecha', sortable: false },
    { key: 'equipos', title: 'Equipo', sortable: false },
    { key: 'estado', title: 'Estado', sortable: false },
  ]

  const f = shallowRef<FichaHospital | null>(null)
  const h = computed(() => f.value?.hospital ?? null)
  const cargando = ref(false)
  const listo = ref(false)
  const error = ref('')
  const codigoError = ref<CodigoError | null>(null) // 404/403/500/503 al cargar
  const foto = ref('')
  const cargandoFoto = ref(false)
  const cirugias = shallowRef<CirugiaDeHospital[]>([])
  const siguiente = ref<string | null>(null)
  const cargandoMas = ref(false)

  const amigable = (e: unknown) => (e instanceof ApiError ? e.mensaje : 'Algo salió mal. Reintente.')

  async function cargar () {
    cargando.value = true
    error.value = ''
    codigoError.value = null
    try {
      const x = await ficha(id.value)
      f.value = x
      cirugias.value = x.cirugias.data
      siguiente.value = x.cirugias.nextCursor
      cargarFoto()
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
  onMounted(cargar)

  async function cargarFoto () {
    foto.value = ''
    if (!h.value?.foto) {
      return
    }
    cargandoFoto.value = true
    try {
      foto.value = await fotoDataUrl(h.value)
    } catch {
      foto.value = '' // se queda el placeholder
    } finally {
      cargandoFoto.value = false
    }
  }

  async function cargarMas () {
    if (!siguiente.value) {
      return
    }
    cargandoMas.value = true
    try {
      const p = await masCirugias(id.value, siguiente.value)
      cirugias.value = [...cirugias.value, ...p.data]
      siguiente.value = p.nextCursor
    } catch (error_) {
      avisos.error(amigable(error_))
    } finally {
      cargandoMas.value = false
    }
  }

  const programar = computed(() => `/cirugias/programar?hospital=${id.value}`)

  const subtitulo = computed(() => {
    const d = h.value?.direccion
    return [[d?.municipio, d?.estadoNombre].filter(Boolean).join(', '), h.value?.clave].filter(Boolean).join(' · ')
  })

  // "Cirugías en noviembre": el mes que manda el back (AAAA-MM).
  const fmtMes = new Intl.DateTimeFormat('es-MX', { month: 'long', timeZone: 'UTC' })
  const breve = (xs: string[]) => (xs.length > 3 ? `${xs.slice(0, 3).join(', ')}…` : xs.join(', '))

  const mosaicos = computed(() => {
    const x = f.value
    if (!x) {
      return []
    }
    const mes = fmtMes.format(new Date(`${x.cirugiasMes.mes}-01T00:00:00Z`))
    return [
      {
        etiqueta: mobile.value ? 'Cirugías' : `Cirugías en ${mes}`,
        valor: x.cirugiasMes.total,
        color: 'primary',
        contexto: breve(x.cirugiasMes.folios.map(c => c.folio)) || 'Sin cirugías este mes',
      },
      {
        etiqueta: mobile.value ? 'Equipo aquí' : 'Equipo aquí ahora',
        valor: x.equipoAhora.length,
        color: estadoUnidad('EN_HOSPITAL').color,
        contexto: breve(x.equipoAhora.map(u => `${u.equipoNombre} ${u.clave}`)) || 'Sin equipo en el hospital',
      },
      {
        etiqueta: mobile.value ? 'Doctores' : 'Doctores que operan',
        valor: x.doctores.length,
        color: 'secondary',
        contexto: breve(x.doctores.map(d => d.nombre)) || 'Sin doctores',
      },
    ]
  })

  const datos = computed(() => {
    const x = h.value
    if (!x) {
      return []
    }
    const d = x.direccion
    const calle = [d.calle, d.numExterior && `#${d.numExterior}`, d.numInterior && `Int. ${d.numInterior}`].filter(Boolean).join(' ')
    const tel = x.telefono.replace(/[^\d+]/g, '')
    return [
      { etiqueta: 'Dirección', valor: [calle, d.colonia].filter(Boolean).join(', '), vacio: 'Sin dirección', href: '' },
      { etiqueta: 'Municipio / estado', valor: [d.municipio, d.estadoNombre].filter(Boolean).join(', '), vacio: 'Sin municipio', href: '' },
      { etiqueta: 'C.P.', valor: d.cp, vacio: 'Sin C.P.', href: '' },
      { etiqueta: 'Teléfono', valor: x.telefono, vacio: 'Sin teléfono', href: mobile.value && tel ? `tel:${tel}` : '' },
    ]
  })

  const coordenadas = computed(() => (h.value?.latitud != null && h.value.longitud != null ? `${h.value.latitud}, ${h.value.longitud}` : ''))
  const mapa = computed(() => (h.value ? ligaMapa(h.value) : ''))

  const cuando = (c: CirugiaDeHospital) => `${diaCorto(c.fecha)} · ${hora(c.entrega)}`

  function iniciales (nombre: string) {
    return nombre.split(/\s+/).filter(Boolean).slice(0, 2).map(p => p[0]!.toUpperCase()).join('')
  }
</script>
