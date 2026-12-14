<template>
  <article
    class="group flex h-full flex-col justify-between rounded-xl border border-gray-200/90 bg-white p-4 shadow-[0_1px_2px_rgba(0,0,0,0.03)] transition-all duration-150 hover:border-gray-300 hover:shadow-md dark:border-dark-800 dark:bg-dark-900 dark:hover:border-dark-600"
  >
    <!-- Top Section: Header + Fixed-Height Description + Single-Line Capability Pills -->
    <div>
      <!-- 1. Header -->
      <div class="flex items-start gap-3">
        <div
          class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border"
          :class="vendorWellClass"
        >
          <ModelVendorIcon :vendor="item.vendor" size="md" />
        </div>

        <div class="min-w-0 flex-1">
          <div class="flex items-center gap-1.5">
            <h3
              class="truncate font-mono text-[13px] font-semibold leading-5 text-gray-900 dark:text-white"
              :title="item.name"
            >
              {{ item.name }}
            </h3>
            <button
              type="button"
              class="inline-flex h-5 w-5 shrink-0 items-center justify-center rounded text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-900 dark:hover:bg-dark-800 dark:hover:text-white"
              :title="copied ? t('portal.pricingPage.copiedModel') : t('portal.pricingPage.copyModel')"
              :aria-label="t('portal.pricingPage.copyModel')"
              @click.stop="handleCopy"
            >
              <Icon
                :name="copied ? 'check' : 'copy'"
                size="xs"
                :class="copied ? 'text-emerald-600 dark:text-emerald-400' : ''"
              />
            </button>
          </div>

          <div class="mt-0.5 flex h-5 items-center gap-1.5 overflow-hidden text-[11px] text-gray-500 dark:text-dark-400">
            <span class="truncate font-medium text-gray-600 dark:text-dark-300">{{ item.vendorLabel }}</span>
            <span aria-hidden="true" class="text-gray-300 dark:text-dark-600">·</span>
            <span
              class="vsve-mono-num shrink-0 rounded px-1.5 py-0.5 font-mono text-[10px] font-semibold leading-none"
              :class="
                offer.effectiveRate < 1
                  ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'
                  : 'bg-gray-100 text-gray-700 dark:bg-dark-800 dark:text-dark-300'
              "
            >
              {{ formatRateMultiplier(offer.effectiveRate) }}
            </span>
            <span
              v-if="priceMode === 'paid' && item.savingsPercent != null"
              class="shrink-0 rounded bg-emerald-50 px-1.5 py-0.5 font-mono text-[10px] font-semibold leading-none text-emerald-700 ring-1 ring-inset ring-emerald-600/15 dark:bg-emerald-500/15 dark:text-emerald-300 dark:ring-emerald-400/20"
            >
              -{{ item.savingsPercent }}%
            </span>
          </div>
        </div>
      </div>

      <!-- 2. Fixed Single-Line Description Slot (prevents row height drift) -->
      <p
        class="mt-2.5 h-4 truncate text-xs leading-4 text-gray-500 dark:text-dark-400"
        :title="item.description || offer.groupName"
      >
        {{ item.description || offer.groupName }}
      </p>

      <!-- 3. Fixed Single-Line Capability Pills Slot -->
      <div class="mt-2.5 flex h-[22px] flex-nowrap items-center gap-1 overflow-hidden">
        <span
          v-for="tag in visibleTags"
          :key="tag"
          class="inline-flex h-[20px] shrink-0 items-center rounded-md border px-1.5 text-[10px] font-medium leading-none"
          :class="getTagClass(tag)"
        >
          {{ t(`portal.pricingPage.tags.${tag}`) }}
        </span>
        <span
          v-if="hiddenTags.length > 0"
          class="inline-flex h-[20px] shrink-0 cursor-default items-center rounded-md border border-gray-200/80 bg-gray-50 px-1.5 font-mono text-[10px] font-medium leading-none text-gray-500 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-400"
          :title="hiddenTags.map((tag) => t(`portal.pricingPage.tags.${tag}`)).join(' · ')"
        >
          +{{ hiddenTags.length }}
        </span>
      </div>
    </div>

    <!-- Bottom Section: Uniform-Height Pricing Block + Fixed 2-Row Footer -->
    <div class="mt-3.5 space-y-3">
      <!-- 4. Pricing Block (exact consistent height across all cards) -->
      <div
        class="flex min-h-[96px] flex-col justify-between rounded-lg border border-gray-200/75 bg-gray-50/90 px-3 py-2.5 dark:border-dark-800 dark:bg-dark-950/75"
      >
        <div class="flex h-5 items-center justify-between gap-2">
          <span
            class="inline-flex h-5 items-center rounded border px-1.5 text-[10px] font-medium leading-none"
            :class="billingBadgeClass"
          >
            {{ billingLabel }}
          </span>
          <span class="vsve-mono-num font-mono text-[10px] text-gray-400 dark:text-dark-500">
            {{ offer.isPerCall ? t('portal.pricingPage.perCallUnit') : unitLabel }}
          </span>
        </div>

        <template v-if="offer.isPerCall">
          <div class="flex items-baseline justify-between py-2">
            <span class="text-[11px] text-gray-500 dark:text-dark-400">
              {{ t('portal.pricingPreview.perCallLabel') }}
            </span>
            <span class="vsve-mono-num font-mono text-sm font-semibold text-gray-900 dark:text-white">
              {{ formattedPerCall }}
            </span>
          </div>
        </template>

        <div v-else class="mt-2 grid grid-cols-3 gap-2">
          <div>
            <span class="block text-[10px] leading-3 text-gray-400 dark:text-dark-500">
              {{ t('portal.pricingPage.colInput') }}
            </span>
            <span class="vsve-mono-num mt-1 block font-mono text-[13px] font-semibold leading-4 text-gray-900 dark:text-white">
              {{ formattedInput }}
            </span>
            <span class="vsve-mono-num mt-0.5 block h-3.5 font-mono text-[10px] leading-3.5 text-gray-400 dark:text-dark-500">
              <span v-if="showOfficialStrikeInput" class="line-through">{{ formattedOfficialInput }}</span>
            </span>
          </div>
          <div>
            <span class="block text-[10px] leading-3 text-gray-400 dark:text-dark-500">
              {{ t('portal.pricingPage.colOutput') }}
            </span>
            <span class="vsve-mono-num mt-1 block font-mono text-[13px] font-semibold leading-4 text-gray-900 dark:text-white">
              {{ formattedOutput }}
            </span>
            <span class="vsve-mono-num mt-0.5 block h-3.5 font-mono text-[10px] leading-3.5 text-gray-400 dark:text-dark-500">
              <span v-if="showOfficialStrikeOutput" class="line-through">{{ formattedOfficialOutput }}</span>
            </span>
          </div>
          <div>
            <span class="block text-[10px] leading-3 text-gray-400 dark:text-dark-500">
              {{ t('portal.pricingPage.colCacheRead') }}
            </span>
            <span class="vsve-mono-num mt-1 block font-mono text-[13px] font-semibold leading-4 text-gray-700 dark:text-dark-200">
              {{ formattedCacheRead }}
            </span>
            <span class="mt-0.5 block h-3.5" aria-hidden="true" />
          </div>
        </div>
      </div>

      <!-- 5. Fixed 2-Row Footer: Groups + Endpoints + Detail Trigger -->
      <div class="flex items-end justify-between gap-2 border-t border-gray-100 pt-2.5 dark:border-dark-800">
        <div class="min-w-0 flex-1 space-y-1.5">
          <!-- Groups row (strict single line) -->
          <div class="flex h-5 flex-nowrap items-center gap-1 overflow-hidden">
            <span class="shrink-0 text-[10px] text-gray-400 dark:text-dark-500">
              {{ t('portal.pricingPage.groupShort') }}
            </span>
            <span
              v-for="g in visibleGroups"
              :key="g.groupId"
              class="min-w-0 max-w-[132px] truncate rounded border border-gray-200 bg-white px-1.5 py-0.5 text-[10px] font-medium leading-none text-gray-700 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-200"
              :title="`${g.groupName} (${formatRateMultiplier(g.effectiveRate)})`"
            >
              {{ g.groupName }}
            </span>
            <span
              v-if="hiddenGroups.length > 0"
              class="shrink-0 cursor-default rounded border border-gray-200 bg-gray-50 px-1.5 py-0.5 font-mono text-[10px] font-medium leading-none text-gray-500 dark:border-dark-700 dark:bg-dark-800 dark:text-dark-400"
              :title="hiddenGroups.map((g) => `${g.groupName} (${formatRateMultiplier(g.effectiveRate)})`).join(', ')"
            >
              +{{ hiddenGroups.length }}
            </span>
          </div>

          <!-- Endpoints row (strict single line) -->
          <div class="flex h-5 flex-nowrap items-center gap-1 overflow-hidden">
            <span class="shrink-0 text-[10px] text-gray-400 dark:text-dark-500">
              {{ t('portal.pricingPage.endpointShort') }}
            </span>
            <span
              v-for="ep in visibleEndpoints"
              :key="ep"
              class="shrink-0 rounded bg-gray-100 px-1.5 py-0.5 text-[10px] font-medium leading-none text-gray-600 dark:bg-dark-800 dark:text-dark-300"
            >
              {{ t(`portal.pricingPage.endpoints.${ep}`) }}
            </span>
            <span
              v-if="hiddenEndpoints.length > 0"
              class="shrink-0 cursor-default rounded bg-gray-100 px-1.5 py-0.5 font-mono text-[10px] font-medium leading-none text-gray-500 dark:bg-dark-800 dark:text-dark-400"
              :title="hiddenEndpoints.map((ep) => t(`portal.pricingPage.endpoints.${ep}`)).join(', ')"
            >
              +{{ hiddenEndpoints.length }}
            </span>
          </div>
        </div>

        <button
          type="button"
          class="inline-flex h-7 shrink-0 items-center gap-0.5 rounded-lg border border-transparent px-2 text-xs font-medium text-gray-600 transition-colors hover:border-gray-200 hover:bg-gray-50 hover:text-gray-900 dark:text-dark-300 dark:hover:border-dark-700 dark:hover:bg-dark-800 dark:hover:text-white"
          @click="$emit('open-detail', item)"
        >
          <span>{{ t('portal.pricingPage.detailAction') }}</span>
          <Icon name="chevronRight" size="xs" />
        </button>
      </div>
    </div>
  </article>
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
  type CapabilityTag,
  type PriceMode,
  type TokenUnit,
} from './catalogUtils'

