<template>
  <button
    type="button"
    @click="toggle"
    :disabled="disabled"
    class="relative inline-flex flex-shrink-0 rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none"
    :class="[
      size === 'sm' ? 'h-5 w-9' : 'h-6 w-11',
      disabled ? 'cursor-not-allowed opacity-50' : 'cursor-pointer',
      monochrome
        ? modelValue
          ? 'bg-gray-950 focus:ring-2 focus:ring-gray-950/30 focus:ring-offset-1 dark:bg-white dark:focus:ring-white/30'
          : 'bg-gray-200 focus:ring-2 focus:ring-gray-400/30 focus:ring-offset-1 dark:bg-dark-700'
        : modelValue
          ? 'bg-primary-600 focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:focus:ring-offset-dark-800'
          : 'bg-gray-200 focus:ring-2 focus:ring-primary-500 focus:ring-offset-2 dark:bg-dark-600 dark:focus:ring-offset-dark-800'
    ]"
    role="switch"
    :aria-checked="modelValue"
  >
    <span
      class="pointer-events-none inline-block transform rounded-full shadow ring-0 transition duration-200 ease-in-out"
      :class="[
        size === 'sm' ? 'h-4 w-4' : 'h-5 w-5',
        modelValue
          ? size === 'sm'
            ? 'translate-x-4'
            : 'translate-x-5'
          : 'translate-x-0',
        monochrome
          ? modelValue
            ? 'bg-white dark:bg-gray-950'
            : 'bg-white dark:bg-dark-300'
          : 'bg-white'
      ]"
    />
  </button>
</template>

<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    modelValue: boolean
    size?: 'sm' | 'md'
    monochrome?: boolean
    disabled?: boolean
  }>(),
  {
    size: 'md',
    monochrome: false,
    disabled: false,
  }
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
}>()

function toggle() {
  if (props.disabled) return
  emit('update:modelValue', !props.modelValue)
}
</script>
