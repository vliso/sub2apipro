<template>
  <div ref="rootRef" class="relative">
    <div class="relative">
      <span
        class="pointer-events-none absolute inset-y-0 left-0 flex items-center pl-3 text-gray-400 dark:text-dark-400"
        aria-hidden="true"
      >
        <ModelVendorIcon v-if="selectedOption" :model="selectedOption.name" size="sm" />
        <Icon v-else name="search" size="xs" />
      </span>
      <input
        :id="inputId"
        ref="inputRef"
        :value="modelValue"
        type="text"
        autocomplete="off"
        class="input h-9 w-full rounded-lg pl-8 pr-8 font-mono text-xs"
        :class="{ 'border-red-500 ring-1 ring-red-500/30 dark:border-red-500': invalid }"
        :placeholder="placeholder"
        :aria-label="ariaLabel"
        :aria-expanded="isOpen"
        aria-autocomplete="list"
        @focus="openDropdown"
        @input="onInput"
        @keydown="onKeydown"
      />
      <button
        v-if="modelValue"
        type="button"
        class="absolute inset-y-0 right-1.5 my-auto inline-flex h-6 w-6 items-center justify-center rounded-md text-gray-400 transition-colors hover:bg-[var(--vsve-kumo-recessed)] hover:text-gray-700 dark:hover:text-dark-200"
        :aria-label="t('common.clear')"
        @mousedown.prevent
        @click="clearValue"
      >
        <Icon name="x" size="xs" />
      </button>
    </div>

    <div
      v-if="isOpen && (filteredOptions.length > 0 || (isFiltering && modelValue.trim().length > 0))"
      class="absolute left-0 right-0 z-[80] mt-1 max-h-48 overflow-y-auto rounded-lg border border-[var(--vsve-kumo-hairline)] bg-[var(--vsve-kumo-base)] p-1 shadow-lg"
      role="listbox"
    >
      <template v-if="filteredOptions.length > 0">
        <button
          v-for="(option, index) in filteredOptions"
          :key="option.name"
          type="button"
          role="option"
          :aria-selected="modelValue === option.name"
          :class="[
            'flex w-full items-center justify-between gap-2 rounded-md px-2 py-1.5 text-left transition-colors [@media(pointer:coarse)]:min-h-11',
            index === highlightedIndex
              ? 'bg-[var(--vsve-kumo-recessed)] text-gray-950 dark:text-white'
              : 'text-gray-700 hover:bg-[var(--vsve-kumo-elevated)] dark:text-dark-200'
          ]"
          @mousedown.prevent
          @mouseenter="highlightedIndex = index"
          @click="selectOption(option.name)"
        >
          <span class="flex min-w-0 items-center gap-2">
            <ModelVendorIcon :model="option.name" size="sm" />
            <span class="min-w-0 font-mono text-xs [overflow-wrap:anywhere]">{{ option.name }}</span>
          </span>
          <Icon
            v-if="modelValue === option.name"
            name="check"
            size="xs"
            class="shrink-0 text-gray-950 dark:text-white"
          />
        </button>
      </template>
      <div
        v-else
        data-test="model-combobox-empty"
        class="px-2 py-3 text-center text-xs text-gray-400 dark:text-dark-400"
      >
        {{ t('keys.ccsClientSelect.noMatchingModel') }}
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'

export interface ModelComboboxOption {
  name: string
  platform?: string
}

const props = withDefaults(
  defineProps<{
    modelValue: string
    options: ModelComboboxOption[]
    placeholder?: string
    inputId?: string
    ariaLabel?: string
    invalid?: boolean
  }>(),
  {
    placeholder: '',
    inputId: undefined,
    ariaLabel: undefined,
    invalid: false,
  }
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
}>()

const { t } = useI18n()
const selectedOption = computed(() => props.options.find(option => option.name === props.modelValue))

const rootRef = ref<HTMLElement | null>(null)
const inputRef = ref<HTMLInputElement | null>(null)
const isOpen = ref(false)
const isFiltering = ref(false)
const highlightedIndex = ref(-1)

const filteredOptions = computed(() => {
  if (!isFiltering.value) return props.options
  const q = props.modelValue.trim().toLowerCase()
  if (!q) return props.options
  return props.options.filter((opt) => opt.name.toLowerCase().includes(q))
})

function openDropdown() {
  isOpen.value = true
  isFiltering.value = false
  highlightedIndex.value = -1
}

function onInput(event: Event) {
  const val = (event.target as HTMLInputElement).value
  emit('update:modelValue', val)
  isOpen.value = true
  isFiltering.value = true
  highlightedIndex.value = -1
}

function selectOption(name: string) {
  emit('update:modelValue', name)
  isOpen.value = false
  isFiltering.value = false
  highlightedIndex.value = -1
}

function clearValue() {
  emit('update:modelValue', '')
  inputRef.value?.focus()
  isOpen.value = true
  isFiltering.value = false
  highlightedIndex.value = -1
}

function onKeydown(event: KeyboardEvent) {
  if (!isOpen.value && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
    openDropdown()
    event.preventDefault()
    return
  }
  if (!isOpen.value) return

  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (filteredOptions.value.length > 0) {
      highlightedIndex.value =
        highlightedIndex.value < 0
          ? 0
          : (highlightedIndex.value + 1) % filteredOptions.value.length
    }
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    if (filteredOptions.value.length > 0) {
      highlightedIndex.value =
        highlightedIndex.value <= 0
          ? filteredOptions.value.length - 1
          : highlightedIndex.value - 1
    }
  } else if (event.key === 'Enter') {
    if (highlightedIndex.value >= 0 && filteredOptions.value[highlightedIndex.value]) {
      event.preventDefault()
      selectOption(filteredOptions.value[highlightedIndex.value].name)
    } else {
      isOpen.value = false
      isFiltering.value = false
    }
  } else if (event.key === 'Escape') {
    isOpen.value = false
    isFiltering.value = false
    highlightedIndex.value = -1
  }
}

function handleDocumentClick(event: MouseEvent) {
  if (!isOpen.value) return
  if (rootRef.value && !rootRef.value.contains(event.target as Node)) {
    isOpen.value = false
    isFiltering.value = false
    highlightedIndex.value = -1
  }
}

function focus() {
  inputRef.value?.focus()
}

defineExpose({ focus })

onMounted(() => {
  document.addEventListener('click', handleDocumentClick)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocumentClick)
})
</script>
