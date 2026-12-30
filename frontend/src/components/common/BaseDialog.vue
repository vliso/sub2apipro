<template>
  <Teleport to="body">
    <Transition name="modal">
      <div
        v-if="show"
        class="modal-overlay"
        :style="zIndexStyle"
        :aria-labelledby="dialogId"
        role="dialog"
        aria-modal="true"
        @click.self="handleClose"
      >
        <div ref="viewportRef" class="dialog-viewport">
          <div ref="dialogRef" tabindex="-1" :class="['modal-content', widthClasses]" @click.stop>
            <!-- Header -->
            <div class="modal-header">
              <slot name="header" :title-id="dialogId">
                <h3 :id="dialogId" class="modal-title">
                  {{ title }}
                </h3>
              </slot>
              <button
                v-if="showCloseButton"
                @click="emit('close')"
                class="-mr-2 rounded-xl p-2 text-gray-400 transition-colors hover:bg-gray-100 hover:text-gray-600 focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500/30 focus-visible:ring-offset-2 dark:text-dark-500 dark:hover:bg-dark-700 dark:hover:text-dark-300 dark:focus-visible:ring-offset-dark-900"
                aria-label="Close modal"
              >
                <Icon name="x" size="md" />
              </button>
            </div>

            <!-- Body -->
            <div ref="modalBodyRef" class="modal-body">
              <slot></slot>
            </div>

            <!-- Footer -->
            <div v-if="$slots.footer" class="modal-footer">
              <slot name="footer"></slot>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script lang="ts">
let dialogIdCounter = 0
</script>

<script setup lang="ts">
import { computed, watch, onBeforeUnmount, ref, nextTick } from 'vue'
import { getTopDialogElement, registerDialog, isTopDialog } from '@/utils/dialogStack'
import Icon from '@/components/icons/Icon.vue'
import { useDialogViewport } from '@/composables/useDialogViewport'

// 生成唯一ID以避免多个对话框时ID冲突
const dialogId = `modal-title-${++dialogIdCounter}`

// 焦点管理
const dialogRef = ref<HTMLElement | null>(null)
const viewportRef = ref<HTMLElement | null>(null)
useDialogViewport(viewportRef, dialogRef)
const modalBodyRef = ref<HTMLElement | null>(null)
let previousActiveElement: HTMLElement | null = null

type DialogWidth = 'narrow' | 'normal' | 'wide' | 'extra-wide' | 'full'

interface Props {
  show: boolean
  title: string
  width?: DialogWidth
  closeOnEscape?: boolean
  closeOnClickOutside?: boolean
  showCloseButton?: boolean
  zIndex?: number
}

interface Emits {
  (e: 'close'): void
}

const props = withDefaults(defineProps<Props>(), {
  width: 'normal',
  closeOnEscape: true,
  closeOnClickOutside: false,
  showCloseButton: true,
  zIndex: 50
})

const emit = defineEmits<Emits>()

// Custom z-index style (overrides the default z-50 from CSS)
const zIndexStyle = computed(() => {
  return props.zIndex !== 50 ? { zIndex: props.zIndex } : undefined
})

const widthClasses = computed(() => {
  // Width guidance: narrow=confirm/short prompts, normal=standard forms,
  // wide=multi-section forms or rich content, extra-wide=analytics/tables,
  // full=full-screen or very dense layouts.
  const widths: Record<DialogWidth, string> = {
    narrow: 'max-w-md',
    normal: 'max-w-lg',
    wide: 'w-full sm:max-w-2xl md:max-w-3xl lg:max-w-4xl',
    'extra-wide': 'w-full sm:max-w-3xl md:max-w-4xl lg:max-w-5xl xl:max-w-6xl',
    full: 'w-full sm:max-w-4xl md:max-w-5xl lg:max-w-6xl xl:max-w-7xl'
  }
  return widths[props.width]
})

const handleClose = () => {
  if (props.closeOnClickOutside) {
    emit('close')
  }
}

let release: (() => void) | undefined

function closeLayer() {
  if (!release) return
  const restore = isTopDialog(dialogRef.value)
  release()
  release = undefined
  if (restore) {
    if (previousActiveElement?.isConnected && !previousActiveElement.closest('[inert]')) {
      previousActiveElement.focus({ preventScroll: true })
    } else {
      getTopDialogElement()?.focus({ preventScroll: true })
    }
  }
  previousActiveElement = null
}

watch(
  () => props.show,
  async (open) => {
    if (!open) return closeLayer()
    previousActiveElement = document.activeElement as HTMLElement | null
    const unregister = registerDialog({
      element: () => dialogRef.value,
      zIndex: props.zIndex,
      trapFocus: true,
      onEscape: () => {
        if (props.closeOnEscape) emit('close')
      }
    })
    release = unregister
    await nextTick()
    if (release !== unregister || !isTopDialog(dialogRef.value)) return
    if (modalBodyRef.value) modalBodyRef.value.scrollTop = 0
    const focusTarget = dialogRef.value?.querySelector<HTMLElement>(
      'button:not(:disabled), [href], input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])'
    ) ?? dialogRef.value
    focusTarget?.focus({ preventScroll: true })
  },
  { immediate: true }
)

onBeforeUnmount(closeLayer)
</script>
