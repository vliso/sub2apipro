<template>
  <div :class="flat ? 'px-4 py-3.5 sm:px-5 sm:py-4' : 'card p-5'">
    <!-- Primary Filters Grid (Uniformly aligned columns) -->
    <div :class="primaryGridClass">
      <!-- User Search -->
      <div ref="userSearchRef" class="usage-filter-dropdown relative min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('admin.usage.userFilter') }}
        </label>
        <div class="relative">
          <input
            v-model="userKeyword"
            type="text"
            class="input h-9 py-1.5 pr-8 text-xs"
            :placeholder="t('admin.usage.searchUserPlaceholder')"
            @input="debounceUserSearch"
            @focus="showUserDropdown = true"
          />
          <button
            v-if="filters.user_id"
            type="button"
            @click="clearUser"
            class="absolute right-2 top-1/2 -translate-y-1/2 rounded p-0.5 text-xs text-gray-400 transition-colors hover:text-gray-700 dark:hover:text-gray-200"
            aria-label="Clear user filter"
          >
            ✕
          </button>
        </div>
        <div
          v-if="showUserDropdown && (userResults.length > 0 || userKeyword)"
          class="absolute z-50 mt-1 max-h-60 w-full overflow-auto rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] py-1 text-xs shadow-lg"
        >
          <button
            v-for="u in userResults"
            :key="u.id"
            type="button"
            @click="selectUser(u)"
            class="flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-elevated)] dark:text-gray-200"
          >
            <span class="truncate">
              {{ u.email }}<span v-if="u.deleted" class="ml-1 text-[11px] text-gray-400">（{{ t('admin.usage.userDeletedBadge') }}）</span>
            </span>
            <span class="vsve-mono-num shrink-0 text-[11px] text-gray-400">#{{ u.id }}</span>
          </button>
        </div>
      </div>

      <!-- API Key Search -->
      <div ref="apiKeySearchRef" class="usage-filter-dropdown relative min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('usage.apiKeyFilter') }}
        </label>
        <div class="relative">
          <input
            v-model="apiKeyKeyword"
            type="text"
            class="input h-9 py-1.5 pr-8 text-xs"
            :placeholder="t('admin.usage.searchApiKeyPlaceholder')"
            @input="debounceApiKeySearch"
            @focus="onApiKeyFocus"
          />
          <button
            v-if="filters.api_key_id"
            type="button"
            @click="onClearApiKey"
            class="absolute right-2 top-1/2 -translate-y-1/2 rounded p-0.5 text-xs text-gray-400 transition-colors hover:text-gray-700 dark:hover:text-gray-200"
            aria-label="Clear API key filter"
          >
            ✕
          </button>
        </div>
        <div
          v-if="showApiKeyDropdown && apiKeyResults.length > 0"
          class="absolute z-50 mt-1 max-h-60 w-full overflow-auto rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] py-1 text-xs shadow-lg"
        >
          <button
            v-for="k in apiKeyResults"
            :key="k.id"
            type="button"
            @click="selectApiKey(k)"
            class="flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-elevated)] dark:text-gray-200"
          >
            <span class="truncate">{{ k.name || `#${k.id}` }}</span>
            <span class="vsve-mono-num shrink-0 text-[11px] text-gray-400">#{{ k.id }}</span>
          </button>
        </div>
      </div>

      <!-- Model Filter -->
      <div class="min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('usage.model') }}
        </label>
        <Select v-model="filters.model" :options="modelOptions" searchable @change="emitChange" />
      </div>

      <!-- Account Filter -->
      <div ref="accountSearchRef" class="usage-filter-dropdown relative min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('admin.usage.account') }}
        </label>
        <div class="relative">
          <input
            v-model="accountKeyword"
            type="text"
            class="input h-9 py-1.5 pr-8 text-xs"
            :placeholder="t('admin.usage.searchAccountPlaceholder')"
            @input="debounceAccountSearch"
            @focus="showAccountDropdown = true"
          />
          <button
            v-if="filters.account_id"
            type="button"
            @click="clearAccount"
            class="absolute right-2 top-1/2 -translate-y-1/2 rounded p-0.5 text-xs text-gray-400 transition-colors hover:text-gray-700 dark:hover:text-gray-200"
            aria-label="Clear account filter"
          >
            ✕
          </button>
        </div>
        <div
          v-if="showAccountDropdown && (accountResults.length > 0 || accountKeyword)"
          class="absolute z-50 mt-1 max-h-60 w-full overflow-auto rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] py-1 text-xs shadow-lg"
        >
          <button
            v-for="a in accountResults"
            :key="a.id"
            type="button"
            @click="selectAccount(a)"
            class="flex w-full items-center justify-between gap-2 px-3 py-2 text-left text-gray-800 transition-colors hover:bg-[var(--vsve-kumo-elevated)] dark:text-gray-200"
          >
            <span class="truncate">{{ a.name }}</span>
            <span class="vsve-mono-num shrink-0 text-[11px] text-gray-400">#{{ a.id }}</span>
          </button>
        </div>
      </div>

      <!-- Group Filter -->
      <div class="min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('admin.usage.group') }}
        </label>
        <Select v-model="filters.group_id" :options="groupOptions" searchable @change="emitChange" />
      </div>

      <!-- Error-mode extra filters stay inline in the balanced 4-column grid -->
      <template v-if="mode === 'errors'">
        <div class="min-w-0">
          <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
            {{ t('admin.ops.errorLog.type') }}
          </label>
          <Select v-model="filters.error_phase" :options="errorPhaseOptions" @change="emitChange" />
        </div>
        <div class="min-w-0">
          <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
            {{ t('usage.errors.category') }}
          </label>
          <Select v-model="filters.error_category" :options="errorCategoryOptions" @change="emitChange" />
        </div>
        <div class="min-w-0">
          <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
            {{ t('admin.ops.errorLog.status') }}
          </label>
          <Select v-model="filters.status_code" :options="statusCodeOptions" @change="emitChange" />
        </div>
      </template>

      <!-- Ranking / Cleanup extra filters stay inline -->
      <template v-if="mode === 'ranking' || mode === 'cleanup'">
        <div class="min-w-0">
          <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
            {{ t('usage.type') }}
          </label>
          <Select v-model="filters.request_type" :options="requestTypeOptions" @change="emitChange" />
        </div>
        <div v-if="mode === 'ranking'" class="min-w-0">
          <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
            {{ t('usage.compactionFilter') }}
          </label>
          <Select v-model="filters.native_compaction_v2" :options="compactionOptions" @change="emitChange" />
        </div>
        <div class="min-w-0">
          <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
            {{ t('admin.usage.billingType') }}
          </label>
          <Select v-model="filters.billing_type" :options="billingTypeOptions" @change="emitChange" />
        </div>
      </template>
    </div>

    <!-- Usage Mode Secondary / Advanced Row (v-show preserves DOM & state; razor-aligned 5-col grid) -->
    <div
      v-if="mode === 'usage'"
      v-show="showAdvanced"
      class="mt-3 grid grid-cols-1 gap-x-3 gap-y-2.5 border-t border-[var(--vsve-kumo-hairline)] pt-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5"
    >
      <!-- Request Type Filter -->
      <div class="min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('usage.type') }}
        </label>
        <Select v-model="filters.request_type" :options="requestTypeOptions" @change="emitChange" />
      </div>

      <!-- Native Compaction Filter -->
      <div class="min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('usage.compactionFilter') }}
        </label>
        <Select v-model="filters.native_compaction_v2" :options="compactionOptions" @change="emitChange" />
      </div>

      <!-- Billing Type Filter -->
      <div class="min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('admin.usage.billingType') }}
        </label>
        <Select v-model="filters.billing_type" :options="billingTypeOptions" @change="emitChange" />
      </div>

      <!-- Billing Mode Filter -->
      <div class="min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('admin.usage.billingMode') }}
        </label>
        <Select v-model="filters.billing_mode" :options="billingModeOptions" @change="emitChange" />
      </div>

      <!-- Upstream Model Audit Filter -->
      <div class="min-w-0">
        <label class="mb-1 block text-[11px] font-medium text-gray-500 dark:text-dark-400">
          {{ t('admin.usage.upstreamModelAudit') }}
        </label>
        <Select v-model="filters.upstream_model_mismatch" :options="upstreamModelMismatchOptions" @change="emitChange" />
      </div>
    </div>

    <!-- Unified Compact Action Bar (VSVE Kumo style) -->
    <div
      v-if="showActions"
      class="mt-3.5 flex flex-wrap items-center justify-between gap-2.5 border-t border-[var(--vsve-kumo-hairline)] pt-3"
    >
      <div class="flex items-center gap-2">
        <button
          v-if="mode === 'usage'"
          type="button"
          class="inline-flex h-8 items-center gap-1.5 rounded-md border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-elevated)] px-2.5 text-xs font-medium text-gray-700 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-950 dark:text-gray-300 dark:hover:text-white"
          @click="showAdvanced = !showAdvanced"
        >
          <svg
            class="h-3.5 w-3.5 transition-transform duration-150"
            :class="showAdvanced ? 'rotate-180' : ''"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7" />
          </svg>
          <span>{{ showAdvanced ? t('admin.usage.lessFilters') : t('admin.usage.moreFilters') }}</span>
          <span
            v-if="activeAdvancedFilterCount > 0"
            class="vsve-mono-num inline-flex h-4 min-w-[16px] items-center justify-center rounded-full bg-gray-950 px-1 text-[10px] font-semibold text-white dark:bg-white dark:text-gray-950"
          >
            {{ activeAdvancedFilterCount }}
          </span>
        </button>
      </div>

      <div class="flex flex-wrap items-center justify-end gap-2">
        <button type="button" @click="$emit('refresh')" class="btn btn-secondary btn-sm h-8">
          {{ t('common.refresh') }}
        </button>
        <button type="button" @click="$emit('reset')" class="btn btn-secondary btn-sm h-8">
          {{ t('common.reset') }}
        </button>
        <slot name="after-reset" />
        <template v-if="mode === 'usage'">
          <span class="hidden h-4 w-px bg-[var(--vsve-kumo-hairline)] sm:inline-block" aria-hidden="true" />
          <button
            type="button"
            @click="$emit('cleanup')"
            class="inline-flex h-8 items-center justify-center rounded-md border border-rose-200/90 bg-rose-50/70 px-3 text-xs font-medium text-rose-600 transition-colors hover:border-rose-300 hover:bg-rose-100/80 dark:border-rose-500/30 dark:bg-rose-500/10 dark:text-rose-400 dark:hover:bg-rose-500/20"
          >
            {{ t('admin.usage.cleanup.button') }}
          </button>
          <button type="button" @click="$emit('export')" :disabled="exporting" class="btn btn-primary btn-sm h-8">
            {{ t('usage.exportExcel') }}
          </button>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, shallowRef, onMounted, onUnmounted, toRef, watch, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import Select, { type SelectOption } from '@/components/common/Select.vue'
