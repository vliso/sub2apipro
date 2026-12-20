<template>
  <BaseDialog
    :show="show"
    :title="t('keys.ccsClientSelect.title')"
    width="normal"
    @close="emit('close')"
  >
    <template #header="{ titleId }">
      <div class="flex items-start gap-3">
        <div
          class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] text-gray-800 dark:text-dark-100"
          aria-hidden="true"
        >
          <Icon name="sync" size="sm" />
        </div>
        <div class="min-w-0">
          <h3 :id="titleId" class="text-[15px] font-semibold leading-5 text-gray-950 dark:text-white">
            {{ t('keys.ccsClientSelect.title') }}
          </h3>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-dark-400">
            {{ t('keys.ccsClientSelect.subtitle') }}
          </p>
        </div>
      </div>
    </template>

    <div v-if="apiKey" class="space-y-4">
      <!-- Monochrome Context Summary Strip + Optional Endpoint Switcher -->
      <div
        class="space-y-2 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3.5 py-2.5 text-xs"
      >
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex min-w-0 flex-wrap items-center gap-x-3.5 gap-y-1.5">
            <div class="flex min-w-0 items-center gap-1.5">
              <span class="text-gray-400 dark:text-dark-400">
                {{ t('keys.ccsClientSelect.endpointLabel') }}
              </span>
              <code
                class="max-w-[240px] truncate rounded bg-[var(--vsve-kumo-base)] px-1.5 py-0.5 font-mono text-[11px] text-gray-900 ring-1 ring-[var(--vsve-kumo-hairline)] dark:text-white"
                :title="resolvedPreview.endpoint"
                data-test="ccs-preview-endpoint"
              >
                {{ resolvedPreview.endpoint }}
              </code>
            </div>
            <div class="flex items-center gap-1.5">
              <span class="text-gray-400 dark:text-dark-400">Key</span>
              <code
                class="rounded bg-[var(--vsve-kumo-base)] px-1.5 py-0.5 font-mono text-[11px] text-gray-700 ring-1 ring-[var(--vsve-kumo-hairline)] dark:text-dark-200"
              >
                {{ maskedApiKey }}
              </code>
            </div>
          </div>
          <span
            class="inline-flex shrink-0 items-center rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] px-2 py-0.5 font-mono text-[10px] font-medium text-gray-600 dark:text-dark-300"
          >
            {{ osBadgeLabel }}
          </span>
        </div>

        <!-- Multi-endpoint line pills when custom_endpoints are configured -->
        <div
          v-if="endpointChoices.length > 1"
          class="flex flex-wrap items-center gap-1.5 border-t border-[var(--vsve-kumo-hairline)] pt-2"
        >
          <span class="text-[11px] text-gray-400 dark:text-dark-400">
            {{ t('keys.ccsClientSelect.endpointChoiceLabel') }}
          </span>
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

      <!-- Target Client Selection (Core + Collapsible More) -->
      <div class="space-y-2">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-semibold text-gray-900 dark:text-white">
            {{ t('keys.ccsClientSelect.selectClientLabel') }}
          </span>
          <span class="text-[11px] text-gray-400 dark:text-dark-400">
            {{ t('keys.ccsClientSelect.legacyHint') }}
          </span>
        </div>

        <div
          class="grid grid-cols-1 gap-2 sm:grid-cols-2"
          role="radiogroup"
          :aria-label="t('keys.ccsClientSelect.selectClientLabel')"
        >
          <button
            v-for="option in visibleClientOptions"
            :key="option.clientType"
            type="button"
            role="radio"
            :aria-checked="selectedClient === option.clientType"
            :data-ccs-client="option.clientType"
            :class="clientCardClass(selectedClient === option.clientType)"
            @click="selectClient(option.clientType)"
          >
            <span :class="clientIconClass(selectedClient === option.clientType)" aria-hidden="true">
              <Icon :name="clientIconName(option.clientType)" size="xs" />
            </span>

            <div class="min-w-0 flex-1 space-y-0.5 pr-4">
              <div class="flex flex-wrap items-center gap-1.5">
                <span class="truncate text-xs font-semibold text-gray-950 dark:text-white">
                  {{ t(`keys.ccsClientSelect.${option.labelKey}`) }}
                </span>
                <span
                  class="inline-flex shrink-0 items-center rounded border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-recessed)] px-1.5 py-0.25 font-mono text-[10px] font-medium text-gray-500 dark:text-dark-300"
                >
                  {{ option.minVersion || t('keys.ccsClientSelect.compatAll') }}
                </span>
              </div>
              <p class="text-[11px] leading-4 text-gray-500 dark:text-dark-400">
                {{ t(`keys.ccsClientSelect.${option.labelKey}Desc`) }}
              </p>
            </div>

            <span
              v-if="selectedClient === option.clientType"
              class="absolute right-2.5 top-2.5 flex h-4 w-4 items-center justify-center rounded-full bg-gray-950 text-white dark:bg-white dark:text-gray-950"
              aria-hidden="true"
            >
              <Icon name="check" size="xs" :stroke-width="2.5" />
            </span>
          </button>
        </div>

        <!-- Secondary / newer clients toggle -->
        <div v-if="extraClientCount > 0" class="pt-0.5">
          <button
            type="button"
            data-test="toggle-more-ccs-clients"
            class="inline-flex items-center gap-1 text-[11px] font-medium text-gray-500 transition-colors hover:text-gray-950 dark:text-dark-400 dark:hover:text-white"
            @click="showMoreClients = !showMoreClients"
          >
            <span>
              {{
                showMoreClients
                  ? t('keys.ccsClientSelect.hideMoreClients')
                  : t('keys.ccsClientSelect.showMoreClients', { count: extraClientCount })
              }}
            </span>
            <Icon
              name="chevronDown"
              size="xs"
              class="transition-transform duration-150"
              :class="{ 'rotate-180': showMoreClients }"
            />
          </button>
        </div>
      </div>

      <!-- Provider Name -->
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
          class="input h-9 w-full text-xs sm:text-sm"
          :placeholder="t('keys.ccsClientSelect.providerNamePlaceholder')"
        />
      </div>

      <!-- Model Selection (Searchable Combobox + Claude Haiku/Sonnet/Opus Tiers) -->
      <div class="space-y-3">
        <div :class="isClaudeFamily ? 'grid grid-cols-1 gap-3 sm:grid-cols-2' : ''">
          <div>
            <label
              class="mb-1.5 flex items-center gap-1 text-xs font-semibold text-gray-900 dark:text-white"
              for="ccs-default-model"
            >
              <span>{{ t('keys.ccsClientSelect.mainModelLabel') }}</span>
              <span v-if="selectedMeta?.requiresModel" class="text-red-500">*</span>
              <span v-else class="text-[11px] font-normal text-gray-400 dark:text-dark-400">
                {{ t('common.optional') }}
              </span>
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
                class="mb-1.5 flex items-center gap-1 text-xs font-medium text-gray-700 dark:text-dark-200"
                for="ccs-haiku-model"
              >
                <span>{{ t('keys.ccsClientSelect.haikuModelLabel') }}</span>
                <span class="text-[11px] text-gray-400 dark:text-dark-400">{{ t('common.optional') }}</span>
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
                class="mb-1.5 flex items-center gap-1 text-xs font-medium text-gray-700 dark:text-dark-200"
                for="ccs-sonnet-model"
              >
                <span>{{ t('keys.ccsClientSelect.sonnetModelLabel') }}</span>
                <span class="text-[11px] text-gray-400 dark:text-dark-400">{{ t('common.optional') }}</span>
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
                class="mb-1.5 flex items-center gap-1 text-xs font-medium text-gray-700 dark:text-dark-200"
                for="ccs-opus-model"
              >
                <span>{{ t('keys.ccsClientSelect.opusModelLabel') }}</span>
                <span class="text-[11px] text-gray-400 dark:text-dark-400">{{ t('common.optional') }}</span>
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
      </div>

      <!-- Monochrome Switch Row: Immediate Activation (OFF by default per CC Switch official spec) -->
      <div
        class="flex items-center justify-between gap-3 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3.5 py-2.5"
      >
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
        <button
          type="button"
          role="switch"
          data-test="ccs-activate-toggle"
          :aria-checked="effectiveActivateImmediately"
          :disabled="isDesktopRoutingRestricted"
          @click="toggleActivateImmediately"
          :class="[
            'relative inline-flex h-5 w-9 shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none',
            isDesktopRoutingRestricted
              ? 'cursor-not-allowed bg-gray-200/70 opacity-50 dark:bg-dark-700/70'
              : effectiveActivateImmediately
                ? 'cursor-pointer bg-gray-950 dark:bg-white'
                : 'cursor-pointer bg-gray-200 dark:bg-dark-700'
          ]"
        >
          <span
            :class="[
              'pointer-events-none inline-block h-4 w-4 transform rounded-full shadow transition duration-200 ease-in-out',
              effectiveActivateImmediately
                ? 'translate-x-4 bg-white dark:bg-gray-950'
                : 'translate-x-0 bg-white dark:bg-dark-300'
            ]"
          />
        </button>
      </div>

      <!-- Target-Tab Guidance / Post-Launch Confirmation Banner -->
      <div
        v-if="lastSentTab"
        data-test="ccs-sent-banner"
        class="flex items-start gap-2.5 rounded-xl border border-gray-950/20 bg-[var(--vsve-kumo-base)] px-3.5 py-3 dark:border-white/25 dark:bg-[var(--vsve-kumo-elevated)]"
      >
        <Icon name="checkCircle" size="sm" class="mt-0.5 shrink-0 text-gray-950 dark:text-white" />
        <div class="min-w-0 space-y-1 text-xs leading-relaxed">
          <p class="font-medium text-gray-950 dark:text-white">
            {{ t('keys.ccsClientSelect.sentBannerTitle', { tab: lastSentTab }) }}
          </p>
          <p class="text-[11px] text-gray-500 dark:text-dark-400">
            {{ t('keys.ccsClientSelect.sentBannerDesc', { tab: lastSentTab }) }}
          </p>
        </div>
      </div>
      <div
        v-else
        class="flex items-start gap-2.5 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3.5 py-2.5 text-[11px] leading-relaxed text-gray-500 dark:text-dark-400"
      >
        <Icon name="infoCircle" size="sm" class="mt-0.5 shrink-0 text-gray-400 dark:text-dark-400" />
        <p>
          {{ t('keys.ccsClientSelect.targetTabHint', { tab: currentTargetTab }) }}
        </p>
      </div>
    </div>

    <template #footer>
      <div class="flex w-full flex-wrap items-center justify-between gap-2">
        <button
          type="button"
          class="btn btn-secondary text-xs"
          data-test="copy-ccs-deeplink"
          @click="handleCopy"
        >
          <Icon :name="copied ? 'check' : 'copy'" size="xs" class="mr-1.5" />
          {{ copied ? t('keys.useKeyModal.copied') : t('keys.ccsClientSelect.copyDeeplink') }}
        </button>

        <div class="flex items-center gap-2">
          <button type="button" class="btn btn-secondary" @click="emit('close')">
            {{ lastSentTab ? t('common.close') : t('common.cancel') }}
          </button>
          <button
            type="button"
            class="btn btn-primary"
            data-test="confirm-ccs-import"
            @click="handleLaunch"
          >
            <Icon name="externalLink" size="xs" class="mr-1.5" />
            {{
              lastSentTab
                ? t('keys.ccsClientSelect.reopenCcSwitch')
                : t('keys.ccsClientSelect.openCcSwitch')
            }}
          </button>
        </div>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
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

