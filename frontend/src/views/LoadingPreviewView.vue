<template>
  <div
    class="relative flex min-h-screen w-full flex-col items-center justify-center overflow-hidden bg-transparent px-4"
    role="status"
    aria-live="polite"
  >
    <!-- Full-viewport transparent frosted glass surface -->
    <div
      class="pointer-events-none fixed inset-0 z-0 bg-white/55 backdrop-blur-2xl dark:bg-[#09090b]/55"
      aria-hidden="true"
    />

    <div class="relative z-10 flex w-full max-w-lg flex-col items-center text-center">
      <div class="h-64 w-full max-w-[440px] sm:h-72">
        <VsveMetaBalls
          :ball-count="13"
          :animation-size="28"
          :speed="0.34"
          :clump-factor="1.05"
          :cursor-ball-size="2.4"
          :enable-mouse-interaction="true"
          :global-pointer="true"
        />
      </div>

      <p class="mt-3 text-base font-medium tracking-tight text-gray-950 dark:text-white">
        {{ t('errors.loadingTitle') }}
      </p>
      <p class="mt-1.5 text-xs text-gray-600 transition-opacity duration-300 dark:text-dark-300">
        {{ showSlowHint ? t('errors.loadingSlowHint') : t('errors.loadingSubtitle') }}
      </p>

      <div class="mt-8 flex items-center gap-2.5">
        <router-link
          to="/"
          class="inline-flex h-9 items-center justify-center gap-1.5 rounded-full border border-black/10 bg-white/65 px-4 text-xs font-medium text-gray-900 backdrop-blur-xl transition-all hover:bg-white/85 dark:border-white/15 dark:bg-white/10 dark:text-white dark:hover:bg-white/18"
        >
          <Icon name="home" size="xs" />
          {{ t('errors.backHome') }}
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import VsveMetaBalls from '@/components/common/VsveMetaBalls.vue'
import Icon from '@/components/icons/Icon.vue'

const { t } = useI18n()
const showSlowHint = ref(false)
let timer: ReturnType<typeof setTimeout> | null = null

onMounted(() => {
  timer = setTimeout(() => {
    showSlowHint.value = true
  }, 3200)
})

onBeforeUnmount(() => {
  if (timer) clearTimeout(timer)
})
</script>
