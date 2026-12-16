import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import i18n, { initI18n } from './i18n'
import { useAppStore } from '@/stores/app'
import { bootstrapThemeEngine } from '@/composables/useThemeMode'
import { updateFavicon } from '@/utils/branding'
import { isIOSDevice } from '@/utils/device'
import { refreshDisplayRates } from '@/composables/useSiteCurrency'
import './style.css'

function initIOSViewportZoomFix() {
  if (!isIOSDevice()) return

  const viewport = document.querySelector('meta[name="viewport"]')
  if (!viewport) return

  const content = viewport.getAttribute('content') || ''
  if (/maximum-scale/i.test(content)) return
  viewport.setAttribute('content', `${content}, maximum-scale=1.0`)
}

async function bootstrap() {
  bootstrapThemeEngine(window.__APP_CONFIG__?.default_theme_mode)
  initIOSViewportZoomFix()

  const app = createApp(App)
  const pinia = createPinia()
  app.use(pinia)

  const appStore = useAppStore()
  appStore.initFromInjectedConfig()

  if (appStore.siteName) {
    document.title = `${appStore.siteName} - AI API Gateway`
  }
  updateFavicon(appStore.siteFavicon || appStore.siteLogo || '/favicon.ico')

  await initI18n()

  app.use(router)
  app.use(i18n)

  await router.isReady()
  app.mount('#app')
  void refreshDisplayRates()
  window.setInterval(refreshDisplayRates, 6 * 60 * 60 * 1000)
  const loader = document.getElementById('vsve-boot-loader')
  if (loader) {
    requestAnimationFrame(() => {
      loader.classList.add('ready')
      window.setTimeout(() => loader.remove(), 200)
    })
  }
}

bootstrap()
