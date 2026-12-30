<template>
  <div class="space-y-2.5 border-t border-[var(--vsve-kumo-hairline)] pt-4" data-tour="key-form-group">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <span class="text-xs font-semibold text-gray-900 dark:text-white">
        {{ t('keys.routingAndGroup') }}
      </span>
      <span
        v-if="selectedGroupMeta"
        class="inline-flex max-w-[min(220px,100%)] items-center gap-1 truncate rounded-full border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-2 py-0.5 text-[11px] font-medium text-gray-700 dark:text-dark-200"
      >
        <PlatformIcon :platform="selectedGroupMeta.platform" size="sm" branded />
        <span class="truncate">{{ selectedGroupMeta.name }}</span>
        <span class="vsve-mono-num font-mono text-gray-500 dark:text-dark-400">
          {{ formatRateBadge(selectedGroupMeta) }}
        </span>
      </span>
    </div>

    <!-- Compact Provider Filter Pills -->
    <div
      v-if="providerTabs.length > 2"
      class="flex flex-wrap items-center gap-1.5"
      data-tour="key-form-provider"
    >
      <button
        v-for="tab in providerTabs"
        :key="tab.value"
        :aria-pressed="activeProviderFilter === tab.value"
        type="button"
        :class="[
          'inline-flex items-center gap-1.5 rounded-full border [@media(pointer:coarse)]:min-h-11 px-2.5 py-0.5 text-[11px] font-medium transition-colors',
          activeProviderFilter === tab.value
            ? 'border-gray-950 bg-[var(--vsve-kumo-elevated)] text-gray-950 dark:border-white dark:text-white'
            : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 hover:border-gray-400 dark:text-dark-300'
        ]"
        @click="activeProviderFilter = tab.value"
      >
        <PlatformIcon v-if="tab.value === 'anthropic' || tab.value === 'openai'" :platform="tab.value" size="sm" branded />
        {{ tab.label }}
        <span class="ml-0.5 opacity-70">{{ tab.count }}</span>
      </button>
    </div>

    <!-- 2-Column Group Radio Cards -->
    <div
      v-if="visibleGroups.length > 0"
      class="grid max-h-[220px] grid-cols-1 gap-2 overflow-y-auto pr-0.5 sm:grid-cols-2"
      role="radiogroup"
      :aria-label="t('keys.groupLabel')"
    >
      <button
        v-for="group in visibleGroups"
        :key="group.id"
        type="button"
        role="radio"
        :aria-checked="modelValue === group.id"
        :data-group-card="group.id"
        :class="[
          'flex items-start justify-between gap-2 rounded-xl border px-3 py-2.5 text-left transition-all',
          modelValue === group.id
            ? 'border-gray-950 bg-[var(--vsve-kumo-base)] ring-1 ring-gray-950 dark:border-white dark:bg-[var(--vsve-kumo-elevated)] dark:ring-white'
            : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] hover:border-gray-400 hover:bg-[var(--vsve-kumo-elevated)] dark:hover:border-dark-500'
        ]"
        @click="emit('update:modelValue', group.id)"
      >
        <div class="flex min-w-0 items-start gap-2">
          <span
            class="mt-0.5 flex h-6 w-6 shrink-0 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]"
            aria-hidden="true"
          >
            <PlatformIcon :platform="group.platform" size="list" branded />
          </span>
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-1">
              <span class="min-w-0 text-xs font-semibold text-gray-950 [overflow-wrap:anywhere] dark:text-white">
                {{ group.name }}
              </span>
              <span
                v-if="group.platform === 'composite'"
                class="rounded bg-gray-950 px-1 py-0.25 text-[10px] font-medium text-white dark:bg-white dark:text-gray-950"
              >
                {{ t('keys.compositeRecommended') }}
              </span>
            </div>
            <div class="mt-0.5 flex flex-wrap items-center gap-1.5 text-[11px] text-gray-500 dark:text-dark-400">
              <span class="vsve-mono-num font-mono font-medium">
                {{ formatRateBadge(group) }}
              </span>
              <span v-if="group.subscription_type === 'subscription'">
                · {{ t('groups.subscription') }}
              </span>
            </div>
          </div>
        </div>
        <span
          class="mt-1 flex h-4 w-4 shrink-0 items-center justify-center rounded-full border transition-colors"
          :class="
            modelValue === group.id
              ? 'border-gray-950 bg-gray-950 dark:border-white dark:bg-white'
              : 'border-gray-300 dark:border-dark-500'
          "
          aria-hidden="true"
        >
          <span
            v-if="modelValue === group.id"
            class="h-1.5 w-1.5 rounded-full bg-white dark:bg-gray-950"
          />
        </span>
      </button>
    </div>
    <p
      v-else
      class="rounded-xl border border-dashed border-[var(--vsve-kumo-hairline)] px-3 py-4 text-center text-xs text-gray-500 dark:text-dark-400"
    >
      {{ t('common.noGroupsAvailable') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { getKeyGroupProvider, KEY_GROUP_PROVIDERS, type KeyGroupProvider } from '@/utils/keyGroupProviders'
import type { Group } from '@/types'

const props = withDefaults(
  defineProps<{
    modelValue: number | null
    groups: Group[]
    userGroupRates: Record<number, number>
    fallbackGroup?: Group | null
  }>(),
  {
    fallbackGroup: null,
  }
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: number | null): void
}>()

const { t } = useI18n()
const activeProviderFilter = ref<'all' | KeyGroupProvider>('all')

const providerTabs = computed(() => {
  const tabs: Array<{ value: 'all' | KeyGroupProvider; label: string; count: number }> = [
    { value: 'all', label: t('common.all'), count: props.groups.length },
  ]
  for (const p of KEY_GROUP_PROVIDERS) {
    const count = props.groups.filter((g) => getKeyGroupProvider(g.platform) === p).length
    if (count > 0) {
      tabs.push({ value: p, label: t(`keys.providers.${p}`), count })
    }
  }
  return tabs
})

const visibleGroups = computed(() => {
  if (activeProviderFilter.value === 'all') return props.groups
  return props.groups.filter((g) => getKeyGroupProvider(g.platform) === activeProviderFilter.value)
})

const selectedGroupMeta = computed(() => {
  const fromAvailable = props.groups.find((g) => g.id === props.modelValue)
  if (fromAvailable) return fromAvailable
  if (props.fallbackGroup && props.fallbackGroup.id === props.modelValue) {
    return props.fallbackGroup
  }
  return null
})

function formatRateBadge(group: Group): string {
  const effective = props.userGroupRates[group.id] ?? group.rate_multiplier ?? 1
  return `${Number(effective.toFixed(2))}x`
}
</script>
