<template>
  <div class="space-y-4">
    <!-- Loading Skeleton -->
    <div v-if="loading && items.length === 0" class="space-y-3">
      <div
        v-for="idx in compact ? 3 : 4"
        :key="idx"
        class="h-24 animate-pulse rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]"
      />
    </div>

    <!-- Empty State -->
    <div
      v-else-if="daySections.length === 0"
      class="flex flex-col items-center justify-center rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/60 text-center"
      :class="compact ? 'px-4 py-10' : 'px-6 py-16'"
    >
      <div
        class="flex h-10 w-10 items-center justify-center rounded-xl bg-[var(--vsve-kumo-recessed)] text-gray-400 dark:text-dark-400"
      >
        <Icon name="activity" size="md" />
      </div>
      <p class="mt-3 text-sm font-medium text-gray-800 dark:text-dark-200">
        {{ hasFilter ? t('siteChanges.emptyFiltered') : t('siteChanges.empty') }}
      </p>
      <p class="mt-1 max-w-sm text-xs text-gray-500 dark:text-dark-400">
        {{ hasFilter ? t('siteChanges.emptyFilteredHint') : t('siteChanges.emptyHint') }}
      </p>
    </div>

    <!-- Date-grouped Change Cards -->
    <div v-else class="space-y-4">
      <section v-for="day in daySections" :key="day.dateKey" class="space-y-2.5">
        <h3 class="text-xs font-medium text-gray-500 dark:text-dark-400">
          {{ day.dateLabel }}
        </h3>

        <div class="space-y-2.5">
          <article
            v-for="groupCard in day.cards"
            :key="groupCard.key"
            class="overflow-hidden rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] shadow-[0_1px_2px_rgba(0,0,0,0.02)]"
          >
            <!-- Card Header: Vendor Icon + Group Name + Time -->
            <div
              class="flex items-center justify-between gap-3 border-b border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/55"
              :class="compact ? 'px-3.5 py-2.5' : 'px-4 py-3'"
            >
              <div class="flex min-w-0 items-center gap-2">
                <PlatformIcon :platform="groupCard.platform" size="sm" branded />
                <span class="truncate text-xs font-semibold text-gray-950 dark:text-white sm:text-[13px]">
                  {{ groupCard.groupName }}
                </span>
              </div>
              <time class="vsve-mono-num shrink-0 font-mono text-[11px] text-gray-400 dark:text-dark-400">
                {{ groupCard.timeLabel }}
              </time>
            </div>

            <!-- Card Entries -->
            <div class="divide-y divide-[var(--vsve-kumo-hairline)]">
              <div
                v-for="entry in groupCard.entries"
                :key="entry.id"
                class="group transition-colors hover:bg-[var(--vsve-kumo-elevated)]/45"
                :class="compact ? 'px-3.5 py-2.5' : 'px-4 py-3'"
              >
                <div class="flex items-start gap-3">
                  <!-- Change Type Label -->
                  <span
                    class="mt-0.5 w-8 shrink-0 text-xs font-medium leading-5"
                    :class="changeTypeTextClass(entry.change_type)"
                  >
                    {{ changeTypeLabel(entry.change_type) }}
                  </span>

                  <!-- Model Name + Price Line -->
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-1.5">
                      <ModelIcon :model="entry.model_name" size="16px" />
                      <button
                        type="button"
                        class="truncate font-mono text-[13px] font-medium text-gray-950 transition-colors hover:text-gray-600 dark:text-white dark:hover:text-dark-200"
                        :title="t('siteChanges.copyModel')"
                        @click="copyModelName(entry.model_name)"
                      >
                        {{ entry.model_name }}
                      </button>
                      <Icon
                        v-if="copiedModel === entry.model_name"
                        name="check"
                        size="xs"
                        class="shrink-0 text-emerald-600 dark:text-emerald-400"
                      />
                    </div>

                    <!-- Pricing Summary Line -->
                    <div class="mt-1 flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-xs leading-relaxed">
                      <!-- Price Changed: old -> new + direction -->
                      <template v-if="entry.change_type === 'price_changed'">
                        <span class="vsve-mono-num text-gray-400 line-through dark:text-dark-500">
                          {{ formatPricingSummary(entry.old_pricing, entry.billing_mode) }}
                        </span>
                        <span class="text-gray-400 dark:text-dark-500" aria-hidden="true">&rarr;</span>
                        <span class="vsve-mono-num font-medium text-gray-950 dark:text-white">
                          {{ formatPricingSummary(entry.new_pricing, entry.billing_mode) }}
                        </span>
                        <span
                          v-if="entry.direction === 'down'"
                          class="inline-flex items-center gap-0.5 text-[11px] font-medium text-emerald-600 dark:text-emerald-400"
                        >
                          &darr; {{ t('siteChanges.direction.down') }}
                        </span>
                        <span
                          v-else-if="entry.direction === 'up'"
                          class="inline-flex items-center gap-0.5 text-[11px] font-medium text-rose-600 dark:text-rose-400"
                        >
                          &uarr; {{ t('siteChanges.direction.up') }}
                        </span>
                      </template>

                      <!-- Added -->
                      <template v-else-if="entry.change_type === 'added'">
                        <span class="vsve-mono-num text-gray-600 dark:text-dark-300">
                          {{ formatPricingSummary(entry.new_pricing, entry.billing_mode) }}
                        </span>
                      </template>

                      <!-- Removed -->
                      <template v-else>
                        <span class="vsve-mono-num text-gray-400 line-through dark:text-dark-500">
                          {{ formatPricingSummary(entry.old_pricing, entry.billing_mode) }}
                        </span>
                      </template>

                      <!-- Optional Detail Toggle -->
                      <button
                        v-if="hasDetailBreakdown(entry)"
                        type="button"
                        class="inline-flex h-4 w-4 items-center justify-center rounded-full text-gray-400 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-800 dark:text-dark-400 dark:hover:text-white"
                        :title="t('siteChanges.viewPricingDetail')"
                        :aria-expanded="expandedIds.has(entry.id)"
                        @click="toggleDetail(entry.id)"
                      >
                        <Icon name="infoCircle" size="xs" />
                      </button>
                    </div>

                    <!-- Expandable Full Pricing Breakdown -->
                    <div
                      v-if="expandedIds.has(entry.id)"
                      class="mt-2 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3 py-2 text-[11px] text-gray-600 dark:text-dark-300"
                    >
                      <div
                        v-for="row in buildDetailRows(entry)"
                        :key="row.label"
                        class="flex items-center justify-between gap-3 py-0.5"
                      >
                        <span class="text-gray-500 dark:text-dark-400">{{ row.label }}</span>
                        <span class="vsve-mono-num font-mono text-gray-900 dark:text-dark-100">
                          <template v-if="row.oldText && row.newText && row.oldText !== row.newText">
                            <span class="text-gray-400 line-through dark:text-dark-500">{{ row.oldText }}</span>
                            <span class="mx-1 text-gray-400">&rarr;</span>
                            <span class="font-medium">{{ row.newText }}</span>
                          </template>
                          <template v-else>
                            {{ row.newText || row.oldText }}
                          </template>
                        </span>
                      </div>
                    </div>
                  </div>

                  <!-- Admin-only Single Record Delete Action -->
                  <button
                    v-if="canDelete"
                    type="button"
                    class="mt-0.5 inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg text-gray-400 opacity-70 transition-all hover:bg-red-50 hover:text-red-600 focus-visible:opacity-100 group-hover:opacity-100 disabled:cursor-not-allowed disabled:opacity-40 dark:text-dark-400 dark:hover:bg-red-950/40 dark:hover:text-red-400"
                    :disabled="deletingId === entry.id"
                    :title="t('siteChanges.cleanup.deleteSingle')"
                    :aria-label="t('siteChanges.cleanup.deleteSingle')"
                    @click="emit('delete', entry)"
                  >
                    <Icon name="trash" size="xs" />
                  </button>
                </div>
              </div>
            </div>
          </article>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import ModelIcon from '@/components/common/ModelIcon.vue'