const props = defineProps<{
  item: AggregatedModelItem
  selectedGroupId: number | 'all'
  priceMode: PriceMode
  tokenUnit: TokenUnit
}>()

defineEmits<{
  'open-detail': [item: AggregatedModelItem]
}>()

const { t } = useI18n()
const copied = ref(false)
let copyTimer: ReturnType<typeof setTimeout> | null = null

const offer = computed(() => getActiveOffer(props.item, props.selectedGroupId))
const vendorWellClass = computed(() => getVendorWellClass(props.item.vendor))

const visibleTags = computed(() => props.item.tags.slice(0, 3))
const hiddenTags = computed(() => props.item.tags.slice(3))

const orderedOffers = computed(() => {
  if (props.selectedGroupId === 'all') return props.item.offers
  const current = props.item.offers.filter((o) => o.groupId === props.selectedGroupId)
  const rest = props.item.offers.filter((o) => o.groupId !== props.selectedGroupId)
  return [...current, ...rest]
})

const visibleGroups = computed(() => orderedOffers.value.slice(0, 1))
const hiddenGroups = computed(() => orderedOffers.value.slice(1))

const visibleEndpoints = computed(() => props.item.endpoints.slice(0, 2))
const hiddenEndpoints = computed(() => props.item.endpoints.slice(2))

