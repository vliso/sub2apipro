<template>
  <div
    ref="containerRef"
    class="relative inline-flex items-center rounded-lg bg-[var(--vsve-kumo-recessed)] p-0.5 ring-1 ring-[var(--vsve-kumo-hairline)]"
    role="tablist"
  >
    <!-- Apple-style fluid sliding pill indicator -->
    <span
      v-if="indicatorReady"
      aria-hidden="true"
      class="vsve-seg-thumb pointer-events-none absolute inset-y-0.5 left-0 z-0 rounded-md bg-[var(--vsve-kumo-base)] shadow-xs ring-1 ring-black/[0.06] dark:ring-white/[0.08]"
      :style="indicatorStyle"
    />

    <button
      v-for="(opt, idx) in options"
      :key="String(opt.value)"
      :ref="(el) => setBtnRef(el, idx)"
      type="button"
      role="tab"
      :aria-selected="modelValue === opt.value"
      class="relative z-10 inline-flex items-center justify-center gap-1.5 rounded-md font-medium transition-colors duration-150"
      :class="[
        size === 'sm' ? 'px-2.5 py-1 text-xs' : 'px-3 py-1.5 text-xs',
        modelValue === opt.value
          ? indicatorReady
            ? 'text-gray-950 dark:text-white'
            : 'bg-[var(--vsve-kumo-base)] text-gray-950 shadow-xs ring-1 ring-black/[0.06] dark:text-white dark:ring-white/[0.08]'
          : 'text-gray-500 hover:text-gray-900 dark:text-dark-400 dark:hover:text-white',
      ]"
      @click="emit('update:modelValue', opt.value)"
    >
      <span>{{ opt.label }}</span>
      <span
        v-if="opt.count !== undefined"
        class="font-mono text-[10px] opacity-75"
      >
        {{ opt.count }}
      </span>
    </button>
  </div>
</template>

<script setup lang="ts" generic="T extends string | number">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch, type ComponentPublicInstance } from 'vue'

export interface SegmentedTabOption<V = string> {
  value: V
  label: string
  count?: number
}

const props = withDefaults(
  defineProps<{
    modelValue: T
    options: SegmentedTabOption<T>[]
    size?: 'sm' | 'md'
  }>(),
  {
    size: 'md',
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: T]
}>()

const containerRef = ref<HTMLElement | null>(null)
const btnRefs = ref<(HTMLElement | null)[]>([])
const thumbLeft = ref(0)
const thumbWidth = ref(0)
const indicatorReady = ref(false)
const hasAnimated = ref(false)
let resizeObserver: ResizeObserver | null = null

function setBtnRef(el: Element | ComponentPublicInstance | null, idx: number) {
  btnRefs.value[idx] = el instanceof HTMLElement ? el : null
}

function measure() {
  const activeIdx = props.options.findIndex((opt) => opt.value === props.modelValue)
  const btn = activeIdx >= 0 ? btnRefs.value[activeIdx] : null
  if (!btn || btn.offsetWidth <= 0) {
    indicatorReady.value = false
    return
  }
  thumbLeft.value = btn.offsetLeft
  thumbWidth.value = btn.offsetWidth
  if (!indicatorReady.value) {
    indicatorReady.value = true
    requestAnimationFrame(() => {
      hasAnimated.value = true
    })
  }
}

const indicatorStyle = computed(() => ({
  width: `${thumbWidth.value}px`,
  transform: `translate3d(${thumbLeft.value}px, 0, 0)`,
  transition: hasAnimated.value
    ? 'transform 280ms var(--vsve-ease-apple-spring), width 220ms var(--vsve-ease-spring)'
    : 'none',
}))

watch(
  () => [props.modelValue, props.options.length, props.size],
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
