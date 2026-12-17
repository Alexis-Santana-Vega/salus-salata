<!--
  Programar y reprogramar cirugía (mock: Programar / ProgramarMovil).
  Bloques 1 Procedimiento, 2 Lugar y equipo humano, 3 Fecha y horario; tarjetas
  de Equipo e Insumos y la cotización inicial en vivo (vista previa del back).
  El procedimiento precarga su plantilla (pregunta antes de reemplazar material ya
  capturado) y "Agregar kit" suma sus elementos; todo sigue ajustable (docs/09 §18).
  La devolución es de horas completas y antes de elegir se consulta la disponibilidad
  de la ventana: no se programa con equipo o personal ocupado (docs/09 › Choque).
-->
<template>
  <error-pagina v-if="codigoError" :codigo="codigoError" />

  <template v-else>
    <page-header :subtitulo="subtitulo" :titulo="titulo">
      <template v-if="!mobile && editable" #acciones>
        <btn-secundario :disabled="guardando" @click="volver">Cancelar</btn-secundario>

        <btn-primario
          :disabled="guardando || cargando"
          :form="idForm"
          :loading="guardando"
          type="submit"
        >
          {{ guardando ? 'Cargando' : etiquetaGuardar }}
        </btn-primario>
      </template>
    </page-header>

    <v-skeleton-loader v-if="cargando" type="heading, text, text, text, actions" />

    <estado-vacio
      v-else-if="!editable"
      icon="$reprogramar"
      pagina
      title="Solo se reprograman cirugías programadas"
    >
      <template #actions>
        <btn-secundario :to="`/cirugias/${id}`">Ver ficha</btn-secundario>
      </template>
    </estado-vacio>

    <template v-else>
      <v-expand-transition>
        <alerta-formulario v-if="error" :text="error" />
      </v-expand-transition>

      <v-form :id="idForm" ref="form" @submit.prevent="enviar">
        <v-row>
          <v-col cols="12" md="8">
            <v-row>
              <!-- Datos de la cirugía -->
              <v-col cols="12">
                <v-card>
                  <v-card-item>
                    <h2 class="text-title-large">Datos de la cirugía</h2>
                  </v-card-item>

                  <seccion-formulario titulo="1 · Procedimiento">
                    <v-col cols="12">
                      <v-input
                        :error-messages="errores.procedimientoId"
                        :model-value="datos.procedimientoId"
                        :rules="[requerido]"
                      >
                        <v-chip-group
                          v-model="datos.procedimientoId"
                          aria-label="Procedimiento"
                          @update:model-value="limpiarError('procedimientoId')"
                        >
                          <v-chip
                            v-for="p in procedimientos.opciones.value"
                            :key="p.value"
                            :text="p.title"
                            :value="p.value"
                          />
                        </v-chip-group>
                      </v-input>

                      <!-- Aviso discreto: elementos dados de baja que no se precargaron (PK6) -->
                      <v-expand-transition>
                        <p v-if="avisoPlantilla" class="text-body-small text-text-muted">{{ avisoPlantilla }}</p>
                      </v-expand-transition>
                    </v-col>

                    <v-col cols="12">
                      <btn-secundario :disabled="cargandoPlantilla" prepend-icon="$agregar" @click="dialogoKit = true">Agregar kit</btn-secundario>
                    </v-col>
                  </seccion-formulario>

                  <seccion-formulario titulo="2 · Lugar y equipo humano">
                    <v-col cols="12" md="6">
                      <v-autocomplete
                        v-model="datos.hospitalId"
                        :error-messages="errores.hospitalId"
                        :items="opcionesHospital"
                        label="Hospital *"
                        :loading="hospitales.cargando.value"
                        no-data-text="No hay hospitales con ese nombre"
                        :rules="[requerido]"
                        @update:model-value="limpiarError('hospitalId')"
                      />

                      <v-expand-transition>
                        <v-sheet v-if="infoHospital" class="d-flex ga-2 pa-4 text-body-small text-text-secondary" color="surface-bright" rounded="lg">
                          <v-icon color="primary" icon="$ubicacion" />
                          <span>{{ infoHospital }}</span>
                        </v-sheet>
                      </v-expand-transition>
                    </v-col>

                    <v-col cols="12" md="6">
                      <v-autocomplete
                        v-model="datos.doctorId"
                        :error-messages="errores.doctorId"
                        :items="doctores.opciones.value"
                        label="Doctor encargado *"
                        :loading="doctores.cargando.value"
                        no-data-text="No hay doctores con ese nombre"
                        :rules="[requerido]"
                        @update:model-value="limpiarError('doctorId')"
                      />
                    </v-col>

                    <v-col cols="12">
                      <p class="text-body-medium text-text-muted">Ayudantes</p>

                      <!-- Solo se eligen los libres en la ventana; uno ya elegido que quede ocupado marca error -->
                      <v-input
                        :error-messages="motivoPersonal ? [motivoPersonal] : []"
                        :model-value="datos.personal"
                        :rules="[disponible(() => motivoPersonal)]"
                      >
                        <v-chip-group v-model="datos.personal" aria-label="Ayudantes" multiple>
                          <v-chip
                            v-for="t in chipsTecnicos"
                            :key="t.value"
                            :color="t.color"
                            :disabled="t.deshabilitado"
                            :prepend-icon="t.ocupado ? '$choque' : undefined"
                            :text="t.texto"
                            :value="t.value"
                          />
                        </v-chip-group>
                      </v-input>

                      <p v-if="!tecnicos.cargando.value && tecnicos.opciones.value.length === 0" class="text-body-small text-text-muted">
                        Aún no hay técnicos dados de alta.
                      </p>

                      <p v-else-if="!ventanaRenta" class="text-body-small text-text-muted">
                        Defina fecha y horario para ver disponibilidad.
                      </p>
                    </v-col>
                  </seccion-formulario>

                  <seccion-formulario titulo="3 · Fecha y horario">
                    <v-col cols="12" sm="6">
                      <campo-fecha
                        v-model="datos.fecha"
                        :error-messages="errores.fecha"
                        label="Fecha *"
                        :rules="[requerido]"
                        @update:model-value="limpiarError('fecha')"
                      />
                    </v-col>

                    <v-col cols="12" sm="6">
                      <campo-hora
                        v-model="datos.entrega"
                        :error-messages="errores.entrega"
                        label="Entrega en hospital *"
                        :rules="[requerido]"
                        @update:model-value="limpiarError('entrega')"
                      />
                    </v-col>

                    <v-col cols="12" sm="6">
                      <campo-hora
                        v-model="datos.inicio"
                        :error-messages="errores.inicio"
                        label="Inicio cirugía *"
                        :rules="[requerido, horaDespuesDe(() => datos.entrega, 'No puede ser antes de la entrega')]"
                        @update:model-value="limpiarError('inicio')"
                      />
                    </v-col>

                    <v-col cols="12" sm="6">
                      <campo-hora
                        v-model="datos.fin"
                        :error-messages="errores.fin"
                        label="Fin cirugía *"
                        :rules="[requerido, horaDespuesDe(() => datos.inicio, 'Debe ser después del inicio', true), horaDespuesDe(() => datos.entrega, 'Debe ser después de la entrega', true)]"
                        @update:model-value="limpiarError('fin')"
                      />
                    </v-col>

                    <!-- Horas completas desde la entrega (docs/09 › Horas completas) -->
                    <v-col cols="12" sm="6">
                      <v-select
                        v-model="datos.devolucion"
                        :disabled="minutos(datos.entrega) == null"
                        :error-messages="errores.devolucion"
                        :items="opcionesDevolucion"
                        label="Devolución en hospital *"
                        no-data-text="No hay horas completas que quepan en el día"
                        :rules="[requerido, horasCompletasDesde(() => datos.entrega), horaDespuesDe(() => datos.fin, 'No puede ser antes del fin')]"
                        @update:model-value="limpiarError('devolucion')"
                      />
                    </v-col>

                    <v-expand-transition>
                      <v-col v-if="ventana" cols="12">
                        <div aria-hidden="true" class="d-flex ga-1">
                          <v-chip
                            v-if="ventana.antes > 0"
                            color="primary"
                            label
                            :style="{ flex: ventana.antes }"
                            :text="`Entrega ${hora12(datos.entrega)}`"
                          />

                          <v-chip
                            color="brand"
                            label
                            :style="{ flex: ventana.cirugia }"
                            :text="`Cirugía ${hora12(datos.inicio)} a ${hora12(datos.fin)}`"
                            variant="flat"
                          />

                          <v-chip
                            v-if="ventana.despues > 0"
                            color="primary"
                            label
                            :style="{ flex: ventana.despues }"
                            :text="hora12(datos.devolucion)"
                          />
                        </div>

                        <div class="d-flex justify-space-between ga-2 text-body-medium">
                          <span class="text-text-muted">Horas en el hospital</span>

                          <strong class="text-primary">
                            {{ duracion(ventana.total) }}<template v-if="previa"> · se cobran {{ previa.horasCobro }} h</template>
                          </strong>
                        </div>
                      </v-col>
                    </v-expand-transition>
                  </seccion-formulario>
                </v-card>
              </v-col>

              <!-- Equipo -->
              <v-col cols="12">
                <v-card :loading="consultando">
                  <v-card-item>
                    <div class="d-flex flex-wrap align-center justify-space-between ga-2">
                      <h2 class="text-title-large">Equipo</h2>
                      <btn-secundario :disabled="!ventanaRenta || datos.equipos.length >= 50" prepend-icon="$agregar" @click="agregarEquipo">Agregar equipo</btn-secundario>
                    </div>
                  </v-card-item>

                  <v-card-text>
                    <v-fade-transition mode="out-in">
                      <p v-if="!ventanaRenta" key="sin-horario" class="text-body-medium text-text-muted">
                        Defina fecha y horario para ver equipo disponible.
                      </p>

                      <p v-else-if="errorDisp" key="error" class="text-body-medium text-error">{{ errorDisp }}</p>

                      <estado-vacio
                        v-else-if="datos.equipos.length === 0"
                        key="vacio"
                        icon="$equipo"
                        sin-padding
                        title="Sin equipo agregado"
                      />
                    </v-fade-transition>

                    <v-row v-if="datos.equipos.length > 0">
                      <v-col v-for="(e, i) in datos.equipos" :key="e.fila" cols="12">
                        <renglon-lista :titulo="`Equipo ${i + 1}`" @quitar="datos.equipos.splice(i, 1)">
                          <v-col cols="12" md="8">
                            <v-autocomplete
                              v-model="e.equipoId"
                              :error-messages="mensajes(`equipos.${i}.equipoId`, motivoEquipo(e))"
                              :hint="pistaEquipo(e.equipoId)"
                              :items="opcionesEquipo(i)"
                              label="Equipo *"
                              no-data-text="No hay equipos con ese nombre"
                              persistent-hint
                              :rules="[requerido, disponible(() => motivoEquipo(e))]"
                              @update:model-value="limpiarError(`equipos.${i}.equipoId`)"
                            />
                          </v-col>

                          <v-col cols="12" md="4">
                            <v-number-input
                              v-model="e.cantidad"
                              :error-messages="errores[`equipos.${i}.cantidad`]"
                              label="Cantidad *"
                              :max="maxCantidad(e.equipoId)"
                              :min="1"
                              :rules="[requerido, enteroEntre(1, 20)]"
                              @update:model-value="limpiarError(`equipos.${i}.cantidad`)"
                            />
                          </v-col>

                          <v-expand-transition>
                            <v-col v-if="e.equipoId && !motivoEquipo(e) && asignacion(e.equipoId)?.unidades.length" class="d-flex flex-wrap align-center ga-2" cols="12">
                              <template v-for="u in asignacion(e.equipoId)!.unidades" :key="u.unidadId">
                                <span class="text-title-small">{{ u.clave }}</span>
                                <v-chip color="success" text="Libre" />
                                <v-chip v-if="u.semaforo === 'ROJO'" color="warning" prepend-icon="$choque" :text="`Ciclo en rojo · ${u.cicloUsos}/${u.cicloMax}`" />
                                <v-chip v-if="u.purgaPendiente" color="warning" prepend-icon="$choque" text="Purga pendiente" />
                              </template>
                            </v-col>
                          </v-expand-transition>
                        </renglon-lista>
                      </v-col>
                    </v-row>
                  </v-card-text>
                </v-card>
              </v-col>

              <!-- Insumos -->
              <v-col cols="12">
                <v-card>
                  <v-card-item>
                    <div class="d-flex flex-wrap align-center justify-space-between ga-2">
                      <h2 class="text-title-large">Insumos</h2>
                      <btn-secundario :disabled="datos.insumos.length >= 200" prepend-icon="$agregar" @click="agregarInsumo">Agregar insumo</btn-secundario>
                    </div>
                  </v-card-item>

                  <v-card-text>
                    <estado-vacio v-if="datos.insumos.length === 0" icon="$insumos" sin-padding title="Sin insumos agregados" />

                    <v-row v-else>
                      <v-col v-for="(n, i) in datos.insumos" :key="n.fila" cols="12">
                        <renglon-lista :titulo="`Insumo ${i + 1}`" @quitar="datos.insumos.splice(i, 1)">
                          <v-col cols="12" md="8">
                            <v-autocomplete
                              v-model="n.insumoId"
                              :error-messages="errores[`insumos.${i}.insumoId`]"
                              :hint="pistaInsumo(n.insumoId)"
                              :items="opcionesInsumo(i)"
                              label="Insumo *"
                              no-data-text="No hay insumos con ese nombre"
                              persistent-hint
                              :rules="[requerido]"
                              @update:model-value="limpiarError(`insumos.${i}.insumoId`)"
                            />
                          </v-col>

                          <v-col cols="12" md="4">
                            <v-number-input
                              v-model="n.piezas"
                              :error-messages="errores[`insumos.${i}.piezas`]"
                              label="Piezas *"
                              :max="Math.max(1, Math.min(9999, stockDe(n.insumoId)?.disponible ?? 9999))"
                              :min="1"
                              :rules="[requerido, enteroEntre(1, 9999), hastaStock(() => stockDe(n.insumoId)?.disponible ?? null, () => mensajeStock(n.insumoId))]"
                              @update:model-value="limpiarError(`insumos.${i}.piezas`)"
                            />
                          </v-col>

                        </renglon-lista>
                      </v-col>
                    </v-row>
                  </v-card-text>
                </v-card>
              </v-col>
            </v-row>
          </v-col>

          <!-- Cotización inicial (en móvil va abajo) -->
          <v-col cols="12" md="4">
            <v-card :loading="calculando">
              <v-card-item>
                <h2 class="text-title-large">Cotización inicial</h2>
              </v-card-item>

              <v-card-text>
                <v-fade-transition mode="out-in">
                  <p v-if="!ventana" key="incompleto" class="text-body-medium text-text-muted">
                    Defina fecha y horario para cotizar.
                  </p>

                  <p v-else-if="errorPrevia" key="error" class="text-body-medium text-error">{{ errorPrevia }}</p>

                  <v-skeleton-loader v-else-if="!previa" key="cargando" type="list-item-two-line@2" />

                  <div v-else key="cotizacion" class="d-flex flex-column ga-4">
                    <v-alert density="compact" :text="`Equipo por hora de renta · ventana de ${previa.horasCobro} h`" />

                    <v-list v-if="conceptosEquipo.length > 0 || insumosCotizados || conceptosGasto.length > 0" lines="two">
                      <v-list-item
                        v-for="c in conceptosEquipo"
                        :key="c.equipoId ?? c.descripcion"
                        :subtitle="calculo(c, moneda, previa.horasCobro)"
                        :title="c.descripcion"
                      >
                        <template #append>
                          <span class="text-body-medium">{{ moneda(c.importe) }}</span>
                        </template>
                      </v-list-item>

                      <v-list-item
                        v-if="insumosCotizados"
                        :subtitle="`${piezas(insumosCotizados.piezas)} × precio unitario`"
                        title="Insumos"
                      >
                        <template #append>
                          <span class="text-body-medium">{{ moneda(insumosCotizados.importe) }}</span>
                        </template>
                      </v-list-item>

                      <!-- Gastos cobrables ya registrados (al reprogramar) -->
                      <v-list-item
                        v-for="(c, i) in conceptosGasto"
                        :key="`gasto-${i}`"
                        :subtitle="calculo(c, moneda, previa.horasCobro)"
                        :title="c.descripcion"
                      >
                        <template #append>
                          <span class="text-body-medium">{{ moneda(c.importe) }}</span>
                        </template>
                      </v-list-item>
                    </v-list>

                    <p v-else class="text-body-medium text-text-muted">Sin equipo ni insumos.</p>

                    <div class="d-flex justify-space-between align-baseline ga-2">
                      <span class="text-title-medium">Total inicial</span>
                      <span class="text-headline-small text-primary">{{ moneda(previa.cotizacion.total) }} MXN</span>
                    </div>

                    <p class="text-body-small text-text-muted">
                      Se calcula en vivo. La final se ajusta al devolver con lo que no se consumió.
                    </p>
                  </div>
                </v-fade-transition>
              </v-card-text>
            </v-card>
          </v-col>
        </v-row>
      </v-form>

      <!-- Cambiar de procedimiento con material capturado: se pregunta antes de reemplazar (PK7) -->
      <v-dialog v-model="reemplazo.abierto">
        <v-card>
          <v-card-item>
            <v-card-title>¿Reemplazar el material?</v-card-title>
          </v-card-item>

          <v-card-text>
            <p class="text-body-medium text-text-secondary">
              El equipo y los insumos capturados se cambian por la plantilla de «{{ reemplazo.nombre }}».
            </p>
          </v-card-text>

          <v-card-actions>
            <v-spacer />
            <btn-secundario @click="reemplazo.abierto = false">Conservar</btn-secundario>
            <btn-primario @click="confirmarReemplazo">Reemplazar</btn-primario>
          </v-card-actions>
        </v-card>
      </v-dialog>

      <!-- Agregar kit: suma sus elementos al material (PK5) -->
      <v-dialog v-model="dialogoKit" :persistent="cargandoPlantilla">
        <v-card>
          <v-card-item>
            <v-card-title>Agregar kit</v-card-title>
          </v-card-item>

          <v-card-text>
            <v-autocomplete
              v-model="kitElegido"
              :error-messages="errorKit ? [errorKit] : []"
              :items="kits.opciones.value"
              label="Kit *"
              :loading="kits.cargando.value"
              no-data-text="No hay kits con ese nombre"
              :rules="[requerido]"
              @update:model-value="errorKit = ''"
            />
          </v-card-text>

          <v-card-actions>
            <v-spacer />
            <btn-secundario :disabled="cargandoPlantilla" @click="dialogoKit = false">Cancelar</btn-secundario>

            <btn-primario :disabled="!kitElegido || cargandoPlantilla" :loading="cargandoPlantilla" @click="agregarKit">
              {{ cargandoPlantilla ? 'Cargando' : 'Agregar' }}
            </btn-primario>
          </v-card-actions>
        </v-card>
      </v-dialog>

      <!-- Móvil: total y acciones fijas abajo -->
      <v-footer v-if="mobile" app border="t">
        <div class="d-flex flex-column w-100">
          <div class="d-flex justify-space-between ga-2 text-body-medium">
            <span class="text-text-muted">Cotización inicial</span>

            <strong class="text-primary">
              <dato vacio="Sin calcular" :valor="previa && ventana ? `${moneda(previa.cotizacion.total)} MXN` : ''" />
            </strong>
          </div>

          <form-actions :etiqueta="etiquetaGuardar" :form="idForm" :guardando="guardando" @cancelar="volver" />
        </div>
      </v-footer>
    </template>
  </template>
