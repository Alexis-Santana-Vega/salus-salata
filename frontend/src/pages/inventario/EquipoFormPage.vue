<!--
  Alta y edición de equipo con sus unidades (mock: AltaEquipo, secciones 1 a 3).
  Escanear series: Fase 8. Accesorios: Fase 9. Al editar,
  guardar o cancelar vuelve a la ficha del equipo.
-->
<template>
  <error-pagina v-if="noEncontrado" codigo="404" />

  <formulario-crud
    v-else
    :cargando="cargando"
    :error="error"
    :etiqueta-guardar="esEdicion ? 'Guardar cambios' : 'Guardar equipo'"
    :guardando="guardando"
    subtitulo="Ficha técnica"
    :titulo="titulo"
    @cancelar="volver"
    @guardar="guardar"
  >
    <template v-if="esEdicion" #acciones>
      <v-btn :block="mobile" color="error" prepend-icon="$eliminar" @click="pedirBaja({ id: id! })">Eliminar</v-btn>
    </template>

    <seccion-formulario primera titulo="1 · Modelo">
      <v-col v-if="esEdicion" cols="12" md="3">
        <campo-generado label="Clave" :valor="datos.clave" />
      </v-col>

      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.nombre"
          autofocus
          :error-messages="errores.nombre"
          label="Nombre del equipo *"
          maxlength="120"
          placeholder="Lámpara quirúrgica LED"
          :rules="[requerido, maximo(120), textoGeneral]"
          @update:model-value="limpiarError('nombre')"
        />
      </v-col>

      <v-col cols="12" :md="esEdicion ? 3 : 6">
        <v-text-field
          v-model="datos.marcaModelo"
          :error-messages="errores.marcaModelo"
          label="Marca / modelo *"
          maxlength="120"
          placeholder="Gimmi LX-300"
          :rules="[requerido, maximo(120), textoGeneral]"
          @update:model-value="limpiarError('marcaModelo')"
        />
      </v-col>

      <v-col cols="12" md="6">
        <v-autocomplete
          v-model="datos.proveedorId"
          clearable
          :error-messages="errores.proveedorId"
          :items="provs.opciones.value"
          label="Proveedor"
          :loading="provs.cargando.value"
          no-data-text="No hay proveedores de equipo con ese nombre"
          :rules="[enLista(provs.opciones.value)]"
          @update:model-value="limpiarError('proveedorId')"
        />
      </v-col>

      <v-col cols="12">
        <v-textarea
          v-model="datos.notas"
          auto-grow
          :error-messages="errores.notas"
          label="Notas"
          maxlength="500"
          placeholder="Accesorios que lleva, cuidados al transportarlo…"
          rows="2"
          :rules="[maximo(500), textoGeneral]"
          @update:model-value="limpiarError('notas')"
        />
      </v-col>
    </seccion-formulario>

    <seccion-formulario titulo="2 · Costo de renta y mantenimiento">
      <v-col cols="12" md="4">
        <v-text-field
          v-model="datos.costoHora"
          :error-messages="errores.costoHora"
          :hint="esEdicion ? 'Queda en el historial desde hoy' : 'Vigente desde hoy'"
          inputmode="decimal"
          label="Costo de renta por hora (MXN) *"
          maxlength="13"
          persistent-hint
          prefix="$"
          :rules="[requerido, dinero]"
          @update:model-value="limpiarError('costoHora')"
        />
      </v-col>

      <v-col cols="12" md="4">
        <v-text-field
          v-model="datos.cicloMax"
          :error-messages="errores.cicloMax"
          inputmode="numeric"
          label="Límite de ciclo (usos) *"
          maxlength="6"
          :rules="[requerido, enteroMayorACero]"
          @update:model-value="limpiarError('cicloMax')"
        />
      </v-col>

      <v-col cols="12" md="4">
        <v-switch v-model="datos.requierePurga" label="Requiere purga" :rules="[]" />
      </v-col>

      <v-expand-transition>
        <v-col v-if="datos.requierePurga" cols="12" md="4">
          <v-text-field
            v-model="datos.purgaCada"
            :error-messages="errores.purgaCada"
            inputmode="numeric"
            label="Purga cada (usos) *"
            maxlength="6"
            :rules="[requerido, enteroMayorACero]"
            @update:model-value="limpiarError('purgaCada')"
          />
        </v-col>
      </v-expand-transition>
    </seccion-formulario>

    <seccion-formulario
      titulo="3 · Unidades"
    >
      <template #extra>
        <v-chip color="primary" :text="unidades(datos.unidades.length)" />
      </template>

      <template v-for="(u, i) in datos.unidades" :key="u.id ?? `nueva-${u.clave}-${i}`">
        <v-col cols="12" md="2">
          <campo-generado label="Unidad" :valor="u.clave || 'Al guardar'" />
        </v-col>

        <v-col cols="12" md="4">
          <v-text-field
            v-model="u.numSerie"
            :error-messages="errores[`unidades[${i}].numSerie`]"
            label="Número de serie"
            maxlength="60"
            :rules="[maximo(60), serie]"
            @update:model-value="limpiarError(`unidades[${i}].numSerie`)"
          />
        </v-col>

        <v-col cols="6" md="3">
          <v-text-field
            v-model="u.fechaAlta"
            :error-messages="errores[`unidades[${i}].fechaAlta`]"
            label="Fecha de alta *"
            :max="hoy"
            :rules="[requerido, fechaNoFutura(hoy)]"
            type="date"
            @update:model-value="limpiarError(`unidades[${i}].fechaAlta`)"
          />
        </v-col>

        <v-col cols="4" md="2">
          <v-text-field
            v-model="u.usosPrevios"
            :error-messages="errores[`unidades[${i}].usosPrevios`]"
            :hint="u.usos == null ? undefined : `${entero(u.usos)} ${u.usos === 1 ? 'uso' : 'usos'}`"
            inputmode="numeric"
            label="Usos previos *"
            maxlength="6"
            :persistent-hint="u.usos != null"
            :rules="[requerido, enteroPositivo]"
            @update:model-value="limpiarError(`unidades[${i}].usosPrevios`)"
          />
        </v-col>

        <v-col cols="2" md="1">
          <btn-icono :aria-label="`Quitar unidad ${u.clave || i + 1}`" icon="$eliminar" @click="datos.unidades.splice(i, 1)" />
        </v-col>
      </template>

      <v-col cols="12">
        <v-btn :disabled="datos.unidades.length >= 200" prepend-icon="$agregar" @click="agregarUnidad">Agregar unidad</v-btn>
      </v-col>
    </seccion-formulario>

    <seccion-formulario v-if="esEdicion" titulo="Historial de tarifas">
      <v-col cols="12">
        <v-table>
          <thead>
            <tr>
              <th>Vigente desde</th>
              <th class="text-end">Costo por hora</th>
              <th />
            </tr>
          </thead>

          <tbody>
            <tr v-for="(t, i) in datos.tarifas" :key="t.vigenteDesde">
              <td>{{ fecha(t.vigenteDesde) }}</td>
              <td class="text-end">{{ moneda(t.costoHora) }}</td>
              <td><v-chip v-if="i === 0" color="success" text="Vigente" /></td>
            </tr>
          </tbody>
        </v-table>
      </v-col>
    </seccion-formulario>
  </formulario-crud>

  <dialogo-eliminar
    v-model="bajaAbierta"
    :eliminando="eliminando"
    :texto="textoBaja"
    titulo="¿Eliminar el equipo?"
    @confirmar="confirmarBaja"
  />
