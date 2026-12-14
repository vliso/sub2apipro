<template>
  <Teleport to="body">
    <Transition name="vsve-modal">
      <div
        v-if="isOpen && mode"
        class="fixed inset-0 z-[70] overflow-y-auto"
        role="dialog"
        aria-modal="true"
      >
        <!-- Dimmed frosted backdrop -->
        <div
          class="fixed inset-0 bg-black/50 backdrop-blur-[2px] transition-opacity"
          @click="handleClose"
        />

        <!-- Centered Modal Dialog -->
        <div class="flex min-h-full items-center justify-center p-4 sm:p-6">
          <div
            class="vsve-auth-card relative w-full max-w-[420px] rounded-2xl border border-gray-200 bg-white p-6 shadow-2xl dark:border-dark-700 dark:bg-dark-900 sm:p-7"
            @click.stop
          >
            <!-- Top-right Close Button -->
            <button
              type="button"
              :aria-label="t('auth.modal.closeAria')"
              class="absolute right-4 top-4 inline-flex h-8 w-8 items-center justify-center rounded-lg text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
              @click="handleClose"
            >
              <Icon name="x" size="sm" />
            </button>

            <!-- Brand Mark -->
            <div class="mb-4 flex justify-center">
              <img
                :src="brandLogoSrc"
                :alt="siteName"
                class="h-9 w-9 rounded-lg object-contain"
              />
            </div>

            <!-- Active Auth Pane (keyed by mode to clear dirty state on switch) -->
            <AuthLoginPane
              v-if="mode === 'login'"
              :key="'login'"
              :settings="publicSettings"
              :settings-loaded="settingsReady"
              :site-name="siteName"
              @switch-mode="handleSwitchMode"
              @authenticated="handleAuthenticated"
            />
            <AuthRegisterPane
              v-else-if="mode === 'register'"
              :key="'register'"
              :settings="publicSettings"
              :settings-loaded="settingsReady"
              :site-name="siteName"
              @switch-mode="handleSwitchMode"
              @authenticated="handleAuthenticated"
            />
            <AuthResetPane
              v-else-if="mode === 'reset'"
              :key="'reset'"
              :settings="publicSettings"
              :settings-loaded="settingsReady"
              @switch-mode="handleSwitchMode"
            />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AuthLoginPane from './AuthLoginPane.vue'
import AuthRegisterPane from './AuthRegisterPane.vue'
import AuthResetPane from './AuthResetPane.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAuthModal, type AuthModalMode } from '@/composables/useAuthModal'
import { useThemeMode } from '@/composables/useThemeMode'
import { useAppStore, useAuthStore } from '@/stores'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()
const { resolveBrandLogo } = useThemeMode()
const { mode, isOpen, switchAuthMode, closeAuthModal, completeAuthNavigation } = useAuthModal()

const publicSettings = computed(() => appStore.cachedPublicSettings)
const settingsReady = computed(
  () => appStore.publicSettingsLoaded || appStore.cachedPublicSettings !== null
)
const siteName = computed(() => appStore.siteName || 'VSVE')

const brandLogoSrc = computed(() =>
  resolveBrandLogo(
    appStore.siteLogoLight || publicSettings.value?.site_logo_light,
    appStore.siteLogoDark || publicSettings.value?.site_logo_dark,
    appStore.siteLogo || publicSettings.value?.site_logo
  )
)

function onKeydown(event: KeyboardEvent): void {
  if (event.key === 'Escape' && isOpen.value) {
    void handleClose()
  }
}

function setBodyScrollLocked(locked: boolean): void {
  if (typeof document === 'undefined') return
  document.body.style.overflow = locked ? 'hidden' : ''
}

watch(
  isOpen,
  (open) => {
    setBodyScrollLocked(open)
    if (typeof window !== 'undefined') {
      if (open) {
        window.addEventListener('keydown', onKeydown)
      } else {
        window.removeEventListener('keydown', onKeydown)
      }
    }
    if (open && !appStore.publicSettingsLoaded) {
      void appStore.fetchPublicSettings()
    }
  },
  { immediate: true }
)

// If session becomes authenticated while `?auth=...` is open (e.g. cross-tab or OAuth),
// navigate cleanly to the sanitized redirect target or strip the modal query.
watch(
  () => authStore.isAuthenticated,
  (authenticated) => {
    if (authenticated && mode.value !== null) {
      void completeAuthNavigation()
    }
  }
)

onBeforeUnmount(() => {
  setBodyScrollLocked(false)
  if (typeof window !== 'undefined') {
    window.removeEventListener('keydown', onKeydown)
  }
})

async function handleSwitchMode(targetMode: AuthModalMode): Promise<void> {
  await switchAuthMode(targetMode)
}

async function handleClose(): Promise<void> {
  await closeAuthModal()
}

async function handleAuthenticated(): Promise<void> {
  await completeAuthNavigation()
}
</script>

<style scoped>
.vsve-modal-enter-active,
.vsve-modal-leave-active {
  transition: opacity 0.16s ease;
}

.vsve-modal-enter-active .vsve-auth-card,
.vsve-modal-leave-active .vsve-auth-card {
  transition:
    transform 0.16s ease,
    opacity 0.16s ease;
}

.vsve-modal-enter-from,
.vsve-modal-leave-to {
  opacity: 0;
}

.vsve-modal-enter-from .vsve-auth-card,
.vsve-modal-leave-to .vsve-auth-card {
  opacity: 0;
  transform: scale(0.97) translateY(6px);
}
</style>
