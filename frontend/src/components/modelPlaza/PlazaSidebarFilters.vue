<template>
  <div class="space-y-4">
    <!-- Filter Header -->
    <div class="flex h-6 items-center justify-between">
      <div class="flex items-center gap-2">
        <Icon name="filter" size="xs" class="text-gray-500 dark:text-dark-400" />
        <h2 class="text-xs font-semibold uppercase tracking-wider text-gray-900 dark:text-white">
          {{ t('portal.pricingPage.filtersTitle') }}
        </h2>
        <span
          v-if="activeFilterCount > 0"
          class="vsve-mono-num inline-flex h-4 min-w-[16px] items-center justify-center rounded-full bg-gray-900 px-1 font-mono text-[10px] font-semibold text-white dark:bg-white dark:text-gray-950"
        >
          {{ activeFilterCount }}
        </span>
      </div>
      <button
        v-if="activeFilterCount > 0"
        type="button"
        class="text-xs font-medium text-gray-500 transition-colors hover:text-gray-900 dark:text-dark-400 dark:hover:text-white"
        @click="$emit('reset')"
      >
        {{ t('portal.pricingPage.resetFilters') }}
      </button>
    </div>

    <!-- Section 1: Group (clean uniform full-width list with aligned rate badge) -->
    <div v-if="groupOptions.length > 0" class="border-t border-gray-100 pt-3.5 dark:border-dark-800">
      <button
        type="button"
        class="flex w-full items-center justify-between text-left text-xs font-semibold text-gray-800 dark:text-dark-200"
        @click="openSections.group = !openSections.group"
      >
        <span>{{ t('portal.pricingPage.groupLabel') }}</span>
        <Icon
          name="chevronDown"
          size="xs"
          class="text-gray-400 transition-transform duration-150"
          :class="openSections.group ? 'rotate-180' : ''"
        />
      </button>
      <div v-show="openSections.group" class="mt-2 space-y-1">
        <button
          v-for="g in groupOptions"
          :key="g.id"
          type="button"
          class="flex h-8 w-full items-center justify-between gap-2 rounded-lg border px-2.5 text-left text-xs font-medium transition-colors"
          :class="
            selectedGroupId === g.id
              ? 'border-gray-900 bg-gray-900 text-white dark:border-white dark:bg-white dark:text-gray-950'
              : 'border-transparent bg-gray-50/70 text-gray-700 hover:border-gray-200 hover:bg-gray-100/80 dark:bg-dark-800/45 dark:text-dark-200 dark:hover:border-dark-700 dark:hover:bg-dark-800'
          "
          @click="$emit('update:selectedGroupId', selectedGroupId === g.id ? 'all' : g.id)"
        >
          <span class="min-w-0 truncate">{{ g.name }}</span>
          <span
            class="vsve-mono-num shrink-0 rounded px-1.5 py-0.5 font-mono text-[10px] font-semibold leading-none"
            :class="
              selectedGroupId === g.id
                ? 'bg-white/15 text-white dark:bg-gray-950/15 dark:text-gray-950'
                : g.effectiveRate < 1
                  ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-300'
                  : 'bg-gray-200/70 text-gray-600 dark:bg-dark-700 dark:text-dark-300'
            "
          >
            {{ formatRateMultiplier(g.effectiveRate) }}
          </span>
        </button>
      </div>
    </div>

    <!-- Section 2: Vendors (with authentic brand icons) -->
    <div v-if="vendorOptions.length > 0" class="border-t border-gray-100 pt-3.5 dark:border-dark-800">
      <button
        type="button"
        class="flex w-full items-center justify-between text-left text-xs font-semibold text-gray-800 dark:text-dark-200"
        @click="openSections.vendor = !openSections.vendor"
      >
        <span>{{ t('portal.pricingPage.vendorLabel') }}</span>
        <Icon
          name="chevronDown"
          size="xs"
          class="text-gray-400 transition-transform duration-150"
          :class="openSections.vendor ? 'rotate-180' : ''"
        />
      </button>
      <div v-show="openSections.vendor" class="mt-2.5 flex flex-wrap gap-1.5">
        <button
          v-for="v in vendorOptions"
          :key="v.vendor"
          type="button"
          :aria-pressed="selectedVendor === v.vendor"
          class="inline-flex min-h-8 max-w-full items-center gap-1.5 rounded-lg border px-2.5 py-1 text-xs font-medium transition-colors [@media(pointer:coarse)]:min-h-11"
          :class="
            selectedVendor === v.vendor
              ? 'border-gray-950 bg-[var(--vsve-kumo-recessed)] text-gray-950 dark:border-white dark:text-white'
              : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-700 hover:border-gray-400 hover:bg-[var(--vsve-kumo-elevated)] dark:text-dark-200 dark:hover:border-dark-500 dark:hover:text-white'
          "
          @click="$emit('update:selectedVendor', selectedVendor === v.vendor ? 'all' : v.vendor)"
        >
          <ModelVendorIcon :vendor="v.vendor" size="sm" />
          <span class="min-w-0 [overflow-wrap:anywhere]">{{ v.label }}</span>
          <span
            class="vsve-mono-num font-mono text-[10px]"
            :class="selectedVendor === v.vendor ? 'opacity-80' : 'text-gray-400 dark:text-dark-500'"
          >
            {{ v.count }}
          </span>
        </button>
      </div>
    </div>

    <!-- Section 3: Capabilities / Tags -->
    <div v-if="tagOptions.length > 0" class="border-t border-gray-100 pt-3.5 dark:border-dark-800">
      <button
        type="button"
        class="flex w-full items-center justify-between text-left text-xs font-semibold text-gray-800 dark:text-dark-200"
        @click="openSections.tag = !openSections.tag"
      >
        <span>{{ t('portal.pricingPage.tagLabel') }}</span>
        <Icon
          name="chevronDown"
          size="xs"
          class="text-gray-400 transition-transform duration-150"
          :class="openSections.tag ? 'rotate-180' : ''"
        />
      </button>
      <div v-show="openSections.tag" class="mt-2.5 flex flex-wrap gap-1.5">
        <button
          v-for="item in tagOptions"
          :key="item.value"
          type="button"
          class="inline-flex h-7 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium leading-none transition-colors"
          :class="
            selectedTag === item.value
              ? 'border-gray-900 bg-gray-900 text-white dark:border-white dark:bg-white dark:text-gray-950'
              : 'border-gray-200 bg-white text-gray-700 hover:border-gray-300 hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-200 dark:hover:border-dark-600 dark:hover:text-white'
          "
          @click="$emit('update:selectedTag', selectedTag === item.value ? 'all' : item.value)"
        >
          <span>{{ item.label }}</span>
          <span
            class="vsve-mono-num font-mono text-[10px]"
            :class="selectedTag === item.value ? 'opacity-80' : 'text-gray-400 dark:text-dark-500'"
          >
            {{ item.count }}
          </span>
        </button>
      </div>
    </div>

    <!-- Section 4: Billing Type -->
    <div v-if="billingOptions.length > 0" class="border-t border-gray-100 pt-3.5 dark:border-dark-800">
      <button
        type="button"
        class="flex w-full items-center justify-between text-left text-xs font-semibold text-gray-800 dark:text-dark-200"
        @click="openSections.billing = !openSections.billing"
      >
        <span>{{ t('portal.pricingPage.billingTypeLabel') }}</span>
        <Icon
          name="chevronDown"
          size="xs"
          class="text-gray-400 transition-transform duration-150"
          :class="openSections.billing ? 'rotate-180' : ''"
        />
      </button>
      <div v-show="openSections.billing" class="mt-2.5 flex flex-wrap gap-1.5">
        <button
          v-for="item in billingOptions"
          :key="item.value"
          type="button"
          class="inline-flex h-7 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium leading-none transition-colors"
          :class="
            selectedBilling === item.value
              ? 'border-gray-900 bg-gray-900 text-white dark:border-white dark:bg-white dark:text-gray-950'
              : 'border-gray-200 bg-white text-gray-700 hover:border-gray-300 hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-200 dark:hover:border-dark-600 dark:hover:text-white'
          "
          @click="$emit('update:selectedBilling', selectedBilling === item.value ? 'all' : item.value)"
        >
          <span>{{ item.label }}</span>
          <span
            class="vsve-mono-num font-mono text-[10px]"
            :class="selectedBilling === item.value ? 'opacity-80' : 'text-gray-400 dark:text-dark-500'"
          >
            {{ item.count }}
          </span>
        </button>
      </div>
    </div>

    <!-- Section 5: Endpoint Protocols -->
    <div v-if="endpointOptions.length > 0" class="border-t border-gray-100 pt-3.5 dark:border-dark-800">
      <button
        type="button"
        class="flex w-full items-center justify-between text-left text-xs font-semibold text-gray-800 dark:text-dark-200"
        @click="openSections.endpoint = !openSections.endpoint"
      >
        <span>{{ t('portal.pricingPage.endpointLabel') }}</span>
        <Icon
          name="chevronDown"
          size="xs"
          class="text-gray-400 transition-transform duration-150"
          :class="openSections.endpoint ? 'rotate-180' : ''"
        />
      </button>
      <div v-show="openSections.endpoint" class="mt-2.5 flex flex-wrap gap-1.5">
        <button
          v-for="item in endpointOptions"
          :key="item.value"
          type="button"
          class="inline-flex h-7 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium leading-none transition-colors"
          :class="
            selectedEndpoint === item.value
              ? 'border-gray-900 bg-gray-900 text-white dark:border-white dark:bg-white dark:text-gray-950'
              : 'border-gray-200 bg-white text-gray-700 hover:border-gray-300 hover:bg-gray-50 dark:border-dark-700 dark:bg-dark-900 dark:text-dark-200 dark:hover:border-dark-600 dark:hover:text-white'
          "
          @click="$emit('update:selectedEndpoint', selectedEndpoint === item.value ? 'all' : item.value)"
        >
          <span>{{ item.label }}</span>
          <span
            class="vsve-mono-num font-mono text-[10px]"
            :class="selectedEndpoint === item.value ? 'opacity-80' : 'text-gray-400 dark:text-dark-500'"
          >
            {{ item.count }}
          </span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'
