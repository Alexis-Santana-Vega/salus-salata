<!--
  Hoja de etiquetas QR para imprimir (docs/09 › Lector de códigos): una por
  unidad con su QR (contenido: la clave), la clave, el nombre del modelo y la
  serie si tiene. Solo existe mientras se imprime; los estilos de impresión
  (blanco y negro aunque la app esté en modo oscuro) están en
  styles/codigos.scss. Uso: ref del componente y `imprimir(etiquetas)`.
-->
<template>
  <teleport v-if="hoja.length > 0" to="body">
    <div class="hoja-etiquetas">
      <div v-for="e in hoja" :key="e.clave" class="etiqueta">
        <svg
          :aria-label="`QR de ${e.clave}`"
          class="etiqueta__qr"
          role="img"
          :viewBox="`0 0 ${e.qr.lado} ${e.qr.lado}`"
          xmlns="http://www.w3.org/2000/svg"
        >
          <path :d="e.qr.trazo" fill="currentColor" />
        </svg>

        <div class="etiqueta__texto">
          <span class="etiqueta__clave">{{ e.clave }}</span>
          <span class="etiqueta__nombre">{{ e.nombre }}</span>
          <span v-if="e.serie" class="etiqueta__serie">Serie {{ e.serie }}</span>
        </div>
      </div>
    </div>
  </teleport>
</template>

<script lang="ts" setup>
  import { nextTick, onBeforeUnmount, shallowRef } from 'vue'
  import { generarQr, type Qr } from '@/utils/qr'

  export interface Etiqueta {
    clave: string // contenido del QR
    nombre: string // nombre del modelo
    serie?: string | null
  }

  const CLASE = 'imprimiendo-etiquetas'
  const hoja = shallowRef<(Etiqueta & { qr: Qr })[]>([])

  function limpiar () {
    document.body.classList.remove(CLASE)
    window.removeEventListener('afterprint', limpiar)
    hoja.value = []
  }

  // Genera los QR, pinta la hoja y abre el diálogo de impresión del navegador.
  async function imprimir (etiquetas: Etiqueta[]) {
    if (etiquetas.length === 0) {
      return
    }
    limpiar()
    hoja.value = await Promise.all(etiquetas.map(async e => ({ ...e, qr: await generarQr(e.clave) })))
    await nextTick()
    document.body.classList.add(CLASE)
    window.addEventListener('afterprint', limpiar)
    window.print()
  }

  onBeforeUnmount(limpiar)

  defineExpose({ imprimir })
</script>
