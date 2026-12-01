<!-- Alta y edición de hospital con sus contactos, ubicación y foto (mock: AltaHospital; docs/09 §20). -->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <formulario-crud
    v-else
    :cargando="cargando"
    :error="error"
    :etiqueta-guardar="esEdicion ? 'Guardar cambios' : 'Guardar hospital'"
    :guardando="guardando"
    subtitulo="Destino de la renta"
    :titulo="titulo"
    @cancelar="volver"
    @guardar="guardar"
  >
    <template v-if="esEdicion" #acciones>
      <v-btn :block="mobile" color="error" prepend-icon="$eliminar" @click="pedirBaja({ id: id! })">Eliminar</v-btn>
    </template>

    <seccion-formulario primera titulo="Datos generales">
      <v-col v-if="esEdicion" cols="12" md="3">
        <campo-generado label="Clave" :valor="datos.clave" />
      </v-col>

      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.nombre"
          autofocus
          :error-messages="errores.nombre"
          label="Nombre del hospital *"
          maxlength="150"
          :rules="[requerido, maximo(150), textoGeneral]"
          @update:model-value="limpiarError('nombre')"
        />
      </v-col>

      <v-col cols="12" md="3">
        <v-text-field
          v-model="datos.telefono"
          :error-messages="errores.telefono"
          inputmode="tel"
          label="Teléfono"
          maxlength="20"
          :rules="[telefono, maximo(20)]"
          type="tel"
          @update:model-value="limpiarError('telefono')"
        />
      </v-col>
    </seccion-formulario>

    <seccion-formulario titulo="Ubicación">
      <campos-direccion v-model="datos.direccion" :errores="errores" obligatoria @limpiar="limpiarError" />

      <v-col cols="6" md="3">
        <v-text-field
          v-model="datos.latitud"
          :error-messages="errores.latitud"
          inputmode="decimal"
          label="Latitud"
          maxlength="11"
          placeholder="20.1011"
          :rules="[coordenada(-90, 90, 'Latitud'), juntoCon(() => datos.longitud, 'Capture también la latitud')]"
          @update:model-value="limpiarError('latitud')"
        />
      </v-col>

      <v-col cols="6" md="3">
        <v-text-field
          v-model="datos.longitud"
          :error-messages="errores.longitud"
          inputmode="decimal"
          label="Longitud"
          maxlength="11"
          placeholder="-98.7591"
          :rules="[coordenada(-180, 180, 'Longitud'), juntoCon(() => datos.latitud, 'Capture también la longitud')]"
          @update:model-value="limpiarError('longitud')"
        />
      </v-col>

      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.ligaMapa"
          :error-messages="errores.ligaMapa"
          inputmode="url"
          label="Liga del mapa"
          maxlength="500"
          placeholder="https://maps.google.com/…"
          :rules="[ligaHttps, maximo(500)]"
          type="url"
          @update:model-value="limpiarError('ligaMapa')"
        />
      </v-col>
    </seccion-formulario>

    <seccion-formulario titulo="Foto">
      <v-col cols="12" md="4">
        <v-fade-transition mode="out-in">
          <v-img
            v-if="vistaPrevia"
            :key="vistaPrevia"
            alt="Foto del hospital"
            :aspect-ratio="4 / 3"
            cover
            rounded="lg"
            :src="vistaPrevia"
          />

          <estado-vacio v-else icon="$foto" sin-padding title="Sin foto" />
        </v-fade-transition>
      </v-col>

      <v-col class="d-flex flex-column ga-2" cols="12" md="8">
        <v-file-input
          v-model="archivo"
          accept="image/jpeg,image/png,image/webp"
          :error-messages="errores.foto"
          label="Foto (JPEG, PNG o WebP, máx. 2 MB)"
          prepend-icon=""
          prepend-inner-icon="$foto"
          :rules="[imagen(TIPOS_FOTO, FOTO_MAX_BYTES)]"
          @update:model-value="elegirFoto"
        />

        <div v-if="vistaPrevia">
          <v-btn prepend-icon="$quitarFoto" @click="quitarLaFoto">Quitar foto</v-btn>
        </div>
      </v-col>
    </seccion-formulario>

    <seccion-formulario titulo="Contactos">
      <template v-for="(c, i) in datos.contactos" :key="i">
        <v-col cols="12" md="5">
          <v-text-field
            v-model="c.nombre"
            :error-messages="errores[`contactos[${i}].nombre`]"
            label="Nombre *"
            maxlength="120"
            :rules="[requerido, maximo(120), nombrePersona]"
            @update:model-value="limpiarError(`contactos[${i}].nombre`)"
          />
        </v-col>

        <v-col cols="12" md="3">
          <v-text-field
            v-model="c.puesto"
            :error-messages="errores[`contactos[${i}].puesto`]"
            label="Puesto"
            maxlength="60"
            :rules="[maximo(60), textoGeneral]"
            @update:model-value="limpiarError(`contactos[${i}].puesto`)"
          />
        </v-col>

        <v-col cols="10" md="3">
          <v-text-field
            v-model="c.telefono"
            :error-messages="errores[`contactos[${i}].telefono`]"
            inputmode="tel"
            label="Teléfono"
            maxlength="20"
            :rules="[telefono, maximo(20)]"
            type="tel"
            @update:model-value="limpiarError(`contactos[${i}].telefono`)"
          />
        </v-col>

        <v-col cols="2" md="1">
          <btn-icono :aria-label="`Quitar contacto ${i + 1}`" icon="$eliminar" @click="datos.contactos.splice(i, 1)" />
        </v-col>
      </template>

      <v-col cols="12">
        <v-btn :disabled="datos.contactos.length >= 20" prepend-icon="$agregar" @click="datos.contactos.push({ nombre: '', puesto: '', telefono: '' })">
          Agregar contacto
        </v-btn>
      </v-col>
    </seccion-formulario>
  </formulario-crud>

  <dialogo-eliminar
    v-model="bajaAbierta"
    :eliminando="eliminando"
    :texto="textoBaja"
    titulo="¿Eliminar el hospital?"
    @confirmar="confirmarBaja"
  />
