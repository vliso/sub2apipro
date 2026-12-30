<template>
  <BaseDialog :show="true" :title="t(entry ? 'admin.modelBrands.edit' : 'admin.modelBrands.add')"
    width="wide" :show-close-button="!saving" :close-on-escape="!saving" @close="emit('close')">
    <form id="model-brand-form" @submit.prevent="submit">
      <fieldset :disabled="saving" class="min-w-0 space-y-4">
        <div class="grid gap-3 sm:grid-cols-3">
          <div>
            <label class="input-label" for="brand-kind">{{ t('admin.modelBrands.kind') }}</label>
            <Select id="brand-kind" v-model="draft.kind" :options="kinds" :disabled="saving"
              :aria-label="t('admin.modelBrands.kind')" />
          </div>
          <div :class="{ 'sm:col-span-2': draft.kind === 'vendor' }">
            <label class="input-label" for="brand-name">{{ t('admin.modelBrands.name') }}</label>
            <input id="brand-name" v-model="draft.name" class="input" maxlength="64" required />
          </div>
          <div v-if="draft.kind === 'product'">
            <label class="input-label" for="brand-vendor">{{ t('admin.modelBrands.vendorName') }}</label>
            <input id="brand-vendor" v-model="draft.vendor" class="input" maxlength="64" required />
          </div>
        </div>
        <div>
          <div class="grid gap-3 sm:grid-cols-2">
            <div v-for="slot in logos" :key="slot.field"
              class="flex flex-wrap items-center gap-3 rounded-xl border border-[var(--vsve-kumo-hairline)] p-3">
              <div class="flex h-14 w-14 shrink-0 items-center justify-center rounded-lg border border-[var(--vsve-kumo-hairline)]"
                :class="slot.theme === 'dark' ? 'bg-dark-900' : 'bg-white'">
                <BrandSvg v-if="!custom || draft.light_png" :icon-id="draft.id" :override="draft"
                  :theme="slot.theme" class="h-9 w-9" />
                <img v-else-if="slot.theme === 'dark' && draft.dark_png" :src="draft.dark_png" alt="" class="h-9 w-9 object-contain" />
                <Icon v-else name="plus" size="md" class="text-gray-400" />
              </div>
              <div class="min-w-0 flex-1">
                <span class="input-label">{{ t('admin.modelBrands.' + slot.theme) }}</span>
                <div class="flex flex-wrap items-center gap-2">
                  <input :id="slot.field" type="file" hidden accept="image/png"
                    @change="upload($event, slot.field)" />
                  <button type="button" class="btn btn-secondary btn-sm [@media(pointer:coarse)]:min-h-11" :disabled="!!reading"
                    :aria-label="t('admin.modelBrands.' + slot.theme) + ' · ' + t('admin.modelBrands.upload')"
                    @click="choose(slot.field)">{{ t('admin.modelBrands.upload') }}</button>
                  <button v-if="draft[slot.field]" type="button" class="btn btn-secondary btn-sm [@media(pointer:coarse)]:min-h-11" :disabled="!!reading"
                    :aria-label="t('common.remove') + ' ' + t('admin.modelBrands.' + slot.theme)"
                    @click="draft[slot.field] = ''; pngError = false">{{ t('common.remove') }}</button>
                </div>
              </div>
            </div>
          </div>
          <p class="mt-2 text-xs text-gray-500 dark:text-dark-300">{{ t('admin.modelBrands.pngHint') }}</p>
          <p v-if="pngError" role="alert" class="mt-1 text-xs text-red-600 dark:text-red-400">{{ t('admin.modelBrands.pngError') }}</p>
        </div>
        <div>
          <div class="grid gap-3 sm:grid-cols-2">
            <div v-for="field in ruleFields" :key="field">
              <label :for="field" class="input-label">{{ t('admin.modelBrands.' + field) }}</label>
              <textarea :id="field" v-model="rules[field]" rows="3" class="input font-mono" spellcheck="false" />
            </div>
          </div>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-300">{{ t('admin.modelBrands.rulesHint') }}</p>
        </div>
        <div class="rounded-xl bg-[var(--vsve-kumo-elevated)] p-3">
          <label for="match-brand" class="input-label">{{ t('admin.modelBrands.trial') }}</label>
          <div class="flex flex-wrap items-center gap-3">
            <input id="match-brand" v-model="trial" class="input min-w-0 flex-1 basis-48 scroll-mb-28"
              :placeholder="t('admin.modelBrands.trialHint')" />
            <output v-if="trial.trim()" class="flex min-w-0 items-center gap-2 break-all text-sm">
              <BrandSvg v-if="match" class="h-6 w-6 shrink-0" :icon-id="match.id" :override="match" />
              {{ match?.name || t('admin.modelBrands.noMatch') }}
            </output>
          </div>
        </div>
      </fieldset>
    </form>
    <template #footer>
      <div class="flex flex-wrap items-center justify-end gap-2">
        <p v-if="attempted && error" role="alert" class="min-w-0 flex-1 basis-44 text-xs text-red-600 dark:text-red-400">
          {{ t('admin.modelBrands.' + error) }}
        </p>
        <button class="btn btn-secondary" :disabled="saving" @click="emit('close')">{{ t('common.cancel') }}</button>
        <button type="submit" form="model-brand-form" class="btn btn-primary" :disabled="saving || !!reading">
          {{ t('common.save') }}
        </button>
      </div>
    </template>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import BrandSvg from '@/components/icons/BrandSvg'
