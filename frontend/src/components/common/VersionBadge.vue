<template>
  <div v-if="currentVersion" class="relative">
    <span
      class="inline-flex items-center rounded-lg bg-gray-100 px-2 py-0.5 text-xs font-medium text-gray-600 dark:bg-dark-800 dark:text-dark-400"
    >
      v{{ currentVersion }}
    </span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '@/stores'

const props = defineProps<{
  version?: string
}>()

const appStore = useAppStore()
const currentVersion = computed(() => appStore.currentVersion || props.version || '')
</script>
