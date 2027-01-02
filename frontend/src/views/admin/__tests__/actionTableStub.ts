import { defineComponent } from 'vue'

// 渠道和代理编辑用例只渲染每行的操作栏。显式声明页面传入的表格属性及事件，
// 防止 Vue 将它们透传给多行根节点，同时保留未知属性和事件的告警。
export const ActionTableStub = defineComponent({
  props: [
    'data', 'columns', 'rowDraggable', 'rowKey', 'loading', 'serverSideSort', 'defaultSortKey', 'defaultSortOrder',
    'stickyThrough', 'stickyActionsColumn', 'compact',
  ],
  emits: ['reorder', 'sort'],
  template: '<div v-for="row in data" :key="row.id"><slot name="cell-actions" :row="row" /></div>'
})
