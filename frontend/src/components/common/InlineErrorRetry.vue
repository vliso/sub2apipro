<template>
  <div
    role="alert"
    class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-red-200/80 bg-red-50/50 px-4 py-3 text-xs text-red-700 dark:border-red-900/50 dark:bg-red-950/20 dark:text-red-300"
  >
    <div class="flex min-w-0 items-center gap-2">
      <Icon name="exclamationTriangle" size="sm" class="shrink-0 text-red-500 dark:text-red-400" />
      <span class="break-words">{{ message }}</span>
    </div>
    <button
      v-if="showRetry"
      type="button"
      class="btn btn-secondary btn-xs shrink-0"
      :disabled="retrying"
      data-testid="inline-error-retry-btn"
      @click="emit('retry')"
    >
      <Icon v-if="retrying" name="refresh" size="xs" class="animate-spin" />
      <span>{{ retryLabel || t('common.refresh') }}</span>
    </button>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

withDefaults(
  defineProps<{
    message: string
    retryLabel?: string
    showRetry?: boolean
    retrying?: boolean
  }>(),
  {
    retryLabel: '',
    showRetry: true,
    retrying: false
  }
)

const emit = defineEmits<{
  (e: 'retry'): void
}>()

const { t } = useI18n()
</script>