</template>

<script lang="ts" setup>
  import { computed, ref } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoGenerado from '@/components/CampoGenerado.vue'
  import CamposDireccion from '@/components/CamposDireccion.vue'
  import DialogoEliminar from '@/components/DialogoEliminar.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import FormularioCrud from '@/components/FormularioCrud.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useBaja } from '@/composables/useBaja'
  import { useFormulario } from '@/composables/useFormulario'
  import { ApiError } from '@/services/api'
  import {
    aEnvio, comoDataUrl, FOTO_MAX_BYTES, fotoDataUrl, type Hospital, hospitales, quitarFoto, subirFoto, TIPOS_FOTO,
  } from '@/services/hospitales'
  import { useAvisosStore } from '@/stores/avisos'
  import { direccionVacia } from '@/utils/direccion'
  import {
    coordenada, imagen, juntoCon, ligaHttps, maximo, nombrePersona, requerido, telefono, textoGeneral,
  } from '@/utils/rules'

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const id = computed(() => (route.params.id as string | undefined) || undefined)

  const { datos, errores, error, cargando, guardando, codigoError, esEdicion, cargar, guardar, limpiarError }
    = useFormulario(hospitales, {
      id,
      vacio: () => ({ clave: '', nombre: '', telefono: '', direccion: direccionVacia(), latitud: '', longitud: '', ligaMapa: '', contactos: [] }),
      desde: h => {
        cargarFoto(h)
        return {
          clave: h.clave, nombre: h.nombre, telefono: h.telefono, direccion: { ...h.direccion },
          latitud: h.latitud == null ? '' : String(h.latitud), longitud: h.longitud == null ? '' : String(h.longitud),
          ligaMapa: h.ligaMapa, contactos: h.contactos.map(c => ({ ...c })),
        }
      },
      enviar: aEnvio,
      mensajes: { creado: 'Hospital dado de alta', actualizado: 'Hospital actualizado' },
      alGuardar: guardarFoto,
    })

  const titulo = computed(() => (esEdicion.value ? 'Editar hospital' : 'Alta de hospital'))
  const textoBaja = computed(() => `${datos.nombre} dejará de aparecer al programar cirugías. Las cirugías que ya tiene lo conservan.`)

  // En móvil la baja se hace desde aquí (la lista solo abre la edición).
  const { abierto: bajaAbierta, eliminando, pedir: pedirBaja, confirmar: confirmarBaja }
    = useBaja<{ id: string }>(hospitales.eliminar, 'Hospital eliminado', alListado)

  function alListado () {
    router.push('/catalogos/hospitales')
  }

  // Cancelar: a la ficha si se editaba; al listado en el alta.
  function volver () {
    if (id.value) {
      router.push(`/catalogos/hospitales/${id.value}`)
    } else {
      alListado()
    }
  }

  // Foto: la guardada, la elegida (vista previa) o ninguna si se quitó.
  const avisos = useAvisosStore()
  const fotoGuardada = ref('')
  const tieneFoto = ref(false)
  const archivo = ref<File | null>(null)
  const fotoNueva = ref('')
  const quitar = ref(false)
  const reglaFoto = imagen(TIPOS_FOTO, FOTO_MAX_BYTES)
  const vistaPrevia = computed(() => fotoNueva.value || (quitar.value ? '' : fotoGuardada.value))

  async function cargarFoto (h: Hospital) {
    tieneFoto.value = !!h.foto
    try {
      fotoGuardada.value = await fotoDataUrl(h)
    } catch {
      fotoGuardada.value = '' // sin vista previa; se puede elegir otra
    }
  }

  async function elegirFoto (v: File | File[] | null) {
    limpiarError('foto')
    const f = Array.isArray(v) ? v[0] ?? null : v
    fotoNueva.value = f && reglaFoto(f) === true ? await comoDataUrl(f) : ''
  }

  function quitarLaFoto () {
    archivo.value = null
    fotoNueva.value = ''
    quitar.value = true
  }

  // Tras guardar el hospital: sube la foto elegida o quita la guardada y va a la ficha.
  async function guardarFoto (h: Hospital) {
    try {
      if (archivo.value && fotoNueva.value) {
        await subirFoto(h.id, archivo.value)
      } else if (quitar.value && tieneFoto.value) {
        await quitarFoto(h.id)
      }
    } catch (error_) {
      avisos.error(error_ instanceof ApiError ? error_.mensaje : 'No se pudo guardar la foto. Reintente.')
    }
    router.push(`/catalogos/hospitales/${h.id}`)
  }
</script>
