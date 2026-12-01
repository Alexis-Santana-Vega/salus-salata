/**
 * Estado de la conexión con la API. Se pierde cuando el navegador queda sin
 * red (evento `offline`) o una petición no llega al servidor (error de red o
 * 502/504 del proxy); se recupera con la siguiente respuesta del servidor.
 * El aviso (AvisoConexion) no bloquea la pantalla ni recarga la página: lo
 * capturado se conserva.
 */
import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useConexionStore = defineStore('conexion', () => {
  const perdida = ref(false)
  const verificando = ref(false)

  function marcar (hayConexion: boolean) {
    perdida.value = !hayConexion
  }

  // Comprueba la API con /health (sin sesión ni reintentos de refresh).
  async function verificar () {
    if (verificando.value) {
      return
    }
    verificando.value = true
    try {
      const res = await fetch('/api/v1/health', { headers: { Accept: 'application/json' }, cache: 'no-store' })
      perdida.value = res.status === 502 || res.status === 504
    } catch {
      perdida.value = true
    } finally {
      verificando.value = false
    }
  }

  return { perdida, verificando, marcar, verificar }
})