</template>

<script lang="ts" setup>
  import { computed, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoGenerado from '@/components/CampoGenerado.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import FormularioCrud from '@/components/FormularioCrud.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useFormulario } from '@/composables/useFormulario'
  import { useOpciones } from '@/composables/useOpciones'
  import { aEnvio, type DatosUnidad, equipos } from '@/services/equipos'
  import { proveedores } from '@/services/proveedores'
  import { entero, fecha, hoyISO, moneda, unidades } from '@/utils/formato'
  import { dinero, enLista, enteroMayorACero, enteroPositivo, fechaNoFutura, maximo, requerido, serie, textoGeneral } from '@/utils/rules'

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const id = computed(() => (route.params.id as string | undefined) || undefined)

  // Solo activos que surten equipo; el que ya tenía el registro se asegura aunque esté de baja.
  const provs = useOpciones(proveedores.listarQueSurten('EQUIPO'), 'nombre', p => ({ value: p.id, title: p.nombre }))

  const { datos, errores, error, cargando, guardando, noEncontrado, esEdicion, guardar, limpiarError }
    = useFormulario(equipos, {
      id,
      vacio: () => ({ clave: '', nombre: '', marcaModelo: '', cicloMax: '50', requierePurga: false, purgaCada: '5', notas: '', costoHora: '', tarifas: [], unidades: [], proveedorId: null }),
      desde: e => {
        if (e.proveedor) {
          provs.asegurar({ value: e.proveedor.id, title: e.proveedor.nombre })
        }
        return {
          clave: e.clave, nombre: e.nombre, marcaModelo: e.marcaModelo, cicloMax: String(e.cicloMax),
          requierePurga: e.requierePurga, purgaCada: e.purgaCada == null ? '5' : String(e.purgaCada),
          notas: e.notas ?? '',
          costoHora: String(e.costoHora), tarifas: e.tarifas,
          unidades: e.unidades.map((u): DatosUnidad => ({ ...u, usosPrevios: String(u.usosPrevios) })),
          proveedorId: e.proveedor?.id ?? null,
        }
      },
      enviar: aEnvio,
      mensajes: { creado: 'Equipo dado de alta', actualizado: 'Equipo actualizado' },
      alGuardar: volver,
    })

  const titulo = computed(() => (esEdicion.value ? 'Editar equipo' : 'Alta de equipo'))
  const textoBaja = computed(() => `${datos.clave} ${datos.nombre} dejará de aparecer al programar cirugías. Su clave no se podrá volver a usar.`)

  // En móvil la baja se hace desde aquí (la lista solo abre la edición).
  const { abierto: bajaAbierta, eliminando, pedir: pedirBaja, confirmar: confirmarBaja }
    = useBaja<{ id: string }>(equipos.eliminar, 'Equipo eliminado', () => router.push('/equipos'))

  const hoy = hoyISO()

  function agregarUnidad () {
    datos.unidades.push({ clave: '', numSerie: '', fechaAlta: hoy, usosPrevios: '0' })
  }

  // Al editar se vuelve a la ficha; el alta vuelve al listado.
  function volver () {
    router.push(id.value ? `/equipos/${id.value}` : '/equipos')
  }

  // "+ Agregar unidades" desde la ficha: al terminar de cargar se agrega un renglón nuevo.
  watch(cargando, (ahora, antes) => {
    if (antes && !ahora && !error.value && route.query.agregar !== undefined) {
      agregarUnidad()
    }
  })
</script>
