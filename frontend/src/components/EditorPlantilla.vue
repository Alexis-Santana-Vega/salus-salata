<!--
  Renglones de una plantilla de material (mock: AltaProcedimiento › "Plantilla
  base"): la del procedimiento y la de cada kit (docs/09 §18). Cada renglón es
  un modelo de equipo o un insumo con su cantidad; en móvil, un renglón por
  bloque en una columna. Va dentro de un FormularioCrud (usa su v-form).
-->
<template>
  <seccion-formulario :titulo="titulo">
    <template #extra>
      <v-spacer />

      <div class="d-flex flex-wrap ga-2">
        <v-btn :disabled="filas.length >= MAX_ELEMENTOS" prepend-icon="$agregar" @click="agregar('EQUIPO')">Agregar equipo</v-btn>
        <v-btn :disabled="filas.length >= MAX_ELEMENTOS" prepend-icon="$agregar" @click="agregar('INSUMO')">Agregar insumo</v-btn>
      </div>
    </template>

    <v-expand-transition>
      <v-col v-if="errores[campo]" cols="12">
        <v-alert :text="errores[campo]![0]" type="error" />
      </v-col>
    </v-expand-transition>

    <v-col v-if="filas.length === 0" cols="12">
      <estado-vacio icon="$vacio" sin-padding :text="textoVacio" title="Plantilla vacía" />
    </v-col>

    <template v-for="(f, i) in filas" :key="f.fila">
      <v-col v-if="!mobile" class="d-flex align-center" md="2">
        <v-chip :color="f.tipo === 'EQUIPO' ? 'info' : undefined" :text="f.tipo === 'EQUIPO' ? 'Equipo' : 'Insumo'" />
      </v-col>

      <v-col cols="12" md="6">
        <v-autocomplete
          v-model="f.id"
          :error-messages="errores[`${campo}[${i}].${f.tipo === 'EQUIPO' ? 'equipoId' : 'insumoId'}`]"
          :hint="f.activo === false ? 'Dado de baja' : undefined"
          :items="opcionesDe(f)"
          :label="f.tipo === 'EQUIPO' ? 'Equipo *' : 'Insumo *'"
          :loading="f.tipo === 'EQUIPO' ? equipos.cargando.value : insumos.cargando.value"
          :no-data-text="f.tipo === 'EQUIPO' ? 'No hay equipos con ese nombre' : 'No hay insumos con ese nombre'"
          persistent-hint
          :rules="[requerido, disponible(() => repetido(i))]"
          @update:model-value="elegido(f, `${campo}[${i}].${f.tipo === 'EQUIPO' ? 'equipoId' : 'insumoId'}`)"
        />
      </v-col>

      <v-col cols="9" md="3">
        <v-number-input
          v-model="f.cantidad"
          :error-messages="errores[`${campo}[${i}].cantidad`]"
          :label="f.tipo === 'EQUIPO' ? 'Unidades *' : 'Piezas *'"
          :max="MAX_CANTIDAD[f.tipo]"
          :min="1"
          :rules="[requerido, enteroEntre(1, MAX_CANTIDAD[f.tipo])]"
          @update:model-value="limpiar(`${campo}[${i}].cantidad`)"
        />
      </v-col>

      <v-col cols="3" md="1">
        <btn-icono :aria-label="`Quitar elemento ${i + 1}`" icon="$eliminar" @click="filas.splice(i, 1)" />
      </v-col>
    </template>
  </seccion-formulario>
</template>

<script lang="ts" setup>
  import type { Opcion } from '@/composables/useOpciones'
  import { useDisplay } from 'vuetify'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useOpciones } from '@/composables/useOpciones'
  import { equipos as apiEquipos } from '@/services/equipos'
  import { insumos as apiInsumos } from '@/services/insumos'
  import { type FilaPlantilla, MAX_CANTIDAD, MAX_ELEMENTOS, nuevaFila, type TipoElemento } from '@/services/plantillas'
  import { disponible, enteroEntre, requerido } from '@/utils/rules'

  const props = defineProps<{
    titulo: string
    campo: string // nombre de la lista en la API: "plantilla" o "elementos"
    errores: Record<string, string[]>
    textoVacio?: string
  }>()
  const emit = defineEmits<{ limpiar: [campo: string] }>()
  const filas = defineModel<FilaPlantilla[]>({ required: true })

  const { mobile } = useDisplay()

  const equipos = useOpciones(apiEquipos.listar, 'nombre', e => ({ value: e.id, title: e.nombre, subtitle: e.clave }))
  const insumos = useOpciones(apiInsumos.listar, 'descripcion', n => ({ value: n.id, title: n.descripcion, subtitle: n.clave }))

  // Opciones del catálogo más la del propio renglón si venía guardada y no está en la
  // primera página (p. ej. dada de baja). Al elegir otra, el renglón deja de ser el guardado.
  function opcionesDe (f: FilaPlantilla) {
    const base: Opcion[] = f.tipo === 'EQUIPO' ? equipos.opciones.value : insumos.opciones.value
    const lista = base.map(o => ({ value: o.value, title: o.title, props: { subtitle: o.subtitle } }))
    if (f.id && f.nombre && !base.some(o => o.value === f.id)) {
      lista.push({ value: f.id, title: f.nombre, props: { subtitle: f.clave } })
    }
    return lista
  }

  function elegido (f: FilaPlantilla, campo: string) {
    f.activo = undefined
    f.nombre = undefined
    limpiar(campo)
  }

  // Un mismo equipo o insumo solo una vez: el repetido marca su renglón.
  function repetido (i: number) {
    const f = filas.value[i]
    if (!f?.id) {
      return ''
    }
    const antes = filas.value.slice(0, i).some(o => o.tipo === f.tipo && o.id === f.id)
    return antes ? 'Este elemento ya está en la lista' : ''
  }

  function agregar (tipo: TipoElemento) {
    filas.value.push(nuevaFila(tipo))
    limpiar(props.campo)
  }

  function limpiar (campo: string) {
    emit('limpiar', campo)
  }
</script>
