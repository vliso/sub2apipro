<template>
  <div class="bg-[var(--vsve-kumo-elevated)]/80">
    <div v-if="loading" class="flex items-center justify-center py-3">
      <LoadingSpinner />
    </div>
    <div v-else-if="items.length === 0" class="py-2.5 text-center text-xs text-gray-400 dark:text-dark-500">
      {{ t('admin.dashboard.noDataAvailable') }}
    </div>
    <table v-else class="w-full text-xs">
      <tbody>
        <tr
          v-for="user in items"
          :key="user.user_id"
          class="border-t border-[var(--vsve-kumo-hairline)]/70"
        >
          <td class="max-w-[160px] truncate py-1.5 pl-6 pr-2 text-gray-600 dark:text-gray-300" :title="user.email">
            {{ user.email || `User #${user.user_id}` }}
          </td>
          <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-gray-500 dark:text-dark-400">
            {{ user.requests.toLocaleString() }}
          </td>
          <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-gray-500 dark:text-dark-400">
            {{ formatTokens(user.total_tokens) }}
          </td>
          <td class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-emerald-600 dark:text-emerald-400">
            {{ formatSiteCost(user.actual_cost, 4) }}
          </td>
          <td v-if="showAccountCost" class="vsve-mono-num whitespace-nowrap px-2 py-1.5 text-right text-amber-600 dark:text-amber-400">
            {{ formatSiteCost(user.account_cost, 4) }}
          </td>
          <td class="vsve-mono-num whitespace-nowrap px-2.5 py-1.5 text-right text-gray-400 dark:text-dark-500">
            {{ formatSiteCost(user.cost, 4) }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { formatSiteCost } from '@/composables/useSiteCurrency'
import type { UserBreakdownItem } from '@/types'

const { t } = useI18n()

const props = withDefaults(defineProps<{
  items: UserBreakdownItem[]
  loading?: boolean
  showAccountCost?: boolean
}>(), {
  loading: false,
  showAccountCost: true,
})

const showAccountCost = computed(() => props.showAccountCost)

const formatTokens = (value: number): string => {
  if (value >= 1_000_000_000) return `${(value / 1_000_000_000).toFixed(2)}B`
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(2)}M`
  if (value >= 1_000) return `${(value / 1_000).toFixed(2)}K`
  return value.toLocaleString()
}
</script>
