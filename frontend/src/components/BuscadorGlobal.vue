<!--
  Buscador global: botón en el encabezado (Ctrl K) que abre un modal con
  páginas de la app y resultados de cirugías, equipos e insumos. Teclado:
  ↑ ↓ para moverse, Enter para abrir, Esc para cerrar (v-hotkey / useHotkey).
-->
<template>
  <v-btn
    aria-label="Buscar"
    block
    class="justify-start text-text-secondary"
    max-width="460"
    prepend-icon="$buscar"
    variant="outlined"
    @click="abrir"
  >
    Buscar
    <template #append>
      <v-hotkey keys="ctrl+k" />
    </template>
  </v-btn>

  <v-dialog v-model="abierto" max-width="640" scrollable>
    <v-card>
      <v-card-text>
        <campo-busqueda
          v-model="consulta"
          autofocus
          clearable
          placeholder="Buscar cirugía, equipo, insumo o página"
        >
          <template #append-inner>
            <v-hotkey keys="escape" />
          </template>
        </campo-busqueda>
      </v-card-text>

      <v-divider />

      <v-sheet class="overflow-y-auto pa-4" height="360">
        <v-skeleton-loader v-if="cargando" type="list-item-two-line@3" />

        <estado-vacio
          v-else-if="grupos.length === 0"
          icon="$sinResultados"
          title="Sin resultados"
        />

        <template v-else>
          <v-list v-for="g in grupos" :key="g.titulo">
            <v-list-subheader>{{ g.titulo }}</v-list-subheader>

            <v-list-item
              v-for="r in g.items"
              :key="r.to"
              :active="r.indice === activo"
              :prepend-icon="r.icono"
              :subtitle="r.detalle"
              :title="r.titulo"
              @click="ir(r)"
              @mouseenter="activo = r.indice"
            />
          </v-list>
        </template>
      </v-sheet>

      <v-divider />

      <v-card-actions class="ga-4 text-body-small text-text-muted">
        <span class="d-flex align-center ga-2"><v-hotkey keys="arrowup" /><v-hotkey keys="arrowdown" /> Moverse</span>
        <span class="d-flex align-center ga-2"><v-hotkey keys="enter" /> Abrir</span>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import { computed, ref, watch } from 'vue'
  import { useRouter } from 'vue-router'
  import { useHotkey } from 'vuetify'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import { menu } from '@/config/menu'
  import { cirugias, nombreDe } from '@/services/cirugias'
  import { equipos } from '@/services/equipos'
  import { insumos } from '@/services/insumos'
  import { useAuthStore } from '@/stores/auth'

  interface Resultado { titulo: string, detalle?: string, icono: string, to: string, indice: number }
  interface Grupo { titulo: string, items: Resultado[] }
  interface GrupoBase { titulo: string, items: Omit<Resultado, 'indice'>[] }

  const router = useRouter()
  const auth = useAuthStore()

  const abierto = ref(false)
  const consulta = ref('')
  const cargando = ref(false)
  const activo = ref(0)
  const remotos = ref<GrupoBase[]>([])

  // Páginas del menú que el rol puede ver (con hijos: cada hijo es una página).
  const paginas = computed(() =>
    menu.flatMap(s => s.opciones.filter(o => auth.tieneRol(o.roles)).flatMap(o =>
      o.hijos
        ? o.hijos.map(h => ({ titulo: `${o.titulo} · ${h.titulo}`, icono: o.icono, to: h.to }))
        : [{ titulo: o.titulo, icono: o.icono, to: o.to ?? '/' }],
    )),
  )

  const grupos = computed<Grupo[]>(() => {
    const q = consulta.value.trim().toLowerCase()
    const base: GrupoBase[] = [
      ...remotos.value,
      {
        titulo: 'Páginas',
        items: paginas.value.filter(p => !q || p.titulo.toLowerCase().includes(q)).slice(0, q ? 6 : 8),
      },
    ]
    let i = 0
    return base
      .filter(g => g.items.length > 0)
      .map(g => ({ titulo: g.titulo, items: g.items.map(r => ({ ...r, indice: i++ })) }))
  })

  const planos = computed(() => grupos.value.flatMap(g => g.items))

  function abrir () {
    abierto.value = true
  }

  function ir (r: Resultado) {
    abierto.value = false
    router.push(r.to)
  }

  // Búsqueda remota con espera: solo la última consulta pinta resultados.
  let temporizador: ReturnType<typeof setTimeout> | undefined
  let secuencia = 0
  watch(consulta, q => {
    clearTimeout(temporizador)
    activo.value = 0
    const texto = (q ?? '').trim()
    if (texto.length < 2) {
      remotos.value = []
      cargando.value = false
      return
    }
    cargando.value = true
    const mia = ++secuencia
    temporizador = setTimeout(async () => {
      const [c, e, n] = await Promise.allSettled([
        cirugias.listar({ q: texto }, null, 5),
        equipos.listar({ page: 1, pageSize: 5, q: texto }),
        insumos.listar({ page: 1, pageSize: 5, q: texto }),
      ])
      if (mia !== secuencia) return
      const grupos: GrupoBase[] = []
      if (c.status === 'fulfilled') {
        grupos.push({
          titulo: 'Cirugías',
          items: c.value.data.map(x => ({
            titulo: `${x.folio} · ${nombreDe(x.procedimiento)}`,
            detalle: `${nombreDe(x.hospital)} · ${nombreDe(x.doctor)}`,
            icono: '$cirugias',
            to: `/cirugias/${x.id}`,
          })),
        })
      }
      if (e.status === 'fulfilled') {
        grupos.push({
          titulo: 'Equipos',
          items: e.value.data.map(x => ({ titulo: `${x.clave} · ${x.nombre}`, detalle: x.marcaModelo, icono: '$equipo', to: `/equipos/${x.id}` })),
        })
      }
      if (n.status === 'fulfilled') {
        grupos.push({
          titulo: 'Insumos',
          items: n.value.data.map(x => ({ titulo: `${x.clave} · ${x.descripcion}`, icono: '$insumos', to: '/insumos' })),
        })
      }
      remotos.value = grupos
      cargando.value = false
    }, 300)
  })

  watch(abierto, a => {
    if (!a) {
      consulta.value = ''
      remotos.value = []
    }
  })

  // Atajos: Ctrl K abre; ↑ ↓ Enter solo con el modal abierto.
  useHotkey('ctrl+k', abrir, { inputs: true })
  useHotkey('arrowdown', () => {
    if (abierto.value && planos.value.length > 0) activo.value = (activo.value + 1) % planos.value.length
  }, { inputs: true })
  useHotkey('arrowup', () => {
    if (abierto.value && planos.value.length > 0) activo.value = (activo.value - 1 + planos.value.length) % planos.value.length
  }, { inputs: true })
  useHotkey('enter', () => {
    const r = planos.value[activo.value]
    if (abierto.value && r) ir(r)
  }, { inputs: true })
</script>
