<template>
  <div class="flex flex-col gap-2 sm:flex-row sm:items-end sm:justify-between">
    <div class="min-w-0">
      <div class="flex flex-wrap items-center gap-2">
        <h1 class="text-[17px] font-semibold tracking-tight text-gray-950 dark:text-white sm:text-[18px] sm:leading-snug">
          {{ title }}
        </h1>
        <span
          v-if="badge"
          class="inline-flex items-center rounded-md bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.5 font-mono text-[11px] font-medium text-gray-600 ring-1 ring-[var(--vsve-kumo-hairline)] dark:text-dark-300"
        >
          {{ badge }}
        </span>
      </div>
      <p v-if="subtitle" class="mt-0.5 text-xs text-gray-500 dark:text-dark-400 sm:text-[13px]">
        {{ subtitle }}
      </p>
    </div>
    <div v-if="$slots.actions" class="flex flex-wrap items-center gap-2">
      <slot name="actions" />
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  title: string
  subtitle?: string
  badge?: string
}>()
</script>
