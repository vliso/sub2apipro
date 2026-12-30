interface DialogLayer {
  element: () => HTMLElement | null
  zIndex?: number
  onEscape?: () => void
  trapFocus?: boolean
  inertApp?: boolean
}

const layers = new Set<DialogLayer>()
let inertRoot: HTMLElement | null = null
let originalInert: string | null = null
let hadBodyLock = false

function topLayer() {
  let top: DialogLayer | undefined
  for (const layer of layers) {
    if (!top || (layer.zIndex ?? 50) >= (top.zIndex ?? 50)) top = layer
  }
  return top
}

export function isTopDialog(element: HTMLElement | null) {
  return element !== null && topLayer()?.element() === element
}

export function getTopDialogElement(): HTMLElement | null {
  return topLayer()?.element() ?? null
}

function hasHiddenDisplayAncestor(el: HTMLElement, root: HTMLElement): boolean {
  let current: HTMLElement | null = el
  while (current) {
    if (getComputedStyle(current).display === 'none') return true
    if (current === root) break
    current = current.parentElement
  }
  return false
}

function focusableElements(root: HTMLElement) {
  const controls = root.querySelectorAll<HTMLElement>(
    'button, a[href], input, select, textarea, iframe, [tabindex], [contenteditable="true"]'
  )
  return Array.from(controls).filter(el =>
    el.tabIndex >= 0 && !el.matches(':disabled, input[type="hidden"]') &&
    !el.closest('[hidden], [inert], [aria-hidden="true"]') &&
    !hasHiddenDisplayAncestor(el, root) &&
    getComputedStyle(el).visibility !== 'hidden'
  )
}

function handleKeydown(event: KeyboardEvent) {
  if (event.defaultPrevented || event.isComposing || event.keyCode === 229) return
  const layer = topLayer()
  if (!layer) return
  // Select teleports its listbox outside the dialog; it owns its keyboard events.
  if (event.target instanceof Element && event.target.closest('[role="listbox"]')) return
  if (event.key === 'Escape') {
    if (layer.element()?.querySelector('.date-picker-dropdown')) return
    event.preventDefault()
    layer.onEscape?.()
    return
  }
  if (!layer.trapFocus || event.key !== 'Tab') return
  const root = layer.element()
  if (!root) return
  const controls = focusableElements(root)
  const index = controls.indexOf(document.activeElement as HTMLElement)
  if (index === -1 || (event.shiftKey ? index === 0 : index === controls.length - 1)) {
    event.preventDefault()
    const next = event.shiftKey ? controls[controls.length - 1] : controls[0]
    ;(next ?? root).focus()
  }
}

function syncInert() {
  if (Array.from(layers).some(layer => layer.inertApp)) {
    if (inertRoot) return
    const app = document.getElementById('app')
    if (!app) return
    inertRoot = app
    originalInert = app.getAttribute('inert')
    app.setAttribute('inert', '')
  } else if (inertRoot) {
    if (originalInert === null) inertRoot.removeAttribute('inert')
    else inertRoot.setAttribute('inert', originalInert)
    inertRoot = null
  }
}

export function registerDialog(layer: DialogLayer): () => void {
  if (layers.size === 0) {
    hadBodyLock = document.body.classList.contains('modal-open')
    document.body.classList.add('modal-open')
    document.addEventListener('keydown', handleKeydown)
  }
  layers.add(layer)
  syncInert()
  return () => {
    if (!layers.delete(layer)) return
    syncInert()
    if (layers.size === 0) {
      document.body.classList.toggle('modal-open', hadBodyLock)
      document.removeEventListener('keydown', handleKeydown)
    }
  }
}
