<!--
  Carga de fotos (docs/09 §26): arrastrar y soltar o tocar para elegir, una o
  varias (`multiple`). Cada foto elegida se ve en la lista con su miniatura y
  su tamaño, y se puede quitar; el tipo y el tamaño se validan con un mensaje
  claro. Las miniaturas son data: URL (la CSP no permite blob:). El modelo
  siempre es una lista de archivos.
-->
<template>
  <v-file-upload
    v-model="archivos"
    :browse-text="multiple ? 'Elegir fotos' : 'Elegir foto'"
    clearable
    :disabled="disabled"
    divider-text="o"
    :error-messages="errorMessages"
    :filter-by-type="tipos.join(',')"
    :multiple="multiple"
    :rules="[imagen(tipos, maxBytes)]"
    show-size
    :subtitle="`JPEG, PNG o WebP, máx. ${maxMb} MB${multiple ? ' cada una' : ''}`"
    :title="titulo"
    @rejected="rechazadas"
  >
    <template #item="{ file, props: item }">
      <v-list-item :subtitle="tamano(file.size)" :title="file.name">
        <template #prepend>
          <v-avatar :image="miniaturas.get(file)" size="56">
            <v-icon v-if="!miniaturas.get(file)" icon="$foto" />
          </v-avatar>
        </template>

        <template #append>
          <btn-accion
            color="error"
            icono="$eliminar"
            :objeto="file.name"
            texto="Quitar"
            @click="item['onClick:remove']()"
          />
        </template>
      </v-list-item>
    </template>
  </v-file-upload>
</template>

<script lang="ts" setup>
  import { computed, reactive, watch } from 'vue'
  import { useDisplay } from 'vuetify'
  import BtnAccion from '@/components/BtnAccion.vue'
  import { useAvisosStore } from '@/stores/avisos'
  import { imagen } from '@/utils/rules'

  const props = withDefaults(defineProps<{
    tipos: readonly string[]
    maxBytes: number
    multiple?: boolean
    disabled?: boolean
    errorMessages?: string[]
  }>(), { multiple: false, disabled: false, errorMessages: () => [] })
  const archivos = defineModel<File[]>({ default: () => [] })

  const { mobile } = useDisplay()
  const avisos = useAvisosStore()
  const maxMb = computed(() => Math.round(props.maxBytes / 1024 / 1024))

  // En móvil no se arrastra: se toca para elegir.
  const titulo = computed(() => {
    if (mobile.value) {
      return props.multiple ? 'Fotos' : 'Foto'
    }
    return props.multiple ? 'Arrastre las fotos aquí' : 'Arrastre la foto aquí'
  })

  // Miniaturas por archivo, leídas una sola vez.
  const miniaturas = reactive(new Map<File, string>())
  watch(archivos, lista => {
    for (const f of miniaturas.keys()) {
      if (!lista.includes(f)) {
        miniaturas.delete(f)
      }
    }
    for (const f of lista) {
      if (!miniaturas.has(f) && props.tipos.includes(f.type)) {
        miniaturas.set(f, '')
        const lector = new FileReader()
        lector.addEventListener('load', () => miniaturas.set(f, String(lector.result)))
        lector.readAsDataURL(f)
      }
    }
  }, { immediate: true })

  function rechazadas (lista: File[]) {
    avisos.error(lista.length === 1
      ? `${lista[0]!.name} no es una foto JPEG, PNG o WebP`
      : `${lista.length} archivos no son fotos JPEG, PNG o WebP`)
  }

  function tamano (bytes: number) {
    return bytes >= 1024 * 1024 ? `${(bytes / 1024 / 1024).toFixed(1)} MB` : `${Math.max(1, Math.round(bytes / 1024))} KB`
  }
</script>
