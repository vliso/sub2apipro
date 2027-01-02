<template>
  <div class="account-table-actions flex min-w-0 max-w-full flex-wrap items-center gap-2 2xl:flex-nowrap 2xl:gap-3">
    <slot name="before"></slot>
    <button
      type="button"
      class="btn btn-secondary px-2.5"
      :aria-label="t('common.refresh')"
      :title="t('common.refresh')"
      :disabled="loading"
      @click="$emit('refresh')"
    >
      <Icon name="refresh" size="md" :class="[loading ? 'animate-spin' : '']" />
    </button>
    <slot name="after"></slot>
    <slot name="beforeCreate"></slot>
    <button type="button" @click="$emit('create')" class="btn btn-primary">{{ t('admin.accounts.createAccount') }}</button>
    <slot name="afterCreate"></slot>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'

defineProps<{ loading: boolean }>()
defineEmits<{ refresh: []; create: [] }>()

const { t } = useI18n()
</script>

<style scoped>
/* 包括插槽内的自动刷新和更多操作，触屏下保留完整点击范围。 */
@media (pointer: coarse) {
  .account-table-actions :deep(.btn) {
    @apply min-h-11 min-w-11;
  }
}
</style>
