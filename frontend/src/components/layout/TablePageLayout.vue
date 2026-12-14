<template>
  <div class="table-page-layout" :class="{ 'mobile-mode': isMobile }">
    <!-- 固定区域：操作按钮 -->
    <div v-if="$slots.actions" class="layout-section-fixed">
      <slot name="actions" />
    </div>

    <!-- 固定区域：搜索和过滤器 -->
    <div v-if="$slots.filters" class="layout-section-fixed">
      <slot name="filters" />
    </div>

    <!-- 滚动区域：单层极简 1px 细线表格容器 -->
    <div class="layout-section-scrollable">
      <div class="table-scroll-container">
        <slot name="table" />
      </div>
    </div>

    <!-- 固定区域：分页器 -->
    <div v-if="$slots.pagination" class="layout-section-fixed">
      <slot name="pagination" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'

const isMobile = ref(false)

const checkMobile = () => {
  isMobile.value = window.innerWidth < 768
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>

<style scoped>
/* 桌面端：Flexbox 布局（适配 Kumo 顶栏 + 页内标题） */
.table-page-layout {
  @apply flex flex-col gap-4;
  height: calc(100dvh - 168px);
  min-height: 480px;
}

.layout-section-fixed {
  @apply flex-shrink-0;
}

.layout-section-scrollable {
  @apply flex-1 min-h-0 flex flex-col;
}

/* 清爽单层 1px 边框容器（彻底消除双层套娃边框） */
.table-scroll-container {
  @apply flex flex-1 min-h-0 flex-col overflow-hidden rounded-xl;
  background-color: var(--vsve-kumo-base);
  border: 1px solid var(--vsve-kumo-hairline);
}

.table-scroll-container :deep(.table-wrapper) {
  @apply flex-1 overflow-x-auto overflow-y-auto;
  scrollbar-gutter: stable;
}

.table-scroll-container :deep(table) {
  @apply w-full;
  min-width: max-content;
  display: table;
}

.table-scroll-container :deep(thead) {
  background-color: var(--vsve-kumo-elevated);
}

.table-scroll-container :deep(th) {
  @apply px-4 py-2.5 text-left text-[11px] font-medium uppercase tracking-wider text-gray-500 dark:text-dark-400;
  border-bottom: 1px solid var(--vsve-kumo-hairline);
}

.table-scroll-container :deep(td) {
  @apply px-4 py-3 text-[13px] text-gray-800 dark:text-gray-200;
  border-bottom: 1px solid var(--vsve-kumo-hairline);
}

.table-scroll-container :deep(tbody tr:last-child td) {
  border-bottom: 0;
}

/* 移动端：恢复正常滚动 */
.table-page-layout.mobile-mode {
  height: auto;
  min-height: 0;
}

.table-page-layout.mobile-mode .table-scroll-container {
  @apply h-auto overflow-visible bg-transparent border-0;
}
</style>
