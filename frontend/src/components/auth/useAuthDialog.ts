import { onBeforeUnmount, watch, type Ref } from 'vue'
import { getTopDialogElement, isTopDialog, registerDialog } from '@/utils/dialogStack'

// Register only after Teleport has moved the dialog outside the application root,
// and release immediately when `open` becomes false (without waiting for leave transitions).
export function useAuthDialog(
  root: Ref<HTMLElement | null>,
  open: Ref<boolean>,
  zIndex: number,
  onEscape: () => void,
  initialFocus?: (root: HTMLElement) => HTMLElement | null,
) {
  let release: (() => void) | undefined
  let registeredEl: HTMLElement | null = null

  function focusDialog() {
    const el = root.value
    if (!open.value || !el || !isTopDialog(el)) return
    const target = initialFocus?.(el) ?? el
    target.focus({ preventScroll: true })
  }

  function close() {
    release?.()
    release = undefined
    registeredEl = null
  }

  watch([open, root], ([isOpen, el]) => {
    if (!isOpen || !el) {
      close()
      return
    }
    if (registeredEl === el) return
    close()
    registeredEl = el
    const previous = document.activeElement as HTMLElement | null
    const unregister = registerDialog({
      element: () => el, zIndex, onEscape, trapFocus: true, inertApp: true,
    })
    release = () => {
      const restore = isTopDialog(el)
      unregister()
      if (!restore) return
      if (previous?.isConnected && !previous.closest('[inert]')) {
        previous.focus({ preventScroll: true })
      } else {
        getTopDialogElement()?.focus({ preventScroll: true })
      }
    }
    focusDialog()
  }, { flush: 'post', immediate: true })
  onBeforeUnmount(close)
  return focusDialog
}
