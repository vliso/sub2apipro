<template>
  <!-- 桌面与表格共用外框，窄屏切为卡片后单独保留边线。 -->
  <div class="account-bulk-actions mb-2 flex flex-wrap items-center justify-between gap-x-3 gap-y-1.5 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3 py-1.5 md:mb-0 md:rounded-none md:border-x-0 md:border-t-0">
    <div class="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 text-sm font-medium text-gray-900 dark:text-gray-100">
      <span v-if="allResultsSelected">
        {{ t('admin.accounts.bulkActions.selectedAll', { count: selectedIds.length }) }}
      </span>
      <span v-else-if="selectedIds.length > 0">
        {{ t('admin.accounts.bulkActions.selected', { count: selectedIds.length }) }}
      </span>
      <span v-else>
        {{ t('admin.accounts.bulkEdit.title') }}
      </span>
      <button v-if="selectedIds.length > 0" class="selection-action" @click="$emit('select-page')">
        {{ t('admin.accounts.bulkActions.selectCurrentPage') }}
      </button>
      <button
        v-if="!allResultsSelected && totalResults > selectedIds.length"
        class="selection-action"
        :disabled="selectingAll"
        @click="$emit('select-all-results')"
      >
        {{
          selectingAll
            ? t('admin.accounts.bulkActions.selectingAll')
            : t('admin.accounts.bulkActions.selectAllResults', { count: totalResults })
        }}
      </button>
      <button v-if="selectedIds.length > 0" class="selection-action" @click="$emit('clear')">
        {{ t('admin.accounts.bulkActions.clear') }}
      </button>
    </div>
    <div class="flex min-w-0 flex-wrap items-center gap-1.5 md:ml-auto">
      <template v-if="selectedIds.length > 0">
        <button @click="$emit('delete')" class="btn btn-danger btn-sm">{{ t('admin.accounts.bulkActions.delete') }}</button>
        <button @click="$emit('reset-status')" class="btn btn-secondary btn-sm">{{ t('admin.accounts.bulkActions.resetStatus') }}</button>
        <button @click="$emit('refresh-token')" class="btn btn-secondary btn-sm">{{ t('admin.accounts.bulkActions.refreshToken') }}</button>
        <button @click="$emit('probe-upstream-billing')" class="btn btn-secondary btn-sm">{{ t('admin.accounts.bulkActions.probeUpstreamBilling') }}</button>
        <button @click="$emit('toggle-schedulable', true)" class="btn btn-success btn-sm">{{ t('admin.accounts.bulkActions.enableScheduling') }}</button>
        <button @click="$emit('toggle-schedulable', false)" class="btn btn-warning btn-sm">{{ t('admin.accounts.bulkActions.disableScheduling') }}</button>
        <button @click="$emit('edit-selected')" class="btn btn-primary btn-sm">{{ t('admin.accounts.bulkActions.edit') }}</button>
      </template>
      <button @click="$emit('edit-filtered')" class="btn btn-primary btn-sm">
        {{ t('admin.accounts.bulkEdit.submit') }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

defineProps<{
  selectedIds: number[]
  totalResults: number
  selectingAll: boolean
  allResultsSelected: boolean
}>()

defineEmits([
  'delete',
  'edit-selected',
  'edit-filtered',
  'clear',
  'select-page',
  'select-all-results',
  'toggle-schedulable',
  'reset-status',
  'refresh-token',
  'probe-upstream-billing'
])

const { t } = useI18n()
</script>

<style scoped>
.selection-action {
  @apply text-xs text-primary-700 hover:text-primary-800 hover:underline disabled:cursor-not-allowed disabled:opacity-60 dark:text-primary-300 dark:hover:text-primary-200;
}

@media (pointer: coarse) {
  .account-bulk-actions button {
    @apply min-h-11 min-w-11;
  }
}
</style>