import { COMMON_ERROR_STATUS_CODES } from '@/utils/errorBadges'
import type { SimpleApiKey, SimpleUser } from '@/api/admin/usage'

type ModelValue = Record<string, any>

interface Props {
  modelValue: ModelValue
  exporting: boolean
  startDate: string
  endDate: string
  showActions?: boolean
  modelOptions?: string[]
  /**
   * errors 模式:隐藏用量专属字段/按钮,显示错误类型+状态码(错误请求 tab 用)
   * ranking 模式:同 usage 但隐藏计费模式筛选与清理/导出按钮(用户排行 tab 用)
   * cleanup 模式:只显示清理接口支持的筛选项(清理弹窗用)
   */
  mode?: 'usage' | 'errors' | 'ranking' | 'cleanup'
  /** 嵌入统一卡片内使用：去掉自身卡片外观 */
  flat?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  showActions: true,
  mode: 'usage',
  flat: false
})
const emit = defineEmits([
  'update:modelValue',
  'change',
  'refresh',
  'reset',
  'export',
  'cleanup'
])

const { t } = useI18n()
const filters = toRef(props, 'modelValue')

const showAdvanced = shallowRef(false)

const primaryGridClass = computed(() => {
  if (props.mode === 'errors' || props.mode === 'ranking') {
    return 'grid grid-cols-1 gap-x-3 gap-y-2.5 sm:grid-cols-2 lg:grid-cols-4'
  }
  if (props.mode === 'cleanup') {
    return 'grid grid-cols-1 gap-x-3 gap-y-2.5 sm:grid-cols-2 lg:grid-cols-3'
  }
  return 'grid grid-cols-1 gap-x-3 gap-y-2.5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5'
})