const unitLabel = computed(() => (props.tokenUnit === '1k' ? '/ 1K Tokens' : '/ 1M Tokens'))

const billingLabel = computed(() => {
  if (offer.value.isImage) return t('portal.pricingPage.billing.image')
  if (offer.value.isPerCall) return t('portal.pricingPage.billing.per_request')
  if (offer.value.intervals.length > 1) return t('portal.pricingPage.billing.tiered')
  return t('portal.pricingPage.billing.token')
})

const billingBadgeClass = computed(() => {
  if (offer.value.isImage) {
    return 'border-violet-200 bg-violet-50 text-violet-700 dark:border-violet-500/30 dark:bg-violet-500/15 dark:text-violet-300'
  }
  if (offer.value.isPerCall) {
    return 'border-sky-200 bg-sky-50 text-sky-700 dark:border-sky-500/30 dark:bg-sky-500/15 dark:text-sky-300'
  }
  if (offer.value.intervals.length > 1) {
    return 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-500/30 dark:bg-amber-500/15 dark:text-amber-300'
  }
  return 'border-gray-200 bg-white text-gray-600 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-300'
})

function getTagClass(tag: CapabilityTag): string {
  switch (tag) {
    case 'reasoning':
      return 'border-indigo-200/80 bg-indigo-50/70 text-indigo-700 dark:border-indigo-500/25 dark:bg-indigo-500/10 dark:text-indigo-300'
    case 'long_context':
    case 'time_pricing':
      return 'border-amber-200/80 bg-amber-50/70 text-amber-700 dark:border-amber-500/25 dark:bg-amber-500/10 dark:text-amber-300'
    default:
      return 'border-gray-200/90 bg-gray-50 text-gray-600 dark:border-dark-700 dark:bg-dark-800/80 dark:text-dark-300'
  }
}

