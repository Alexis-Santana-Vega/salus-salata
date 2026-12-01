// Punto de entrada: fuente, plugins y montaje de la app.
import { createApp } from 'vue'
import { registerPlugins } from '@/plugins'
import App from './App.vue'

// Títulos y botones: Poppins 700 (botones 600). Texto: Inter 400/500/600.
import '@fontsource/inter/400.css'
import '@fontsource/inter/500.css'
import '@fontsource/inter/600.css'
import '@/styles/tipografia.scss'
import '@/styles/codigos.scss'
import '@/styles/cotizacion.scss'
import '@fontsource/poppins/600.css'
import '@fontsource/poppins/700.css'

const app = createApp(App)

registerPlugins(app)

app.mount('#app')