const activeAdvancedFilterCount = computed(() => {
  let count = 0
  if (filters.value.request_type != null && filters.value.request_type !== '') count++
  if (filters.value.native_compaction_v2 != null) count++
  if (filters.value.billing_type != null && filters.value.billing_type !== '') count++
  if (filters.value.billing_mode != null && filters.value.billing_mode !== '') count++
  if (filters.value.upstream_model_mismatch != null) count++
  return count
})

const userSearchRef = ref<HTMLElement | null>(null)
const apiKeySearchRef = ref<HTMLElement | null>(null)
const accountSearchRef = ref<HTMLElement | null>(null)

const userKeyword = shallowRef('')
const userResults = ref<SimpleUser[]>([])
const showUserDropdown = shallowRef(false)
let userSearchTimeout: ReturnType<typeof setTimeout> | null = null
let userSearchSequence = 0

const apiKeyKeyword = shallowRef('')
const apiKeyResults = ref<SimpleApiKey[]>([])
const showApiKeyDropdown = shallowRef(false)
let apiKeySearchTimeout: ReturnType<typeof setTimeout> | null = null

interface SimpleAccount {
  id: number
  name: string
}
const accountKeyword = shallowRef('')
const accountResults = ref<SimpleAccount[]>([])
const showAccountDropdown = shallowRef(false)
let accountSearchTimeout: ReturnType<typeof setTimeout> | null = null

const modelOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allModels') },
  ...(props.modelOptions ?? []).map((m) => ({ value: m, label: m })),
])
const groupOptions = ref<SelectOption[]>([{ value: null, label: t('admin.usage.allGroups') }])

const requestTypeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allTypes') },
  { value: 'ws_v2', label: t('usage.ws') },
  { value: 'live', label: t('usage.live') },
  { value: 'stream', label: t('usage.stream') },
  { value: 'sync', label: t('usage.sync') },
  { value: 'cyber', label: t('usage.cyber') }
])

const compactionOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.allCompactionTypes') },
  { value: true, label: t('usage.compactionOnly') }
])

const billingTypeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingTypes') },
  { value: 0, label: t('admin.usage.billingTypeBalance') },
  { value: 1, label: t('admin.usage.billingTypeSubscription') }
])

// 错误类型对应后端 phase 参数(与错误表"类型"徽章同语义)
const errorPhaseOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allTypes') },
  { value: 'upstream', label: t('admin.ops.errorLog.typeUpstream') },
  { value: 'account_auth', label: t('admin.ops.errorLog.typeAccountAuth') },
  { value: 'request', label: t('admin.ops.errorLog.typeRequest') },
  { value: 'auth', label: t('admin.ops.errorLog.typeAuth') },
  { value: 'routing', label: t('admin.ops.errorLog.typeRouting') },
  { value: 'internal', label: t('admin.ops.errorLog.typeInternal') },
])

// 分类码同用户端 /usage 错误筛选;"other" 无法反查为过滤条件,刻意不列
const errorCategoryCodes = ['auth', 'rate_limit', 'quota', 'invalid_request', 'service_unavailable', 'upstream', 'internal', 'cyber']

const errorCategoryOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.errors.allCategories') },
  ...errorCategoryCodes.map((c) => ({ value: c, label: t('usage.errors.categories.' + c) })),
])

const statusCodeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('usage.errors.allStatuses') },
  ...COMMON_ERROR_STATUS_CODES.map((c) => ({ value: c, label: String(c) })),
])

const billingModeOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allBillingModes') },
  { value: 'token', label: t('admin.usage.billingModeToken') },
  { value: 'per_request', label: t('admin.usage.billingModePerRequest') },
  { value: 'image', label: t('admin.usage.billingModeImage') },
  { value: 'video', label: t('admin.usage.billingModeVideo') }
])

const upstreamModelMismatchOptions = computed<SelectOption[]>(() => [
  { value: null, label: t('admin.usage.allUpstreamModelAudit') },
  { value: true, label: t('admin.usage.upstreamModelMismatchOnly') },
  { value: false, label: t('admin.usage.upstreamModelMatchedOnly') }
])

const emitChange = () => emit('change')

const clearPendingUserSearch = () => {
  if (userSearchTimeout) {
    clearTimeout(userSearchTimeout)
    userSearchTimeout = null
  }
  userSearchSequence += 1
}

const debounceUserSearch = () => {
  clearPendingUserSearch()
  const query = userKeyword.value.trim()
  if (!query) {
    userResults.value = []
    return
  }

  const sequence = userSearchSequence
  userSearchTimeout = setTimeout(async () => {
    userSearchTimeout = null
    try {
      const results = await adminAPI.usage.searchUsers(query)
      if (sequence === userSearchSequence) {
        userResults.value = results.sort((a, b) => Number(a.deleted) - Number(b.deleted))
      }
    } catch {
      if (sequence === userSearchSequence) {
        userResults.value = []
      }
    }
  }, 300)
}

const debounceApiKeySearch = () => {
  if (apiKeySearchTimeout) clearTimeout(apiKeySearchTimeout)
  apiKeySearchTimeout = setTimeout(async () => {
    try {
      apiKeyResults.value = await adminAPI.usage.searchApiKeys(
        filters.value.user_id,
        apiKeyKeyword.value || ''
      )
    } catch {
      apiKeyResults.value = []
    }
  }, 300)
}

