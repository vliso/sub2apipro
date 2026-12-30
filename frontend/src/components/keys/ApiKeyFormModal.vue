<template>
  <BaseDialog
    :show="show"
    :title="isEdit ? t('keys.editKey') : t('keys.createModalTitle')"
    width="normal"
    @close="emit('close')"
  >
    <template #header="{ titleId }">
      <div class="flex items-start gap-3">
        <div
          class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] text-gray-800 dark:text-dark-100"
          aria-hidden="true"
        >
          <Icon name="key" size="sm" />
        </div>
        <div class="min-w-0">
          <h3 :id="titleId" class="text-[15px] font-semibold leading-5 text-gray-950 dark:text-white">
            {{ isEdit ? t('keys.editKey') : t('keys.createModalTitle') }}
          </h3>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
            {{ isEdit ? t('keys.editModalSubtitle') : t('keys.createModalSubtitle') }}
          </p>
        </div>
      </div>
    </template>

    <form id="key-form" class="divide-y divide-[var(--vsve-kumo-hairline)]" @submit.prevent="handleFormSubmit">
      <!-- 1. Name -->
      <div class="pb-4">
        <label class="mb-1.5 block text-xs font-semibold text-gray-900 dark:text-white" for="key-form-name-input">
          {{ t('keys.nameLabel') }}
        </label>
        <input
          id="key-form-name-input"
          ref="nameInputRef"
          v-model="localForm.name"
          type="text"
          required
          maxlength="100"
          class="input h-10 text-sm"
          :placeholder="t('keys.namePlaceholder')"
          data-tour="key-form-name"
        />
      </div>

      <!-- 2. Spending Limit -->
      <div class="py-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="min-w-0">
            <span class="block text-xs font-semibold text-gray-900 dark:text-white">
              {{ t('keys.spendingLimit') }}
            </span>
            <p class="mt-0.5 text-[11px] text-gray-500 dark:text-dark-400">
              {{ localForm.enableQuota ? t('keys.spendingLimitSetHint') : t('keys.spendingLimitUnlimitedHint') }}
            </p>
          </div>
          <div
            class="inline-flex shrink-0 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] p-0.5 text-xs"
            role="radiogroup"
            :aria-label="t('keys.spendingLimit')"
          >
            <button
              type="button"
              role="radio"
              :aria-checked="!localForm.enableQuota"
              data-test="quota-mode-unlimited"
              :class="segmentButtonClass(!localForm.enableQuota)"
              @click="setQuotaMode(false)"
            >
              {{ t('keys.unlimited') }}
            </button>
            <button
              type="button"
              role="radio"
              :aria-checked="localForm.enableQuota"
              data-test="quota-mode-limited"
              :class="segmentButtonClass(localForm.enableQuota)"
              @click="setQuotaMode(true)"
            >
              {{ t('keys.setLimit') }}
            </button>
          </div>
        </div>

        <div v-if="localForm.enableQuota" class="mt-3 space-y-2.5">
          <div class="relative">
            <span
              class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 font-mono text-sm font-medium text-gray-500 dark:text-dark-400"
            >
              {{ currencyOption.symbol }}
            </span>
            <input
              v-model.number="localForm.quotaDisplay"
              type="number"
              :step="currencyOption.zeroDecimalDisplay ? '1' : '0.01'"
              min="0"
              class="input h-9 pl-8 font-mono text-sm"
              :placeholder="String(quotaPresets[1])"
              data-test="quota-amount-input"
              @input="dirtyFlags.quota = true"
            />
          </div>

          <div class="flex flex-wrap items-center gap-1.5">
            <button
              v-for="preset in quotaPresets"
              :key="preset"
              type="button"
              :class="[
                'vsve-mono-num rounded-lg border px-2.5 py-1 font-mono text-xs font-medium transition-colors',
                localForm.quotaDisplay === preset
                  ? 'border-gray-950 bg-gray-950 text-white dark:border-white dark:bg-white dark:text-gray-950'
                  : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 hover:border-gray-400 hover:text-gray-950 dark:text-dark-300 dark:hover:text-white'
              ]"
              @click="selectQuotaPreset(preset)"
            >
              {{ currencyOption.symbol }}{{ preset }}
            </button>
          </div>

          <!-- Edit mode quota usage bar -->
          <div
            v-if="isEdit && editingKey && editingKey.quota > 0"
            class="flex items-center justify-between gap-2 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3 py-2 text-xs"
          >
            <div class="vsve-mono-num">
              <span class="text-gray-500 dark:text-dark-400">{{ t('keys.quotaUsed') }}: </span>
              <span class="font-medium text-gray-950 dark:text-white">
                {{ formatSiteCost(editingKey.quota_used || 0, 4) }}
              </span>
              <span class="mx-1 text-gray-400">/</span>
              <span class="text-gray-500 dark:text-dark-400">
                {{ formatSiteMoney(editingKey.quota || 0, 2) }}
              </span>
            </div>
            <button
              type="button"
              class="rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2 py-0.5 text-[11px] font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] dark:text-dark-200"
              :title="t('keys.resetQuotaUsed')"
              data-test="reset-quota-btn"
              @click="emit('reset-quota')"
            >
              {{ t('keys.reset') }}
            </button>
          </div>
        </div>
      </div>

      <!-- 3. Expiration -->
      <div class="py-4">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="min-w-0">
            <span class="block text-xs font-semibold text-gray-900 dark:text-white">
              {{ t('keys.expiration') }}
            </span>
            <p
              v-if="isEdit && editingKey?.expires_at"
              class="mt-0.5 text-[11px] text-gray-500 dark:text-dark-400"
            >
              {{ t('keys.currentExpiration') }}: {{ formatDisplayDateTime(editingKey.expires_at) }}
            </p>
          </div>

          <div
            class="inline-flex flex-wrap rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] p-0.5 text-xs"
            role="radiogroup"
            :aria-label="t('keys.expiration')"
          >
            <button
              v-for="opt in expiryOptions"
              :key="opt.value"
              type="button"
              role="radio"
              :aria-checked="localForm.expiryMode === opt.value"
              :data-test="`expiry-mode-${opt.value}`"
              :class="segmentButtonClass(localForm.expiryMode === opt.value)"
              @click="selectExpiryMode(opt.value)"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>

        <div v-if="localForm.expiryMode === 'custom'" class="mt-3">
          <input
            v-model="localForm.expirationDate"
            type="datetime-local"
            :min="minExpiryLocal"
            class="input h-9 font-mono text-xs sm:text-sm"
            :class="{ 'border-red-500 dark:border-red-500': customExpiryError }"
            data-test="expiry-custom-input"
          />
          <p v-if="customExpiryError" class="mt-1 text-[11px] text-red-500" data-test="expiry-error">
            {{ customExpiryError }}
          </p>
          <p v-else class="mt-1 text-[11px] text-gray-500 dark:text-dark-400">
            {{ t('keys.expirationDateHint') }}
          </p>
        </div>
      </div>

      <!-- 4. Collapsible Advanced Settings -->
      <div class="pt-4">
        <button
          type="button"
          class="flex w-full items-center justify-between gap-3 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-3.5 py-2.5 text-left transition-colors hover:bg-[var(--vsve-kumo-elevated)]"
          :class="{ 'border-gray-950/60 dark:border-white/50': advancedExpanded }"
          :aria-expanded="advancedExpanded"
          data-test="toggle-advanced-settings"
          @click="advancedExpanded = !advancedExpanded"
        >
          <span class="flex items-center gap-2 text-xs font-semibold text-gray-900 dark:text-white">
            <Icon name="filter" size="xs" class="text-gray-500 dark:text-dark-400" />
            <span>{{ t('keys.advancedSettings') }}</span>
          </span>
          <span class="flex min-w-0 items-center gap-1.5 text-[11px] text-gray-500 dark:text-dark-400">
            <PlatformIcon v-if="selectedGroupMeta && !advancedExpanded" :platform="selectedGroupMeta.platform" size="sm" branded />
            <span class="truncate">{{ advancedSummaryText }}</span>
            <Icon
              name="chevronDown"
              size="xs"
              class="shrink-0 transition-transform duration-150"
              :class="{ 'rotate-180': advancedExpanded }"
            />
          </span>
        </button>

        <div v-if="advancedExpanded" class="mt-3.5 space-y-5">
          <!-- 4a. Notes (Optional) -->
          <div>
            <div class="mb-1.5 flex items-center gap-1.5">
              <label class="text-xs font-semibold text-gray-900 dark:text-white" for="key-form-notes-input">
                {{ t('keys.notesLabel') }}
              </label>
              <span class="text-[11px] text-gray-400 dark:text-dark-400">{{ t('common.optional') }}</span>
            </div>
            <textarea
              id="key-form-notes-input"
              v-model="localForm.notes"
              rows="2"
              maxlength="500"
              class="input text-xs sm:text-sm"
              :placeholder="t('keys.notesPlaceholder')"
              data-test="key-notes-input"
            />
          </div>

          <!-- 4b. Group & Routing -->
          <ApiKeyGroupPicker
            v-model="localForm.groupId"
            :groups="groups"
            :user-group-rates="userGroupRates"
            :fallback-group="editingKey?.group ?? null"
          />

          <!-- 4c. Status (Edit Mode Only) -->
          <div
            v-if="isEdit"
            class="flex items-center justify-between gap-3 border-t border-[var(--vsve-kumo-hairline)] pt-4"
          >
            <div>
              <span class="block text-xs font-semibold text-gray-900 dark:text-white">
                {{ t('keys.statusLabel') }}
              </span>
            </div>
            <div class="inline-flex rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] p-0.5 text-xs">
              <button
                type="button"
                data-test="key-status-active"
                :class="segmentButtonClass(localForm.status === 'active')"
                @click="localForm.status = 'active'"
              >
                {{ t('common.active') }}
              </button>
              <button
                type="button"
                data-test="key-status-inactive"
                :class="segmentButtonClass(localForm.status === 'inactive')"
                @click="localForm.status = 'inactive'"
              >
                {{ t('common.inactive') }}
              </button>
            </div>
          </div>

          <!-- 4d. Rate Limits (5h / 1d / 7d) -->
          <div class="space-y-3 border-t border-[var(--vsve-kumo-hairline)] pt-4">
            <div class="flex items-center justify-between gap-3">
              <div class="min-w-0">
                <span class="block text-xs font-semibold text-gray-900 dark:text-white">
                  {{ t('keys.rateLimitSection') }}
                </span>
                <p class="mt-0.5 text-[11px] text-gray-500 dark:text-dark-400">
                  {{ t('keys.rateLimitHint') }}
                </p>
              </div>
              <Toggle v-model="localForm.enableRateLimit" size="sm" monochrome />
            </div>

            <div v-if="localForm.enableRateLimit" class="grid grid-cols-1 gap-2.5 sm:grid-cols-3">
              <div>
                <label class="mb-1 block text-[11px] font-medium text-gray-600 dark:text-dark-300">
                  {{ t('keys.rateLimit5h') }}
                </label>
                <div class="relative">
                  <span class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 font-mono text-xs text-gray-400">
                    {{ currencyOption.symbol }}
                  </span>
                  <input
                    v-model.number="localForm.rateLimit5hDisplay"
                    type="number"
                    step="0.01"
                    min="0"
                    class="input h-[34px] pl-7 font-mono text-xs"
                    placeholder="0"
                    @input="dirtyFlags.rateLimit5h = true"
                  />
                </div>
              </div>
              <div>
                <label class="mb-1 block text-[11px] font-medium text-gray-600 dark:text-dark-300">
                  {{ t('keys.rateLimit1d') }}
                </label>
                <div class="relative">
                  <span class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 font-mono text-xs text-gray-400">
                    {{ currencyOption.symbol }}
                  </span>
                  <input
                    v-model.number="localForm.rateLimit1dDisplay"
                    type="number"
                    step="0.01"
                    min="0"
                    class="input h-[34px] pl-7 font-mono text-xs"
                    placeholder="0"
                    @input="dirtyFlags.rateLimit1d = true"
                  />
                </div>
              </div>
              <div>
                <label class="mb-1 block text-[11px] font-medium text-gray-600 dark:text-dark-300">
                  {{ t('keys.rateLimit7d') }}
                </label>
                <div class="relative">
                  <span class="pointer-events-none absolute left-2.5 top-1/2 -translate-y-1/2 font-mono text-xs text-gray-400">
                    {{ currencyOption.symbol }}
                  </span>
                  <input
                    v-model.number="localForm.rateLimit7dDisplay"
                    type="number"
                    step="0.01"
                    min="0"
                    class="input h-[34px] pl-7 font-mono text-xs"
                    placeholder="0"
                    @input="dirtyFlags.rateLimit7d = true"
                  />
                </div>
              </div>
            </div>

            <div
              v-if="
                localForm.enableRateLimit &&
                isEdit &&
                editingKey &&
                (editingKey.rate_limit_5h > 0 || editingKey.rate_limit_1d > 0 || editingKey.rate_limit_7d > 0)
              "
              class="flex items-center justify-between gap-2 rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3 py-2 text-[11px] text-gray-600 dark:text-dark-300"
            >
              <span class="vsve-mono-num">
                5h {{ formatSiteMoney(editingKey.usage_5h || 0, 2) }} · 1d {{ formatSiteMoney(editingKey.usage_1d || 0, 2) }} · 7d {{ formatSiteMoney(editingKey.usage_7d || 0, 2) }}
              </span>
              <button
                type="button"
                class="shrink-0 rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2 py-0.5 text-[11px] font-medium text-gray-700 hover:bg-[var(--vsve-kumo-recessed)] dark:text-dark-200"
                @click="emit('reset-rate-limit')"
              >
                {{ t('keys.resetUsage') }}
              </button>
            </div>
          </div>

          <!-- 4e. Security & Custom Key -->
          <div class="space-y-3 border-t border-[var(--vsve-kumo-hairline)] pt-4">
            <span class="block text-xs font-semibold text-gray-900 dark:text-white">
              {{ t('keys.securityAndCustom') }}
            </span>

            <!-- IP Restriction Toggle -->
            <div class="flex items-center justify-between gap-3">
              <div class="min-w-0">
                <span class="block text-xs font-medium text-gray-800 dark:text-dark-200">
                  {{ t('keys.ipRestriction') }}
                </span>
                <p class="mt-0.5 text-[11px] text-gray-500 dark:text-dark-400">
                  {{ t('keys.ipWhitelistHint') }}
                </p>
              </div>
              <Toggle v-model="localForm.enableIpRestriction" size="sm" monochrome />
            </div>

            <div v-if="localForm.enableIpRestriction" class="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <div>
                <label class="mb-1 block text-[11px] font-medium text-gray-600 dark:text-dark-300">
                  {{ t('keys.ipWhitelist') }}
                </label>
                <textarea
                  v-model="localForm.ipWhitelist"
                  rows="3"
                  class="input font-mono text-xs"
                  :placeholder="t('keys.ipWhitelistPlaceholder')"
                />
              </div>
              <div>
                <label class="mb-1 block text-[11px] font-medium text-gray-600 dark:text-dark-300">
                  {{ t('keys.ipBlacklist') }}
                </label>
                <textarea
                  v-model="localForm.ipBlacklist"
                  rows="3"
                  class="input font-mono text-xs"
                  :placeholder="t('keys.ipBlacklistPlaceholder')"
                />
              </div>
            </div>

            <!-- Custom Key Toggle (Create Mode Only) -->
            <div v-if="!isEdit" class="space-y-2 pt-1">
              <div class="flex items-center justify-between gap-3">
                <div class="min-w-0">
                  <span class="block text-xs font-medium text-gray-800 dark:text-dark-200">
                    {{ t('keys.customKeyLabel') }}
                  </span>
                  <p class="mt-0.5 text-[11px] text-gray-500 dark:text-dark-400">
                    {{ t('keys.customKeyHint') }}
                  </p>
                </div>
                <Toggle v-model="localForm.useCustomKey" size="sm" monochrome />
              </div>
              <div v-if="localForm.useCustomKey">
                <input
                  v-model="localForm.customKey"
                  type="text"
                  class="input h-9 font-mono text-xs"
                  :class="{ 'border-red-500 dark:border-red-500': customKeyError }"
                  :placeholder="t('keys.customKeyPlaceholder')"
                />
                <p v-if="customKeyError" class="mt-1 text-xs text-red-500">{{ customKeyError }}</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </form>

    <template #footer>
      <div class="flex w-full flex-wrap items-center justify-between gap-3">
        <!-- Live Summary -->
        <div
          class="vsve-mono-num flex min-w-0 items-center gap-1.5 text-xs text-gray-500 dark:text-dark-400"
          data-test="key-form-live-summary"
        >
          <Icon name="lock" size="xs" class="shrink-0 text-gray-400 dark:text-dark-500" />
          <span class="truncate">{{ footerLiveSummary }}</span>
        </div>

        <div class="flex shrink-0 items-center gap-2">
          <button type="button" class="btn btn-secondary" @click="emit('close')">
            {{ t('common.cancel') }}
          </button>
          <button
            form="key-form"
            type="submit"
            :disabled="submitting || !canSubmit"
            class="btn btn-primary disabled:opacity-45"
            data-tour="key-form-submit"
          >
            <Icon v-if="submitting" name="refresh" size="xs" class="mr-1.5 animate-spin" />
            {{
              submitting
                ? t('keys.saving')
                : isEdit
                  ? t('common.save')
                  : t('keys.createKey')
            }}
          </button>
        </div>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, nextTick, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import Toggle from '@/components/common/Toggle.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import ApiKeyGroupPicker from './ApiKeyGroupPicker.vue'
