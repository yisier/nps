import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import './assets/index.css'
import 'vue-sonner/style.css'
import { loadLanguages } from './lib/i18n'
import { mapLegacyRoute } from './lib/legacy'

async function bootstrap() {
  mapLegacyRoute()
  await loadLanguages()
  const app = createApp(App)
  app.use(router)
  app.mount('#app')
}

bootstrap()