const selectUser = async (u: SimpleUser) => {
  clearPendingUserSearch()
  userKeyword.value = u.email
  showUserDropdown.value = false
  filters.value.user_id = u.id
  clearApiKey()

  // Auto-load API keys for this user
  try {
    apiKeyResults.value = await adminAPI.usage.searchApiKeys(u.id, '')
  } catch {
    apiKeyResults.value = []
  }

  emitChange()
}

const clearUser = () => {
  clearPendingUserSearch()
  userKeyword.value = ''
  userResults.value = []
  showUserDropdown.value = false
  filters.value.user_id = undefined
  clearApiKey()
  emitChange()
}

const selectApiKey = (k: SimpleApiKey) => {
  apiKeyKeyword.value = k.name || String(k.id)
  showApiKeyDropdown.value = false
  filters.value.api_key_id = k.id
  emitChange()
}

const clearApiKey = () => {
  apiKeyKeyword.value = ''
  apiKeyResults.value = []
  showApiKeyDropdown.value = false
  filters.value.api_key_id = undefined
}

const onClearApiKey = () => {
  clearApiKey()
  emitChange()
}

const debounceAccountSearch = () => {
  if (accountSearchTimeout) clearTimeout(accountSearchTimeout)
  accountSearchTimeout = setTimeout(async () => {
    if (!accountKeyword.value) {
      accountResults.value = []
      return
    }
    try {
      const res = await adminAPI.accounts.list(1, 20, { search: accountKeyword.value })
      accountResults.value = res.items.map((a) => ({ id: a.id, name: a.name }))
    } catch {
      accountResults.value = []
    }
  }, 300)
}

const selectAccount = (a: SimpleAccount) => {
  accountKeyword.value = a.name
  showAccountDropdown.value = false
  filters.value.account_id = a.id
  emitChange()
}

const clearAccount = () => {
  accountKeyword.value = ''
  accountResults.value = []
  showAccountDropdown.value = false
  filters.value.account_id = undefined
  emitChange()
}

const onApiKeyFocus = () => {
  showApiKeyDropdown.value = true
  // Trigger search if no results yet
  if (apiKeyResults.value.length === 0) {
    debounceApiKeySearch()
  }
}

const onDocumentClick = (e: MouseEvent) => {
  const target = e.target as Node | null
  if (!target) return

  const clickedInsideUser = userSearchRef.value?.contains(target) ?? false
  const clickedInsideApiKey = apiKeySearchRef.value?.contains(target) ?? false
  const clickedInsideAccount = accountSearchRef.value?.contains(target) ?? false

  if (!clickedInsideUser) showUserDropdown.value = false
  if (!clickedInsideApiKey) showApiKeyDropdown.value = false
  if (!clickedInsideAccount) showAccountDropdown.value = false
}

watch(
  () => props.startDate,
  (value) => {
    filters.value.start_date = value
  },
  { immediate: true }
)

watch(
  () => props.endDate,
  (value) => {
    filters.value.end_date = value
  },
  { immediate: true }
)

watch(
  () => filters.value.user_id,
  (userId) => {
    if (!userId) {
      clearPendingUserSearch()
      userKeyword.value = ''
      userResults.value = []
    }
  }
)

watch(
  () => filters.value.api_key_id,
  (apiKeyId) => {
    if (!apiKeyId) {
      apiKeyKeyword.value = ''
      apiKeyResults.value = []
    }
  }
)

watch(
  () => filters.value.account_id,
  (accountId) => {
    if (!accountId) {
      accountKeyword.value = ''
      accountResults.value = []
    }
  }
)

onMounted(async () => {
  document.addEventListener('click', onDocumentClick)
  try {
    const gs = await adminAPI.groups.list(1, 1000)
    groupOptions.value.push(...gs.items.map((g: any) => ({ value: g.id, label: g.name })))
  } catch {
    // Ignore filter option loading errors (page still usable)
  }
})

onUnmounted(() => {
  clearPendingUserSearch()
  document.removeEventListener('click', onDocumentClick)
})

// 供外部(如用户排行下钻)在程序化设置 user_id 后回显选中的用户邮箱
const setUserKeyword = (email: string) => {
  clearPendingUserSearch()
  userKeyword.value = email
  userResults.value = []
  showUserDropdown.value = false
}

const getUserSearchRevision = () => userSearchSequence

defineExpose({ getUserSearchRevision, setUserKeyword })
</script>
