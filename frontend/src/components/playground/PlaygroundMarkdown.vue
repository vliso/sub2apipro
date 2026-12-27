<template>
  <div v-html="html" />
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { renderSafeMarkdown } from '@/utils/safeMarkdown'

const props = defineProps<{ content: string }>()
const html = computed(() => renderSafeMarkdown(props.content))
</script>
