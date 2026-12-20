<template>
  <div
    class="overflow-hidden rounded-xl border border-gray-200 bg-white dark:border-dark-800 dark:bg-dark-900"
  >
    <div class="overflow-x-auto">
      <table class="min-w-full divide-y divide-gray-200 text-left text-xs dark:divide-dark-800">
        <thead class="bg-gray-50/90 text-[11px] font-semibold uppercase tracking-wider text-gray-500 dark:bg-dark-950/70 dark:text-dark-400">
          <tr>
            <th class="pl-3.5 pr-2.5 py-2.5">{{ t('portal.pricingPage.table.model') }}</th>
            <th class="px-2.5 py-2.5">{{ t('portal.pricingPage.table.vendor') }}</th>
            <th class="px-2.5 py-2.5">{{ t('portal.pricingPage.table.billing') }}</th>
            <th class="px-2.5 py-2.5 text-right">
              {{ t('portal.pricingPage.colInput') }}
              <span class="font-mono font-normal normal-case opacity-75">({{ unitSuffix }})</span>
            </th>
            <th class="px-2.5 py-2.5 text-right">
              {{ t('portal.pricingPage.colOutput') }}
              <span class="font-mono font-normal normal-case opacity-75">({{ unitSuffix }})</span>
            </th>
            <th class="px-2.5 py-2.5 text-right">
              {{ t('portal.pricingPage.colCacheRead') }}
            </th>
            <th class="px-2.5 py-2.5">{{ t('portal.pricingPage.table.groups') }}</th>
            <th class="px-2.5 py-2.5">{{ t('portal.pricingPage.table.endpoints') }}</th>
            <th class="pl-2.5 pr-3.5 py-2.5 text-right">{{ t('portal.pricingPage.table.action') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
          <tr
            v-for="item in items"
            :key="item.name"
            class="cursor-pointer transition-colors hover:bg-gray-50/90 dark:hover:bg-dark-800/60"
            @click="$emit('open-detail', item)"
          >
            <!-- Model Name + Copy -->
            <td class="whitespace-nowrap pl-3.5 pr-2.5 py-2.5">
              <div class="flex items-center gap-2">
                <span
                  class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border"
                  :class="getVendorWellClass(item.vendor)"
                >
                  <ModelVendorIcon :vendor="item.vendor" size="xs" />
                </span>
                <span class="font-mono text-xs font-semibold text-gray-900 dark:text-white">
                  {{ item.name }}
                </span>
                <button
                  type="button"
                  class="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded text-gray-400 transition-colors hover:bg-gray-200/70 hover:text-gray-900 dark:hover:bg-dark-700 dark:hover:text-white"
                  :title="copiedName === item.name ? t('portal.pricingPage.copiedModel') : t('portal.pricingPage.copyModel')"
                  @click.stop="copyModel(item.name)"
                >
                  <Icon
                    :name="copiedName === item.name ? 'check' : 'copy'"
                    size="xs"
                    :class="copiedName === item.name ? 'text-emerald-600 dark:text-emerald-400' : ''"
                  />
                </button>
              </div>
            </td>

            <!-- Vendor -->
            <td class="whitespace-nowrap px-2.5 py-2.5 text-gray-600 dark:text-dark-300">
              {{ item.vendorLabel }}
            </td>

            <!-- Billing -->
            <td class="whitespace-nowrap px-2.5 py-2.5">
              <span
                class="inline-flex items-center rounded border border-gray-200 bg-gray-50 px-1.5 py-0.5 text-[10px] font-medium text-gray-600 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-300"
              >
                {{ getBillingLabel(item) }}
              </span>
            </td>

            <!-- Input -->
            <td class="vsve-mono-num whitespace-nowrap px-2.5 py-2.5 text-right font-mono font-semibold text-gray-900 dark:text-white">
              <template v-if="activeOffer(item).isPerCall">
                {{ formatUsdPrice(getDisplayPrice(activeOffer(item), 'perRequest', priceMode), tokenUnit, true) }}
                <span class="text-[10px] font-normal text-gray-400">{{ t('portal.pricingPage.perCallShort') }}</span>
              </template>
              <template v-else>
                {{ formatUsdPrice(getDisplayPrice(activeOffer(item), 'input', priceMode), tokenUnit) }}
              </template>
            </td>

            <!-- Output -->
            <td class="vsve-mono-num whitespace-nowrap px-2.5 py-2.5 text-right font-mono font-semibold text-gray-900 dark:text-white">
              <template v-if="activeOffer(item).isPerCall">—</template>
              <template v-else>
                {{ formatUsdPrice(getDisplayPrice(activeOffer(item), 'output', priceMode), tokenUnit) }}
              </template>
            </td>

            <!-- Cache Read -->
            <td class="vsve-mono-num whitespace-nowrap px-2.5 py-2.5 text-right font-mono text-gray-600 dark:text-dark-300">
              <template v-if="activeOffer(item).isPerCall">—</template>
              <template v-else>
                {{ formatUsdPrice(getDisplayPrice(activeOffer(item), 'cacheRead', priceMode), tokenUnit) }}
              </template>
            </td>

            <!-- Groups -->
            <td class="whitespace-nowrap px-2.5 py-2.5">
              <div class="flex items-center gap-1">
                <span
                  class="max-w-[110px] truncate rounded border border-gray-200 bg-white px-1.5 py-0.5 text-[10px] font-medium text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
                  :title="`${activeOffer(item).groupName} (${formatRateMultiplier(activeOffer(item).effectiveRate)})`"
                >
                  {{ activeOffer(item).groupName }}
                </span>
                <span
                  v-if="item.offers.length > 1"
                  class="rounded border border-gray-200 bg-gray-50 px-1.5 py-0.5 font-mono text-[10px] text-gray-500 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-400"
                  :title="item.offers.map((o) => `${o.groupName} (${formatRateMultiplier(o.effectiveRate)})`).join(', ')"
                >
                  +{{ item.offers.length - 1 }}
                </span>
              </div>
            </td>

            <!-- Endpoints -->
            <td class="whitespace-nowrap px-2.5 py-2.5">
              <div class="flex items-center gap-1">
                <span
                  v-for="ep in item.endpoints.slice(0, 2)"
                  :key="ep"
                  class="rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium text-gray-600 dark:bg-dark-800 dark:text-dark-300"
                >
                  {{ t(`portal.pricingPage.endpoints.${ep}`) }}
                </span>
                <span
                  v-if="item.endpoints.length > 2"
                  class="rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[10px] text-gray-500 dark:bg-dark-800 dark:text-dark-400"
                  :title="item.endpoints.slice(2).map((ep) => t(`portal.pricingPage.endpoints.${ep}`)).join(', ')"
                >
                  +{{ item.endpoints.length - 2 }}
                </span>
              </div>
            </td>

            <!-- Detail Action -->
            <td class="whitespace-nowrap pl-2.5 pr-3.5 py-2.5 text-right">
              <span class="inline-flex items-center gap-0.5 text-xs font-medium text-gray-500 dark:text-dark-400">
                <span>{{ t('portal.pricingPage.detailAction') }}</span>
                <Icon name="chevronRight" size="xs" />
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import {
  formatRateMultiplier,
  formatUsdPrice,
  getActiveOffer,
  getDisplayPrice,
  getVendorWellClass,
  type AggregatedModelItem,
  type PriceMode,
  type TokenUnit,
} from './catalogUtils'

const props = defineProps<{
  items: AggregatedModelItem[]
  selectedGroupId: number | 'all'
  priceMode: PriceMode
  tokenUnit: TokenUnit
}>()

defineEmits<{
  'open-detail': [item: AggregatedModelItem]
}>()

const { t } = useI18n()
const copiedName = ref<string | null>(null)
let copyTimer: ReturnType<typeof setTimeout> | null = null

const unitSuffix = computed(() => (props.tokenUnit === '1k' ? '/1K' : '/1M'))

function activeOffer(item: AggregatedModelItem) {
  return getActiveOffer(item, props.selectedGroupId)
}

function getBillingLabel(item: AggregatedModelItem): string {
  const offer = activeOffer(item)
  if (offer.isImage) return t('portal.pricingPage.billing.image')
  if (offer.isPerCall) return t('portal.pricingPage.billing.per_request')
  if (offer.intervals.length > 1) return t('portal.pricingPage.billing.tiered')
  return t('portal.pricingPage.billing.token')
}

async function copyModel(name: string) {
  try {
    await navigator.clipboard.writeText(name)
    copiedName.value = name
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      copiedName.value = null
    }, 1600)
  } catch {
    // ignore clipboard errors
  }
}
</script>
