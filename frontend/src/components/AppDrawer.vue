<!--
  Sidebar (mock: Sidebar): marca arriba, secciones con título y opciones sola o expandible.
  lg o más: fijo y siempre visible (el modelo se fuerza; solo cambia el rail); el botón
  del encabezado lo colapsa a un rail de solo iconos, con un
  tooltip por opción (las secciones con hijos llevan a su página base, la primera).
  Menor a lg (tablet y móvil): oculto y flotante.
-->
<template>
  <v-navigation-drawer
    :model-value="lgAndUp || app.drawer"
    :permanent="lgAndUp"
    :rail="rail"
    :temporary="!lgAndUp"
    @update:model-value="(v: boolean) => app.drawer = v"
  >
    <template #prepend>
      <v-list class="pa-2">
        <v-list-item v-if="!rail">
          <template #prepend>
            <app-marca tamano="32" />
          </template>

          <template #title>
            <span class="text-title-medium">Salus Salata</span>
          </template>
        </v-list-item>

        <!-- Rail: solo la marca, centrada -->
        <v-list-item v-else>
          <div class="d-flex justify-center">
            <app-marca tamano="32" />
          </div>
        </v-list-item>
      </v-list>
    </template>

    <!-- Colapsado: un icono con tooltip por opción; una línea separa las secciones -->
    <v-list v-if="rail" class="pa-2">
      <template v-for="(seccion, i) in secciones" :key="seccion.titulo">
        <v-divider v-if="i > 0" />

        <v-tooltip v-for="op in seccion.opciones" :key="op.titulo" location="end" :text="op.titulo">
          <template #activator="{ props }">
            <v-list-item
              v-bind="props"
              :active="activa(op)"
              :aria-label="op.titulo"
              :to="destino(op)"
            >
              <div class="d-flex justify-center">
                <v-icon :icon="op.icono" />
              </div>
            </v-list-item>
          </template>
        </v-tooltip>
      </template>
    </v-list>

    <v-list v-else class="pa-2">
      <template v-for="seccion in secciones" :key="seccion.titulo">
        <v-list-subheader>{{ seccion.titulo }}</v-list-subheader>

        <template v-for="op in seccion.opciones" :key="op.titulo">
          <!-- Opción expandible: módulo principal y sus altas -->
          <v-list-group v-if="op.hijos" :value="op.titulo">
            <template #activator="{ props }">
              <v-list-item v-bind="props" :prepend-icon="op.icono" :title="op.titulo" />
            </template>

            <v-list-item
              v-for="hijo in op.hijos"
              :key="hijo.to"
              exact
              :title="hijo.titulo"
              :to="hijo.to"
            />
          </v-list-group>

          <!-- Opción sola: lleva directo al módulo -->
          <v-list-item
            v-else
            exact
            :prepend-icon="op.icono"
            :title="op.titulo"
            :to="op.to"
          />
        </template>
      </template>
    </v-list>
  </v-navigation-drawer>
</template>

<script lang="ts" setup>
  import type { OpcionMenu } from '@/config/menu'
  import { computed } from 'vue'
  import { useRoute } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import AppMarca from '@/components/AppMarca.vue'
  import { menu } from '@/config/menu'
  import { useAppStore } from '@/stores/app'
  import { useAuthStore } from '@/stores/auth'

  const app = useAppStore()
  const route = useRoute()
  const { lgAndUp } = useDisplay()

  const auth = useAuthStore()

  // Rail: solo en lg o más y con el sidebar colapsado.
  const rail = computed(() => lgAndUp.value && app.rail)

  const secciones = computed(() =>
    menu
      .map(s => ({ ...s, opciones: s.opciones.filter(o => auth.tieneRol(o.roles)) }))
      .filter(s => s.opciones.length > 0),
  )

  // Página a la que lleva la opción: la suya o, con hijos, la base (la primera).
  const destino = (op: OpcionMenu) => op.hijos?.[0]?.to ?? op.to

  // Con hijos queda activa cuando se está en cualquiera de ellos.
  function activa (op: OpcionMenu) {
    return op.hijos
      ? op.hijos.some(h => route.path === h.to)
      : route.path === op.to
  }
</script>