</template>

<script lang="ts" setup>
  import type { ElementoPlantilla } from '@/services/plantillas'
  import type { VForm } from 'vuetify/components'
  import { computed, nextTick, onMounted, reactive, ref, shallowRef, useId, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { useDisplay } from 'vuetify'
  import CampoFecha from '@/components/CampoFecha.vue'
  import CampoHora from '@/components/CampoHora.vue'
  import Dato from '@/components/Dato.vue'
  import ErrorPagina from '@/components/ErrorPagina.vue'
  import EstadoVacio from '@/components/EstadoVacio.vue'
  import FormActions from '@/components/FormActions.vue'
  import PageHeader from '@/components/PageHeader.vue'
  import RenglonLista from '@/components/RenglonLista.vue'
  import SeccionFormulario from '@/components/SeccionFormulario.vue'
  import { useOpciones } from '@/composables/useOpciones'
  import { ApiError, type CodigoError, codigoPagina } from '@/services/api'
  import { calculo, cirugias, type DatosCirugia, type Previsualizacion } from '@/services/cirugias'
  import {
    disponibilidad, type DisponibilidadEquipo, type DisponibilidadTecnico, libresDe, sinLibres,
  } from '@/services/disponibilidad'
  import { doctores as apiDoctores } from '@/services/doctores'
  import { equipos as apiEquipos } from '@/services/equipos'
  import { hospitales as apiHospitales } from '@/services/hospitales'
  import { insumos as apiInsumos } from '@/services/insumos'
  import { kits as apiKits } from '@/services/kits'
  import { procedimientos as apiProcedimientos } from '@/services/procedimientos'
  import { tecnicos as apiTecnicos, nombrePuesto } from '@/services/tecnicos'
  import { useAvisosStore } from '@/stores/avisos'
  import { direccionCompleta } from '@/utils/direccion'
  import { aHora, duracion, entero, hora12, minutos, moneda, piezas, unidades } from '@/utils/formato'
  import { disponible, enteroEntre, hastaStock, horaDespuesDe, horasCompletasDesde, requerido } from '@/utils/rules'

  interface FilaEquipo { fila: number, equipoId: string | null, cantidad: number | null }
  interface FilaInsumo { fila: number, insumoId: string | null, piezas: number | null }

  const ESPERA_PREVIA = 400 // ms
  const FIN_DEL_DIA = 23 * 60 + 59

  const route = useRoute()
  const router = useRouter()
  const avisos = useAvisosStore()
  const { mobile } = useDisplay()

  const id = computed(() => (route.params.id as string | undefined) || undefined)
  const esEdicion = computed(() => !!id.value)
  const idForm = `form-${useId()}`
  const form = ref<VForm>()

  // Catálogos para los campos.
  const procedimientos = useOpciones(apiProcedimientos.listar, 'nombre', p => ({ value: p.id, title: p.nombre, extra: p.duracionHoras ?? undefined }))
  const hospitales = useOpciones(apiHospitales.listar, 'nombre', h => ({ value: h.id, title: h.nombre, subtitle: h.clave }))
  const doctores = useOpciones(apiDoctores.listar, 'nombre', d => ({ value: d.id, title: d.nombre, subtitle: d.numero }))
  const tecnicos = useOpciones(apiTecnicos.listar, 'nombre', t => ({ value: t.id, title: t.nombre, subtitle: nombrePuesto(t.puesto) }))
  const equipos = useOpciones(apiEquipos.listar, 'nombre', e => ({ value: e.id, title: e.nombre, subtitle: e.clave, extra: e.numUnidades }))
  // Stock de cada insumo (actual, apartado por otras cirugías y disponible) aparte de sus opciones.
  const stockInsumos = new Map<string, { actual: number, apartado: number, disponible: number }>()
  const insumos = useOpciones(apiInsumos.listar, 'descripcion', n => {
    stockInsumos.set(n.id, { actual: n.stockActual, apartado: n.apartado, disponible: n.disponible })
    return { value: n.id, title: n.descripcion, subtitle: n.clave, extra: n.disponible }
  })
  // Al reprogramar, las piezas que esta cirugía ya tenía apartadas son suyas.
  let propias = new Map<string, number>()

  const datos = reactive({
    procedimientoId: null as string | null,
    hospitalId: null as string | null,
    doctorId: null as string | null,
    fecha: '',
    entrega: '',
    inicio: '',
    fin: '',
    devolucion: '',
    personal: [] as string[],
    equipos: [] as FilaEquipo[],
    insumos: [] as FilaInsumo[],
  })

  const errores = reactive<Record<string, string[]>>({})
  const error = ref('')
  const cargando = ref(false)
  const guardando = ref(false)
  const codigoError = ref<CodigoError | null>(null) // 404/403/500/503 al cargar
  const editable = ref(true) // al reprogramar: solo si sigue PROGRAMADA
  const folio = ref('')
  const intentado = ref(false) // ya se intentó guardar: revalida al mover las horas
  let llenando = false // se está llenando con la cirugía guardada: no se proponen valores

  const titulo = computed(() => (esEdicion.value ? 'Reprogramar cirugía' : 'Programar cirugía'))
  const subtitulo = computed(() => (folio.value ? `Folio: ${folio.value}` : 'Folio: se asigna al guardar'))
  const etiquetaGuardar = computed(() => {
    if (esEdicion.value) {
      return 'Guardar cambios'
    }
    return mobile.value ? 'Programar' : 'Guardar y programar'
  })

  let filas = 0
  function agregarEquipo () {
    datos.equipos.push({ fila: ++filas, equipoId: null, cantidad: 1 })
  }
  function agregarInsumo () {
    datos.insumos.push({ fila: ++filas, insumoId: null, piezas: 1 })
  }

  // Error del servidor de un campo + el motivo de disponibilidad (si hay).
  function mensajes (campo: string, motivo = '') {
    return [...(errores[campo] ?? []), ...(motivo ? [motivo] : [])]
  }

  // Procedimiento con duración típica: llena el fin desde el inicio (si cabe en el día).
  watch(() => datos.procedimientoId, procedimientoId => {
    const horas = procedimientos.opciones.value.find(o => o.value === procedimientoId)?.extra
    const inicio = minutos(datos.inicio)
    if (llenando || !horas || inicio == null) {
      return
    }
    const fin = aHora(inicio + horas * 60)
    if (fin) {
      datos.fin = fin
      limpiarError('fin')
    }
  })

  // Plantilla y kits (docs/09 §18). Solo se precargan los elementos activos;
  // los dados de baja se avisan sin bloquear. Todo pasa después por la misma
  // disponibilidad y el mismo tope de stock de los renglones capturados a mano.
  const kits = useOpciones(apiKits.listar, 'nombre', k => ({ value: k.id, title: k.nombre, subtitle: k.clave }))
  const avisoPlantilla = ref('')
  const cargandoPlantilla = ref(false)
  const dialogoKit = ref(false)
  const kitElegido = ref<string | null>(null)
  const errorKit = ref('')
  const reemplazo = reactive({ abierto: false, nombre: '', elementos: [] as ElementoPlantilla[] })

  const hayMaterial = () => datos.equipos.some(e => e.equipoId) || datos.insumos.some(n => n.insumoId)

  // Separa activos y dados de baja; deja las opciones listas para los autocompletes.
  function activos (els: ElementoPlantilla[], origen: string) {
    const bajas = els.filter(e => !e.activo)
    avisoPlantilla.value = bajas.length === 0
      ? ''
      : `No se agregaron de ${origen} por estar dados de baja: ${bajas.map(e => e.nombre).join(', ')}.`
    const lista = els.filter(e => e.activo)
    for (const e of lista) {
      if (e.equipoId) {
        equipos.asegurar({ value: e.equipoId, title: e.nombre, subtitle: e.clave })
      } else if (e.insumoId) {
        insumos.asegurar({ value: e.insumoId, title: e.nombre, subtitle: e.clave })
      }
    }
    return lista
  }

  function reemplazarMaterial (els: ElementoPlantilla[]) {
    datos.equipos = els.filter(e => e.equipoId).map(e => ({ fila: ++filas, equipoId: e.equipoId, cantidad: e.cantidad }))
    datos.insumos = els.filter(e => e.insumoId).map(e => ({ fila: ++filas, insumoId: e.insumoId, piezas: e.cantidad }))
  }

  // Suma al material: si el elemento ya está, suma la cantidad.
  function sumarMaterial (els: ElementoPlantilla[]) {
    for (const e of els) {
      if (e.equipoId) {
        const fila = datos.equipos.find(x => x.equipoId === e.equipoId)
        if (fila) {
          fila.cantidad = (Number(fila.cantidad) || 0) + e.cantidad
        } else {
          datos.equipos.push({ fila: ++filas, equipoId: e.equipoId, cantidad: e.cantidad })
        }
      } else if (e.insumoId) {
        const fila = datos.insumos.find(x => x.insumoId === e.insumoId)
        if (fila) {
          fila.piezas = (Number(fila.piezas) || 0) + e.cantidad
        } else {
          datos.insumos.push({ fila: ++filas, insumoId: e.insumoId, piezas: e.cantidad })
        }
      }
    }
  }

  // Al elegir procedimiento se precarga su plantilla; con material capturado, se pregunta.
  watch(() => datos.procedimientoId, async procedimientoId => {
    avisoPlantilla.value = ''
    if (llenando || !procedimientoId) {
      return
    }
    cargandoPlantilla.value = true
    try {
      const p = await apiProcedimientos.obtener(procedimientoId)
      if (datos.procedimientoId !== procedimientoId) {
        return
      }
      const els = activos(p.plantilla ?? [], 'la plantilla')
      if (els.length === 0) {
        return
      }
      if (hayMaterial()) {
        Object.assign(reemplazo, { abierto: true, nombre: p.nombre, elementos: els })
      } else {
        reemplazarMaterial(els)
      }
    } catch {
      // Solo es una precarga: si falla, el material se captura a mano.
    } finally {
      cargandoPlantilla.value = false
    }
  })

  function confirmarReemplazo () {
    reemplazarMaterial(reemplazo.elementos)
    reemplazo.abierto = false
  }

  async function agregarKit () {
    if (!kitElegido.value) {
      return
    }
    cargandoPlantilla.value = true
    errorKit.value = ''
    try {
      const k = await apiKits.obtener(kitElegido.value)
      sumarMaterial(activos(k.elementos ?? [], `«${k.nombre}»`))
      dialogoKit.value = false
      kitElegido.value = null
    } catch (error_) {
      errorKit.value = error_ instanceof ApiError ? error_.mensaje : 'No se pudo cargar el kit. Reintente.'
    } finally {
      cargandoPlantilla.value = false
    }
  }

  // Hospitales donde opera el doctor: van primero y, si es uno solo, se propone.
  const hospitalesDoctor = ref<string[]>([])
  watch(() => datos.doctorId, async doctorId => {
    hospitalesDoctor.value = []
    if (!doctorId) {
      return
    }
    const proponer = !llenando
    try {
      const d = await apiDoctores.obtener(doctorId)
      if (datos.doctorId !== doctorId) {
        return
      }
      const suyos = d.hospitales ?? []
      for (const h of suyos) {
        hospitales.asegurar({ value: h.id, title: h.nombre, subtitle: h.clave })
      }
      hospitalesDoctor.value = suyos.map(h => h.id)
      if (proponer && suyos.length === 1 && !datos.hospitalId) {
        datos.hospitalId = suyos[0]!.id
        limpiarError('hospitalId')
      }
    } catch {
      // Solo es una sugerencia: si falla, la lista queda en su orden.
    }
  })

  const opcionesHospital = computed(() => {
    const suyos = new Set(hospitalesDoctor.value)
    const lista = hospitales.opciones.value.map(o => ({
      value: o.value,
      title: o.title,
      props: suyos.has(o.value) ? { subtitle: 'Opera aquí' } : {},
    }))
    return [...lista.filter(o => suyos.has(o.value)), ...lista.filter(o => !suyos.has(o.value))]
  })

  // Dirección y contacto del hospital elegido.
  const infoHospital = ref('')
  watch(() => datos.hospitalId, async hospitalId => {
    infoHospital.value = ''
    if (!hospitalId) {
      return
    }
    try {
      const h = await apiHospitales.obtener(hospitalId)
      if (datos.hospitalId !== hospitalId) {
        return
      }
      const contacto = h.contactos[0]?.nombre
      infoHospital.value = [direccionCompleta(h.direccion), contacto && `Contacto: ${contacto}`].filter(Boolean).join(' · ')
    } catch {
      // Solo informativo: si falla, no se muestra.
    }
  })

  // Devolución: horas completas desde la entrega, sin pasar del día y no antes del fin.
  const opcionesDevolucion = computed(() => {
    const entrega = minutos(datos.entrega)
    if (entrega == null) {
      return []
    }
    const fin = minutos(datos.fin)
    const lista: { value: string, title: string }[] = []
    for (let h = 1; entrega + h * 60 <= FIN_DEL_DIA; h++) {
      const m = entrega + h * 60
      if (fin == null || m >= fin) {
        const t = aHora(m)!
        lista.push({ value: t, title: `${hora12(t)}, ${h} h` })
      }
    }
    return lista
  })

  // Si se mueve la entrega, la devolución conserva su duración si sigue cabiendo.
  let entregaPrevia: number | null = null
  watch(() => datos.entrega, nueva => {
    const n = minutos(nueva)
    if (n == null) {
      return
    }
    const anterior = entregaPrevia
    entregaPrevia = n
    const d = minutos(datos.devolucion)
    if (llenando || anterior == null || anterior === n || d == null) {
      return
    }
    const horas = d - anterior
    const propuesta = horas > 0 && horas % 60 === 0 ? aHora(n + horas) : null
    const fin = minutos(datos.fin)
    datos.devolucion = propuesta && (fin == null || minutos(propuesta)! >= fin) ? propuesta : ''
  })

  // Ventana de renta (solo si la fecha y las horas están completas y en orden).
  const ventana = computed(() => {
    const [e, i, f, d] = [datos.entrega, datos.inicio, datos.fin, datos.devolucion].map(h => minutos(h))
    if (!/^\d{4}-\d{2}-\d{2}$/.test(datos.fecha) || e == null || i == null || f == null || d == null) {
      return null
    }
    if (!(e <= i && i < f && f <= d)) {
      return null
    }
    return { antes: i - e, cirugia: f - i, despues: d - f, total: d - e }
  })

  // Ventana entrega → devolución para consultar la disponibilidad (horas completas).
  const ventanaRenta = computed(() => {
    const e = minutos(datos.entrega)
    const d = minutos(datos.devolucion)
    if (!/^\d{4}-\d{2}-\d{2}$/.test(datos.fecha) || e == null || d == null || d <= e || (d - e) % 60 !== 0) {
      return null
    }
    return { desde: `${datos.fecha}T${datos.entrega}`, hasta: `${datos.fecha}T${datos.devolucion}`, cirugiaId: id.value }
  })
  const claveVentana = computed(() => (ventanaRenta.value ? `${ventanaRenta.value.desde}|${ventanaRenta.value.hasta}` : ''))

  // Disponibilidad de equipo y técnicos en la ventana (antes de elegir).
  interface Disponibilidad {
    clave: string
    equipos: Map<string, DisponibilidadEquipo>
    tecnicos: Map<string, DisponibilidadTecnico>
  }
  const disp = shallowRef<Disponibilidad | null>(null)
  const consultando = ref(false)
  const errorDisp = ref('')
  // Solo vale la de la ventana actual (mientras llega la nueva no se juzga nada).
  const dispVigente = computed(() => (disp.value && disp.value.clave === claveVentana.value ? disp.value : null))

  let turnoDisp = 0
  let esperaDisp: ReturnType<typeof setTimeout> | undefined
  function consultarDisponibilidad (inmediata = false) {
    clearTimeout(esperaDisp)
    const v = ventanaRenta.value
    if (!v) {
      turnoDisp++
      disp.value = null
      consultando.value = false
      errorDisp.value = ''
      return
    }
    esperaDisp = setTimeout(async () => {
      const mio = ++turnoDisp
      consultando.value = true
      errorDisp.value = ''
      try {
        const [eq, tec] = await Promise.all([disponibilidad.equipos(v), disponibilidad.tecnicos(v)])
        if (mio === turnoDisp) {
          disp.value = {
            clave: `${v.desde}|${v.hasta}`,
            equipos: new Map(eq.map(e => [e.equipoId, e])),
            tecnicos: new Map(tec.map(t => [t.tecnicoId, t])),
          }
        }
      } catch (error_) {
        if (mio === turnoDisp) {
          disp.value = null
          errorDisp.value = error_ instanceof ApiError
            ? `No se pudo consultar la disponibilidad. ${error_.mensaje}`
            : 'No se pudo consultar la disponibilidad. Reintente.'
        }
      } finally {
        if (mio === turnoDisp) {
          consultando.value = false
        }
      }
    }, inmediata ? 0 : ESPERA_PREVIA)
  }
  watch(claveVentana, () => consultarDisponibilidad())

  // Motivo por el que un renglón de equipo no se puede llevar en la ventana ('' si sí).
  function motivoEquipo (e: FilaEquipo) {
    const d = e.equipoId ? dispVigente.value?.equipos.get(e.equipoId) : undefined
    if (!d) {
      return ''
    }
    if (d.libres === 0) {
      return sinLibres(d)
    }
    const n = Number(e.cantidad)
    if (Number.isInteger(n) && n > d.libres) {
      return d.libres === 1 ? 'Solo queda 1 unidad libre en este horario' : `Solo quedan ${d.libres} unidades libres en este horario`
    }
    return ''
  }

  function maxCantidad (equipoId: string | null) {
    const d = equipoId ? dispVigente.value?.equipos.get(equipoId) : undefined
    return d ? Math.max(1, Math.min(20, d.libres)) : 20
  }

  // Un modelo solo una vez; con disponibilidad, los que no tienen unidades libres no se eligen.
  function opcionesEquipo (i: number) {
    const otros = new Set(datos.equipos.filter((_, j) => j !== i).map(e => e.equipoId))
    const propio = datos.equipos[i]?.equipoId
    const d = dispVigente.value
    const base = new Map<string, { title: string, clave: string }>()
    for (const e of d?.equipos.values() ?? []) {
      base.set(e.equipoId, { title: e.nombre, clave: e.clave })
    }
    for (const o of equipos.opciones.value) {
      if (!base.has(o.value) && (!d || o.value === propio)) {
        base.set(o.value, { title: o.title, clave: o.subtitle ?? '' })
      }
    }
    return [...base.entries()]
      .filter(([value]) => !otros.has(value))
      .map(([value, o]) => {
        const e = d?.equipos.get(value)
        if (!e) {
          return { value, title: o.title, props: { subtitle: o.clave } }
        }
        return {
          value,
          title: o.title,
          props: {
            subtitle: e.libres === 0 ? sinLibres(e) : `${e.clave} · ${libresDe(e.libres, e.numUnidades)}`,
            disabled: e.libres === 0 && value !== propio,
          },
        }
      })
  }
  function opcionesInsumo (i: number) {
    const otros = new Set(datos.insumos.filter((_, j) => j !== i).map(n => n.insumoId))
    return insumos.opciones.value.filter(o => !otros.has(o.value))
  }

  function pistaEquipo (equipoId: string | null) {
    const d = equipoId ? dispVigente.value?.equipos.get(equipoId) : undefined
    if (d) {
      return `${d.clave} · ${libresDe(d.libres, d.numUnidades)}`
    }
    const o = equipos.opciones.value.find(x => x.value === equipoId)
    if (!o) {
      return ''
    }
    return o.extra == null ? o.subtitle : `${o.subtitle} · ${unidades(o.extra)}`
  }
  // Stock del insumo para esta cirugía: el disponible más lo que ya tenía apartado ella misma.
  function stockDe (insumoId: string | null) {
    const o = insumos.opciones.value.find(x => x.value === insumoId)
    const s = o ? stockInsumos.get(o.value) : undefined
    if (!s) {
      return null
    }
    const mias = propias.get(o!.value) ?? 0
    return { actual: s.actual, disponible: s.disponible + mias, apartadoOtras: Math.max(0, s.apartado - mias) }
  }
  function mensajeStock (insumoId: string | null) {
    const s = stockDe(insumoId)
    if (!s) {
      return ''
    }
    const base = `Solo hay ${entero(s.disponible)} disponibles`
    return s.apartadoOtras > 0 ? `${base} (${entero(s.apartadoOtras)} apartadas en otras cirugías)` : base
  }
  function pistaInsumo (insumoId: string | null) {
    const o = insumos.opciones.value.find(x => x.value === insumoId)
    if (!o) {
      return ''
    }
    const s = stockDe(insumoId)
    return s ? `${o.subtitle} · stock ${entero(s.actual)} · disponibles ${entero(s.disponible)}` : o.subtitle
  }

  // Técnicos: sin ventana o ocupados no se eligen; uno elegido que quede ocupado se marca.
  const chipsTecnicos = computed(() => tecnicos.opciones.value.map(o => {
    const t = dispVigente.value?.tecnicos.get(o.value)
    const ocupado = !!t && !t.libre
    const elegido = datos.personal.includes(o.value)
    return {
      value: o.value,
      texto: ocupado ? `${o.title} · Ocupado · ${t!.folios.join(', ')}` : o.title,
      ocupado,
      deshabilitado: !elegido && (!ventanaRenta.value || ocupado),
      color: ocupado && elegido ? 'error' : undefined,
    }
  }))

  const motivoPersonal = computed(() => {
    const d = dispVigente.value
    if (!d) {
      return ''
    }
    const ocupados = datos.personal
      .map(id => d.tecnicos.get(id))
      .filter((t): t is DisponibilidadTecnico => !!t && !t.libre)
      .map(t => `${t.nombre} está ocupado en ${t.folios.join(', ')}`)
    return ocupados.length > 0 ? `${ocupados.join('; ')}. Quítelo o cambie el horario.` : ''
  })

  // Cuerpo para guardar y para la vista previa.
  function cuerpo (): DatosCirugia {
    return {
      procedimientoId: datos.procedimientoId,
      hospitalId: datos.hospitalId,
      doctorId: datos.doctorId,
      fecha: datos.fecha,
      entrega: datos.entrega,
      inicio: datos.inicio,
      fin: datos.fin,
      devolucion: datos.devolucion,
      personal: [...datos.personal],
      equipos: datos.equipos.map(e => ({ equipoId: e.equipoId ?? '', cantidad: Number(e.cantidad) })),
      insumos: datos.insumos.map(n => ({ insumoId: n.insumoId ?? '', piezas: Number(n.piezas) })),
    }
  }

  // Vista previa en vivo: horas, unidades asignadas y cotización.
  const previa = shallowRef<Previsualizacion | null>(null)
  const calculando = ref(false)
  const errorPrevia = ref('')

  const cuerpoPrevia = computed(() => {
    if (!ventana.value) {
      return null
    }
    const c = cuerpo()
    // Solo renglones completos y válidos; lo opcional vacío no se manda.
    return {
      ...c,
      procedimientoId: c.procedimientoId || undefined,
      hospitalId: c.hospitalId || undefined,
      doctorId: c.doctorId || undefined,
      equipos: c.equipos.filter(e => e.equipoId && Number.isInteger(e.cantidad) && e.cantidad >= 1),
      insumos: c.insumos.filter(n => n.insumoId && Number.isInteger(n.piezas) && n.piezas >= 1),
      cirugiaId: id.value,
    }
  })

  let turno = 0
  let espera: ReturnType<typeof setTimeout> | undefined
  watch(() => JSON.stringify(cuerpoPrevia.value), () => {
    clearTimeout(espera)
    const c = cuerpoPrevia.value
    if (!c) {
      turno++
      previa.value = null
      calculando.value = false
      return
    }
    espera = setTimeout(async () => {
      const mio = ++turno
      calculando.value = true
      errorPrevia.value = ''
      try {
        const r = await cirugias.previsualizar(c)
        if (mio === turno) {
          previa.value = r
        }
      } catch (error_) {
        if (mio === turno) {
          previa.value = null
          errorPrevia.value = error_ instanceof ApiError && error_.status !== 422
            ? error_.mensaje
            : 'Revise horario y material para cotizar.'
        }
      } finally {
        if (mio === turno) {
          calculando.value = false
        }
      }
    }, ESPERA_PREVIA)
  })

  function asignacion (equipoId: string) {
    return previa.value?.equipos.find(e => e.equipoId === equipoId)
  }

  const conceptosEquipo = computed(() => previa.value?.cotizacion.conceptos.filter(c => c.tipo === 'EQUIPO') ?? [])
  const conceptosGasto = computed(() => previa.value?.cotizacion.conceptos.filter(c => c.tipo === 'GASTO') ?? [])
  const insumosCotizados = computed(() => {
    const lista = previa.value?.cotizacion.conceptos.filter(c => c.tipo === 'INSUMO') ?? []
    if (lista.length === 0) {
      return null
    }
    return {
      piezas: lista.reduce((s, c) => s + c.cantidad, 0),
      importe: lista.reduce((s, c) => s + c.importe, 0),
    }
  })

  // Las reglas de orden dependen de otras horas: se revalida al moverlas.
  watch(() => [datos.entrega, datos.inicio, datos.fin, datos.devolucion], () => {
    if (intentado.value) {
      form.value?.validate()
    }
  })

  // "Programar cirugía aquí" (ficha de hospital): ?hospital=<id> lo preelige.
  onMounted(async () => {
    const hospitalId = route.query.hospital
    if (id.value || typeof hospitalId !== 'string' || !hospitalId) {
      return
    }
    try {
      const h = await apiHospitales.obtener(hospitalId)
      hospitales.asegurar({ value: h.id, title: h.nombre, subtitle: h.clave })
      datos.hospitalId ??= h.id
    } catch {
      // Hospital inexistente o dado de baja: se elige a mano.
    }
  })

  // Reprogramar: carga la cirugía.
  onMounted(async () => {
    if (!id.value) {
      return
    }
    cargando.value = true
    try {
      const c = await cirugias.obtener(id.value)
      folio.value = c.folio
      editable.value = c.estado === 'PROGRAMADA'
      procedimientos.asegurar({ value: c.procedimiento.id, title: c.procedimiento.nombre })
      hospitales.asegurar({ value: c.hospital.id, title: c.hospital.nombre, subtitle: c.hospital.clave })
      doctores.asegurar({ value: c.doctor.id, title: c.doctor.nombre, subtitle: c.doctor.numero })
      for (const p of c.personal) {
        tecnicos.asegurar({ value: p.tecnicoId, title: p.nombre, subtitle: nombrePuesto(p.puesto) })
      }

      // Una fila por unidad → un renglón por modelo con su cantidad.
      const porModelo = new Map<string, FilaEquipo>()
      for (const e of c.equipos) {
        equipos.asegurar({ value: e.equipoId, title: e.nombre, subtitle: e.clave })
        const fila = porModelo.get(e.equipoId)
        if (fila) {
          fila.cantidad = (fila.cantidad ?? 0) + 1
        } else {
          porModelo.set(e.equipoId, { fila: ++filas, equipoId: e.equipoId, cantidad: 1 })
        }
      }
      propias = new Map(c.insumos.map(n => [n.insumoId, n.piezas]))
      for (const n of c.insumos) {
        insumos.asegurar({ value: n.insumoId, title: n.descripcion, subtitle: n.clave })
      }

      // Lo guardado se respeta: los watchers no proponen fin, hospital ni devolución.
      llenando = true
      Object.assign(datos, {
        procedimientoId: c.procedimiento.id,
        hospitalId: c.hospital.id,
        doctorId: c.doctor.id,
        fecha: c.fecha,
        entrega: c.entrega,
        inicio: c.inicio,
        fin: c.fin,
        devolucion: c.devolucion,
        personal: c.personal.map(p => p.tecnicoId),
        equipos: [...porModelo.values()],
        insumos: c.insumos.map(n => ({ fila: ++filas, insumoId: n.insumoId, piezas: n.piezas })),
      })
      await nextTick()
    } catch (error_) {
      codigoError.value = codigoPagina(error_)
      if (!codigoError.value) {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      llenando = false
      cargando.value = false
    }
  })

  // Campos que pintan su propio error; lo demás va a la alerta de arriba.
  const CAMPO = /^(?:procedimientoId|hospitalId|doctorId|fecha|entrega|inicio|fin|devolucion|equipos\.\d+\.(?:equipoId|cantidad)|insumos\.\d+\.(?:insumoId|piezas))$/

  async function enviar () {
    intentado.value = true
    const { valid } = await form.value!.validate()
    if (!valid) {
      return
    }

    error.value = ''
    for (const k of Object.keys(errores)) {
      delete errores[k]
    }
    guardando.value = true
    try {
      const d = cuerpo()
      const c = id.value ? await cirugias.actualizar(id.value, d) : await cirugias.crear(d)
      avisos.exito(`Cirugía ${c.folio} ${id.value ? 'reprogramada' : 'programada'}`)
      router.push(`/cirugias/${c.id}`)
    } catch (error_) {
      if (error_ instanceof ApiError && error_.code === 'CHOQUE') {
        // Alguien más ganó la unidad o el técnico: se dice qué y se vuelve a consultar.
        error.value = error_.detalles.length > 0 ? error_.detalles.map(x => x.message).join(' ') : error_.mensaje
        consultarDisponibilidad(true)
      } else if (error_ instanceof ApiError && error_.detalles.length > 0) {
        const otros: string[] = []
        for (const x of error_.detalles) {
          const campo = x.field.replaceAll(/\[(\d+)\]/g, '.$1') // equipos[0].cantidad → equipos.0.cantidad
          if (CAMPO.test(campo)) {
            errores[campo] = [x.message]
          } else {
            otros.push(x.message)
          }
        }
        error.value = otros.length > 0 ? otros.join(' ') : 'Revise los campos marcados.'
      } else {
        error.value = error_ instanceof ApiError ? error_.mensaje : 'Algo salió mal. Reintente.'
      }
    } finally {
      guardando.value = false
    }
  }

  function limpiarError (campo: string) {
    delete errores[campo]
  }

  function volver () {
    router.push(id.value ? `/cirugias/${id.value}` : '/cirugias')
  }
</script>
