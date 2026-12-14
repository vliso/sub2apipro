<template>
  <div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
    <div class="min-w-0">
      <div class="flex flex-wrap items-center gap-2.5">
        <h1 class="text-2xl font-semibold tracking-tight text-gray-950 dark:text-white sm:text-[28px] sm:leading-tight">
          {{ title }}
        </h1>
        <span
          v-if="badge"
          class="inline-flex items-center rounded-md bg-[var(--vsve-kumo-recessed)] px-2 py-0.5 font-mono text-xs font-medium text-gray-600 ring-1 ring-[var(--vsve-kumo-hairline)] dark:text-dark-300"
        >
          {{ badge }}
        </span>
      </div>
      <p v-if="subtitle" class="mt-1 text-sm text-gray-500 dark:text-dark-400">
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