import Icon from '@/components/icons/Icon.vue'
import { matchBrand, validateBrands, type ModelBrand } from '@/utils/modelBrand'

const props = defineProps<{ entry?: ModelBrand, model: string, items: ModelBrand[], saving: boolean }>()
const emit = defineEmits<{ close: [], save: [items: ModelBrand[]] }>()
const { t } = useI18n()
const kinds = computed(() => ['vendor', 'product'].map(value => ({ value, label: t('admin.modelBrands.' + value) })))
const logos = [{ field: 'light_png', theme: 'light' }, { field: 'dark_png', theme: 'dark' }] as const
type LogoField = typeof logos[number]['field']
const reading = ref<LogoField | null>(null)
const pngError = ref(false)
const attempted = ref(false)
const draft = reactive<ModelBrand>(props.entry ? { ...props.entry } : {
  id: 'custom-' + Array.from(crypto.getRandomValues(new Uint8Array(12)), n => n.toString(16).padStart(2, '0')).join(''),
  name: '', kind: 'vendor', vendor: '', light_png: '', dark_png: '', aliases: [], prefixes: [],
})
const custom = draft.id.startsWith('custom-')
const trial = ref(props.model)
const ruleFields = ['aliases', 'prefixes'] as const
const rules = reactive({
  aliases: [...draft.aliases, props.model].filter(Boolean).join('\n'),
  prefixes: draft.prefixes.join('\n'),
})

function normalize(value: string) {
  return [...new Set(value.split('\n').map(line => line.trim().toLowerCase()).filter(Boolean))]
}

const next = computed(() => {
  const current = {
    ...draft,
    name: draft.name.trim(),
    vendor: draft.kind === 'product' ? draft.vendor.trim() : '',
    aliases: normalize(rules.aliases),
    prefixes: normalize(rules.prefixes),
  }
  return [...props.items.filter(item => item.id !== draft.id), current]
})
const match = computed(() => trial.value.trim() ? matchBrand(trial.value.trim(), next.value) : null)
const error = computed(() => custom && !draft.light_png ? 'missingLogo' : validateBrands(next.value))

function submit() {
  attempted.value = true
  if (!props.saving && !reading.value && !error.value) emit('save', next.value)
}

function choose(field: LogoField) {
  document.getElementById(field)?.click()
}

async function upload(event: Event, field: LogoField) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || reading.value) return
  reading.value = field
  pngError.value = false
  try {
    if (file.type !== 'image/png' || file.size > 128 * 1024) throw new Error('png')
    const url = await new Promise<string>((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(String(reader.result))
      reader.onerror = reader.onabort = reject
      reader.readAsDataURL(file)
    })
    // Inspect the PNG signature and IHDR dimensions before decoding the image.
    const header = atob(url.split(',')[1].slice(0, 32))
    if (!header.startsWith('\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR')) throw new Error('header')
    const view = new DataView(Uint8Array.from(header, char => char.charCodeAt(0)).buffer)
    if ([view.getUint32(16), view.getUint32(20)].some(size => size < 32 || size > 512)) throw new Error('size')
    const image = new Image()
    image.src = url
    await image.decode()
    draft[field] = url
  } catch {
    pngError.value = true
  } finally {
    reading.value = null
  }
}
</script>
