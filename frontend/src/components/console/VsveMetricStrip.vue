<template>
  <div
    class="grid gap-px overflow-hidden rounded-xl bg-[var(--vsve-kumo-hairline)] ring-1 ring-[var(--vsve-kumo-hairline)]"
    :class="gridClass"
  >
    <div
      v-for="(item, idx) in items"
      :key="item.key || idx"
      class="flex flex-col justify-between bg-[var(--vsve-kumo-base)] px-5 py-4 transition-colors hover:bg-[var(--vsve-kumo-elevated)]/50"
    >
      <div class="flex items-center justify-between gap-2">
        <span class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ item.label }}
        </span>
        <span
          v-if="item.badge"
          class="inline-flex items-center rounded-md bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.5 font-mono text-[11px] font-medium text-gray-600 dark:text-dark-300"
        >
          {{ item.badge }}
        </span>
      </div>
      <div
        class="vsve-mono-num mt-2 font-mono text-2xl font-semibold tracking-tight"
        :class="valueToneClass(item.tone)"
      >
        {{ item.value }}
      </div>
      <div
        v-if="item.subtext"
        class="mt-1.5 flex items-center gap-1.5 text-xs text-gray-500 dark:text-dark-400"
      >
        <span
          v-if="item.dot"
          class="inline-block h-1.5 w-1.5 shrink-0 rounded-full"
          :class="dotClass(item.dot)"
        />
        <span class="truncate">{{ item.subtext }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

export interface VsveMetricItem {
  key?: string
  label: string
  value: string | number
  subtext?: string
  badge?: string
  tone?: 'default' | 'success' | 'warning' | 'danger'
  dot?: 'success' | 'warning' | 'danger' | 'neutral'
}

const props = withDefaults(
  defineProps<{
    items: VsveMetricItem[]
    cols?: 2 | 3 | 4
  }>(),
  {
    cols: 4,
  }
)

const gridClass = computed(() => {
  if (props.cols === 2) return 'grid-cols-1 sm:grid-cols-2'
  if (props.cols === 3) return 'grid-cols-1 sm:grid-cols-3'
  return 'grid-cols-2 xl:grid-cols-4'
})

function valueToneClass(tone?: VsveMetricItem['tone']): string {
  switch (tone) {
    case 'success':
      return 'text-emerald-600 dark:text-emerald-400'
    case 'warning':
      return 'text-amber-600 dark:text-amber-400'
    case 'danger':
      return 'text-red-600 dark:text-red-400'
    default:
      return 'text-gray-950 dark:text-white'
  }
}

function dotClass(dot?: VsveMetricItem['dot']): string {
  switch (dot) {
    case 'success':
      return 'bg-emerald-500'
    case 'warning':
      return 'bg-amber-500'
    case 'danger':
      return 'bg-red-500'
    default:
      return 'bg-gray-400 dark:bg-dark-500'
  }
}
</script>