import {
  convertUsdToSiteCurrency,
  formatSiteCost,
  formatSiteMoney,
  getActiveSiteCurrencyOption,
  getActiveSiteCurrencyRate,
} from '@/composables/useSiteCurrency'
import type { ApiKey, Group } from '@/types'

export type ExpiryMode = 'never' | '7' | '30' | '90' | 'custom'

export interface ApiKeyFormSubmitPayload {
  isEdit: boolean
  name: string
  notes: string
  groupId: number | null
  status: 'active' | 'inactive'
  customKey?: string
  ipWhitelist: string[]
  ipBlacklist: string[]
  quotaUsd: number
  expiresInDays?: number
  expiresAt?: string
  rateLimit5hUsd: number
  rateLimit1dUsd: number
  rateLimit7dUsd: number
}

const props = defineProps<{
  show: boolean
  editingKey: ApiKey | null
  groups: Group[]
  userGroupRates: Record<number, number>
  submitting: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'submit', payload: ApiKeyFormSubmitPayload): void
  (e: 'reset-quota'): void
  (e: 'reset-rate-limit'): void
}>()

const { t } = useI18n()

const nameInputRef = ref<HTMLInputElement | null>(null)
const advancedExpanded = ref(false)
const minExpiryLocal = ref('')

const isEdit = computed(() => props.editingKey !== null)

