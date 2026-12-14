<template>
  <component
    :is="to ? 'router-link' : 'div'"
    :to="to || undefined"
    class="group inline-flex shrink-0 items-center focus:outline-none"
    :class="gapClass"
  >
    <span
      class="flex shrink-0 items-center justify-center overflow-hidden ring-1 ring-black/10 transition-transform duration-150 dark:ring-white/15"
      :class="[iconSizeClass, radiusClass, to ? 'group-hover:scale-[1.03]' : '']"
    >
      <img :src="resolvedLogoSrc" :alt="resolvedSiteName" class="h-full w-full object-contain" />
    </span>
    <span
      v-if="showName"
      class="font-semibold tracking-tight text-gray-950 dark:text-white"
      :class="textSizeClass"
    >
      {{ resolvedSiteName }}
    </span>
    <span
      v-if="badge"
      class="rounded bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.5 font-mono text-[10px] font-semibold uppercase tracking-wider text-gray-600 ring-1 ring-[var(--vsve-kumo-hairline)] dark:text-dark-300"
    >
      {{ badge }}
    </span>
  </component>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { getActivePinia } from 'pinia'
import { useAppStore } from '@/stores'
import { useThemeMode } from '@/composables/useThemeMode'
import { sanitizeUrl } from '@/utils/url'

const props = withDefaults(
  defineProps<{
    size?: 'sm' | 'md' | 'lg' | 'xl'
    showName?: boolean
    to?: string
    badge?: string
  }>(),
  {
    size: 'md',
    showName: true,
    to: '',
    badge: ''
  }
)

const appStore = getActivePinia() ? useAppStore() : null
const { isDark, resolveBrandLogo } = useThemeMode()

const resolvedSiteName = computed(() => appStore?.siteName || 'VSVE')

const resolvedLogoSrc = computed(() => {
  // Explicitly read isDark.value so Vue tracks theme switches reactively
  void isDark.value
  const s = appStore?.cachedPublicSettings
  const light = sanitizeUrl(appStore?.siteLogoLight || s?.site_logo_light || '', {
    allowRelative: true,
    allowDataUrl: true
  })
  const dark = sanitizeUrl(appStore?.siteLogoDark || s?.site_logo_dark || '', {
    allowRelative: true,
    allowDataUrl: true
  })
  const legacy = sanitizeUrl(appStore?.siteLogo || s?.site_logo || '', {
    allowRelative: true,
    allowDataUrl: true
  })
  return resolveBrandLogo(light, dark, legacy)
})

const iconSizeClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'h-6 w-6'
    case 'lg':
      return 'h-10 w-10'
    case 'xl':
      return 'h-12 w-12'
    default:
      return 'h-8 w-8'
  }
})

const radiusClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'rounded-md'
    case 'xl':
      return 'rounded-xl'
    default:
      return 'rounded-lg'
  }
})

const gapClass = computed(() => (props.size === 'sm' ? 'gap-2' : 'gap-2.5'))

const textSizeClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'text-sm'
    case 'lg':
      return 'text-lg'
    case 'xl':
      return 'text-xl'
    default:
      return 'text-[15px]'
  }
})
</script>
