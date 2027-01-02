<template>
  <AppLayout>
    <TablePageLayout>
      <template #filters>
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex max-w-full gap-1 rounded-lg bg-[var(--vsve-kumo-elevated)] p-1">
            <button
              v-for="tab in tabs" :key="tab" :aria-pressed="active === tab"
              class="rounded-md px-3 py-1.5 text-sm font-medium [@media(pointer:coarse)]:min-h-11"
              :class="active === tab ? 'bg-[var(--vsve-kumo-base)] shadow-sm' : 'text-gray-500 dark:text-dark-300'"
              @click="switchTab(tab)"
            >{{ t('admin.modelBrands.' + tab) }}</button>
          </div>
          <div class="flex min-w-0 flex-1 flex-wrap items-center justify-end gap-2 max-sm:basis-full">
            <div class="relative min-w-0 flex-1 max-[480px]:basis-full sm:max-w-64">
              <Icon name="search" size="md" class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
              <input v-model="search" type="search" class="input pl-10" :placeholder="placeholder" :aria-label="placeholder" />
            </div>
            <button class="btn btn-secondary max-[480px]:mr-auto" :aria-label="t('common.refresh')" :disabled="busy" @click="refresh">
              <Icon name="refresh" size="md" :class="{ 'animate-spin': busy }" />
            </button>
            <button class="btn btn-primary shrink-0" :disabled="busy || loadFailed" @click="openEditor()">
              <Icon name="plus" size="md" class="mr-1" />{{ t('admin.modelBrands.add') }}
            </button>
          </div>
        </div>
        <p v-if="active === 'unknown'" class="mt-2 text-xs text-gray-500 dark:text-dark-300">
          {{ t('admin.modelBrands.unknownHint') }}
        </p>
      </template>
      <template #table>
        <InlineErrorRetry v-if="loadFailed || (active === 'unknown' && modelFailed)"
          :message="t(loadFailed ? 'admin.modelBrands.loadError' : 'admin.modelBrands.modelError')"
          :retrying="busy" @retry="refresh" />
        <DataTable v-else-if="active === 'list'" key="brands" row-key="id"
          sticky-through="name" sticky-actions-column compact
          :columns="columns" :data="filtered" :loading="loading">
          <template #cell-name="{ row }">
            <div class="flex min-w-0 items-center gap-2.5">
              <BrandSvg :icon-id="row.id" :override="row" class="h-7 w-7 shrink-0" />
              <div class="min-w-0 whitespace-normal [overflow-wrap:anywhere] sm:max-w-52">
                <div class="font-medium">{{ row.name }}</div>
                <div v-if="row.vendor" class="text-xs text-gray-500 dark:text-dark-300">{{ row.vendor }}</div>
              </div>
            </div>
          </template>
          <template #cell-kind="{ row }">
            {{ t('admin.modelBrands.' + row.kind) }}
            <span class="ml-1 rounded-md bg-[var(--vsve-kumo-elevated)] px-1.5 py-1 text-xs">
              {{ t('admin.modelBrands.' + source(row.id)) }}
            </span>
          </template>
          <template #cell-rules="{ row }">
            <span v-if="source(row.id) !== 'custom'" class="text-gray-500 dark:text-dark-300">
              {{ t('admin.modelBrands.builtin') }}
            </span>
            <span v-if="row.aliases.length || row.prefixes.length || source(row.id) === 'custom'">
              {{ t('admin.modelBrands.ruleCount', { aliases: row.aliases.length, prefixes: row.prefixes.length }) }}
            </span>
          </template>
          <template #cell-actions="{ row }">
            <div class="flex flex-wrap items-center gap-2">
              <button class="btn btn-secondary btn-sm [@media(pointer:coarse)]:min-h-11" :disabled="busy" @click="openEditor(row)">{{ t('common.edit') }}</button>
              <button v-if="source(row.id) !== 'builtin'" class="btn btn-secondary btn-sm [@media(pointer:coarse)]:min-h-11"
                :disabled="busy" @click="removing = row">
                {{ t(source(row.id) === 'custom' ? 'common.delete' : 'admin.modelBrands.restore') }}
              </button>
            </div>
          </template>
          <template #empty>{{ t('admin.modelBrands.none') }}</template>
        </DataTable>
        <DataTable v-else key="models" row-key="id"
          sticky-through="id" sticky-actions-column compact
          :columns="modelColumns" :data="unknown" :loading="busy">
          <template #cell-id="{ value }">
            <span class="block whitespace-normal font-mono [overflow-wrap:anywhere] md:max-w-xs xl:max-w-xl">{{ value }}</span>
          </template>
          <template #cell-actions="{ row }">
            <div class="flex flex-wrap gap-2">
              <button class="btn btn-secondary btn-sm [@media(pointer:coarse)]:min-h-11" :disabled="busy" @click="assigning = row.id">
                {{ t('admin.modelBrands.assign') }}
              </button>
              <button class="btn btn-secondary btn-sm [@media(pointer:coarse)]:min-h-11" :disabled="busy" @click="openEditor(undefined, row.id)">
                {{ t('admin.modelBrands.add') }}
              </button>
            </div>
          </template>
          <template #empty>{{ t(query ? 'admin.modelBrands.none' : 'admin.modelBrands.allKnown') }}</template>
        </DataTable>
      </template>
    </TablePageLayout>
    <BaseDialog :show="!!assigning" :title="t('admin.modelBrands.assign')" @close="assigning = ''">
      <p class="mb-3 break-all font-mono text-sm">{{ assigning }}</p>
      <Select :model-value="''" :options="options" searchable
        :placeholder="t('admin.modelBrands.choose')" :aria-label="t('admin.modelBrands.choose')"
        @change="assign" />
    </BaseDialog>
    <ModelBrandEditor v-if="editor" :entry="editor.entry" :model="editor.model"
      :items="items" :saving="saving" @close="editor = null" @save="save" />
    <ConfirmDialog :show="!!removing" :danger="deleting"
      :title="t(deleting ? 'common.delete' : 'admin.modelBrands.restore')"
      :message="t(deleting ? 'admin.modelBrands.deleteHint' : 'admin.modelBrands.restoreHint', { name: removing?.name })"
      @cancel="removing = null" @confirm="remove" />
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { loadModelBrands, saveModelBrands, listChannelModelIds } from '@/api/admin/modelBrands'
import { builtinBrands, mergeBrands, createBrandMatcher, type ModelBrand } from '@/utils/modelBrand'
import AppLayout from '@/components/layout/AppLayout.vue'
import TablePageLayout from '@/components/layout/TablePageLayout.vue'
import DataTable from '@/components/common/DataTable.vue'
import InlineErrorRetry from '@/components/common/InlineErrorRetry.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import Select from '@/components/common/Select.vue'
import BrandSvg from '@/components/icons/BrandSvg'
import Icon from '@/components/icons/Icon.vue'
import ModelBrandEditor from '@/components/admin/channel/ModelBrandEditor.vue'

