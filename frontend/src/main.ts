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
import { initModelBrands } from '@/api/modelBrands'
import './style.css'

function initIOSViewportZoomFix() {
  if (!isIOSDevice()) return

  const viewport = document.querySelector('meta[name="viewport"]')
  if (!viewport) return

  const content = viewport.getAttribute('content') || ''
  if (/maximum-scale/i.test(content)) return
  viewport.setAttribute('content', `${content}, maximum-scale=1.0`)
}

function initVitePreloadErrorRecovery() {
  // 热升级/滚动发版后，已打开的旧标签页按需加载已被新版本替换的静态资源时，
  // 后端对缺失的 /assets/* 返回 404 + no-store，此处与 router.onError 共享
  // 10 秒防死循环保护，自动刷新一次拉取最新 index.html。
  window.addEventListener('vite:preloadError', (event) => {
    const reloadKey = 'chunk_reload_attempted'
    const lastReload = sessionStorage.getItem(reloadKey)
    const now = Date.now()
    if (!lastReload || now - parseInt(lastReload, 10) > 10000) {
      event.preventDefault()
      sessionStorage.setItem(reloadKey, now.toString())
      window.location.reload()
    }
  })
}
async function bootstrap() {
  bootstrapThemeEngine(window.__APP_CONFIG__?.default_theme_mode)
  initIOSViewportZoomFix()
  initVitePreloadErrorRecovery()

  const app = createApp(App)
  const pinia = createPinia()
  app.use(pinia)

  const appStore = useAppStore()
  appStore.initFromInjectedConfig()
  initModelBrands()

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