const currencyOption = computed(() => getActiveSiteCurrencyOption())
const currencyRate = computed(() => getActiveSiteCurrencyRate())

const quotaPresets = computed<number[]>(() => {
  const code = currencyOption.value.code
  if (code === 'JPY' || code === 'KRW') return [1000, 5000, 10000, 50000]
  if (code === 'VND') return [50000, 200000, 500000, 1000000]
  if (code === 'CNY' || code === 'HKD' || code === 'TWD' || code === 'RUB') return [10, 50, 100, 500]
  return [1, 10, 50, 100]
})

const localForm = reactive({
  name: '',
  notes: '',
  groupId: null as number | null,
  status: 'active' as 'active' | 'inactive',
  enableQuota: false,
  quotaDisplay: null as number | null,
  expiryMode: 'never' as ExpiryMode,
  expirationDate: '',
  enableRateLimit: false,
  rateLimit5hDisplay: null as number | null,
  rateLimit1dDisplay: null as number | null,
  rateLimit7dDisplay: null as number | null,
  enableIpRestriction: false,
  ipWhitelist: '',
  ipBlacklist: '',
  useCustomKey: false,
  customKey: '',
})

const expiryOptions = computed(() => [
  { value: 'never' as ExpiryMode, label: t('keys.expiryNever') },
  { value: '7' as ExpiryMode, label: t('keys.expiryDaysShort', { days: 7 }) },
  { value: '30' as ExpiryMode, label: t('keys.expiryDaysShort', { days: 30 }) },
  { value: '90' as ExpiryMode, label: t('keys.expiryDaysShort', { days: 90 }) },
  { value: 'custom' as ExpiryMode, label: t('keys.expiryCustomShort') },
])

