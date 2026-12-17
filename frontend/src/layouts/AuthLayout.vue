<!--
  Layout de acceso (login y cambio de contraseña): una sola card con borde.
  Web: a la izquierda el panel azul con frase y animación; a la derecha marca,
  formulario y pie legal. Móvil: solo el lado del formulario.
-->
<template>
  <v-main>
    <v-container class="fill-height d-flex align-center" fluid>
      <v-row align="center" justify="center">
        <v-col cols="12" lg="10" xl="8">
          <v-card class="d-flex flex-column overflow-hidden" min-height="640">
            <v-row class="flex-grow-1" no-gutters>
              <!-- Solo desde md: en móvil no se pinta ni ocupa espacio. -->
              <v-col class="d-none d-md-flex" md="6">
                <v-sheet class="d-flex flex-column justify-center flex-grow-1 pa-4" color="primary">
                  <v-row align-content="center" justify="center">
                    <v-col cols="10">
                      <h2 class="text-headline-large">Su equipo médico, siempre a la mano</h2>
                      <p class="text-body-medium">Cirugías, equipo e insumos en un solo lugar.</p>
                    </v-col>

                    <v-col cols="12">
                      <animacion-lottie alto="55vh" src="/hospital-lottie.json" :velocidad="0.5" />
                    </v-col>
                  </v-row>
                </v-sheet>
              </v-col>

              <v-col class="d-flex align-center" cols="12" md="6">
                <v-card-text>
                  <v-row justify="center">
                    <v-col cols="12" lg="10">
                      <v-row>
                        <v-col class="d-flex justify-center" cols="12">
                          <app-marca tamano="64" />
                        </v-col>

                        <v-col cols="12">
                          <slot />
                        </v-col>

                        <v-col class="text-center text-body-small text-text-muted pt-6" cols="12">
                          © {{ anio }} Salus Salata. Todos los derechos reservados.
                        </v-col>
                      </v-row>
                    </v-col>
                  </v-row>
                </v-card-text>
              </v-col>
            </v-row>
          </v-card>
        </v-col>
      </v-row>
    </v-container>
  </v-main>
</template>

<script lang="ts" setup>
  import AnimacionLottie from '@/components/AnimacionLottie.vue'
  import AppMarca from '@/components/AppMarca.vue'

  const anio = new Date().getFullYear()
</script>
