<template>
  <div class="overflow-hidden rounded-xl bg-[var(--vsve-kumo-hairline)] ring-1 ring-[var(--vsve-kumo-hairline)]">
    <div class="grid grid-cols-1 gap-px sm:grid-cols-2 lg:grid-cols-4">
      <!-- Today Revenue -->
      <div class="bg-[var(--vsve-kumo-base)] px-5 py-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ t('payment.admin.todayRevenue') }}
        </p>
        <p
          v-for="[currency, amount] in sortedAmounts(stats.today_amount)"
          :key="currency"
          class="vsve-mono-num mt-1.5 font-mono text-2xl font-semibold tracking-tight text-gray-950 dark:text-white"
        >
          {{ formatMoney(currency, amount) }}
        </p>
        <p class="vsve-mono-num mt-1 text-[11px] text-gray-500 dark:text-dark-400">
          {{ stats.today_count }} {{ t('payment.admin.orders') }}
        </p>
      </div>

      <!-- Total Revenue -->
      <div class="bg-[var(--vsve-kumo-base)] px-5 py-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ t('payment.admin.totalRevenue') }}
        </p>
        <p
          v-for="[currency, amount] in sortedAmounts(stats.total_amount)"
          :key="currency"
          class="vsve-mono-num mt-1.5 font-mono text-2xl font-semibold tracking-tight text-gray-950 dark:text-white"
        >
          {{ formatMoney(currency, amount) }}
        </p>
        <p class="vsve-mono-num mt-1 text-[11px] text-gray-500 dark:text-dark-400">
          {{ stats.total_count }} {{ t('payment.admin.orders') }}
        </p>
      </div>

      <!-- Today Orders -->
      <div class="bg-[var(--vsve-kumo-base)] px-5 py-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ t('payment.admin.todayOrders') }}
        </p>
        <p class="vsve-mono-num mt-1.5 font-mono text-2xl font-semibold tracking-tight text-gray-950 dark:text-white">
          {{ stats.today_count }}
        </p>
        <p class="mt-1 text-[11px] text-gray-400 dark:text-dark-500">
          {{ t('payment.admin.orders') }}
        </p>
      </div>

      <!-- Average Amount -->
      <div class="bg-[var(--vsve-kumo-base)] px-5 py-4">
        <p class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ t('payment.admin.avgAmount') }}
        </p>
        <p
          v-for="[currency, amount] in sortedAmounts(stats.avg_amount)"
          :key="currency"
          class="vsve-mono-num mt-1.5 font-mono text-2xl font-semibold tracking-tight text-gray-950 dark:text-white"
        >
          {{ formatMoney(currency, amount) }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { CurrencyAmounts, DashboardStats } from '@/types/payment'

const { t } = useI18n()

defineProps<{
  stats: DashboardStats
}>()

function sortedAmounts(amounts: CurrencyAmounts): [string, number][] {
  return Object.entries(amounts).sort(([left], [right]) => left.localeCompare(right))
}

function formatMoney(currency: string, amount: number): string {
  return new Intl.NumberFormat(undefined, { style: 'currency', currency }).format(amount)
}
</script>
