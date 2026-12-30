<template>
  <Teleport to="body">
    <Transition name="vsve-loader-fade">
      <div
        v-if="visible"
        class="fixed inset-0 z-[110] flex flex-col items-center justify-center bg-white/55 px-4 backdrop-blur-2xl dark:bg-[#09090b]/55"
        role="status"
        aria-live="polite"
      >
        <div class="flex flex-col items-center text-center">
          <div class="h-60 w-80 sm:h-64 sm:w-[400px]">
            <VsveMetaBalls
              :ball-count="12"
              :animation-size="28"
              :speed="0.34"
              :clump-factor="1.05"
              :cursor-ball-size="2.2"
            />
          </div>
          <p class="mt-2 text-sm font-medium tracking-tight text-gray-900 dark:text-white">
            {{ t('errors.loadingTitle') }}
          </p>
          <p
            class="mt-1 text-xs text-gray-500 transition-opacity duration-300 dark:text-dark-400"
            :class="showSlowHint ? 'opacity-100' : 'opacity-70'"
          >
            {{ showSlowHint ? t('errors.loadingSlowHint') : t('errors.loadingSubtitle') }}
          </p>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import VsveMetaBalls from './VsveMetaBalls.vue'

const { t } = useI18n()
const router = useRouter()

const visible = ref(false)
const showSlowHint = ref(false)
let showTimer: ReturnType<typeof setTimeout> | null = null
let slowHintTimer: ReturnType<typeof setTimeout> | null = null
let unsubBefore: (() => void) | null = null
let unsubAfter: (() => void) | null = null
let unsubError: (() => void) | null = null

function clearTimers(): void {
  if (showTimer) {
    clearTimeout(showTimer)
    showTimer = null
  }
  if (slowHintTimer) {
    clearTimeout(slowHintTimer)
    slowHintTimer = null
  }
}

function startPending(): void {
  clearTimers()
  showSlowHint.value = false
  // Only reveal overlay if route chunk / guard exceeds 260ms (zero flash on fast connections)
  showTimer = setTimeout(() => {
    visible.value = true
    slowHintTimer = setTimeout(() => {
      showSlowHint.value = true
    }, 3200)
  }, 260)
}

function endPending(): void {
  clearTimers()
  visible.value = false
  showSlowHint.value = false
}

onMounted(() => {
  unsubBefore = router.beforeEach((to, from) => {
    if (to.name === 'Home') {
      endPending()
    } else if (to.path !== from.path) {
      startPending()
    }
  })
  unsubAfter = router.afterEach(() => {
    endPending()
  })
  unsubError = router.onError(() => {
    endPending()
  })
})

onBeforeUnmount(() => {
  clearTimers()
  unsubBefore?.()
  unsubAfter?.()
  unsubError?.()
})
</script>

<style scoped>
.vsve-loader-fade-enter-active {
  transition: opacity 220ms var(--vsve-ease-apple-glass);
}
.vsve-loader-fade-leave-active {
  transition: opacity 180ms ease-out;
}
.vsve-loader-fade-enter-from,
.vsve-loader-fade-leave-to {
  opacity: 0;
}
</style>