function pickDefaultGroupId(groups: Group[]): number | null {
  if (!groups.length) return null
  const composite = groups.find((g) => g.platform === 'composite')
  return composite ? composite.id : groups[0].id
}

function formatDateTimeLocal(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function formatDisplayDateTime(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function roundDisplayFromUsd(usd: number): number | null {
  if (!usd || usd <= 0) return null
  const converted = convertUsdToSiteCurrency(usd)
  return currencyOption.value.zeroDecimalDisplay
    ? Math.round(converted)
    : Math.round(converted * 100) / 100
}

function toUsdFromDisplay(displayVal: number | null): number {
  if (displayVal == null || !Number.isFinite(displayVal) || displayVal <= 0) return 0
  const rate = currencyRate.value || 1
  return Math.round((displayVal / rate) * 1e6) / 1e6
}

const dirtyFlags = reactive({
  quota: false,
  rateLimit5h: false,
  rateLimit1d: false,
  rateLimit7d: false,
})

function refreshMinExpiry() {
  minExpiryLocal.value = formatDateTimeLocal(new Date(Date.now() + 60_000).toISOString())
}

const customExpiryError = computed(() => {
  if (localForm.expiryMode !== 'custom' || !localForm.expirationDate) return ''
  // In edit mode, allow leaving an untouched historical expiration unchanged if not creating a new key
  if (
    isEdit.value &&
    props.editingKey?.expires_at &&
    localForm.expirationDate === formatDateTimeLocal(props.editingKey.expires_at)
  ) {
    return ''
  }
  const ts = new Date(localForm.expirationDate).getTime()
  if (Number.isNaN(ts) || ts <= Date.now()) {
    return t('keys.expiryMustBeFuture')
  }
  return ''
})

function resetForm() {
  refreshMinExpiry()
  dirtyFlags.quota = false
  dirtyFlags.rateLimit5h = false
  dirtyFlags.rateLimit1d = false
  dirtyFlags.rateLimit7d = false
  const key = props.editingKey
  if (key) {
    const hasIP = (key.ip_whitelist?.length ?? 0) > 0 || (key.ip_blacklist?.length ?? 0) > 0
    const hasRL = (key.rate_limit_5h ?? 0) > 0 || (key.rate_limit_1d ?? 0) > 0 || (key.rate_limit_7d ?? 0) > 0
    localForm.name = key.name || ''
    localForm.notes = key.notes || ''
    // Preserve original group_id (even null or revoked exclusive group) so editing other fields never mutates or blocks save.
    localForm.groupId = key.group_id ?? null
    localForm.status = key.status === 'active' ? 'active' : 'inactive'
    localForm.enableQuota = (key.quota ?? 0) > 0
    localForm.quotaDisplay = roundDisplayFromUsd(key.quota ?? 0)
    localForm.expiryMode = key.expires_at ? 'custom' : 'never'
    localForm.expirationDate = key.expires_at ? formatDateTimeLocal(key.expires_at) : ''
    localForm.enableRateLimit = hasRL
    localForm.rateLimit5hDisplay = roundDisplayFromUsd(key.rate_limit_5h ?? 0)
    localForm.rateLimit1dDisplay = roundDisplayFromUsd(key.rate_limit_1d ?? 0)
    localForm.rateLimit7dDisplay = roundDisplayFromUsd(key.rate_limit_7d ?? 0)
    localForm.enableIpRestriction = hasIP
    localForm.ipWhitelist = (key.ip_whitelist || []).join('\n')
    localForm.ipBlacklist = (key.ip_blacklist || []).join('\n')
    localForm.useCustomKey = false
    localForm.customKey = ''
    advancedExpanded.value = false
  } else {
    localForm.name = ''
    localForm.notes = ''
    localForm.groupId = pickDefaultGroupId(props.groups)
    localForm.status = 'active'
    localForm.enableQuota = false
    localForm.quotaDisplay = quotaPresets.value[1]
    localForm.expiryMode = 'never'
    localForm.expirationDate = ''
    localForm.enableRateLimit = false
    localForm.rateLimit5hDisplay = null
    localForm.rateLimit1dDisplay = null
    localForm.rateLimit7dDisplay = null
    localForm.enableIpRestriction = false
    localForm.ipWhitelist = ''
    localForm.ipBlacklist = ''
    localForm.useCustomKey = false
    localForm.customKey = ''
    advancedExpanded.value = false
  }
}

watch(
  () => [props.show, props.editingKey?.id] as const,
  ([visible]) => {
    if (visible) {
      resetForm()
      void nextTick(() => {
        nameInputRef.value?.focus()
      })
    }
  },
  { immediate: true }
)

watch(
  () => props.groups,
  (groups) => {
    if (props.show && !isEdit.value && localForm.groupId === null && groups.length > 0) {
      localForm.groupId = pickDefaultGroupId(groups)
    }
  }
)

// Rescale visible currency amounts when the user switches display currency while the modal is open.
watch(currencyRate, (newRate, oldRate) => {
  if (!props.show || !oldRate || !newRate || newRate === oldRate) return
  const rescale = (val: number | null): number | null => {
    if (val == null || !Number.isFinite(val) || val <= 0) return val
    const next = (val / oldRate) * newRate
    return currencyOption.value.zeroDecimalDisplay ? Math.round(next) : Math.round(next * 100) / 100
  }
  localForm.quotaDisplay = rescale(localForm.quotaDisplay)
  localForm.rateLimit5hDisplay = rescale(localForm.rateLimit5hDisplay)
  localForm.rateLimit1dDisplay = rescale(localForm.rateLimit1dDisplay)
  localForm.rateLimit7dDisplay = rescale(localForm.rateLimit7dDisplay)
})

// Sync form status when an edit-time quota reset reactivates a quota_exhausted key without clobbering unsaved edits
watch(
  () => props.editingKey?.status,
  (newStatus, oldStatus) => {
    if (!props.show || !newStatus || newStatus === oldStatus) return
    localForm.status = newStatus === 'active' ? 'active' : 'inactive'
  }
)

const selectedGroupMeta = computed(() => {
  const fromAvailable = props.groups.find((g) => g.id === localForm.groupId)
  if (fromAvailable) return fromAvailable
  if (props.editingKey?.group && props.editingKey.group.id === localForm.groupId) {
    return props.editingKey.group
  }
  return null
})

function formatRateBadge(group: Group): string {
  const effective = props.userGroupRates[group.id] ?? group.rate_multiplier ?? 1
  return `${Number(effective.toFixed(2))}x`
}

const customKeyError = computed(() => {
  if (!localForm.useCustomKey || !localForm.customKey) return ''
  const key = localForm.customKey.trim()
  if (key.length < 16) return t('keys.customKeyTooShort')
  if (!/^[a-zA-Z0-9_-]+$/.test(key)) return t('keys.customKeyInvalidChars')
  return ''
})

const customAdvancedCount = computed(() => {
  let count = 0
  if (localForm.notes.trim()) count++
  if (localForm.enableRateLimit) count++
  if (localForm.enableIpRestriction) count++
  if (!isEdit.value && localForm.useCustomKey) count++
  return count
})

const advancedSummaryText = computed(() => {
  const parts: string[] = []
  if (selectedGroupMeta.value) {
    parts.push(`${selectedGroupMeta.value.name} · ${formatRateBadge(selectedGroupMeta.value)}`)
  }
  if (customAdvancedCount.value > 0) {
    parts.push(t('keys.advancedCustomizedCount', { count: customAdvancedCount.value }))
  }
  return parts.join(' · ') || t('keys.selectGroup')
})

const footerLiveSummary = computed(() => {
  const parts: string[] = []
  if (localForm.enableQuota && localForm.quotaDisplay && localForm.quotaDisplay > 0) {
    const decimals = currencyOption.value.zeroDecimalDisplay ? 0 : 2
    parts.push(`${currencyOption.value.symbol}${Number(localForm.quotaDisplay).toFixed(decimals)}`)
  } else {
    parts.push(t('keys.unlimited'))
  }

  if (localForm.expiryMode === 'never') {
    parts.push(t('keys.noExpiration'))
  } else if (localForm.expiryMode === 'custom') {
    if (localForm.expirationDate) {
      parts.push(localForm.expirationDate.replace('T', ' '))
    } else {
      parts.push(t('keys.expiryCustomShort'))
    }
  } else {
    parts.push(t('keys.expiryDaysShort', { days: Number(localForm.expiryMode) }))
  }

  if (localForm.enableIpRestriction) {
    parts.push(t('keys.ipSummaryTag'))
  }
  return parts.join(' · ')
})

const canSubmit = computed(() => {
  if (!localForm.name.trim()) return false
  if (!isEdit.value && localForm.groupId === null) return false
  if (customExpiryError.value) return false
  if (!isEdit.value && localForm.useCustomKey && (!localForm.customKey.trim() || !!customKeyError.value)) {
    return false
  }
  return true
})

function setQuotaMode(limited: boolean) {
  localForm.enableQuota = limited
  dirtyFlags.quota = true
  if (limited && (!localForm.quotaDisplay || localForm.quotaDisplay <= 0)) {
    localForm.quotaDisplay = quotaPresets.value[1]
  }
}

function selectQuotaPreset(preset: number) {
  localForm.quotaDisplay = preset
  dirtyFlags.quota = true
}

function selectExpiryMode(mode: ExpiryMode) {
  localForm.expiryMode = mode
  if (mode === 'custom') {
    refreshMinExpiry()
    if (!localForm.expirationDate) {
      const dt = new Date()
      dt.setDate(dt.getDate() + 30)
      localForm.expirationDate = formatDateTimeLocal(dt.toISOString())
    }
  }
}

function segmentButtonClass(active: boolean): string {
  return active
    ? 'rounded-md bg-[var(--vsve-kumo-base)] px-2.5 py-1 font-medium text-gray-950 shadow-xs ring-1 ring-[var(--vsve-kumo-hairline)] dark:bg-dark-800 dark:text-white'
    : 'rounded-md px-2.5 py-1 font-medium text-gray-500 transition-colors hover:text-gray-900 dark:text-dark-400 dark:hover:text-white'
}

function parseLines(raw: string): string[] {
  return raw
    .split('\n')
    .map((line) => line.trim())
    .filter((line) => line.length > 0)
}

function handleFormSubmit() {
  if (!canSubmit.value) return
  if (!isEdit.value && localForm.groupId === null) return

  // Preserve exact original USD limits when untouched in edit mode to prevent non-USD rounding drift / micro-quota erasure.
  const quotaUsd = !localForm.enableQuota
    ? 0
    : isEdit.value && !dirtyFlags.quota && (props.editingKey?.quota ?? 0) > 0
      ? props.editingKey!.quota
      : toUsdFromDisplay(localForm.quotaDisplay)

  const rateLimit5hUsd = !localForm.enableRateLimit
    ? 0
    : isEdit.value && !dirtyFlags.rateLimit5h && (props.editingKey?.rate_limit_5h ?? 0) > 0
      ? props.editingKey!.rate_limit_5h
      : toUsdFromDisplay(localForm.rateLimit5hDisplay)

  const rateLimit1dUsd = !localForm.enableRateLimit
    ? 0
    : isEdit.value && !dirtyFlags.rateLimit1d && (props.editingKey?.rate_limit_1d ?? 0) > 0
      ? props.editingKey!.rate_limit_1d
      : toUsdFromDisplay(localForm.rateLimit1dDisplay)

  const rateLimit7dUsd = !localForm.enableRateLimit
    ? 0
    : isEdit.value && !dirtyFlags.rateLimit7d && (props.editingKey?.rate_limit_7d ?? 0) > 0
      ? props.editingKey!.rate_limit_7d
      : toUsdFromDisplay(localForm.rateLimit7dDisplay)

  let expiresInDays: number | undefined
  let expiresAt: string | undefined

  if (localForm.expiryMode === 'never') {
    if (isEdit.value) {
      expiresAt = ''
    }
  } else if (localForm.expiryMode === 'custom') {
    if (localForm.expirationDate) {
      expiresAt = new Date(localForm.expirationDate).toISOString()
    } else if (isEdit.value) {
      expiresAt = ''
    }
  } else {
    const days = Number(localForm.expiryMode)
    if (isEdit.value) {
      const dt = new Date()
      dt.setDate(dt.getDate() + days)
      expiresAt = dt.toISOString()
    } else {
      expiresInDays = days
    }
  }

  emit('submit', {
    isEdit: isEdit.value,
    name: localForm.name.trim(),
    notes: localForm.notes.trim(),
    groupId: localForm.groupId,
    status: localForm.status,
    customKey: !isEdit.value && localForm.useCustomKey ? localForm.customKey.trim() : undefined,
    ipWhitelist: localForm.enableIpRestriction ? parseLines(localForm.ipWhitelist) : [],
    ipBlacklist: localForm.enableIpRestriction ? parseLines(localForm.ipBlacklist) : [],
    quotaUsd,
    expiresInDays,
    expiresAt,
    rateLimit5hUsd,
    rateLimit1dUsd,
    rateLimit7dUsd,
  })
}
</script>