const { t } = useI18n()
const app = useAppStore()
const tabs = ['list', 'unknown'] as const
type Tab = typeof tabs[number]
const active = ref<Tab>('list')
const items = ref<ModelBrand[]>([])
const ids = ref<string[] | null>(null)
const loading = ref(false)
const readingModels = ref(false)
const saving = ref(false)
const loadFailed = ref(false)
const modelFailed = ref(false)
const busy = computed(() => loading.value || saving.value || readingModels.value)
const search = ref('')
const query = computed(() => search.value.trim().toLowerCase())
const placeholder = computed(() => t(active.value === 'list' ? 'admin.modelBrands.search' : 'admin.modelBrands.searchModel'))
const editor = ref<{ entry?: ModelBrand, model: string } | null>(null)
const assigning = ref('')
const removing = ref<ModelBrand | null>(null)
const deleting = computed(() => !!removing.value && source(removing.value.id) === 'custom')
const brands = computed(() => mergeBrands(items.value))
const builtinIds = new Set(builtinBrands.map(item => item.id))
const modified = computed(() => new Set(items.value.map(item => item.id)))
function source(id: string) {
  if (!builtinIds.has(id)) return 'custom'
  return modified.value.has(id) ? 'modified' : 'builtin'
}

const columns = computed(() => [
  { key: 'name', label: t('admin.modelBrands.brand') },
  { key: 'kind', label: t('admin.modelBrands.kind') },
  { key: 'rules', label: t('admin.modelBrands.rules') },
  { key: 'actions', label: t('common.actions') },
])
const modelColumns = computed(() => [
  { key: 'id', label: t('admin.modelBrands.model') },
  { key: 'actions', label: t('common.actions') },
])
const options = computed(() => brands.value.map(item => ({
  value: item.id, label: [item.name, item.vendor || t('admin.modelBrands.' + item.kind)].join(' · '),
})))
const filtered = computed(() => brands.value.filter(item =>
  [item.name, item.vendor, ...item.aliases, ...item.prefixes].some(value => value.toLowerCase().includes(query.value))))
const unmatched = computed(() => {
  const match = createBrandMatcher(items.value)
  return [...new Set(ids.value)].filter(id => !match(id))
})
const unknown = computed(() => unmatched.value.filter(id => id.toLowerCase().includes(query.value)).map(id => ({ id })))

async function loadModels() {
  if (readingModels.value) return
  readingModels.value = true
  modelFailed.value = false
  try {
    ids.value = await listChannelModelIds()
  } catch {
    modelFailed.value = true
  } finally {
    readingModels.value = false
  }
}

function switchTab(tab: Tab) {
  if (active.value === tab) return
  active.value = tab
  search.value = ''
  if (tab === 'unknown' && !ids.value && !loading.value && !loadFailed.value) void loadModels()
}

async function refresh() {
  loading.value = true
  loadFailed.value = false
  ids.value = null
  modelFailed.value = false
  try {
    items.value = await loadModelBrands()
    if (active.value === 'unknown') await loadModels()
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

function openEditor(entry?: ModelBrand, model = '') {
  editor.value = { entry, model }
}

function assign(id: string | number | boolean | null) {
  const target = brands.value.find(item => item.id === id)
  if (target) openEditor(target, assigning.value)
  assigning.value = ''
}

async function save(next: ModelBrand[]) {
  if (saving.value) return
  saving.value = true
  try {
    items.value = await saveModelBrands(next)
    editor.value = null
    app.showSuccess(t('common.saved'))
  } catch {
    app.showError(t('admin.modelBrands.saveError'))
  } finally {
    saving.value = false
  }
}

function remove() {
  if (!removing.value) return
  const id = removing.value.id
  removing.value = null
  void save(items.value.filter(item => item.id !== id))
}

onMounted(refresh)
</script>