const formattedPerCall = computed(() =>
  formatUsdPrice(getDisplayPrice(offer.value, 'perRequest', props.priceMode), props.tokenUnit, true)
)
const formattedInput = computed(() =>
  formatUsdPrice(getDisplayPrice(offer.value, 'input', props.priceMode), props.tokenUnit)
)
const formattedOutput = computed(() =>
  formatUsdPrice(getDisplayPrice(offer.value, 'output', props.priceMode), props.tokenUnit)
)
const formattedCacheRead = computed(() =>
  formatUsdPrice(getDisplayPrice(offer.value, 'cacheRead', props.priceMode), props.tokenUnit)
)

const formattedOfficialInput = computed(() =>
  formatUsdPrice(offer.value.officialInput, props.tokenUnit)
)
const formattedOfficialOutput = computed(() =>
  formatUsdPrice(offer.value.officialOutput, props.tokenUnit)
)

const showOfficialStrikeInput = computed(
  () =>
    props.priceMode === 'paid' &&
    offer.value.officialInput != null &&
    offer.value.paidInput != null &&
    offer.value.officialInput - offer.value.paidInput > 0.0001
)

const showOfficialStrikeOutput = computed(
  () =>
    props.priceMode === 'paid' &&
    offer.value.officialOutput != null &&
    offer.value.paidOutput != null &&
    offer.value.officialOutput - offer.value.paidOutput > 0.0001
)

async function handleCopy() {
  try {
    await navigator.clipboard.writeText(props.item.name)
    copied.value = true
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      copied.value = false
    }, 1600)
  } catch {
    // ignore clipboard failures in restricted contexts
  }
}
</script>
