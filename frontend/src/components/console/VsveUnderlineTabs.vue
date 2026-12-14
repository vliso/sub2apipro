<template>
  <div
    ref="containerRef"
    class="relative flex items-center gap-5 overflow-x-auto border-b border-[var(--vsve-kumo-hairline)] scrollbar-hide"
    role="tablist"
  >
    <button
      v-for="(tab, idx) in tabs"
      :key="String(tab.value)"
      :ref="(el) => setBtnRef(el, idx)"
      type="button"
      role="tab"
      :aria-selected="modelValue === tab.value"
      class="relative inline-flex shrink-0 items-center gap-2 pb-2.5 pt-1 text-sm font-medium transition-colors duration-150"
      :class="
        modelValue === tab.value
          ? 'text-gray-950 dark:text-white'
          : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-gray-200'
      "
      @click="emit('update:modelValue', tab.value)"
    >
      <span>{{ tab.label }}</span>
      <span
        v-if="tab.count !== undefined"
        class="inline-flex min-w-[20px] items-center justify-center rounded-full px-1.5 py-0.5 font-mono text-[11px] leading-none transition-colors duration-200"
        :class="
          modelValue === tab.value
            ? 'bg-gray-900 text-white dark:bg-white dark:text-gray-950'
            : 'bg-[var(--vsve-kumo-recessed)] text-gray-600 dark:text-dark-300'
        "
      >
        {{ tab.count }}
      </span>
      <!-- Fallback static underline when layout measurements are unavailable (e.g., SSR/JSDOM) -->
      <span
        v-if="!indicatorReady && modelValue === tab.value"
        class="absolute inset-x-0 bottom-0 h-0.5 rounded-full bg-gray-950 dark:bg-white"
      />
    </button>

    <!-- Apple-style magnetic sliding underline bar -->
    <span
      v-if="indicatorReady"
      aria-hidden="true"
      class="pointer-events-none absolute bottom-0 left-0 h-0.5 rounded-full bg-gray-950 dark:bg-white"
      :style="indicatorStyle"
    />
  </div>
</template>

<script setup lang="ts" generic="T extends string">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type ComponentPublicInstance } from 'vue'

export interface UnderlineTabItem<V = string> {
  value: V
  label: string
  count?: number
}

const props = defineProps<{
  modelValue: T
  tabs: UnderlineTabItem<T>[]
}>()

const emit = defineEmits<{
  'update:modelValue': [value: T]
}>()

const containerRef = ref<HTMLElement | null>(null)
const btnRefs = ref<(HTMLElement | null)[]>([])
const barLeft = ref(0)
const barWidth = ref(0)
const indicatorReady = ref(false)
const hasAnimated = ref(false)
let resizeObserver: ResizeObserver | null = null

function setBtnRef(el: Element | ComponentPublicInstance | null, idx: number) {
  btnRefs.value[idx] = el instanceof HTMLElement ? el : null
}

function measure() {
  const activeIdx = props.tabs.findIndex((t) => t.value === props.modelValue)
  const btn = activeIdx >= 0 ? btnRefs.value[activeIdx] : null
  if (!btn || btn.offsetWidth <= 0) {
    indicatorReady.value = false
    return
  }
  barLeft.value = btn.offsetLeft
  barWidth.value = btn.offsetWidth
  if (!indicatorReady.value) {
    indicatorReady.value = true
    requestAnimationFrame(() => {
      hasAnimated.value = true
    })
  }
}

const indicatorStyle = computed(() => ({
  width: `${barWidth.value}px`,
  transform: `translate3d(${barLeft.value}px, 0, 0)`,
  transition: hasAnimated.value
    ? 'transform 280ms var(--vsve-ease-apple-spring), width 220ms var(--vsve-ease-spring)'
    : 'none',
}))

watch(
  () => [props.modelValue, props.tabs.map((t) => `${t.value}:${t.count ?? ''}`).join('|')],
  async () => {
    await nextTick()
    measure()
  },
  { flush: 'post' }
)

onMounted(async () => {
  await nextTick()
  measure()
  if (typeof ResizeObserver !== 'undefined' && containerRef.value) {
    resizeObserver = new ResizeObserver(() => measure())
    resizeObserver.observe(containerRef.value)
  }
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
})
</script>
