/**
 * Opciones de un catálogo para selects y autocompletes: trae la primera página
 * (hasta 100, ordenada) al montar. `asegurar` agrega una opción que ya está
 * elegida en un registro aunque no venga en esa página (p. ej. al editar).
 */
import type { Pagina } from '@/services/api'
import type { ParametrosListado } from '@/services/recursos'
import { onMounted, ref, shallowRef } from 'vue'

export interface Opcion {
  value: string
  title: string
  subtitle?: string
  extra?: number // dato numérico de apoyo (stock, unidades)
}

export function useOpciones<T> (
  listar: (p: ParametrosListado) => Promise<Pagina<T>>,
  sort: string,
  aOpcion: (t: T) => Opcion,
) {
  const opciones = shallowRef<Opcion[]>([])
  const cargando = ref(false)

  async function cargar () {
    cargando.value = true
    try {
      const r = await listar({ page: 1, pageSize: 100, sort })
      const nuevas = r.data.map(t => aOpcion(t))
      // Conserva las que se aseguraron antes de que llegara la lista.
      const extra = opciones.value.filter(o => !nuevas.some(n => n.value === o.value))
      opciones.value = [...nuevas, ...extra]
    } catch {
      // El campo queda sin opciones; el error real se ve al guardar.
    } finally {
      cargando.value = false
    }
  }

  function asegurar (o: Opcion) {
    if (!opciones.value.some(x => x.value === o.value)) {
      opciones.value = [...opciones.value, o]
    }
  }

  function titulo (value: string | null | undefined) {
    return opciones.value.find(o => o.value === value)?.title ?? ''
  }

  onMounted(cargar)

  return { opciones, cargando, asegurar, titulo }
}
