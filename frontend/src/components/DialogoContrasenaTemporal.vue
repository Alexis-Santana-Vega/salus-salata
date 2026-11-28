<!--
  Contraseña temporal recién generada (alta o restablecimiento de usuario).
  Se ve una sola vez: no se guarda en ningún lado del front y al cerrar se
  pierde. Botón para copiarla y aviso de que debe cambiarla al entrar.
-->
<template>
  <v-dialog v-model="abierto" persistent>
    <v-card>
      <v-card-item>
        <template #prepend>
          <v-avatar color="primary" icon="$restablecer" variant="tonal" />
        </template>

        <v-card-title>{{ titulo }}</v-card-title>
      </v-card-item>

      <v-card-text class="d-flex flex-column ga-4">
        <p class="text-body-medium text-text-secondary">
          Compártela con {{ nombre }} por un medio seguro. Solo se muestra esta vez: al cerrar ya no podrás verla.
        </p>

        <v-text-field
          :counter="false"
          hint="Al entrar, el sistema le pedirá cambiarla."
          label="Contraseña temporal"
          :model-value="contrasena"
          persistent-hint
          readonly
          :rules="[]"
        >
          <template #append-inner>
            <btn-icono aria-label="Copiar contraseña" icon="$copiar" @click="copiar" />
          </template>
        </v-text-field>
      </v-card-text>

      <v-card-actions>
        <v-spacer />
        <btn-primario @click="cerrar">Listo</btn-primario>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script lang="ts" setup>
  import { useAvisosStore } from '@/stores/avisos'

  const props = defineProps<{ titulo: string, nombre: string, contrasena: string }>()
  const emit = defineEmits<{ cerrado: [] }>()
  const abierto = defineModel<boolean>({ required: true })

  const avisos = useAvisosStore()

  async function copiar () {
    try {
      await navigator.clipboard.writeText(props.contrasena)
      avisos.exito('Contraseña copiada')
    } catch {
      avisos.error('No pudimos copiarla. Selecciónala y cópiala a mano.')
    }
  }

  function cerrar () {
    abierto.value = false
    emit('cerrado')
  }
</script>
