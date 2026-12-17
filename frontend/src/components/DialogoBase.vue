<!--
  Diálogo estandarizado (formularios y confirmaciones). ÚNICO lugar con el encabezado
  y el pie de los diálogos: cambiarlo aquí cambia todos.
  Encabezado: título (+ subtítulo opcional) y borde inferior. Web: cerrar a la derecha.
  Móvil: pantalla completa (sin esquinas redondeadas) y chevron de regreso a la izquierda,
  salvo con `pantalla-completa` en falso (confirmaciones pequeñas), que conservan el cerrar a la derecha.
  Siempre persistente (VDialog en plugins/vuetify.ts): solo se sale con cerrar o Cancelar.
  Pie: Cancelar y la acción principal, a la derecha y de tamaño normal; el slot "izquierda"
  va al extremo opuesto (p. ej. una baja).
  Formulario: el `v-form` del slot lleva el `id` que se pasa en `form` y el botón lo envía.
  Confirmación (sin `form`): el botón emite `confirmar`. Con `peligro`, la acción es roja
  y Cancelar también.
-->
<template>
  <v-dialog v-model="abierto" :fullscreen="completa">
    <v-card>
      <v-card-item :class="completa ? 'ps-1 pe-4' : 'ps-4 pe-1'">
        <template v-if="completa" #prepend>
          <btn-icono
            aria-label="Volver"
            :disabled="enviando"
            icon="$volver"
            tabindex="-1"
            @click="abierto = false"
          />
        </template>

        <v-card-title>{{ titulo }}</v-card-title>
        <v-card-subtitle v-if="subtitulo" class="text-wrap">{{ subtitulo }}</v-card-subtitle>

        <template v-if="!completa" #append>
          <btn-icono
            aria-label="Cerrar"
            :disabled="enviando"
            icon="$close"
            tabindex="-1"
            @click="abierto = false"
          />
        </template>
      </v-card-item>

      <!-- El divisor también evita que Vuetify quite el padding superior del texto tras el encabezado. -->
      <v-divider />

      <v-card-text>
        <slot />
      </v-card-text>

      <v-divider />

      <v-card-actions>
        <slot name="izquierda" />
        <v-spacer />
        <btn-secundario :color="peligro ? 'error' : undefined" :disabled="enviando" @click="abierto = false">Cancelar</btn-secundario>

        <component
          :is="peligro ? BtnPeligro : BtnPrimario"
          :disabled="enviando"
          :form="form"
          :loading="enviando"
          :type="form ? 'submit' : 'button'"
          @click="!form && emit('confirmar')"
        >
          {{ enviando ? 'Cargando' : etiqueta }}
        </component>
      </v-card-actions>
    </v-card>

    <slot name="extra" />
  </v-dialog>
</template>

<script lang="ts" setup>
  import { computed, resolveComponent } from 'vue'
  import { useDisplay } from 'vuetify'

  const props = withDefaults(defineProps<{
    titulo: string
    subtitulo?: string
    etiqueta: string // texto de la acción principal ("Guardar", "Eliminar")
    form?: string // id del v-form que envía el botón; sin él, el botón emite `confirmar`
    enviando: boolean
    peligro?: boolean // baja: acción y Cancelar en rojo
    pantallaCompleta?: boolean // en móvil, a pantalla completa (por omisión sí; las confirmaciones pequeñas no)
  }>(), { pantallaCompleta: true })

  const emit = defineEmits<{ confirmar: [] }>()
  const abierto = defineModel<boolean>({ required: true })
  const { mobile } = useDisplay()
  const completa = computed(() => mobile.value && props.pantallaCompleta)

  // Alias globales de Vuetify (plugins/vuetify.ts).
  const BtnPrimario = resolveComponent('BtnPrimario')
  const BtnPeligro = resolveComponent('BtnPeligro')
</script>
