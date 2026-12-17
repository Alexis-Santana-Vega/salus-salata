/**
 * Reactivar un registro dado de baja: sin confirmación (es reversible), avisa
 * con un toast y recarga el listado. El error también sale como toast.
 */
import { ref } from 'vue'
import { ApiError } from '@/services/api'
import { useAvisosStore } from '@/stores/avisos'

export function useReactivar<T extends { id: string }> (reactivar: (id: string) => Promise<unknown>, mensaje: string, despues: () => unknown) {
  const avisos = useAvisosStore()
  const reactivando = ref(false)

  async function ejecutar (r: T) {
    reactivando.value = true
    try {
      await reactivar(r.id)
      avisos.exito(mensaje)
      await despues()
    } catch (error_) {
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.')
    } finally {
      reactivando.value = false
    }
  }

  return { reactivando, reactivar: ejecutar }
}
