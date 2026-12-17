<!--
  Enlace de activación recién generado (alta o restablecimiento de usuario,
  docs/09 §25). Se ve una sola vez: no se guarda en ningún lado del front y
  al cerrar se pierde. Copiar, y Compartir donde el sistema lo ofrece
  (celular: WhatsApp, mensajes…).
-->
<template>
  <v-dialog v-model="abierto" persistent>
    <v-card>
      <v-card-item>
        <template #prepend>
          <v-avatar color="primary" icon="$enlace" variant="tonal" />
        </template>

        <v-card-title>{{ titulo }}</v-card-title>
      </v-card-item>

      <v-card-text>
        <v-row>
          <v-col cols="12">
            <p class="text-body-medium text-text-secondary">
              Con este enlace, {{ nombre }} elige su contraseña. Se muestra solo esta vez y sirve una sola vez.
            </p>
          </v-col>

          <v-col cols="12">
            <v-text-field
              :counter="false"
              :hint="`Vence el ${fechaHora(activacion.expiraEn)}`"
              label="Enlace de acceso"
              :model-value="enlace"
              persistent-hint
              readonly
              :rules="[]"
            >
              <template #append-inner>
                <btn-icono aria-label="Copiar enlace" icon="$copiar" @click="copiar" />
              </template>
            </v-text-field>
          </v-col>
        </v-row>
      </v-card-text>

      <v-card-actions>
        <btn-secundario v-if="puedeCompartir" prepend-icon="$compartir" @click="compartir">Compartir</btn-secundario>
        <v-spacer />
        <btn-primario @click="cerrar">Listo</btn-primario>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import type { Activacion } from '@/services/usuarios'
  import { computed } from 'vue'
  import { enlaceActivacion } from '@/services/usuarios'
  import { useAvisosStore } from '@/stores/avisos'
  import { fechaHora } from '@/utils/formato'

  const props = defineProps<{ titulo: string, nombre: string, activacion: Activacion }>()
  const emit = defineEmits<{ cerrado: [] }>()
  const abierto = defineModel<boolean>({ required: true })

  const avisos = useAvisosStore()
  const enlace = computed(() => enlaceActivacion(props.activacion))
  const puedeCompartir = typeof navigator.share === 'function'

  async function copiar () {
    try {
      await navigator.clipboard.writeText(enlace.value)
      avisos.exito('Enlace copiado')
    } catch {
      avisos.error('No se pudo copiar. Cópielo manualmente.')
    }
  }

  async function compartir () {
    try {
      await navigator.share({ title: 'Acceso a Salus', text: `Enlace de acceso para ${props.nombre}`, url: enlace.value })
    } catch {
      // Cancelado por el usuario: no es un error.
    }
  }

  function cerrar () {
    abierto.value = false
    emit('cerrado')
  }
</script>
