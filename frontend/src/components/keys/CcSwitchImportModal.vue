<template>
  <BaseDialog
    :show="show"
    :title="t('keys.ccsClientSelect.title')"
    width="normal"
    @close="emit('close')"
  >
    <div v-if="apiKey" class="space-y-4">
      <!-- Monochrome Context Summary Strip (matches UseKeyModal Kumo hairline bar) -->
      <div
        class="flex flex-wrap items-center justify-between gap-2.5 rounded-xl border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-3.5 py-2.5 text-xs"
      >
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

      <!-- Target Client Selection -->
      <div class="space-y-2">
        <div class="flex items-center justify-between gap-2">
          <span class="text-xs font-medium text-gray-700 dark:text-dark-200">
            {{ t('keys.ccsClientSelect.selectClientLabel') }}
          </span>
          <span class="text-[11px] text-gray-400 dark:text-dark-400">
            {{ t('keys.ccsClientSelect.legacyHint') }}
          </span>
        </div>

        <div class="grid grid-cols-1 gap-2 sm:grid-cols-2" role="radiogroup" :aria-label="t('keys.ccsClientSelect.selectClientLabel')">
          <button
            v-for="option in clientOptions"
            :key="option.clientType"
            type="button"
            role="radio"
            :aria-checked="selectedClient === option.clientType"
            :data-ccs-client="option.clientType"
            @click="selectClient(option.clientType)"
            :class="[
              'group relative flex items-start gap-2.5 rounded-xl border p-3 text-left transition-all duration-150',
              selectedClient === option.clientType
                ? 'border-gray-950 bg-[var(--vsve-kumo-base)] ring-1 ring-gray-950 dark:border-white dark:bg-[var(--vsve-kumo-elevated)] dark:ring-white'
                : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] hover:border-gray-400 hover:bg-[var(--vsve-kumo-elevated)] dark:hover:border-dark-500'
            ]"
          >
            <!-- Monochrome icon tile -->
            <span
              :class="[
                'mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg border transition-colors',
                selectedClient === option.clientType
                  ? 'border-gray-950 bg-gray-950 text-white dark:border-white dark:bg-white dark:text-gray-950'
                  : 'border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-recessed)] text-gray-600 group-hover:text-gray-950 dark:text-dark-300 dark:group-hover:text-white'
              ]"
              aria-hidden="true"
            >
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

            <!-- Monochrome selection checkmark -->
            <span
              v-if="selectedClient === option.clientType"
              class="absolute right-2.5 top-2.5 flex h-4 w-4 items-center justify-center rounded-full bg-gray-950 text-white dark:bg-white dark:text-gray-950"
              aria-hidden="true"
            >
              <Icon name="check" size="xs" :stroke-width="2.5" />
            </span>
          </button>
        </div>
      </div>

      <!-- Compact Configuration Fields -->
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-300" for="ccs-provider-name">
            {{ t('keys.ccsClientSelect.providerNameLabel') }}
          </label>
          <input
            id="ccs-provider-name"
            v-model="providerName"
            type="text"
            class="input w-full text-sm"
            :placeholder="t('keys.ccsClientSelect.providerNamePlaceholder')"
          />
        </div>
        <div>
          <label class="mb-1 block text-xs font-medium text-gray-700 dark:text-dark-300" for="ccs-default-model">
            {{
              selectedMeta?.requiresModel
                ? t('keys.ccsClientSelect.modelRequiredLabel')
                : t('keys.ccsClientSelect.modelLabel')
            }}
          </label>
          <input
            id="ccs-default-model"
            v-model="model"
            type="text"
            class="input w-full font-mono text-sm"
            :placeholder="t('keys.ccsClientSelect.modelPlaceholder')"
          />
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
          :disabled="!canSubmit"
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
            :disabled="!canSubmit"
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
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Icon from '@/components/icons/Icon.vue'
import { useAppStore } from '@/stores/app'
import { useClipboard } from '@/composables/useClipboard'
import type { ApiKey } from '@/types'
import {
  CC_SWITCH_USAGE_SCRIPT,
  buildCcSwitchImportDeeplink,
  claudeDesktopRequiresRouting,
  detectClientOs,
  getCcSwitchClientOptionsForPlatform,
  getDefaultCcSwitchModel,
  launchCcSwitchDeeplink,
  resolveCcSwitchImportConfig,
  type CcSwitchClientType
} from '@/utils/ccswitchImport'

