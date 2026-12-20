<template>
  <BaseDialog
    :show="show"
    :title="t('keys.ccsClientSelect.title')"
    width="normal"
    @close="emit('close')"
  >
    <template #header="{ titleId }">
      <div class="flex items-center gap-3">
        <div
          class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] text-gray-800 dark:text-dark-100"
          aria-hidden="true"
        >
          <Icon name="swap" size="sm" />
        </div>
        <h3 :id="titleId" class="text-[15px] font-semibold leading-5 text-gray-950 dark:text-white">
          {{ t('keys.ccsClientSelect.title') }}
        </h3>
      </div>
    </template>

    <div v-if="apiKey" class="space-y-4">
      <!-- 1. App Selector (Minimalist 2-Column Single-Line Radio Cards) -->
      <div class="space-y-2">
        <label class="block text-xs font-semibold text-gray-900 dark:text-white">
          {{ t('keys.ccsClientSelect.appLabel') }}
        </label>
        <div
          class="grid grid-cols-2 gap-2"
          role="radiogroup"
          :aria-label="t('keys.ccsClientSelect.appLabel')"
        >
          <button
            v-for="option in primaryClientOptions"
            :key="option.clientType"
            type="button"
            role="radio"
            :aria-checked="selectedClient === option.clientType"
            :data-ccs-client="option.clientType"
            :class="appCardClass(selectedClient === option.clientType)"
            @click="selectClient(option.clientType)"
          >
            <span class="truncate text-xs font-medium text-gray-950 dark:text-white">
              {{ getShortClientLabel(option.clientType, option.labelKey) }}
            </span>
            <span
              class="flex h-4 w-4 shrink-0 items-center justify-center rounded-full border transition-colors"
              :class="
                selectedClient === option.clientType
                  ? 'border-gray-950 bg-gray-950 dark:border-white dark:bg-white'
                  : 'border-gray-300 dark:border-dark-500'
              "
              aria-hidden="true"
            >
              <span
                v-if="selectedClient === option.clientType"
                class="h-1.5 w-1.5 rounded-full bg-white dark:bg-gray-950"
              />
            </span>
          </button>
        </div>
      </div>

      <!-- 2. Provider Name -->
      <div>
        <label
          class="mb-1.5 block text-xs font-semibold text-gray-900 dark:text-white"
          for="ccs-provider-name"
        >
          {{ t('keys.ccsClientSelect.providerNameLabel') }}
        </label>
        <input
          id="ccs-provider-name"
          v-model="providerName"
          type="text"
          class="input h-9 w-full rounded-lg text-xs sm:text-sm"
          :placeholder="defaultProviderPlaceholder"
        />
      </div>

      <!-- 3. Single-Column Model Selection (Main + Claude Haiku/Sonnet/Opus) -->
      <div class="space-y-3.5">
        <div>
          <label
            class="mb-1.5 flex items-center gap-1 text-xs font-semibold text-gray-900 dark:text-white"
            for="ccs-default-model"
          >
            <span>{{ t('keys.ccsClientSelect.mainModelLabel') }}</span>
            <span v-if="selectedMeta?.requiresModel" class="text-red-500">*</span>
          </label>
          <ModelCombobox
            ref="mainModelRef"
            v-model="model"
            input-id="ccs-default-model"
            :options="modelOptions"
            :placeholder="t('keys.ccsClientSelect.modelSearchPlaceholder')"
            :aria-label="t('keys.ccsClientSelect.mainModelLabel')"
            :invalid="modelInvalid"
            @update:model-value="modelInvalid = false"
          />
        </div>

        <template v-if="isClaudeFamily">
          <div>
            <label
              class="mb-1.5 block text-xs font-semibold text-gray-900 dark:text-white"
              for="ccs-haiku-model"
            >
              {{ t('keys.ccsClientSelect.haikuModelLabel') }}
            </label>
            <ModelCombobox
              v-model="haikuModel"
              input-id="ccs-haiku-model"
              :options="modelOptions"
              :placeholder="t('keys.ccsClientSelect.modelSearchPlaceholder')"
              :aria-label="t('keys.ccsClientSelect.haikuModelLabel')"
            />
          </div>

          <div>
            <label
              class="mb-1.5 block text-xs font-semibold text-gray-900 dark:text-white"
              for="ccs-sonnet-model"
            >
              {{ t('keys.ccsClientSelect.sonnetModelLabel') }}
            </label>
            <ModelCombobox
              v-model="sonnetModel"
              input-id="ccs-sonnet-model"
              :options="modelOptions"
              :placeholder="t('keys.ccsClientSelect.modelSearchPlaceholder')"
              :aria-label="t('keys.ccsClientSelect.sonnetModelLabel')"
            />
          </div>

          <div>
            <label
              class="mb-1.5 block text-xs font-semibold text-gray-900 dark:text-white"
              for="ccs-opus-model"
            >
              {{ t('keys.ccsClientSelect.opusModelLabel') }}
            </label>
            <ModelCombobox
              v-model="opusModel"
              input-id="ccs-opus-model"
              :options="modelOptions"
              :placeholder="t('keys.ccsClientSelect.modelSearchPlaceholder')"
              :aria-label="t('keys.ccsClientSelect.opusModelLabel')"
            />
          </div>
        </template>
      </div>

      <!-- 4. Collapsible Advanced Options (Extra Clients, Endpoints, Auto-Activate, Copy Link) -->
      <div class="border-t border-[var(--vsve-kumo-hairline)] pt-3">
        <button
          type="button"
          data-test="toggle-more-ccs-clients"
          class="flex w-full items-center justify-between gap-2 rounded-lg px-1 py-1 text-left text-xs font-medium text-gray-500 transition-colors hover:text-gray-950 dark:text-dark-400 dark:hover:text-white"
          :aria-expanded="showAdvancedOptions"
          @click="showAdvancedOptions = !showAdvancedOptions"
        >
          <span class="inline-flex items-center gap-1.5">
            <span>{{ t('keys.ccsClientSelect.advancedOptions') }}</span>
            <span
              v-if="advancedSummaryTag"
              class="rounded bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.25 font-mono text-[10px] text-gray-600 dark:text-dark-300"
            >
              {{ advancedSummaryTag }}
            </span>
          </span>
          <Icon
            name="chevronDown"
            size="xs"
            class="transition-transform duration-150"
            :class="{ 'rotate-180': showAdvancedOptions }"
          />
        </button>

        <div
          v-if="showAdvancedOptions"
          class="mt-3 space-y-3.5 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)]/70 p-3.5"
        >
          <!-- Extra Clients & Protocols -->
          <div v-if="extraClientOptions.length > 0" class="space-y-2">
            <span class="block text-[11px] font-medium text-gray-500 dark:text-dark-400">
              {{ t('keys.ccsClientSelect.extraClientLabel') }}
            </span>
            <div class="grid grid-cols-2 gap-1.5" role="radiogroup">
              <button
                v-for="option in extraClientOptions"
                :key="option.clientType"
                type="button"
                role="radio"
                :aria-checked="selectedClient === option.clientType"
                :data-ccs-client="option.clientType"
                :class="[
                  'flex items-center justify-between gap-1.5 rounded-lg border px-2.5 py-2 text-left text-xs transition-colors',
                  selectedClient === option.clientType
                    ? 'border-gray-950 bg-[var(--vsve-kumo-base)] font-medium text-gray-950 ring-1 ring-gray-950 dark:border-white dark:bg-[var(--vsve-kumo-base)] dark:text-white dark:ring-white'
                    : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 hover:border-gray-400 hover:text-gray-950 dark:text-dark-300 dark:hover:text-white'
                ]"
                @click="selectClient(option.clientType)"
              >
                <span class="truncate">{{ t(`keys.ccsClientSelect.${option.labelKey}`) }}</span>
                <span
                  v-if="option.minVersion"
                  class="shrink-0 font-mono text-[10px] text-gray-400 dark:text-dark-400"
                >
                  {{ option.minVersion }}
                </span>
              </button>
            </div>
          </div>

          <!-- Endpoint Preview & Multi-Endpoint Switcher -->
          <div class="space-y-1.5">
            <div class="flex items-center justify-between gap-2 text-[11px]">
              <span class="font-medium text-gray-500 dark:text-dark-400">
                {{ t('keys.ccsClientSelect.endpointLabel') }}
              </span>
              <code
                class="max-w-[260px] truncate rounded bg-[var(--vsve-kumo-base)] px-1.5 py-0.5 font-mono text-[11px] text-gray-800 ring-1 ring-[var(--vsve-kumo-hairline)] dark:text-dark-100"
                :title="resolvedPreview.endpoint"
                data-test="ccs-preview-endpoint"
              >
                {{ resolvedPreview.endpoint }}
              </code>
            </div>
            <div v-if="endpointChoices.length > 1" class="flex flex-wrap items-center gap-1.5 pt-0.5">
              <button
                v-for="ep in endpointChoices"
                :key="ep.url"
                type="button"
                :class="[
                  'rounded-md border px-2 py-0.5 text-[11px] font-medium transition-colors',
                  selectedBaseUrl === ep.url
                    ? 'border-gray-950 bg-gray-950 text-white dark:border-white dark:bg-white dark:text-gray-950'
                    : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] text-gray-600 hover:border-gray-400 dark:text-dark-300'
                ]"
                @click="chooseEndpoint(ep.url)"
              >
                {{ ep.name }}
              </button>
            </div>
          </div>

          <!-- Immediate Activation Toggle -->
          <div class="flex items-center justify-between gap-3 border-t border-[var(--vsve-kumo-hairline)] pt-3">
            <div class="min-w-0">
              <p class="text-xs font-medium text-gray-900 dark:text-white">
                {{ t('keys.ccsClientSelect.activateAfterImport') }}
              </p>
              <p class="mt-0.5 text-[11px] leading-4 text-gray-500 dark:text-dark-400">
                {{
                  isDesktopRoutingRestricted
                    ? t('keys.ccsClientSelect.desktopRoutingHint')
                    : t('keys.ccsClientSelect.activateAfterImportHint')
                }}
              </p>
            </div>
            <Toggle
              :model-value="effectiveActivateImmediately"
              :disabled="isDesktopRoutingRestricted"
              size="sm"
              monochrome
              data-test="ccs-activate-toggle"
              @update:model-value="onToggleActivateImmediately"
            />
          </div>

          <!-- Copy Deeplink Fallback -->
          <div class="flex items-center justify-between gap-2 border-t border-[var(--vsve-kumo-hairline)] pt-2.5">
            <span class="truncate text-[11px] text-gray-500 dark:text-dark-400">
              {{ osBadgeLabel }} · {{ currentTargetTab }}
            </span>
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2.5 py-1 text-[11px] font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-dark-200 dark:hover:text-white"
              data-test="copy-ccs-deeplink"
              @click="handleCopy"
            >
              <Icon :name="copied ? 'check' : 'copy'" size="xs" />
              <span>{{ copied ? t('keys.useKeyModal.copied') : t('keys.ccsClientSelect.copyDeeplink') }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- Post-Launch Confirmation Banner (only shown after user clicks Open CC Switch) -->
      <div
        v-if="lastSentTab"
        data-test="ccs-sent-banner"
        class="flex items-start gap-2.5 rounded-xl border border-gray-950/20 bg-[var(--vsve-kumo-elevated)] px-3.5 py-2.5 dark:border-white/25"
      >
        <Icon name="checkCircle" size="sm" class="mt-0.5 shrink-0 text-gray-950 dark:text-white" />
        <div class="min-w-0 space-y-0.5 text-xs leading-relaxed">
          <p class="font-medium text-gray-950 dark:text-white">
            {{ t('keys.ccsClientSelect.sentBannerTitle', { tab: lastSentTab }) }}
          </p>
          <p class="text-[11px] text-gray-500 dark:text-dark-400">
            {{ t('keys.ccsClientSelect.sentBannerDesc', { tab: lastSentTab }) }}
          </p>
        </div>
      </div>
    </div>

    <template #footer>
      <div class="flex w-full items-center justify-end gap-2">
        <button type="button" class="btn btn-secondary" @click="emit('close')">
          {{ lastSentTab ? t('common.close') : t('common.cancel') }}
        </button>
        <button
          type="button"
          class="btn btn-primary"
          data-test="confirm-ccs-import"
          @click="handleLaunch"
        >
          {{
            lastSentTab
              ? t('keys.ccsClientSelect.reopenCcSwitch')
              : t('keys.ccsClientSelect.openCcSwitch')
          }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import Toggle from '@/components/common/Toggle.vue'
import ModelCombobox, { type ModelComboboxOption } from './ModelCombobox.vue'
import { getModelPlaza, type ModelPlazaGroup } from '@/api/modelPlaza'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import type { ApiKey, CustomEndpoint } from '@/types'
import {
  CC_SWITCH_USAGE_SCRIPT,
  buildCcSwitchImportDeeplink,
  claudeDesktopRequiresRouting,
  detectClientOs,
  getCcSwitchClientOptionsForPlatform,
  getDefaultCcSwitchModel,
  getFallbackCcSwitchModels,
  launchCcSwitchDeeplink,
  resolveCcSwitchImportConfig,
  type CcSwitchClientOption,
  type CcSwitchClientType
} from '@/utils/ccswitchImport'

interface Props {
  show: boolean
  apiKey: ApiKey | null
  baseUrl: string
  customEndpoints?: CustomEndpoint[]
  siteName: string
}

interface Emits {
  (e: 'close'): void
}

const CORE_CLIENT_TYPES: CcSwitchClientType[] = ['claude', 'codex-http', 'gemini']

const props = withDefaults(defineProps<Props>(), {
  customEndpoints: () => []
})
const emit = defineEmits<Emits>()

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const mainModelRef = ref<InstanceType<typeof ModelCombobox> | null>(null)
const selectedClient = ref<CcSwitchClientType>('claude')
const showAdvancedOptions = ref(false)
const providerName = ref('')
const model = ref('')
const haikuModel = ref('')
const sonnetModel = ref('')
const opusModel = ref('')
const modelInvalid = ref(false)
const selectedBaseUrl = ref('')
const endpointManuallyChosen = ref(false)
const activateImmediately = ref(false)
const lastSentTab = ref<string | null>(null)
const copied = ref(false)
const plazaGroups = ref<ModelPlazaGroup[]>([])
let plazaLoadedAt = 0
let plazaInFlight: Promise<void> | null = null
const PLAZA_CACHE_TTL_MS = 60_000
let copiedTimer: ReturnType<typeof setTimeout> | null = null

const detectedOs = detectClientOs()
const osBadgeLabel = computed(() => {
  switch (detectedOs) {
    case 'macos':
      return 'macOS'
    case 'windows':
      return 'Windows'
    case 'linux':
      return 'Linux'
    default:
      return 'Desktop'
  }
})

const effectivePlatform = computed(() => props.apiKey?.group?.platform || 'anthropic')

const defaultBaseUrl = computed(() => {
  const configured = props.baseUrl?.trim()
  if (configured) return configured
  return typeof window !== 'undefined' && window.location?.origin
    ? window.location.origin
    : 'https://api.vsve.ai'
})

const endpointChoices = computed(() => {
  const list: Array<{ name: string; url: string }> = [
    { name: t('keys.ccsClientSelect.defaultEndpoint'), url: defaultBaseUrl.value }
  ]
  const seen = new Set<string>([defaultBaseUrl.value.replace(/\/+$/, '')])
  for (const ep of props.customEndpoints || []) {
    const clean = (ep.endpoint || '').trim()
    const norm = clean.replace(/\/+$/, '')
    if (clean && !seen.has(norm)) {
      seen.add(norm)
      list.push({ name: ep.name?.trim() || clean, url: clean })
    }
  }
  return list
})

const effectiveBaseUrl = computed(() => selectedBaseUrl.value || defaultBaseUrl.value)

const clientOptions = computed(() =>
  getCcSwitchClientOptionsForPlatform(effectivePlatform.value)
)

const primaryClientOptions = computed<CcSwitchClientOption[]>(() => {
  const all = clientOptions.value
  const result: CcSwitchClientOption[] = []
  const seen = new Set<CcSwitchClientType>()

  // Always include the platform's primary default first if it is a specialized client (e.g., grokbuild)
  if (all[0] && !CORE_CLIENT_TYPES.includes(all[0].clientType)) {
    result.push(all[0])
    seen.add(all[0].clientType)
  }

  for (const coreType of CORE_CLIENT_TYPES) {
    const match = all.find((opt) => opt.clientType === coreType)
    if (match && !seen.has(match.clientType)) {
      result.push(match)
      seen.add(match.clientType)
    }
  }

  // Ensure at least 2 options when a platform only has 1 core client (e.g. anthropic)
  if (result.length < 2) {
    for (const opt of all) {
      if (!seen.has(opt.clientType)) {
        result.push(opt)
        seen.add(opt.clientType)
        if (result.length >= 3) break
      }
    }
  }

  return result
})

const extraClientOptions = computed<CcSwitchClientOption[]>(() => {
  const primarySet = new Set(primaryClientOptions.value.map((o) => o.clientType))
  return clientOptions.value.filter((opt) => !primarySet.has(opt.clientType))
})

const selectedMeta = computed(
  () => clientOptions.value.find((option) => option.clientType === selectedClient.value) || null
)

const isClaudeFamily = computed(
  () => selectedClient.value === 'claude' || selectedClient.value === 'claude-desktop'
)

const currentTargetTab = computed(
  () => selectedMeta.value?.ccSwitchTab || 'Claude'
)

const advancedSummaryTag = computed(() => {
  const isExtraSelected = extraClientOptions.value.some((o) => o.clientType === selectedClient.value)
  if (isExtraSelected && selectedMeta.value) {
    return t(`keys.ccsClientSelect.${selectedMeta.value.labelKey}`)
  }
  if (endpointManuallyChosen.value) {
    const match = endpointChoices.value.find((e) => e.url === selectedBaseUrl.value)
    if (match) return match.name
  }
  return ''
})

const modelOptions = computed<ModelComboboxOption[]>(() => {
  const groupId = props.apiKey?.group_id
  const matchedGroup = groupId
    ? plazaGroups.value.find((g) => g.id === groupId)
    : undefined
  if (matchedGroup && matchedGroup.models.length > 0) {
    return matchedGroup.models.map((m) => ({ name: m.name, platform: m.platform }))
  }
  const samePlatformModels: ModelComboboxOption[] = []
  const seen = new Set<string>()
  for (const g of plazaGroups.value) {
    if (g.platform === effectivePlatform.value) {
      for (const m of g.models) {
        if (!seen.has(m.name)) {
          seen.add(m.name)
          samePlatformModels.push({ name: m.name, platform: m.platform })
        }
      }
    }
  }
  if (samePlatformModels.length > 0) return samePlatformModels

  return getFallbackCcSwitchModels(effectivePlatform.value).map((name) => ({
    name,
    platform: effectivePlatform.value
  }))
})

const resolvedPreview = computed(() =>
  resolveCcSwitchImportConfig(
    effectivePlatform.value,
    selectedClient.value,
    effectiveBaseUrl.value,
    model.value.trim()
  )
)

const isDesktopRoutingRestricted = computed(() =>
  claudeDesktopRequiresRouting(selectedClient.value, resolvedPreview.value.model)
)

const effectiveActivateImmediately = computed(
  () => activateImmediately.value && !isDesktopRoutingRestricted.value
)

function getShortClientLabel(clientType: CcSwitchClientType, labelKey: string): string {
  switch (clientType) {
    case 'claude':
      return t('keys.ccsClientSelect.appClaude')
    case 'codex-http':
      return t('keys.ccsClientSelect.appCodex')
    case 'gemini':
      return t('keys.ccsClientSelect.appGemini')
    default:
      return t(`keys.ccsClientSelect.${labelKey}`)
  }
}

const buildDefaultProviderName = (row: ApiKey): string => {
  const site = (props.siteName || 'VSVE').trim() || 'VSVE'
  const suffix = (row.group?.name || row.name || '').trim()
  if (!suffix || suffix.toLowerCase() === site.toLowerCase()) {
    return site
  }
  return `${site} - ${suffix}`
}

const defaultProviderPlaceholder = computed(() => {
  if (props.apiKey) return buildDefaultProviderName(props.apiKey)
  return t('keys.ccsClientSelect.providerNamePlaceholder')
})

function chooseEndpoint(url: string) {
  selectedBaseUrl.value = url
  endpointManuallyChosen.value = true
}

async function ensurePlazaModelsLoaded() {
  if (plazaLoadedAt > 0 && Date.now() - plazaLoadedAt < PLAZA_CACHE_TTL_MS) return
  if (plazaInFlight) {
    await plazaInFlight
    return
  }
  plazaInFlight = (async () => {
    try {
      const res = await getModelPlaza()
      plazaGroups.value = res.groups || []
      plazaLoadedAt = Date.now()
    } catch {
      // Do not poison cache on transient failure; fallback curated model list applies for this attempt.
    } finally {
      plazaInFlight = null
    }
  })()
  await plazaInFlight
}

const resetStateForKey = (row: ApiKey | null) => {
  lastSentTab.value = null
  copied.value = false
  modelInvalid.value = false
  showAdvancedOptions.value = false
  endpointManuallyChosen.value = false
  selectedBaseUrl.value = defaultBaseUrl.value
  if (!row) return
  const platform = row.group?.platform || 'anthropic'
  const options = getCcSwitchClientOptionsForPlatform(platform)
  const initialClient = options[0]?.clientType || 'claude'
  selectedClient.value = initialClient
  providerName.value = buildDefaultProviderName(row)
  model.value = getDefaultCcSwitchModel(platform, initialClient)
  haikuModel.value = ''
  sonnetModel.value = ''
  opusModel.value = ''
  activateImmediately.value = false
}

watch(defaultBaseUrl, (nextUrl) => {
  if (props.show && !endpointManuallyChosen.value) {
    selectedBaseUrl.value = nextUrl
  }
})

watch(
  () => [props.show, props.apiKey?.id] as const,
  ([isOpen]) => {
    if (isOpen) {
      resetStateForKey(props.apiKey)
      void ensurePlazaModelsLoaded()
    } else {
      lastSentTab.value = null
      copied.value = false
      modelInvalid.value = false
    }
  },
  { immediate: true }
)

const appCardClass = (active: boolean) => [
  'flex items-center justify-between gap-2 rounded-lg border px-3 py-2.5 text-left transition-all duration-150',
  active
    ? 'border-gray-950 bg-[var(--vsve-kumo-elevated)] ring-1 ring-gray-950 dark:border-white dark:ring-white'
    : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] hover:border-gray-400 hover:bg-[var(--vsve-kumo-elevated)]/60 dark:hover:border-dark-500'
]

const selectClient = (clientType: CcSwitchClientType) => {
  selectedClient.value = clientType
  model.value = getDefaultCcSwitchModel(effectivePlatform.value, clientType)
  haikuModel.value = ''
  sonnetModel.value = ''
  opusModel.value = ''
  modelInvalid.value = false
  lastSentTab.value = null
  if (claudeDesktopRequiresRouting(clientType, model.value)) {
    activateImmediately.value = false
  }
}

const onToggleActivateImmediately = (next: boolean) => {
  if (isDesktopRoutingRestricted.value) return
  activateImmediately.value = next
}

const validateBeforeAction = (): boolean => {
  if (!props.apiKey) return false
  if (selectedMeta.value?.requiresModel && !model.value.trim()) {
    modelInvalid.value = true
    appStore.showError(t('keys.ccsClientSelect.mainModelRequiredToast'))
    mainModelRef.value?.focus()
    return false
  }
  modelInvalid.value = false
  return true
}

const buildCurrentDeeplink = (): string => {
  const row = props.apiKey
  if (!row) return ''
  const site = (props.siteName || 'VSVE').trim() || 'VSVE'
  const name = providerName.value.trim() || buildDefaultProviderName(row) || site
  const origin =
    typeof window !== 'undefined' && window.location?.origin ? window.location.origin : ''
  const iconUrl = origin ? `${origin.replace(/\/+$/, '')}/brand/vsve-logo-light.png` : undefined

  return buildCcSwitchImportDeeplink({
    baseUrl: effectiveBaseUrl.value,
    platform: effectivePlatform.value,
    clientType: selectedClient.value,
    providerName: name,
    apiKey: row.key,
    usageScript: CC_SWITCH_USAGE_SCRIPT,
    model: model.value.trim(),
    ...(isClaudeFamily.value && haikuModel.value.trim() ? { haikuModel: haikuModel.value.trim() } : {}),
    ...(isClaudeFamily.value && sonnetModel.value.trim() ? { sonnetModel: sonnetModel.value.trim() } : {}),
    ...(isClaudeFamily.value && opusModel.value.trim() ? { opusModel: opusModel.value.trim() } : {}),
    ...(effectiveActivateImmediately.value ? { enabled: true } : {}),
    iconUrl
  })
}

const handleLaunch = () => {
  if (!validateBeforeAction()) return
  const deeplink = buildCurrentDeeplink()
  if (!deeplink) return

  const launched = launchCcSwitchDeeplink(deeplink)
  if (!launched) {
    appStore.showError(t('keys.ccSwitchNotInstalled'))
    return
  }

  lastSentTab.value = currentTargetTab.value
  appStore.showSuccess(
    t('keys.ccsClientSelect.launchedHint', { tab: currentTargetTab.value })
  )
}

const handleCopy = async () => {
  if (!validateBeforeAction()) return
  const deeplink = buildCurrentDeeplink()
  if (!deeplink) return

  await copyToClipboard(deeplink, t('keys.ccsClientSelect.deeplinkCopied'))
  copied.value = true
  if (copiedTimer) clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => {
    copied.value = false
  }, 2000)
}

onBeforeUnmount(() => {
  if (copiedTimer) clearTimeout(copiedTimer)
})
</script>