const props = withDefaults(defineProps<Props>(), {
  customEndpoints: () => []
})
const emit = defineEmits<Emits>()

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const mainModelRef = ref<InstanceType<typeof ModelCombobox> | null>(null)
const selectedClient = ref<CcSwitchClientType>('claude')
const showMoreClients = ref(false)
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

const PRIMARY_CLIENT_LIMIT = 4
const visibleClientOptions = computed(() =>
  showMoreClients.value
    ? clientOptions.value
    : clientOptions.value.slice(0, PRIMARY_CLIENT_LIMIT)
)
const extraClientCount = computed(() =>
  Math.max(0, clientOptions.value.length - PRIMARY_CLIENT_LIMIT)
)

const selectedMeta = computed(
  () => clientOptions.value.find((option) => option.clientType === selectedClient.value) || null
)

const isClaudeFamily = computed(
  () => selectedClient.value === 'claude' || selectedClient.value === 'claude-desktop'
)

const currentTargetTab = computed(
  () => selectedMeta.value?.ccSwitchTab || 'Claude'
)

const maskedApiKey = computed(() => {
  const key = props.apiKey?.key || ''
  if (key.length <= 12) return key
  return `${key.slice(0, 7)}...${key.slice(-4)}`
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

const buildDefaultProviderName = (row: ApiKey): string => {
  const site = (props.siteName || 'VSVE').trim() || 'VSVE'
  const suffix = (row.group?.name || row.name || '').trim()
  if (!suffix || suffix.toLowerCase() === site.toLowerCase()) {
    return site
  }
  return `${site} - ${suffix}`
}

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
  showMoreClients.value = false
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

// Keep selectedBaseUrl synced if publicSettings.api_base_url arrives asynchronously while modal is open.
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

const clientCardClass = (active: boolean) => [
  'group relative flex items-start gap-2.5 rounded-xl border p-3 text-left transition-all duration-150',
  active
    ? 'border-gray-950 bg-[var(--vsve-kumo-base)] ring-1 ring-gray-950 dark:border-white dark:bg-[var(--vsve-kumo-elevated)] dark:ring-white'
    : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] hover:border-gray-400 hover:bg-[var(--vsve-kumo-elevated)] dark:hover:border-dark-500'
]

const clientIconClass = (active: boolean) => [
  'mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border transition-colors',
  active
    ? 'border-gray-950 bg-gray-950 text-white dark:border-white dark:bg-white dark:text-gray-950'
    : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-recessed)] text-gray-600 group-hover:text-gray-950 dark:text-dark-300 dark:group-hover:text-white'
]

const clientIconName = (clientType: CcSwitchClientType) => {
  switch (clientType) {
    case 'gemini':
    case 'agy':
      return 'sparkles' as const
    case 'claude-desktop':
      return 'cube' as const
    case 'opencode':
    case 'openclaw':
    case 'hermes':
      return 'cpu' as const
    case 'codex-websocket':
      return 'bolt' as const
    default:
      return 'terminal' as const
  }
}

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

const toggleActivateImmediately = () => {
  if (isDesktopRoutingRestricted.value) return
  activateImmediately.value = !activateImmediately.value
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