interface Props {
  show: boolean
  apiKey: ApiKey | null
  baseUrl: string
  siteName: string
}

interface Emits {
  (e: 'close'): void
}

const props = defineProps<Props>()
const emit = defineEmits<Emits>()

const { t } = useI18n()
const appStore = useAppStore()
const { copyToClipboard } = useClipboard()

const selectedClient = ref<CcSwitchClientType>('claude')
const providerName = ref('')
const model = ref('')
const activateImmediately = ref(false)
const lastSentTab = ref<string | null>(null)
const copied = ref(false)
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
const effectiveBaseUrl = computed(() => {
  const configured = props.baseUrl?.trim()
  if (configured) return configured
  return typeof window !== 'undefined' && window.location?.origin
    ? window.location.origin
    : 'https://api.vsve.ai'
})

const clientOptions = computed(() =>
  getCcSwitchClientOptionsForPlatform(effectivePlatform.value)
)

const selectedMeta = computed(
  () => clientOptions.value.find((option) => option.clientType === selectedClient.value) || null
)

const currentTargetTab = computed(
  () => selectedMeta.value?.ccSwitchTab || 'Claude'
)

const maskedApiKey = computed(() => {
  const key = props.apiKey?.key || ''
  if (key.length <= 12) return key
  return `${key.slice(0, 7)}...${key.slice(-4)}`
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

const canSubmit = computed(() => {
  if (!props.apiKey) return false
  if (selectedMeta.value?.requiresModel && !model.value.trim()) return false
  return true
})

const buildDefaultProviderName = (row: ApiKey): string => {
  const site = (props.siteName || 'VSVE').trim() || 'VSVE'
  const suffix = (row.group?.name || row.name || '').trim()
  if (!suffix || suffix.toLowerCase() === site.toLowerCase()) {
    return site
  }
  return `${site} - ${suffix}`
}

const resetStateForKey = (row: ApiKey | null) => {
  lastSentTab.value = null
  copied.value = false
  if (!row) return
  const platform = row.group?.platform || 'anthropic'
  const options = getCcSwitchClientOptionsForPlatform(platform)
  const initialClient = options[0]?.clientType || 'claude'
  selectedClient.value = initialClient
  providerName.value = buildDefaultProviderName(row)
  model.value = getDefaultCcSwitchModel(platform, initialClient)
  activateImmediately.value = false
}

watch(
  () => [props.show, props.apiKey?.id] as const,
  ([isOpen]) => {
    if (isOpen) {
      resetStateForKey(props.apiKey)
    } else {
      lastSentTab.value = null
      copied.value = false
    }
  },
  { immediate: true }
)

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
  lastSentTab.value = null
  if (claudeDesktopRequiresRouting(clientType, model.value)) {
    activateImmediately.value = false
  }
}

const toggleActivateImmediately = () => {
  if (isDesktopRoutingRestricted.value) return
  activateImmediately.value = !activateImmediately.value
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
    ...(effectiveActivateImmediately.value ? { enabled: true } : {}),
    iconUrl
  })
}

const handleLaunch = () => {
  if (!canSubmit.value) return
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
  if (!canSubmit.value) return
  const deeplink = buildCurrentDeeplink()
  if (!deeplink) return

  await copyToClipboard(deeplink, t('keys.ccsClientSelect.deeplinkCopied'))
  copied.value = true
  if (copiedTimer) clearTimeout(copiedTimer)
  copiedTimer = setTimeout(() => {
    copied.value = false
  }, 2000)
}
</script>
