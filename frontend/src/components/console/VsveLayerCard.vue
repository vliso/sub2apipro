<template>
  <section
    :id="id"
    class="scroll-mt-24 overflow-hidden rounded-xl border transition-colors"
    :class="
      danger
        ? 'border-red-200/80 bg-red-50/30 dark:border-red-900/50 dark:bg-red-950/15'
        : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)]'
    "
  >
    <!-- Single-Layer Clean Header -->
    <div
      v-if="title || $slots.header || $slots['header-extra']"
      class="flex flex-wrap items-center justify-between gap-3 border-b px-4 py-3.5 sm:px-5"
      :class="
        danger
          ? 'border-red-200/70 bg-red-50/40 dark:border-red-900/40 dark:bg-red-950/25'
          : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/45'
      "
    >
      <slot name="header">
        <div class="flex min-w-0 items-center gap-3">
          <div
            v-if="$slots.icon"
            class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-700 dark:text-gray-200"
          >
            <slot name="icon" />
          </div>
          <div class="min-w-0">
            <h2
              class="text-sm font-semibold tracking-tight"
              :class="danger ? 'text-red-700 dark:text-red-400' : 'text-gray-900 dark:text-white'"
            >
              {{ title }}
            </h2>
            <p
              v-if="description"
              class="mt-0.5 text-xs text-gray-500 dark:text-dark-400"
            >
              {{ description }}
            </p>
          </div>
        </div>
      </slot>
      <div v-if="$slots['header-extra']" class="flex shrink-0 items-center gap-2">
        <slot name="header-extra" />
      </div>
    </div>

    <!-- Content Body (no nested second border) -->
    <div :class="bodyClass">
      <slot />
    </div>

    <!-- Optional Footer Bar -->
    <div
      v-if="$slots.footer"
      class="flex flex-wrap items-center justify-between gap-3 border-t border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/45 px-5 py-3"
    >
      <slot name="footer" />
    </div>
  </section>
</template>

<script setup lang="ts">
withDefaults(
  defineProps<{
    id?: string
    title?: string
    description?: string
    danger?: boolean
    bodyClass?: string
  }>(),
  {
    danger: false,
    bodyClass: '',
  }
)
</script>
