<template>
  <span class="group/copy inline-flex max-w-full items-center gap-1 align-middle">
    <span
      :class="[truncate ? 'truncate' : 'break-all', textClass]"
      :title="tooltip || text || ''"
    >
      {{ text }}
    </span>
    <button
      v-if="text"
      type="button"
      class="inline-flex h-4 w-4 shrink-0 items-center justify-center rounded text-gray-400 opacity-60 transition-opacity hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-700 focus:opacity-100 sm:opacity-0 sm:group-hover/copy:opacity-100 dark:text-dark-400 dark:hover:text-gray-200"
      :aria-label="copied ? copiedLabel : copyLabel"
      :title="copied ? copiedLabel : copyLabel"
      data-testid="copyable-text-btn"
      @click.stop="handleCopy"
    >
      <Icon :name="copied ? 'check' : 'copy'" size="xs" :class="copied ? 'text-emerald-600 dark:text-emerald-400' : ''" />
    </button>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useClipboard } from '@/composables/useClipboard'
import Icon from '@/components/icons/Icon.vue'

const props = withDefaults(
  defineProps<{
    text?: string | null
    tooltip?: string
    truncate?: boolean
    textClass?: string
  }>(),
  {
    text: '',
    tooltip: '',
    truncate: false,
    textClass: ''
  }
)

const { t } = useI18n()
const { copied, copyToClipboard } = useClipboard()

const copyLabel = computed(() => t('common.copy'))
const copiedLabel = computed(() => t('common.copied'))

function handleCopy() {
  if (!props.text) return
  void copyToClipboard(props.text)
}
</script>
