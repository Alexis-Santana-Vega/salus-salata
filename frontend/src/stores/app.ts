// Estado de la interfaz: tema y sidebar. La preferencia de tema se guarda
// en este navegador; cuando exista el perfil se guardará por usuario.
import { defineStore } from 'pinia'
import { ref, watch } from 'vue'
import { useTheme } from 'vuetify'

const CLAVE_TEMA = 'salus.tema'
const CLAVE_RAIL = 'salus.rail'

export const useAppStore = defineStore('app', () => {
  const theme = useTheme()
  const drawer = ref(false) // oculto/visible en pantallas menores a lg (sidebar flotante)
  const rail = ref(false) // lg o más: sidebar colapsado a solo iconos
  const inspector = ref(false) // solo desarrollo: inspector de espacios

  // Recupera el tema guardado (si el almacenamiento está bloqueado, se ignora).
  try {
    const guardado = localStorage.getItem(CLAVE_TEMA)
    if (guardado === 'salus' || guardado === 'salusOscuro') {
      theme.change(guardado)
    }
  } catch {
    // almacenamiento bloqueado: se usa el tema por defecto
  }

  // Recupera si el sidebar quedó colapsado.
  try {
    rail.value = localStorage.getItem(CLAVE_RAIL) === '1'
  } catch {
    // almacenamiento bloqueado: sidebar abierto
  }

  watch(rail, activo => {
    try {
      localStorage.setItem(CLAVE_RAIL, activo ? '1' : '0')
    } catch {
      // almacenamiento bloqueado: no se recuerda
    }
  })

  function alternarTema () {
    theme.toggle(['salus', 'salusOscuro'])
  }

  watch(() => theme.global.name.value, nombre => {
    try {
      localStorage.setItem(CLAVE_TEMA, nombre)
    } catch {
    // almacenamiento bloqueado: se usa el tema por defecto
    }
  })

  return { drawer, rail, inspector, alternarTema, esOscuro: () => theme.global.current.value.dark }
})
