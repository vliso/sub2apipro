<template>
  <div
    class="overflow-hidden rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] shadow-[0_1px_2px_rgba(0,0,0,0.02)]"
  >
    <div class="overflow-x-auto">
      <table class="w-full table-auto divide-y divide-[var(--vsve-kumo-hairline)] text-left text-xs">
        <thead class="bg-[var(--vsve-kumo-elevated)]/80 text-[11px] font-semibold uppercase tracking-wider text-gray-500 dark:text-dark-400">
          <tr>
            <th class="py-2.5 pl-4 pr-3">{{ t('portal.pricingPage.table.model') }}</th>
            <th class="px-3 py-2.5 text-right whitespace-nowrap">
              {{ t('portal.pricingPage.colInput') }}
              <span class="font-mono font-normal normal-case opacity-75">({{ unitSuffix }})</span>
            </th>
            <th class="px-3 py-2.5 text-right whitespace-nowrap">
              {{ t('portal.pricingPage.colOutput') }}
              <span class="font-mono font-normal normal-case opacity-75">({{ unitSuffix }})</span>
            </th>
            <th class="hidden px-3 py-2.5 text-right whitespace-nowrap md:table-cell">
              {{ t('portal.pricingPage.colCacheRead') }}
            </th>
            <th class="px-3 py-2.5 whitespace-nowrap">{{ t('portal.pricingPage.table.groups') }}</th>
            <th class="py-2.5 pl-2 pr-4 text-right whitespace-nowrap">{{ t('portal.pricingPage.table.action') }}</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-[var(--vsve-kumo-hairline)]">
          <tr
            v-for="item in items"
            :key="item.name"
            class="group cursor-pointer transition-colors hover:bg-[var(--vsve-kumo-elevated)]/65"
            @click="$emit('open-detail', item)"
          >
            <!-- Column 1: 1:1 Brand Logo + Model ID + Copy + Compact Vendor / Billing / Endpoint Sub-line -->
            <td class="py-2.5 pl-4 pr-3">
              <div class="flex min-w-0 items-center gap-2.5">
                <span
                  class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]"
                >
                  <ModelVendorIcon :vendor="item.vendor" :model="item.name" size="list" />
                </span>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-1.5">
                    <span
                      class="truncate font-mono text-[13px] font-semibold text-gray-950 dark:text-white"
                      :title="item.name"
                    >
                      {{ item.name }}
                    </span>
                    <button
                      type="button"
                      class="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded text-gray-400 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:hover:text-white"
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
                  <div class="mt-0.5 flex flex-wrap items-center gap-1.5 text-[11px] text-gray-500 dark:text-dark-400">
                    <span class="font-medium text-gray-600 dark:text-dark-300">{{ item.vendorLabel }}</span>
                    <span class="text-gray-300 dark:text-dark-600" aria-hidden="true">·</span>
                    <span
                      class="inline-flex items-center rounded border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-1.5 py-px text-[10px] font-medium text-gray-600 dark:text-dark-300"
                    >
                      {{ getBillingLabel(item) }}
                    </span>
                    <span
                      v-if="item.endpoints.length > 0"
                      class="hidden items-center gap-1 sm:inline-flex"
                    >
                      <span
                        v-for="ep in item.endpoints.slice(0, 2)"
                        :key="ep"
                        class="rounded bg-[var(--vsve-kumo-recessed)] px-1.5 py-px text-[10px] font-medium text-gray-500 dark:text-dark-400"
                      >
                        {{ t(`portal.pricingPage.endpoints.${ep}`) }}
                      </span>
                    </span>
                  </div>
                </div>
              </div>
            </td>

            <!-- Column 2: Input / Per-Call Price -->
            <td class="vsve-mono-num whitespace-nowrap px-3 py-2.5 text-right font-mono font-semibold text-gray-950 dark:text-white">
              <template v-if="activeOffer(item).isPerCall">
                <span>{{ formatUsdPrice(getDisplayPrice(activeOffer(item), 'perRequest', priceMode), tokenUnit, true) }}</span>
                <span class="ml-0.5 text-[10px] font-normal text-gray-400">{{ t('portal.pricingPage.perCallShort') }}</span>
              </template>
              <template v-else>
                {{ formatUsdPrice(getDisplayPrice(activeOffer(item), 'input', priceMode), tokenUnit) }}
              </template>
            </td>

            <!-- Column 3: Output Price -->
            <td class="vsve-mono-num whitespace-nowrap px-3 py-2.5 text-right font-mono font-semibold text-gray-950 dark:text-white">
              <template v-if="activeOffer(item).isPerCall">—</template>
              <template v-else>
                {{ formatUsdPrice(getDisplayPrice(activeOffer(item), 'output', priceMode), tokenUnit) }}
              </template>
            </td>

            <!-- Column 4: Cache Read Price -->
            <td class="vsve-mono-num hidden whitespace-nowrap px-3 py-2.5 text-right font-mono text-gray-600 dark:text-dark-300 md:table-cell">
              <template v-if="activeOffer(item).isPerCall">—</template>
              <template v-else>
                {{ formatUsdPrice(getDisplayPrice(activeOffer(item), 'cacheRead', priceMode), tokenUnit) }}
              </template>
            </td>

            <!-- Column 5: Available Groups + Rate Multiplier -->
            <td class="whitespace-nowrap px-3 py-2.5">
              <div class="flex items-center gap-1.5">
                <span
                  class="max-w-[130px] truncate rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2 py-0.5 text-[11px] font-medium text-gray-700 dark:text-dark-200"
                  :title="`${activeOffer(item).groupName} (${formatRateMultiplier(activeOffer(item).effectiveRate)})`"
                >
                  {{ activeOffer(item).groupName }}
                </span>
                <span
                  class="vsve-mono-num rounded px-1.5 py-0.5 font-mono text-[10px] font-semibold"
                  :class="
                    activeOffer(item).effectiveRate < 1
                      ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'
                      : 'bg-[var(--vsve-kumo-recessed)] text-gray-600 dark:text-dark-300'
                  "
                >
                  {{ formatRateMultiplier(activeOffer(item).effectiveRate) }}
                </span>
                <span
                  v-if="item.offers.length > 1"
                  class="rounded border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-1.5 py-0.5 font-mono text-[10px] text-gray-500 dark:text-dark-400"
                  :title="item.offers.map((o) => `${o.groupName} (${formatRateMultiplier(o.effectiveRate)})`).join(', ')"
                >
                  +{{ item.offers.length - 1 }}
                </span>
              </div>
            </td>

            <!-- Column 6: Detail Action -->
            <td class="whitespace-nowrap py-2.5 pl-2 pr-4 text-right">
              <span class="inline-flex items-center gap-0.5 text-xs font-medium text-gray-500 transition-colors group-hover:text-gray-950 dark:text-dark-400 dark:group-hover:text-white">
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
