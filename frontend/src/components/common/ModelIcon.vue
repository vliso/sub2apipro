<template>
  <ModelVendorIcon
    class="model-icon"
    :model="model"
    :style="{ width: size, height: size }"
  />
</template>

<script setup lang="ts">
import ModelVendorIcon from '@/components/icons/ModelVendorIcon.vue'

withDefaults(defineProps<{ model: string; size?: string }>(), { size: '18px' })
</script>
