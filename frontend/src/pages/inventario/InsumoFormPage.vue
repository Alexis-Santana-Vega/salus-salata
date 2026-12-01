<!--
  Alta y edición de insumo (mock: AltaInsumo). El stock inicial solo se
  captura en el alta (queda como "Entrada · carga inicial"); después cambia
  con entradas y ajustes desde la ficha. Al editar, guardar o cancelar vuelve
  a la ficha.
-->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" @reintentar="cargar" />

  <formulario-crud
    v-else
    :cargando="cargando"
    :error="error"
    :etiqueta-guardar="esEdicion ? 'Guardar cambios' : 'Guardar insumo'"
    :guardando="guardando"
    subtitulo="Desechable"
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

      <v-col cols="12" :md="esEdicion ? 9 : 12">
        <v-text-field
          v-model="datos.descripcion"
          autofocus
          :error-messages="errores.descripcion"
          label="Descripción / material *"
          maxlength="200"
          placeholder="Sonda Foley 3 vías 24 fr"
          :rules="[requerido, maximo(200), textoGeneral]"
          @update:model-value="limpiarError('descripcion')"
        />
      </v-col>

      <v-col cols="12" md="4">
        <v-autocomplete
          v-model="datos.tipoMaterialId"
          clearable
          :error-messages="errores.tipoMaterialId"
          :items="tipos.opciones.value"
          label="Tipo de material"
          :loading="tipos.cargando.value"
          no-data-text="No hay tipos con ese nombre"
          :rules="[enLista(tipos.opciones.value)]"
          @update:model-value="limpiarError('tipoMaterialId')"
        />
      </v-col>

      <v-col cols="12" md="4">
        <v-select
          v-model="datos.unidad"
          :error-messages="errores.unidad"
          :items="UNIDADES"
          label="Unidad *"
          :rules="[requerido, enLista(UNIDADES)]"
          @update:model-value="limpiarError('unidad')"
        />
      </v-col>

      <v-col cols="12" md="4">
        <v-text-field
          v-model="datos.codigoBarras"
          :error-messages="errores.codigoBarras"
          inputmode="numeric"
          label="Código de barras"
          maxlength="64"
          :rules="[maximo(64), codigo]"
          @update:model-value="limpiarError('codigoBarras')"
        />
      </v-col>
    </seccion-formulario>

    <seccion-formulario titulo="Precio y existencias">
      <v-col cols="12" md="6">
        <v-text-field
          v-model="datos.precio"
          :error-messages="errores.precio"
          inputmode="decimal"
          label="Precio unitario (MXN) *"
          maxlength="13"
          prefix="$"
          :rules="[requerido, dinero]"
          @update:model-value="limpiarError('precio')"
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
          no-data-text="No hay proveedores de insumos con ese nombre"
          :rules="[enLista(provs.opciones.value)]"
          @update:model-value="limpiarError('proveedorId')"
        />
      </v-col>

      <v-col cols="6" md="6">
        <campo-generado
          v-if="esEdicion"
          hint="Se cambia con entradas y ajustes"
          label="Stock actual"
          :valor="entero(Number(datos.stockActual))"
        />

        <v-text-field
          v-else
          v-model="datos.stockActual"
          :error-messages="errores.stockActual"
          inputmode="numeric"
          label="Stock inicial *"
          maxlength="7"
          :rules="[requerido, enteroPositivo]"
          @update:model-value="limpiarError('stockActual')"
        />
      </v-col>

      <v-col cols="6" md="6">
        <v-text-field
          v-model="datos.stockMinimo"
          :error-messages="errores.stockMinimo"
          inputmode="numeric"
          label="Stock mínimo *"
          maxlength="7"
          :rules="[requerido, enteroPositivo]"
          @update:model-value="limpiarError('stockMinimo')"
        />
      </v-col>
    </seccion-formulario>

    <seccion-formulario titulo="Notas">
      <v-col cols="12">
        <v-textarea
          v-model="datos.notas"
          auto-grow
          :error-messages="errores.notas"
          label="Notas"
          maxlength="500"
          rows="3"
          :rules="[maximo(500), textoGeneral]"
          @update:model-value="limpiarError('notas')"
        />
      </v-col>
    </seccion-formulario>
  </formulario-crud>

  <dialogo-eliminar
    v-model="bajaAbierta"
    :eliminando="eliminando"
    :texto="textoBaja"
    titulo="¿Eliminar el insumo?"
    @confirmar="confirmarBaja"
  />
</template>

<script lang="ts" setup>
  import { computed } from 'vue'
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
  import { tiposMaterial } from '@/services/catalogosSimples'
  import { aEnvio, type Insumo, insumos, UNIDADES } from '@/services/insumos'
  import { proveedores } from '@/services/proveedores'
  import { entero } from '@/utils/formato'
  import { codigo, dinero, enLista, enteroPositivo, maximo, requerido, textoGeneral } from '@/utils/rules'

  const route = useRoute()
  const router = useRouter()
  const { mobile } = useDisplay()
  const id = computed(() => (route.params.id as string | undefined) || undefined)

  // Solo activos (y que surtan insumos); el que ya tenía el registro se asegura aunque esté de baja.
  const tipos = useOpciones(tiposMaterial.listar, 'nombre', t => ({ value: t.id, title: t.nombre }))
  const provs = useOpciones(proveedores.listarQueSurten('INSUMO'), 'nombre', p => ({ value: p.id, title: p.nombre }))

  function desde (i: Insumo) {
    if (i.tipoMaterial) {
      tipos.asegurar({ value: i.tipoMaterial.id, title: i.tipoMaterial.nombre })
    }
    if (i.proveedor) {
      provs.asegurar({ value: i.proveedor.id, title: i.proveedor.nombre })
    }
    return {
      clave: i.clave, descripcion: i.descripcion, unidad: i.unidad, precio: String(i.precio),
      codigoBarras: i.codigoBarras, stockActual: String(i.stockActual), stockMinimo: String(i.stockMinimo),
      tipoMaterialId: i.tipoMaterial?.id ?? null, proveedorId: i.proveedor?.id ?? null, notas: i.notas ?? '',
      apartado: i.apartado,
    }
  }

  const { datos, errores, error, cargando, guardando, codigoError, esEdicion, cargar, guardar, limpiarError }
    = useFormulario(insumos, {
      id,
      vacio: () => ({
        clave: '', descripcion: '', unidad: 'PIEZA', precio: '', codigoBarras: '', stockActual: '0', stockMinimo: '0',
        tipoMaterialId: null, proveedorId: null, notas: '', apartado: 0,
      }),
      desde,
      enviar: aEnvio,
      mensajes: { creado: 'Insumo dado de alta', actualizado: 'Insumo actualizado' },
      // El alta y la edición terminan en la ficha.
      alGuardar: i => router.push(`/insumos/${i.id}`),
    })

  const titulo = computed(() => (esEdicion.value ? 'Editar insumo' : 'Alta de insumo'))
  const textoBaja = computed(() => `${datos.clave} dejará de aparecer al programar cirugías. Su clave no se podrá volver a usar.`)

  // En móvil la baja se hace desde aquí.
  const { abierto: bajaAbierta, eliminando, pedir: pedirBaja, confirmar: confirmarBaja }
    = useBaja<{ id: string }>(insumos.eliminar, 'Insumo eliminado', () => router.push('/insumos'))

  // Cancelar: la edición vuelve a la ficha; el alta, al listado.
  function volver () {
    router.push(id.value ? `/insumos/${id.value}` : '/insumos')
  }
</script>
