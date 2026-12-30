import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { computed, reactive, ref } from 'vue'
import AuthModalHost from '../AuthModalHost.vue'
import TotpLoginModal from '../TotpLoginModal.vue'
import LoginAgreementPrompt from '../LoginAgreementPrompt.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'

const mode = ref<string | null>('login')
const auth = reactive({ isAuthenticated: false })
const close = vi.fn(() => { mode.value = null })
const navigate = vi.fn()
vi.mock('@/stores', () => ({
  useAppStore: () => ({ cachedPublicSettings: { registration_enabled: true }, publicSettingsLoaded: true }),
  useAuthStore: () => auth,
}))
vi.mock('vue-i18n', async original => ({
  ...await original<typeof import('vue-i18n')>(),
  useI18n: () => ({ t: (key: string) => key, locale: ref('en') }),
}))
vi.mock('vue-router', async original => ({
  ...await original<typeof import('vue-router')>(), useRoute: () => ({ query: {} }),
}))
vi.mock('@/composables/useThemeMode', () => ({ useThemeMode: () => ({ resolveBrandLogo: () => '' }) }))
vi.mock('@/composables/useAuthModal', () => ({
  useAuthModal: () => ({
    mode,
    isOpen: computed(() => mode.value !== null && !auth.isAuthenticated),
    closeAuthModal: close,
    completeAuthNavigation: navigate,
    switchAuthMode: (value: string) => { mode.value = value },
  }),
}))
vi.mock('@/api/auth', () => ({}))

const stubs = { transition: true, RouterLink: RouterLinkStub, CaptchaChallenge: true, AuthOAuthIconRow: true, Icon: true }
let app: HTMLElement
let launcher: HTMLButtonElement
let host: ReturnType<typeof mount>
const escape = () => document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }))

async function showHost() {
  host = mount(AuthModalHost, { attachTo: app, global: { stubs } })
  await flushPromises()
}

beforeEach(() => {
  mode.value = 'login'
  auth.isAuthenticated = false
  vi.clearAllMocks()
  app = document.createElement('div')
  app.id = 'app'
  launcher = document.createElement('button')
  app.append(launcher)
  document.body.append(app)
  launcher.focus()
})

afterEach(() => {
  host?.unmount()
  app.remove()
  vi.unstubAllGlobals()
})

describe('authentication dialog', () => {
  it('focuses a non-editing control on touch screens and returns to the opener after Escape', async () => {
    vi.stubGlobal('matchMedia', (value: string) => ({ matches: value === '(pointer: coarse)' }))
    await showHost()
    expect(app.hasAttribute('inert')).toBe(true)
    expect(document.activeElement?.getAttribute('aria-label')).toBe('auth.modal.closeAria')
    escape()
    await flushPromises()
    expect(close).toHaveBeenCalledTimes(1)
    expect(app.hasAttribute('inert')).toBe(false)
    expect(document.activeElement).toBe(launcher)
    expect(document.body.classList.contains('modal-open')).toBe(false)
  })

  it('keeps the prior inert attribute on unmount', async () => {
    app.setAttribute('inert', 'inert')
    await showHost()
    host.unmount()
    expect(app.getAttribute('inert')).toBe('inert')
    expect(document.body.classList.contains('modal-open')).toBe(false)
  })

  it('handles external sign-in without leaving the background locked', async () => {
    await showHost()
    auth.isAuthenticated = true
    await flushPromises()
    expect(navigate).toHaveBeenCalledOnce()
    expect(app.hasAttribute('inert')).toBe(false)
    expect(document.querySelector('[role="dialog"]')).toBeNull()
  })

  it('lets agreement, second factor and BaseDialog own their Escape in turn', async () => {
    await showHost()
    const agreement = mount(LoginAgreementPrompt, {
      props: { visible: true, mode: 'modal', accepted: false, documents: [{ id: 'terms', title: 'Terms' }] },
      global: { stubs },
    })
    await flushPromises()
    escape()
    expect(agreement.emitted('reject')).toHaveLength(1)
    agreement.unmount()
    const totp = mount(TotpLoginModal, { props: { tempToken: 'test' } })
    await flushPromises()
    totp.vm.setVerifying(true)
    escape()
    expect(totp.emitted('cancel')).toBeUndefined()
    totp.vm.setVerifying(false)
    escape()
    expect(totp.emitted('cancel')).toHaveLength(1)
    totp.unmount()
    const child = mount(BaseDialog, { props: { show: true, title: 'child', zIndex: 160 } })
    await flushPromises()
    escape()
    expect(child.emitted('close')).toHaveLength(1)
    child.unmount()
    expect(close).not.toHaveBeenCalled()
    expect(document.body.classList.contains('modal-open')).toBe(true)
    escape()
    expect(close).toHaveBeenCalledOnce()
  })

  it.each([
    ['login', 'vsve-login-password', 'auth.modal.showPassword'],
    ['register', 'vsve-reg-password', 'auth.modal.showPassword'],
    ['register', 'vsve-reg-confirm-password', 'auth.modal.showConfirmationPassword'],
  ])('keeps %s field %s while toggling password visibility', async (pane, id, label) => {
    await showHost()
    mode.value = pane
    await flushPromises()
    const input = document.getElementById(id) as HTMLInputElement
    const button = document.querySelector<HTMLButtonElement>('[aria-controls="' + id + '"]')!
    const submit = vi.fn()
    input.form!.addEventListener('submit', submit)
    input.value = 'local-value'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    expect(button.type).toBe('button')
    button.focus()
    for (const visible of [true, false]) {
      button.click()
      await flushPromises()
      expect(button.getAttribute('aria-label')).toBe(label)
      expect(button.getAttribute('aria-pressed')).toBe(String(visible))
      expect(input.type).toBe(visible ? 'text' : 'password')
      expect(input.value).toBe('local-value')
      expect(document.activeElement).toBe(button)
    }
    expect(submit).not.toHaveBeenCalled()
  })

  it('falls back focus to the underlying top dialog when a stacked modal closes and previous activeElement is detached', async () => {
    await showHost()
    const tempBtn = document.createElement('button')
    document.querySelector('[role="dialog"]')!.append(tempBtn)
    tempBtn.focus()
    expect(document.activeElement).toBe(tempBtn)

    const agreement = mount(LoginAgreementPrompt, {
      props: { visible: true, mode: 'modal', accepted: false, documents: [{ id: 'terms', title: 'Terms' }] },
      global: { stubs },
    })
    await flushPromises()
    // Detach the original trigger button while the stacked agreement modal is open
    tempBtn.remove()
    await agreement.setProps({ visible: false })
    await flushPromises()

    const hostDialog = document.querySelector<HTMLElement>('[role="dialog"]')
    expect(hostDialog).not.toBeNull()
    expect(document.activeElement).toBe(hostDialog)
    agreement.unmount()
  })
})
