<template>
  <Teleport to="body">
    <Transition name="vsve-modal">
      <div
        v-if="isOpen && mode"
        ref="dialogRef"
        class="fixed inset-0 z-[70] overflow-y-auto"
        role="dialog"
        tabindex="-1"
        :aria-label="t('auth.modal.' + mode + 'Title', { siteName })"
        aria-modal="true"
      >
        <!-- Dimmed frosted backdrop -->
        <div
          class="fixed inset-0 bg-black/50 backdrop-blur-[2px] transition-opacity"
          @click="handleClose"
        />

        <!-- Centered Modal Dialog with generous top/bottom breathing room -->
        <div class="flex min-h-full items-center justify-center px-4 py-8 sm:px-6 sm:py-10">
          <div
            class="vsve-auth-card relative max-h-[calc(100dvh-4rem)] w-full max-w-[440px] overflow-y-auto scrollbar-hide rounded-2xl border border-gray-200/90 bg-white/95 px-6 py-5 shadow-2xl backdrop-blur-xl dark:border-dark-700/90 dark:bg-dark-900/95 sm:px-7 sm:py-6"
            @click.stop
          >
            <!-- Top-right Close Button -->
            <button
              type="button"
              ref="closeRef"
              :aria-label="t('auth.modal.closeAria')"
              class="absolute right-3.5 top-3.5 z-10 inline-flex h-8 w-8 items-center justify-center rounded-lg text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
              @click="handleClose"
            >
              <Icon name="x" size="sm" />
            </button>

            <!-- Brand Mark -->
            <div class="mb-3 flex justify-center">
              <img
                :src="brandLogoSrc"
                :alt="siteName"
                class="h-8 w-8 rounded-lg object-contain"
              />
            </div>

            <!-- Morphing Stage: silky spring height expansion + cross-fade between Login / Register / Reset -->
            <div ref="stageRef" class="vsve-auth-stage">
              <Transition
                name="vsve-auth-pane"
                mode="out-in"
                @before-leave="onBeforeLeave"
                @enter="onEnter"
                @after-enter="onAfterEnter"
                @enter-cancelled="resetStageHeight"
                @leave-cancelled="resetStageHeight"
              >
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
              </Transition>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AuthLoginPane from './AuthLoginPane.vue'
import AuthRegisterPane from './AuthRegisterPane.vue'
import AuthResetPane from './AuthResetPane.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAuthModal, type AuthModalMode } from '@/composables/useAuthModal'
import { useThemeMode } from '@/composables/useThemeMode'
import { useAppStore, useAuthStore } from '@/stores'
import { useAuthDialog } from './useAuthDialog'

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

const dialogRef = ref<HTMLElement | null>(null)
const closeRef = ref<HTMLButtonElement | null>(null)
const dialogVisible = computed(() => isOpen.value && Boolean(mode.value))
const focusDialog = useAuthDialog(dialogRef, dialogVisible, 70, handleClose, el => {
  if (window.matchMedia?.('(pointer: coarse)').matches) return closeRef.value
  return el.querySelector<HTMLInputElement>('input:not(:disabled):not([type="hidden"])') ?? closeRef.value
})

watch(
  isOpen,
  (open) => {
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

const stageRef = ref<HTMLElement | null>(null)
let stageTimer: ReturnType<typeof setTimeout> | null = null

function clearStageTimer(): void {
  if (stageTimer) {
    clearTimeout(stageTimer)
    stageTimer = null
  }
}

function resetStageHeight(): void {
  clearStageTimer()
  const stage = stageRef.value
  if (!stage) return
  stage.style.height = ''
  stage.style.overflow = ''
}

function prefersReducedMotion(): boolean {
  return (
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-reduced-motion: reduce)').matches
  )
}

function onBeforeLeave(): void {
  if (prefersReducedMotion()) return
  const stage = stageRef.value
  if (!stage) return
  clearStageTimer()
  stage.style.height = `${stage.offsetHeight}px`
  stage.style.overflow = 'hidden'
}

function onEnter(el: Element): void {
  if (prefersReducedMotion()) {
    resetStageHeight()
    return
  }
  const stage = stageRef.value
  if (!stage) return
  clearStageTimer()
  const targetHeight = (el as HTMLElement).scrollHeight
  // Force reflow so the browser interpolates cleanly from previous locked height
  void stage.offsetHeight
  stage.style.height = `${targetHeight}px`
  stageTimer = setTimeout(() => {
    resetStageHeight()
  }, 460)
}

function onAfterEnter(): void {
  resetStageHeight()
  if (!dialogRef.value?.contains(document.activeElement)) focusDialog()
}

onBeforeUnmount(resetStageHeight)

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
  transition: opacity 0.2s ease;
}

.vsve-modal-enter-active .vsve-auth-card {
  transition:
    transform 0.34s cubic-bezier(0.22, 1.08, 0.36, 1),
    opacity 0.22s ease;
}

.vsve-modal-leave-active .vsve-auth-card {
  transition:
    transform 0.18s ease-in,
    opacity 0.18s ease-in;
}

.vsve-modal-enter-from,
.vsve-modal-leave-to {
  opacity: 0;
}

.vsve-modal-enter-from .vsve-auth-card,
.vsve-modal-leave-to .vsve-auth-card {
  opacity: 0;
  transform: scale(0.96) translateY(8px);
}

/* Silky spring ("jelly") container height morph */
.vsve-auth-stage {
  transition: height 0.42s cubic-bezier(0.22, 1.12, 0.36, 1);
  will-change: height;
}

/* Smooth cross-fade + micro-scale pane transition */
.vsve-auth-pane-enter-active {
  transition:
    opacity 0.26s cubic-bezier(0.22, 1, 0.36, 1),
    transform 0.34s cubic-bezier(0.22, 1.1, 0.36, 1),
    filter 0.24s ease-out;
}

.vsve-auth-pane-leave-active {
  transition:
    opacity 0.14s ease-in,
    transform 0.14s ease-in,
    filter 0.14s ease-in;
}

.vsve-auth-pane-enter-from {
  opacity: 0;
  transform: translateY(8px) scale(0.985);
  filter: blur(2.5px);
}

.vsve-auth-pane-leave-to {
  opacity: 0;
  transform: translateY(-6px) scale(0.985);
  filter: blur(2px);
}

@media (prefers-reduced-motion: reduce) {
  .vsve-auth-stage,
  .vsve-auth-pane-enter-active,
  .vsve-auth-pane-leave-active,
  .vsve-modal-enter-active,
  .vsve-modal-leave-active,
  .vsve-modal-enter-active .vsve-auth-card,
  .vsve-modal-leave-active .vsve-auth-card {
    transition: none !important;
  }
}
</style>