import {
  formatRateMultiplier,
  type BillingFilterType,
  type CapabilityTag,
  type EndpointType,
  type ModelVendorId,
} from './catalogUtils'

export interface FilterGroupOption {
  id: number
  name: string
  effectiveRate: number
  count: number
}

export interface FilterVendorOption {
  vendor: ModelVendorId
  label: string
  count: number
}

export interface FilterCountOption<T extends string> {
  value: T
  label: string
  count: number
}

defineProps<{
  activeFilterCount: number
  selectedGroupId: number | 'all'
  selectedVendor: ModelVendorId | 'all'
  selectedTag: CapabilityTag | 'all'
  selectedBilling: BillingFilterType | 'all'
  selectedEndpoint: EndpointType | 'all'
  groupOptions: FilterGroupOption[]
  vendorOptions: FilterVendorOption[]
  tagOptions: FilterCountOption<CapabilityTag>[]
  billingOptions: FilterCountOption<BillingFilterType>[]
  endpointOptions: FilterCountOption<EndpointType>[]
}>()

defineEmits<{
  reset: []
  'update:selectedGroupId': [value: number | 'all']
  'update:selectedVendor': [value: ModelVendorId | 'all']
  'update:selectedTag': [value: CapabilityTag | 'all']
  'update:selectedBilling': [value: BillingFilterType | 'all']
  'update:selectedEndpoint': [value: EndpointType | 'all']
}>()

const { t } = useI18n()

const openSections = reactive({
  group: true,
  vendor: true,
  tag: true,
  billing: true,
  endpoint: true,
})
</script>
