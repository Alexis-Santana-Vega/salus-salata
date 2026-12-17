<!--
  Alta y edición de equipo con sus unidades (mock: AltaEquipo, secciones 1 a 3).
  Serie de cada unidad: tecleada, con el lector USB o (móvil) con la cámara.
  Accesorios: Fase 9. Al editar,
  guardar o cancelar vuelve a la ficha del equipo.
-->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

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
      <btn-secundario color="error" prepend-icon="$eliminar" @click="pedirBaja({ id: id! })">Eliminar</btn-secundario>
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

      <v-col v-for="(u, i) in datos.unidades" :key="u.id ?? `nueva-${u.clave}-${i}`" cols="12">
        <renglon-lista :titulo="u.clave ? `Unidad ${u.clave}` : `Unidad ${i + 1} (clave al guardar)`" @quitar="datos.unidades.splice(i, 1)">
          <v-col cols="12" md="5">
            <v-text-field
              v-model="u.numSerie"
              :error-messages="errores[`unidades[${i}].numSerie`]"
              label="Número de serie"
              maxlength="60"
              :rules="[maximo(60), serie]"
              @update:model-value="limpiarError(`unidades[${i}].numSerie`)"
            >
              <!-- Móvil: leer la serie con la cámara (en web el lector USB escribe en el campo) -->
              <template v-if="mobile" #append-inner>
                <btn-icono :aria-label="`Leer la serie de la unidad ${u.clave || i + 1} con la cámara`" icon="$escanear" @click="leerSerie(i)" />
              </template>
            </v-text-field>
          </v-col>

          <v-col cols="12" md="4" sm="6">
            <campo-fecha
              v-model="u.fechaAlta"
              :error-messages="errores[`unidades[${i}].fechaAlta`]"
              label="Fecha de alta *"
              :max="hoy"
              :rules="[requerido, fechaNoFutura(hoy)]"
              @update:model-value="limpiarError(`unidades[${i}].fechaAlta`)"
            />
          </v-col>

          <v-col cols="12" md="3" sm="6">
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

        </renglon-lista>
      </v-col>

      <v-col cols="12">
        <btn-secundario :disabled="datos.unidades.length >= 200" prepend-icon="$agregar" @click="agregarUnidad">Agregar unidad</btn-secundario>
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

  <lector-codigos
    v-if="mobile"
    v-model="lectorAbierto"
    indicacion="Apunte al código del número de serie en la placa del equipo."
    titulo="Leer serie"
    @leido="ponerSerie"
  />
</template>

<script lang="ts" setup>
  import { computed, defineAsyncComponent, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoFecha from '@/components/CampoFecha.vue'
  import CampoGenerado from '@/components/CampoGenerado.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import FormularioCrud from '@/components/FormularioCrud.vue'
  import RenglonLista from '@/components/RenglonLista.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useFormulario } from '@/composables/useFormulario'
  import { useOpciones } from '@/composables/useOpciones'
  import { aEnvio, type DatosUnidad, equipos } from '@/services/equipos'
  import { proveedores } from '@/services/proveedores'
  import { entero, fecha, hoyISO, moneda, unidades } from '@/utils/formato'
  import { dinero, enLista, enteroMayorACero, enteroPositivo, fechaNoFutura, maximo, requerido, serie, textoGeneral } from '@/utils/rules'

  // El lector de la cámara solo se carga en móvil.
  const LectorCodigos = defineAsyncComponent(() => import('@/components/LectorCodigos.vue'))

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const id = computed(() => (route.params.id as string | undefined) || undefined)

  // Solo activos que surten equipo; el que ya tenía el registro se asegura aunque esté de baja.
  const provs = useOpciones(proveedores.listarQueSurten('EQUIPO'), 'nombre', p => ({ value: p.id, title: p.nombre }))

  const { datos, errores, error, cargando, guardando, codigoError, esEdicion, cargar, guardar, limpiarError }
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

  // Serie leída con la cámara: llena el campo de esa unidad (mismas reglas y errores).
  const lectorAbierto = ref(false)
  let unidadLeida = -1

  function leerSerie (i: number) {
    unidadLeida = i
    lectorAbierto.value = true
  }

  function ponerSerie (c: string) {
    const u = datos.unidades[unidadLeida]
    if (u) {
      u.numSerie = c.slice(0, 60)
      limpiarError(`unidades[${unidadLeida}].numSerie`)
    }
    lectorAbierto.value = false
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
