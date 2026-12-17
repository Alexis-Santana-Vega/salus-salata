<!--
  Visor de fotos a pantalla completa (docs/09 §26). Botón para girar la foto
  (de 90 en 90 grados); con varias fotos, flechas en web, deslizar en móvil
  (v-window) y tira de miniaturas abajo para saltar a cualquiera.
-->
<template>
  <v-dialog v-model="abierto" fullscreen>
    <v-card class="d-flex flex-column h-100">
      <v-toolbar color="surface" density="comfortable">
        <v-toolbar-title>
          <span class="text-title-medium">{{ titulo }}</span>
        </v-toolbar-title>

        <template #append>
          <div class="d-flex align-center ga-2">
            <span v-if="fotos.length > 1" class="text-body-medium text-text-muted">{{ actual + 1 }} de {{ fotos.length }}</span>
            <btn-accion icono="$girar" texto="Girar" @click="girar" />
            <btn-accion icono="$cerrar" texto="Cerrar" @click="abierto = false" />
          </div>
        </template>
      </v-toolbar>

      <!-- Área de la foto: ocupa el resto de la pantalla y la foto cabe completa, también girada -->
      <div class="flex-1-1 position-relative overflow-hidden">
        <v-window
          v-model="actual"
          class="position-absolute top-0 left-0 w-100 h-100"
          :continuous="fotos.length > 1"
          :show-arrows="!mobile && fotos.length > 1 ? 'hover' : false"
          :touch="fotos.length > 1"
        >
          <v-window-item v-for="(f, i) in fotos" :key="i" class="h-100">
            <div class="position-relative w-100 h-100" :style="{ containerType: 'size' }">
              <v-img
                :alt="`${titulo} ${i + 1}`"
                class="position-absolute"
                :src="f"
                :style="estiloFoto(giros[i] ?? 0)"
              />
            </div>
          </v-window-item>
        </v-window>
      </div>

      <!-- Tira de miniaturas: solo con varias fotos -->
      <v-slide-group
        v-if="fotos.length > 1"
        v-model="actual"
        center-active
        class="pa-4"
        mandatory
        :show-arrows="!mobile"
      >
        <v-slide-group-item v-for="(f, i) in fotos" :key="i" v-slot="{ isSelected, toggle }" :value="i">
          <v-card
            :aria-label="`Ver foto ${i + 1}`"
            :color="isSelected ? 'primary' : undefined"
            :variant="isSelected ? 'outlined' : 'flat'"
            @click="toggle"
          >
            <v-img
              :alt="`Miniatura ${i + 1}`"
              cover
              height="64"
              :src="f"
              width="88"
            />
          </v-card>
        </v-slide-group-item>
      </v-slide-group>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import { reactive, ref, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import BtnAccion from '@/components/BtnAccion.vue'

  const props = withDefaults(defineProps<{ fotos: string[], titulo?: string, inicial?: number }>(), { titulo: 'Foto', inicial: 0 })
  const abierto = defineModel<boolean>({ required: true })

  const { mobile } = useDisplay()
  const actual = ref(0)
  const giros = reactive<Record<number, number>>({})

  // Cada vez que se abre: en la foto pedida y sin giros.
  watch(abierto, a => {
    if (a) {
      actual.value = Math.min(props.inicial, Math.max(0, props.fotos.length - 1))
      for (const k of Object.keys(giros)) {
        delete giros[Number(k)]
      }
    }
  })

  // Centrada; de lado (90° / 270°) se intercambian ancho y alto para que quepa.
  function estiloFoto (grados: number) {
    const lado = grados % 180 !== 0
    return {
      top: '50%',
      left: '50%',
      width: lado ? '100cqh' : '100%',
      height: lado ? '100cqw' : '100%',
      transform: `translate(-50%, -50%) rotate(${grados}deg)`,
    }
  }

  function girar () {
    giros[actual.value] = ((giros[actual.value] ?? 0) + 90) % 360
  }
</script>
