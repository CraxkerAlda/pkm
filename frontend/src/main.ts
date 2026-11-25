/**
 * main.ts
 *
 * Bootstraps Vuetify and other plugins then mounts the App`
 */

// Composables
import { createApp } from 'vue'
import { createPinia } from 'pinia'

// Plugins
import { registerPlugins } from '@/plugins'

// Components
import App from './App.vue'

// Styles
import 'unfonts.css'

import { processPendingSync } from '@/services/syncService'

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)

registerPlugins(app)

app.mount('#app')

// Registro SW
const registrarServiceWorker = async () => {
  if (!('serviceWorker' in navigator)) return;

  try {
    const registro = await navigator.serviceWorker.register('/sw.js');
    console.log('Service Worker Pokémon registrado:', registro.scope);
  } catch (error) {
    console.error('Error al registrar el Service Worker:', error);
  }
};

// Listener automático al reconectarse a Internet
window.addEventListener('online', async () => {
  console.log('Conexión restablecida. Ejecutando auto-sincronización...');
  try {
    const res = await processPendingSync();
    console.log(`Auto-sincronización finalizada: ${res.success} exitosos, ${res.failed} fallidos.`);
  } catch (error) {
    console.error('Error durante la auto-sincronización:', error);
  }
});

registrarServiceWorker();