import type { GroupPlatform } from '@/types'
import { formatUsdPrice } from '@/components/modelPlaza/catalogUtils'
import type { SiteChangePricingSnapshot, SiteModelChange } from '@/api/siteChanges'

const props = withDefaults(
  defineProps<{
    items: SiteModelChange[]
    loading?: boolean
    compact?: boolean
    hasFilter?: boolean
    canDelete?: boolean
    deletingId?: number | null
  }>(),
  {
    loading: false,
    compact: false,
    hasFilter: false,
    canDelete: false,
    deletingId: null,
  }
)

const emit = defineEmits<{
  delete: [item: SiteModelChange]
}>()

const { t } = useI18n()
const copiedModel = ref<string | null>(null)
const expandedIds = reactive(new Set<number>())
let copyTimer: ReturnType<typeof setTimeout> | null = null

interface GroupCard {
  key: string
  groupId: number
  groupName: string
  platform: GroupPlatform
  timeLabel: string
  entries: SiteModelChange[]
}

interface DaySection {
  dateKey: string
  dateLabel: string
  cards: GroupCard[]
}

function toLocalDateKey(d: Date): string {
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function formatDayHeading(dateKey: string): string {
  const now = new Date()
  const todayKey = toLocalDateKey(now)
  if (dateKey === todayKey) return t('siteChanges.today')
  const yesterday = new Date(now)
  yesterday.setDate(now.getDate() - 1)
  if (dateKey === toLocalDateKey(yesterday)) return t('siteChanges.yesterday')
  return dateKey
}

function formatTimeHM(d: Date): string {
  return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
}

const daySections = computed<DaySection[]>(() => {
  const sections: DaySection[] = []
  const dayMap = new Map<string, { section: DaySection; cardMap: Map<string, GroupCard> }>()

  for (const item of props.items) {
    const dt = new Date(item.occurred_at)
    const dateKey = Number.isNaN(dt.getTime()) ? 'unknown' : toLocalDateKey(dt)
    const timeLabel = Number.isNaN(dt.getTime()) ? '' : formatTimeHM(dt)

    let dayBucket = dayMap.get(dateKey)
    if (!dayBucket) {
      const section: DaySection = {
        dateKey,
        dateLabel: dateKey === 'unknown' ? '' : formatDayHeading(dateKey),
        cards: [],
      }
      dayBucket = { section, cardMap: new Map() }
      dayMap.set(dateKey, dayBucket)
      sections.push(section)
    }

    const cardKey = `${item.batch_id}:${item.group_id}`
    let card = dayBucket.cardMap.get(cardKey)
    if (!card) {
      card = {
        key: cardKey,
        groupId: item.group_id,
        groupName: item.group_name,
        platform: item.group_platform as GroupPlatform,
        timeLabel,
        entries: [],
      }
      dayBucket.cardMap.set(cardKey, card)
      dayBucket.section.cards.push(card)
    }
    card.entries.push(item)
  }

  return sections
})

function changeTypeLabel(type: SiteModelChange['change_type']): string {
  switch (type) {
    case 'added':
      return t('siteChanges.types.added')
    case 'removed':
      return t('siteChanges.types.removed')
    default:
      return t('siteChanges.types.priceChanged')
  }
}

function changeTypeTextClass(type: SiteModelChange['change_type']): string {
  switch (type) {
    case 'added':
      return 'text-emerald-600 dark:text-emerald-400'
    case 'removed':
      return 'text-gray-400 dark:text-dark-400'
    default:
      return 'text-amber-600 dark:text-amber-400'
  }
}

function formatPricingSummary(
  pricing: SiteChangePricingSnapshot | null | undefined,
  fallbackBillingMode: string
): string {
  if (!pricing) return t('siteChanges.pricing.unavailable')
  const mode = pricing.billing_mode || fallbackBillingMode

  // Image per-sheet pricing (may have 1K/2K/4K tiers)
  if (mode === 'image') {
    const tieredPerCall = (pricing.tiers || []).filter((tier) => tier.per_request != null)
    if (tieredPerCall.length > 1) {
      return tieredPerCall
        .slice(0, 3)
        .map(
          (tier) =>
            `${tier.label} ${formatUsdPrice(tier.per_request ?? null, '1m', true)}${t('siteChanges.pricing.perImageUnit')}`
        )
        .join(' · ')
    }
    if (pricing.per_request != null) {
      return `${t('siteChanges.pricing.pricePrefix')} ${formatUsdPrice(pricing.per_request, '1m', true)}${t('siteChanges.pricing.perImageUnit')}`
    }
  }

  // Per-request pricing
  if (mode === 'per_request' && pricing.per_request != null) {
    return `${t('siteChanges.pricing.pricePrefix')} ${formatUsdPrice(pricing.per_request, '1m', true)}${t('siteChanges.pricing.perCallUnit')}`
  }

  // Token pricing (USD / 1M tokens)
  const parts: string[] = []
  if (pricing.input != null) {
    parts.push(`${t('siteChanges.pricing.input')} ${formatUsdPrice(pricing.input, '1m')}`)
  }
  if (pricing.output != null) {
    parts.push(`${t('siteChanges.pricing.output')} ${formatUsdPrice(pricing.output, '1m')}`)
  }
  if (parts.length > 0) {
    return `${parts.join(' · ')} / 1M`
  }
  if (pricing.per_request != null) {
    return `${t('siteChanges.pricing.pricePrefix')} ${formatUsdPrice(pricing.per_request, '1m', true)}${t('siteChanges.pricing.perCallUnit')}`
  }
  return t('siteChanges.pricing.unavailable')
}

interface DetailRow {
  label: string
  oldText: string
  newText: string
}

function buildDetailRows(entry: SiteModelChange): DetailRow[] {
  const oldP = entry.old_pricing
  const newP = entry.new_pricing
  const mode = (newP?.billing_mode || oldP?.billing_mode || entry.billing_mode || 'token')
  const rows: DetailRow[] = []

  const pushTokenRow = (label: string, oldVal?: number | null, newVal?: number | null) => {
    if (oldVal == null && newVal == null) return
    rows.push({
      label,
      oldText: oldVal != null ? `${formatUsdPrice(oldVal, '1m')} / 1M` : '',
      newText: newVal != null ? `${formatUsdPrice(newVal, '1m')} / 1M` : '',
    })
  }

  if (mode === 'image' || mode === 'per_request') {
    const unit = mode === 'image' ? t('siteChanges.pricing.perImageUnit') : t('siteChanges.pricing.perCallUnit')
    if (oldP?.per_request != null || newP?.per_request != null) {
      rows.push({
        label: t('siteChanges.pricing.pricePrefix'),
        oldText: oldP?.per_request != null ? `${formatUsdPrice(oldP.per_request, '1m', true)}${unit}` : '',
        newText: newP?.per_request != null ? `${formatUsdPrice(newP.per_request, '1m', true)}${unit}` : '',
      })
    }
    const tierLabels = new Set<string>()
    for (const tier of oldP?.tiers || []) tierLabels.add(tier.label)
    for (const tier of newP?.tiers || []) tierLabels.add(tier.label)
    for (const label of tierLabels) {
      const ot = oldP?.tiers?.find((item) => item.label === label)
      const nt = newP?.tiers?.find((item) => item.label === label)
      if (ot?.per_request != null || nt?.per_request != null) {
        rows.push({
          label,
          oldText: ot?.per_request != null ? `${formatUsdPrice(ot.per_request, '1m', true)}${unit}` : '',
          newText: nt?.per_request != null ? `${formatUsdPrice(nt.per_request, '1m', true)}${unit}` : '',
        })
      }
    }
  } else {
    pushTokenRow(t('siteChanges.pricing.input'), oldP?.input, newP?.input)
    pushTokenRow(t('siteChanges.pricing.output'), oldP?.output, newP?.output)
    pushTokenRow(t('siteChanges.pricing.cacheRead'), oldP?.cache_read, newP?.cache_read)
    pushTokenRow(t('siteChanges.pricing.cacheWrite'), oldP?.cache_write, newP?.cache_write)
  }

  return rows
}

function hasDetailBreakdown(entry: SiteModelChange): boolean {
  return buildDetailRows(entry).length > 1
}

function toggleDetail(id: number): void {
  if (expandedIds.has(id)) {
    expandedIds.delete(id)
  } else {
    expandedIds.add(id)
  }
}

async function copyModelName(name: string): Promise<void> {
  try {
    await navigator.clipboard.writeText(name)
    copiedModel.value = name
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      copiedModel.value = null
    }, 1500)
  } catch {
    // ignore clipboard errors
  }
}
</script>
