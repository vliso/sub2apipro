<template>
  <Teleport to="body">
    <Transition name="vsve-drawer">
      <div
        v-if="open"
        class="fixed inset-0 z-[65] lg:hidden"
        role="dialog"
        aria-modal="true"
      >
        <!-- Backdrop -->
        <div
          class="fixed inset-0 bg-black/40 backdrop-blur-[2px]"
          @click="emit('close')"
        />

        <!-- Full-height right sheet -->
        <div
          class="vsve-drawer-panel fixed inset-y-0 right-0 flex w-full max-w-xs flex-col border-l border-gray-200 bg-white dark:border-dark-800 dark:bg-dark-950"
        >
          <!-- Drawer Top Bar -->
          <div class="flex h-16 items-center justify-between border-b border-gray-200 px-5 dark:border-dark-800">
            <router-link
              to="/"
              class="flex items-center gap-2.5"
              @click="emit('close')"
            >
              <img
                :src="brandLogoSrc"
                :alt="siteName"
                class="h-7 w-7 rounded-md object-contain"
              />
              <span class="text-sm font-semibold tracking-tight text-gray-900 dark:text-white">
                {{ siteName }}
              </span>
            </router-link>

            <button
              type="button"
              :aria-label="t('portal.nav.closeMenu')"
              class="inline-flex h-9 w-9 items-center justify-center rounded-lg text-gray-500 hover:bg-gray-100 hover:text-gray-900 dark:text-dark-400 dark:hover:bg-dark-800 dark:hover:text-white"
              @click="emit('close')"
            >
              <Icon name="x" size="md" />
            </button>
          </div>

          <!-- Navigation Links -->
          <nav class="flex-1 space-y-1 overflow-y-auto px-4 py-4">
            <button
              v-for="item in navItems"
              :key="item.key"
              type="button"
              class="flex w-full items-center justify-between rounded-lg px-3.5 py-2.5 text-left text-sm font-medium transition-colors"
              :class="
                item.active
                  ? 'bg-gray-100 text-gray-900 dark:bg-dark-800 dark:text-white'
                  : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900 dark:text-dark-300 dark:hover:bg-dark-800/60 dark:hover:text-white'
              "
              @click="emit('navigate', item.key)"
            >
              <span>{{ item.label }}</span>
              <span class="text-xs text-gray-400 dark:text-dark-500">&rarr;</span>
            </button>
          </nav>

          <!-- Theme + Language + Bottom Pill CTA -->
          <div class="space-y-4 border-t border-gray-200 p-5 dark:border-dark-800">
            <!-- 3-State Theme Segmented Control -->
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium text-gray-500 dark:text-dark-400">
                {{ t('portal.nav.themeLabel') }}
              </span>
              <div class="inline-flex rounded-lg border border-gray-200 bg-gray-50 p-0.5 dark:border-dark-700 dark:bg-dark-900">
                <button
                  v-for="modeItem in themeModes"
                  :key="modeItem.value"
                  type="button"
                  class="rounded-md px-2.5 py-1 text-xs font-medium transition-colors"
                  :class="
                    themeMode === modeItem.value
                      ? 'bg-white text-gray-900 shadow-sm dark:bg-dark-700 dark:text-white'
                      : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
                  "
                  @click="setThemeMode(modeItem.value)"
                >
                  {{ modeItem.label }}
                </button>
              </div>
            </div>

            <!-- Language Switcher -->
            <div class="flex items-center justify-between">
              <span class="text-xs font-medium text-gray-500 dark:text-dark-400">
                {{ t('portal.nav.languageLabel') }}
              </span>
              <LocaleSwitcher placement="top" />
            </div>

            <!-- Primary Full-Width Pill CTA -->
            <button
              type="button"
              class="inline-flex h-10 w-full items-center justify-center gap-1.5 rounded-full bg-[#09090b] px-5 text-sm font-medium text-white transition-colors hover:bg-[#27272a] dark:bg-[#fafafa] dark:text-[#09090b] dark:hover:bg-[#e4e4e7]"
              @click="emit('primary-cta')"
            >
              <span>
                {{
                  isAuthenticated
                    ? t('portal.nav.enterConsole')
                    : t('portal.nav.loginOrRegister')
                }}
              </span>
              <span aria-hidden="true">&rarr;</span>
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import { useThemeMode, type ThemeMode } from '@/composables/useThemeMode'

export interface PortalNavItem {
  key: 'home' | 'console' | 'pricing' | 'quickstart' | 'docs' | 'status'
  label: string
  active: boolean
}

defineProps<{
  open: boolean
  siteName: string
  brandLogoSrc: string
  isAuthenticated: boolean
  navItems: PortalNavItem[]
}>()

const emit = defineEmits<{
  close: []
  navigate: [key: PortalNavItem['key']]
  'primary-cta': []
}>()

const { t } = useI18n()
const { themeMode, setThemeMode } = useThemeMode()

const themeModes = computed<Array<{ value: ThemeMode; label: string }>>(() => [
  { value: 'light', label: t('portal.nav.themeLight') },
  { value: 'dark', label: t('portal.nav.themeDark') },
  { value: 'system', label: t('portal.nav.themeSystem') },
])
</script>

<style scoped>
.vsve-drawer-enter-active,
.vsve-drawer-leave-active {
  transition: opacity 0.18s ease;
}
.vsve-drawer-enter-active .vsve-drawer-panel,
.vsve-drawer-leave-active .vsve-drawer-panel {
  transition: transform 0.2s ease;
}
.vsve-drawer-enter-from,
.vsve-drawer-leave-to {
  opacity: 0;
}
.vsve-drawer-enter-from .vsve-drawer-panel,
.vsve-drawer-leave-to .vsve-drawer-panel {
  transform: translateX(100%);
}
</style>
