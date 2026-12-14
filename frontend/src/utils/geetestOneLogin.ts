export interface GeetestOneLoginTokenResult {
  process_id: string
  token: string
  phone?: string
  auth_code?: string
}

interface GOLInstance {
  gateway?: () => void
  onTokenSuccess?: (cb: (data: Record<string, unknown>) => void) => void
  onTokenFail?: (cb: (err: unknown) => void) => void
  onError?: (cb: (err: unknown) => void) => void
  destory?: () => void
  destroy?: () => void
}

type GOLConstructor = new (options: Record<string, unknown>) => GOLInstance

declare global {
  interface Window {
    GOL?: GOLConstructor
  }
}

const DEFAULT_ONELOGIN_SDK_URL = 'https://static.geetest.com/onelogin/oneloginh5.js'
const loadedScripts = new Map<string, Promise<void>>()

function loadOneLoginScript(url: string, timeoutMs: number): Promise<void> {
  if (typeof window.GOL === 'function') return Promise.resolve()
  const normalizedUrl = new URL(url.trim() || DEFAULT_ONELOGIN_SDK_URL, document.baseURI).href
  const existingPromise = loadedScripts.get(normalizedUrl)
  if (existingPromise) return existingPromise

  const promise = new Promise<void>((resolve, reject) => {
    // Compare URLs directly: configurable URLs must not become CSS selectors.
    const existing = Array.from(document.scripts).find((script) => script.src === normalizedUrl)
    const script = existing || document.createElement('script')
    let settled = false
    const finish = (error?: Error) => {
      if (settled) return
      settled = true
      window.clearTimeout(timer)
      script.removeEventListener('load', onLoad)
      script.removeEventListener('error', onError)
      if (error) {
        script.remove()
        reject(error)
      } else {
        resolve()
      }
    }
    const onLoad = () => finish(typeof window.GOL === 'function' ? undefined : new Error('ONELOGIN_SDK_LOAD_FAILED'))
    const onError = () => finish(new Error('ONELOGIN_SDK_LOAD_FAILED'))
    const timer = window.setTimeout(() => finish(new Error('ONELOGIN_SDK_LOAD_FAILED')), timeoutMs)
    script.addEventListener('load', onLoad)
    script.addEventListener('error', onError)
    if (!existing) {
      script.src = normalizedUrl
      script.async = true
      document.head.appendChild(script)
    }
  }).catch((error: unknown) => {
    loadedScripts.delete(normalizedUrl)
    throw error
  })
  loadedScripts.set(normalizedUrl, promise)
  return promise
}

export async function triggerGeetestOneLogin(options: {
  appId: string
  appName?: string
  sdkUrl?: string
  timeoutMs?: number
}): Promise<GeetestOneLoginTokenResult> {
  const appId = options.appId.trim()
  if (!appId) {
    throw new Error('ONELOGIN_NOT_CONFIGURED')
  }

  const timeoutMs = Math.max(1, Math.min(options.timeoutMs || 15000, 60000))
  await loadOneLoginScript(options.sdkUrl || DEFAULT_ONELOGIN_SDK_URL, timeoutMs)
  if (typeof window.GOL !== 'function') {
    throw new Error('ONELOGIN_SDK_LOAD_FAILED')
  }

  return new Promise<GeetestOneLoginTokenResult>((resolve, reject) => {
    let settled = false
    let instance: GOLInstance | null = null

    const cleanup = () => {
      try {
        instance?.destory?.()
        instance?.destroy?.()
      } catch {
        // ignore cleanup errors
      }
      instance = null
    }

    const timer = window.setTimeout(() => {
      if (!settled) {
        settled = true
        cleanup()
        reject(new Error('ONELOGIN_TIMEOUT'))
      }
    }, timeoutMs)

    const finishSuccess = (data: Record<string, unknown>) => {
      if (settled) return
      settled = true
      window.clearTimeout(timer)
      cleanup()
      const processId = String(data.process_id || data.processId || '').trim()
      const token = String(data.token || '').trim()
      if (!processId || !token) {
        reject(new Error('ONELOGIN_GATEWAY_FAILED'))
        return
      }
      resolve({
        process_id: processId,
        token,
        phone: data.phone ? String(data.phone) : undefined,
        auth_code: data.auth_code ? String(data.auth_code) : undefined,
      })
    }

    const finishError = () => {
      if (settled) return
      settled = true
      window.clearTimeout(timer)
      cleanup()
      reject(new Error('ONELOGIN_GATEWAY_FAILED'))
    }

    try {
      instance = new window.GOL!({
        app_id: appId,
        timeout: timeoutMs,
        app: (options.appName || 'VSVE').trim() || 'VSVE',
      })
      instance.onTokenSuccess?.(finishSuccess)
      instance.onTokenFail?.(finishError)
      instance.onError?.(finishError)
      instance.gateway?.()
    } catch {
      finishError()
    }
  })
}
