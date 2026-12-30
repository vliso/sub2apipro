import { watch, type Ref } from 'vue'

// Keep the backdrop full-screen. Only the inner positioning area follows the
// keyboard and pinch zoom. VisualViewport already reports CSS pixels.
export function useDialogViewport(
  viewport: Ref<HTMLElement | null>,
  panel: Ref<HTMLElement | null>
) {
  watch([viewport, panel], ([area, dialog], _, onCleanup) => {
    if (!area || !dialog) return
    const visible = window.visualViewport
    const body = dialog.querySelector<HTMLElement>(':scope > .modal-body')
    const header = dialog.querySelector<HTMLElement>(':scope > .modal-header')
    const footer = dialog.querySelector<HTMLElement>(':scope > .modal-footer')
    let frame: number | undefined
    let atBottom = false

    // Capture the boundary before a height change alters the scroll range.
    const rememberEnd = (event: Event) => {
      const current = dialog.classList.contains('dialog-scroll-all') ? dialog : body
      if (current && event.target === current) {
        atBottom = current.scrollTop > 0 && current.scrollHeight - current.clientHeight - current.scrollTop <= 1
      }
    }

    function update() {
      frame = undefined
      if (!area || !dialog) return
      if (visible && visible.height > 0 && visible.width > 0) {
        Object.assign(area.style, {
          left: visible.offsetLeft + 'px',
          top: visible.offsetTop + 'px',
          width: visible.width + 'px',
          height: visible.height + 'px'
        })
      }
      // With less than one field of space, scroll the entire panel instead
      // of leaving an inaccessible sliver between the header and footer.
      // Guard against short dialogs on large desktops whose natural height is
      // small (space < 64) even though the body does not overflow and the
      // viewport has ample vertical budget.
      const headerHeight = header?.offsetHeight ?? 0
      const footerHeight = footer?.offsetHeight ?? 0
      const space = dialog.clientHeight - headerHeight - footerHeight
      const bodyOverflowing = body ? body.scrollHeight > body.clientHeight + 1 : false
      const areaStyle = getComputedStyle(area)
      const padY = (parseFloat(areaStyle.paddingTop) || 0) + (parseFloat(areaStyle.paddingBottom) || 0)
      const areaHeight = visible && visible.height > 0 ? visible.height : area.clientHeight
      const budgetSpace = Math.max(dialog.clientHeight, areaHeight - padY) - headerHeight - footerHeight
      const whole = dialog.clientHeight > 0 && space < 64 && (bodyOverflowing || budgetSpace < 64)
      if (!body || whole === dialog.classList.contains('dialog-scroll-all')) return

      // Switching the scroll owner would otherwise take a long form back to
      // the very first field when the keyboard opens or the device rotates.
      const offset = whole ? body.scrollTop : dialog.scrollTop
      dialog.classList.toggle('dialog-scroll-all', whole)
      const next = whole ? dialog : body
      const adjusted = whole ? offset + headerHeight : offset - headerHeight
      next.scrollTop = atBottom ? next.scrollHeight : offset > 0 ? Math.max(0, adjusted) : 0
      const active = document.activeElement
      if (active instanceof HTMLElement && body.contains(active) &&
        active.matches('input:not([type=checkbox]):not([type=radio]), textarea, [contenteditable=true]')) {
        active.scrollIntoView?.({ block: 'nearest', inline: 'nearest' })
      }
    }

    function schedule() {
      if (frame === undefined) frame = window.requestAnimationFrame(update)
    }

    update()
    dialog.addEventListener('scroll', rememberEnd)
    body?.addEventListener('scroll', rememberEnd)
    const observer = typeof ResizeObserver !== 'undefined' ? new ResizeObserver(schedule) : null
    observer?.observe(dialog)
    for (const child of dialog.children) observer?.observe(child)
    window.addEventListener('resize', schedule)
    visible?.addEventListener('resize', schedule)
    visible?.addEventListener('scroll', schedule)
    onCleanup(() => {
      if (frame !== undefined) window.cancelAnimationFrame(frame)
      observer?.disconnect()
      dialog.removeEventListener('scroll', rememberEnd)
      body?.removeEventListener('scroll', rememberEnd)
      window.removeEventListener('resize', schedule)
      visible?.removeEventListener('resize', schedule)
      visible?.removeEventListener('scroll', schedule)
    })
  }, { flush: 'post' })
}
