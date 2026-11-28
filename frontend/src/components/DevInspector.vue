<!--
  SOLO DESARROLLO (AppLayout lo carga únicamente con import.meta.env.DEV; no
  entra al build de producción). Con el interruptor de la cuenta encendido
  pinta, sobre TODOS los elementos, sus cajas como el inspector del
  navegador: borde (primario), padding (verde) y margen (naranja), atenuadas.
  El elemento bajo el cursor se resalta con tonos fuertes y una etiqueta con
  tamaño, padding y margen; el resto queda opaco.
  Es una herramienta de depuración: sus colores usan el tema, no la paleta de la app.
-->
<template>
  <div v-if="app.inspector" ref="capa" aria-hidden="true" class="dev-inspector dev-inspector-base" />
  <div v-if="app.inspector" ref="resalte" aria-hidden="true" class="dev-inspector" />
  <div v-if="app.inspector" ref="etiqueta" class="dev-inspector-etiqueta" />
</template>

<script lang="ts" setup>
  import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
  import { useAppStore } from '@/stores/app'

  const app = useAppStore()
  const capa = ref<HTMLElement>()
  const resalte = ref<HTMLElement>()
  const etiqueta = ref<HTMLElement>()

  const MAX = 4000 // tope de elementos pintados para no frenar la página
  const tono = (nombre: string, alfa: number) => `rgba(var(--v-theme-${nombre}), ${alfa})`

  let pendiente = 0
  let observador: MutationObserver | undefined
  let bajoCursor: HTMLElement | null = null

  const px = (v: string) => Number.parseFloat(v) || 0

  function caja (estilo: Partial<CSSStyleDeclaration>) {
    const d = document.createElement('div')
    Object.assign(d.style, { position: 'fixed', boxSizing: 'border-box', pointerEvents: 'none' }, estilo)
    return d
  }

  // Cajas de un elemento: margen, padding y borde. `fuerte` = el del cursor.
  function cajas (el: HTMLElement, fuerte: boolean) {
    const r = el.getBoundingClientRect()
    if (r.width === 0 && r.height === 0) return []
    const e = getComputedStyle(el)
    if (e.display === 'none' || e.display === 'contents' || e.visibility === 'hidden') return []
    const m = [px(e.marginTop), px(e.marginRight), px(e.marginBottom), px(e.marginLeft)]
    const b = [px(e.borderTopWidth), px(e.borderRightWidth), px(e.borderBottomWidth), px(e.borderLeftWidth)]
    const p = [px(e.paddingTop), px(e.paddingRight), px(e.paddingBottom), px(e.paddingLeft)]
    const alfa = fuerte ? 0.6 : 0.5
    const salida: HTMLElement[] = []

    // Margen: marco naranja alrededor de la caja.
    if (m.some(v => v > 0)) {
      salida.push(caja({
        top: `${r.top - m[0]!}px`,
        left: `${r.left - m[3]!}px`,
        width: `${r.width + m[1]! + m[3]!}px`,
        height: `${r.height + m[0]! + m[2]!}px`,
        borderStyle: 'solid',
        borderColor: tono('warning', alfa),
        borderWidth: m.map(v => `${Math.max(v, 0)}px`).join(' '),
      }))
    }
    // Padding: marco verde dentro del borde.
    if (p.some(v => v > 0)) {
      salida.push(caja({
        top: `${r.top + b[0]!}px`,
        left: `${r.left + b[3]!}px`,
        width: `${r.width - b[1]! - b[3]!}px`,
        height: `${r.height - b[0]! - b[2]!}px`,
        borderStyle: 'solid',
        borderColor: tono('success', alfa),
        borderWidth: p.map(v => `${v}px`).join(' '),
      }))
    }
    // Borde del elemento.
    salida.push(caja({
      top: `${r.top}px`,
      left: `${r.left}px`,
      width: `${r.width}px`,
      height: `${r.height}px`,
      outline: `${fuerte ? 2 : 1}px solid ${tono('primary', fuerte ? 1 : 0.7)}`,
      outlineOffset: '-1px',
    }))
    return salida
  }

  const propio = (el: Element) => !!el.closest('.dev-inspector, .dev-inspector-etiqueta')

  // Capa base: todos los elementos, atenuada por CSS (opacity).
  function pintar () {
    pendiente = 0
    if (!capa.value) return
    const fragmento = document.createDocumentFragment()
    let n = 0
    for (const el of document.body.querySelectorAll<HTMLElement>('*')) {
      if (n >= MAX) break
      if (propio(el)) continue
      // Dentro de un svg solo se pinta el svg, no cada trazo.
      if (el.closest('svg') && el.tagName.toLowerCase() !== 'svg') continue
      const hechas = cajas(el, false)
      if (hechas.length > 0) n++
      fragmento.append(...hechas)
    }
    capa.value.replaceChildren(fragmento)
    resaltar()
  }

  // Capa de resalte: solo el elemento bajo el cursor, a opacidad completa.
  function resaltar () {
    if (!resalte.value) return
    resalte.value.replaceChildren(...(bajoCursor ? cajas(bajoCursor, true) : []))
    if (capa.value) capa.value.style.opacity = bajoCursor ? '0.25' : '0.6'
  }

  // Un solo repintado por cuadro, sin importar cuántos eventos lleguen.
  function programar () {
    if (!pendiente) pendiente = requestAnimationFrame(pintar)
  }

  function describir (el: HTMLElement) {
    const e = getComputedStyle(el)
    const r = el.getBoundingClientRect()
    const lado = (a: string, b: string, c: string, d: string) =>
      [a, b, c, d].map(v => Math.round(px(v))).join(' ')
    const clase = [...el.classList].slice(0, 3).map(c => `.${c}`).join('')
    return `${el.tagName.toLowerCase()}${clase} · ${Math.round(r.width)}×${Math.round(r.height)}
padding ${lado(e.paddingTop, e.paddingRight, e.paddingBottom, e.paddingLeft)}
margen ${lado(e.marginTop, e.marginRight, e.marginBottom, e.marginLeft)}`
  }

  function alMover (ev: MouseEvent) {
    const el = etiqueta.value
    const objetivo = ev.target as HTMLElement | null
    if (!el || !objetivo || propio(objetivo)) return
    if (objetivo !== bajoCursor) {
      bajoCursor = objetivo
      resaltar()
    }
    el.textContent = describir(objetivo)
    Object.assign(el.style, {
      display: 'block',
      left: `${Math.min(ev.clientX + 12, window.innerWidth - 260)}px`,
      top: `${Math.min(ev.clientY + 16, window.innerHeight - 70)}px`,
    })
  }

  function activar () {
    globalThis.addEventListener('scroll', programar, true)
    globalThis.addEventListener('resize', programar)
    globalThis.addEventListener('mousemove', alMover)
    // Los cambios de la propia capa no cuentan (evita un bucle).
    observador = new MutationObserver(cambios => {
      if (cambios.every(c => (c.target as HTMLElement).closest?.('.dev-inspector, .dev-inspector-etiqueta'))) return
      programar()
    })
    observador.observe(document.body, { childList: true, subtree: true, attributes: true })
    programar()
  }

  function desactivar () {
    globalThis.removeEventListener('scroll', programar, true)
    globalThis.removeEventListener('resize', programar)
    globalThis.removeEventListener('mousemove', alMover)
    observador?.disconnect()
    cancelAnimationFrame(pendiente)
    pendiente = 0
    bajoCursor = null
  }

  watch(() => app.inspector, async activo => {
    if (activo) {
      await nextTick()
      activar()
    } else {
      desactivar()
    }
  }, { immediate: true })

  onBeforeUnmount(desactivar)
</script>

<style>
/* Solo desarrollo: capas por encima de todo, sin capturar el ratón. */
.dev-inspector {
  position: fixed;
  inset: 0;
  z-index: 99998;
  pointer-events: none;
}

.dev-inspector-base {
  opacity: .6;
}

.dev-inspector-etiqueta {
  display: none;
  position: fixed;
  z-index: 99999;
  pointer-events: none;
  max-width: 260px;
  padding: 6px 8px;
  border-radius: 6px;
  background: rgb(var(--v-theme-on-surface));
  color: rgb(var(--v-theme-surface));
  font: 11px/1.4 ui-monospace, monospace;
  white-space: pre-line;
}
</style>
