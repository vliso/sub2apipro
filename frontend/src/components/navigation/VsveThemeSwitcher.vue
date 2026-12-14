<template>
  <div ref="rootRef" class="relative">
    <button
      type="button"
      :title="`${t('portal.nav.themeLabel')}: ${currentLabel}`"
      :aria-label="t('portal.nav.themeLabel')"
      :aria-expanded="isOpen"
      aria-haspopup="menu"
      class="vsve-icon-btn inline-flex h-8 w-8 items-center justify-center rounded-lg text-gray-500 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-400 dark:hover:text-white"
      @click.stop="isOpen = !isOpen"
    >
      <!-- Sun (light) -->
      <svg
        v-if="themeMode === 'light'"
        class="h-[18px] w-[18px]"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <circle cx="12" cy="12" r="4" />
        <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
      </svg>

      <!-- Moon (dark) -->
      <svg
        v-else-if="themeMode === 'dark'"
        class="h-[18px] w-[18px]"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z" />
      </svg>

      <!-- Monitor (system auto) -->
      <svg
        v-else
        class="h-[18px] w-[18px]"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="1.75"
        stroke-linecap="round"
        stroke-linejoin="round"
      >
        <rect x="2" y="3" width="20" height="14" rx="2" />
        <line x1="8" y1="21" x2="16" y2="21" />
        <line x1="12" y1="17" x2="12" y2="21" />
      </svg>
    </button>

    <Transition name="vsve-pop">
      <div
        v-if="isOpen"
        role="menu"
        data-testid="theme-switcher-menu"
        class="absolute right-0 z-[80] mt-1.5 w-36 overflow-hidden rounded-xl bg-[var(--vsve-kumo-base)] p-1 shadow-xl ring-1 ring-[var(--vsve-kumo-hairline)]"
        @click.stop
      >
        <button
          v-for="opt in options"
          :key="opt.mode"
          type="button"
          class="flex w-full items-center gap-2 rounded-lg px-2.5 py-1.5 text-xs font-medium transition-colors"
          :class="
            themeMode === opt.mode
              ? 'bg-gray-100 text-gray-900 dark:bg-dark-800 dark:text-white'
              : 'text-gray-600 hover:bg-gray-50 hover:text-gray-900 dark:text-dark-300 dark:hover:bg-dark-800/60 dark:hover:text-white'
          "
          @click="selectMode(opt.mode)"
        >
          <svg
            v-if="opt.mode === 'light'"
            class="h-3.5 w-3.5 shrink-0"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.75"
          >
            <circle cx="12" cy="12" r="4" />
            <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
          </svg>
          <svg
            v-else-if="opt.mode === 'dark'"
            class="h-3.5 w-3.5 shrink-0"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.75"
          >
            <path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z" />
          </svg>
          <svg
            v-else
            class="h-3.5 w-3.5 shrink-0"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.75"
          >
            <rect x="2" y="3" width="20" height="14" rx="2" />
            <line x1="8" y1="21" x2="16" y2="21" />
            <line x1="12" y1="17" x2="12" y2="21" />
          </svg>
          <span>{{ opt.label }}</span>
          <Icon
            v-if="themeMode === opt.mode"
            name="check"
            size="xs"
            class="ml-auto text-gray-900 dark:text-white"
          />
        </button>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import { useThemeMode, type ThemeMode } from '@/composables/useThemeMode'

const { t } = useI18n()
const { themeMode, setThemeMode } = useThemeMode()

const isOpen = ref(false)
const rootRef = ref<HTMLElement | null>(null)

const options = computed<Array<{ mode: ThemeMode; label: string }>>(() => [
  { mode: 'light', label: t('nav.lightMode') },
  { mode: 'dark', label: t('nav.darkMode') },
  { mode: 'system', label: t('nav.systemMode') },
])

const currentLabel = computed(
  () => options.value.find((o) => o.mode === themeMode.value)?.label || t('nav.lightMode')
)

function selectMode(mode: ThemeMode): void {
  setThemeMode(mode)
  isOpen.value = false
}

function handleOutsideClick(event: MouseEvent): void {
  if (rootRef.value && !rootRef.value.contains(event.target as Node)) {
    isOpen.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleOutsideClick)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleOutsideClick)
})
</script>

<style scoped>
.vsve-pop-enter-active,
.vsve-pop-leave-active {
  transition: all 0.14s ease;
}
.vsve-pop-enter-from,
.vsve-pop-leave-to {
  opacity: 0;
  transform: translateY(-4px) scale(0.97);
}
</style>
