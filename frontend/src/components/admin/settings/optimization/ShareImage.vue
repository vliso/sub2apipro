<template>
  <div class="min-w-0 space-y-2">
    <ContentField
      v-if="!inline"
      v-model="image"
      :label="localText('url')"
      :limit="2048"
      :placeholder="placeholder"
      :inherited="inherited"
      url
    />
    <div class="flex flex-wrap items-center gap-2">
      <input
        ref="picker"
        class="hidden"
        type="file"
        accept="image/jpeg,image/png,image/webp"
        @change="readFile"
      />
      <button type="button" class="btn btn-secondary btn-sm" :disabled="loading" @click="picker?.click()">
        <Icon name="upload" size="sm" class="mr-1.5" />{{ localText(inline ? 'replace' : 'upload') }}
      </button>
      <button v-if="inline" type="button" class="btn btn-secondary btn-sm" @click="reset">
        {{ localText('reset') }}
      </button>
      <span v-if="inline" class="text-xs text-gray-500 dark:text-gray-400"
        >{{ Math.ceil(atobSize / 1024) }} KiB</span
      >
    </div>
    <p class="text-xs leading-5 text-gray-500 dark:text-gray-400">{{ localText('hint') }}</p>
    <p v-if="error" class="text-xs text-red-600 dark:text-red-400" role="alert">{{ error }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ContentField from './ContentField.vue'

defineProps<{ inherited?: string; placeholder?: string }>()
const image = defineModel<string>({ required: true })
const inline = computed(() => image.value.startsWith('data:'))
const atobSize = computed(() => {
  const bytes = image.value.split(',')[1] || ''
  return bytes.length * 0.75 - (bytes.endsWith('==') ? 2 : bytes.endsWith('=') ? 1 : 0)
})
const picker = ref<HTMLInputElement>()
const error = ref('')
const loading = ref(false)
const { t: localText } = useI18n({
  useScope: 'local',
  messages: {
    zh: {
      url: '封面图片地址',
      upload: '上传封面',
      replace: '更换图片',
      reset: '恢复默认',
      hint: '支持 PNG、JPEG、WebP，最大 512 KiB。推荐 1200 × 630。',
      invalid: '请选择格式正确的图片，大小不超过 512 KiB。',
      dimensions: '图片无法读取或尺寸过大，请使用不超过 1600 万像素且每边不超过 8192 像素的图片。'
    },
    en: {
      url: 'Cover image URL',
      upload: 'Upload cover',
      replace: 'Replace image',
      reset: 'Reset',
      hint: 'PNG, JPEG or WebP, up to 512 KiB. Recommended size 1200 × 630.',
      invalid: 'Choose a valid image no larger than 512 KiB.',
      dimensions: 'Image unreadable or too large. Use up to 16 megapixels, 8192 pixels per side.'
    }
  }
})
let reader: FileReader | undefined
function cancelRead() {
  reader?.abort()
  reader = undefined
  loading.value = false
}
onBeforeUnmount(cancelRead)
function reset() {
  cancelRead()
  image.value = ''
  error.value = ''
}
function readFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return
  if (!/^image\/(png|jpeg|webp)$/.test(file.type) || !file.size || file.size > 512 * 1024) {
    error.value = localText('invalid')
    return
  }
  const original = image.value
  loading.value = true
  error.value = ''
  const current = (reader = new FileReader())
  current.onload = async () => {
    if (typeof current.result !== 'string') return
    try {
      const img = new Image()
      img.src = current.result
      await img.decode()
      if (
        !img.naturalWidth ||
        !img.naturalHeight ||
        img.naturalWidth > 8192 ||
        img.naturalHeight > 8192 ||
        img.naturalWidth * img.naturalHeight > 16_000_000
      ) {
        throw new Error('dimensions')
      }
      if (reader === current && original === image.value) image.value = current.result
    } catch {
      if (reader === current) error.value = localText('dimensions')
    } finally {
      if (reader === current) loading.value = false
    }
  }
  current.onerror = () => {
    error.value = localText('invalid')
    loading.value = false
  }
  current.readAsDataURL(file)
}
</script>
