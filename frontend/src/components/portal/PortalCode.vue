<template>
  <pre
    ref="containerRef"
    class="overflow-x-auto font-mono text-xs leading-relaxed text-[#e4e4e7]"
    :class="typewriter ? 'relative' : undefined"
  ><template v-if="typewriter"><span class="sr-only">{{ code }}</span><span class="relative block min-w-max" aria-hidden="true"><code class="pointer-events-none block select-none invisible"><span v-for="(part, index) in parts" :key="`ghost-${index}`" :class="part.style">{{ part.text }}</span></code><code ref="typingLayerRef" class="absolute inset-0 block"><span v-for="(part, index) in visibleParts" :key="`vis-${index}`" :class="part.style">{{ part.text }}</span><span ref="caretRef" class="portal-code-caret">&#8203;</span><span
    v-if="showCursor"
    ref="cursorRef"
    data-testid="portal-code-cursor"
    class="portal-code-cursor"
    :class="[
      `portal-code-cursor--${cursorStyle}`,
      {
        'portal-code-cursor--glide': cursorGlideActive,
        'portal-code-cursor--typing': isTyping,
        'portal-code-cursor--idle': !isTyping,
      },
    ]"
    :style="cursorTransformStyle"
  ><span class="portal-code-cursor__shape" /></span></code></span></template><code v-else><span v-for="(part, index) in parts" :key="index" :class="part.style">{{ part.text }}</span></code></pre>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'

export interface PortalCodeProps {
  code: string
  typewriter?: boolean
  snippetKey?: string
  cursorStyle?: 'bar' | 'underscore' | 'block'
  showCursor?: boolean
  minSpeed?: number
  maxSpeed?: number
  indentSpeed?: number
  newlinePause?: number
  blankLinePause?: number
  initialDelay?: number
}

const props = withDefaults(defineProps<PortalCodeProps>(), {
  typewriter: false,
  snippetKey: '',
  cursorStyle: 'bar',
  showCursor: true,
  minSpeed: 11,
  maxSpeed: 22,
  indentSpeed: 4,
  newlinePause: 70,
  blankLinePause: 120,
  initialDelay: 120,
})

// Only the short, local SDK and HTTP examples use this lexer. Keep every byte of
// whitespace and render text nodes so configured URLs and site names stay text.
const token =
  /#[^\r\n]*|https?:\/\/[^\s"'\\]+|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|\b(?:from|import|const|let|new|await|async|export|true|false|null|True|False|None|POST|GET|curl)\b|\b[A-Za-z_][\w-]*(?=\s*[:=(])|\b\d+(?:\.\d+)?\b/g

function splitGraphemes(value: string): string[] {
  if (!value) return []
  const IntlWithSegmenter = Intl as typeof Intl & {
    Segmenter?: new (
      locales?: string | string[],
      options?: { granularity: 'grapheme' | 'word' | 'sentence' }
    ) => { segment(input: string): Iterable<{ segment: string }> }
  }
  if (typeof IntlWithSegmenter.Segmenter === 'function') {
    const segmenter = new IntlWithSegmenter.Segmenter(undefined, { granularity: 'grapheme' })
    return Array.from(segmenter.segment(value), (seg) => seg.segment)
  }
  return Array.from(value)
}

const parts = computed(() => {
  const result: { text: string; style?: string }[] = []
  const source = props.code
  let cursor = 0
  for (const match of source.matchAll(token)) {
    const start = match.index!
    const text = match[0]
    if (start > cursor) result.push({ text: source.slice(cursor, start) })
    cursor = start + text.length
    let style = 'text-violet-300'
    if (text.startsWith('#')) style = 'text-zinc-400 italic'
    else if (/^["']/.test(text)) style = source[cursor] === ':' ? 'text-sky-300' : 'text-emerald-300'
    else if (/^\d/.test(text)) style = 'text-amber-200'
    else if (/^https?:/.test(text) || /^\s*[:=(]/.test(source.slice(cursor))) style = 'text-sky-300'
    result.push({ text, style })
  }
  if (cursor < source.length) result.push({ text: source.slice(cursor) })
  return result
})

const graphemeParts = computed(() =>
  parts.value.map((part) => ({
    text: part.text,
    style: part.style,
    chars: splitGraphemes(part.text),
  }))
)

const allGraphemes = computed(() => {
  const flat: string[] = []
  for (const part of graphemeParts.value) {
    for (const ch of part.chars) {
      flat.push(ch)
    }
  }
  return flat
})

const containerRef = ref<HTMLElement | null>(null)
const typingLayerRef = ref<HTMLElement | null>(null)
const caretRef = ref<HTMLElement | null>(null)
const cursorRef = ref<HTMLElement | null>(null)

const hasTriggered = ref(false)
const typedLength = ref(0)
const isTyping = ref(false)
const reduceMotion = ref(false)
const cursorPos = ref({ x: 0, y: 0 })
const cursorGlideActive = ref(false)

let lastCursorPos: { x: number; y: number } | null = null
let stepTimer: ReturnType<typeof setTimeout> | null = null
let intersectionObserver: IntersectionObserver | null = null
let resizeObserver: ResizeObserver | null = null
let motionMediaQuery: MediaQueryList | null = null
let scrollListenerAttached = false

const visibleParts = computed(() => {
  if (!props.typewriter) return parts.value
  let remaining = typedLength.value
  if (remaining <= 0) return []
  const out: { text: string; style?: string }[] = []
  for (const part of graphemeParts.value) {
    if (remaining <= 0) break
    if (remaining >= part.chars.length) {
      out.push({ text: part.text, style: part.style })
      remaining -= part.chars.length
    } else {
      out.push({ text: part.chars.slice(0, remaining).join(''), style: part.style })
      remaining = 0
    }
  }
  return out
})

const cursorTransformStyle = computed(() => ({
  transform: `translate3d(${cursorPos.value.x}px, ${cursorPos.value.y}px, 0)`,
}))

function clearStepTimer(): void {
  if (stepTimer !== null) {
    clearTimeout(stepTimer)
    stepTimer = null
  }
}

function updateCursorPosition(instant = false): void {
  if (!props.typewriter || !caretRef.value) return
  const x = caretRef.value.offsetLeft
  const y = caretRef.value.offsetTop
  const shouldSnap =
    instant ||
    !lastCursorPos ||
    reduceMotion.value ||
    Math.abs(lastCursorPos.y - y) > 1
  cursorGlideActive.value = !shouldSnap
  cursorPos.value = { x, y }
  lastCursorPos = { x, y }
}

function isLeadingIndentSpace(chars: string[], index: number): boolean {
  if (chars[index] !== ' ' && chars[index] !== '\t') return false
  for (let i = index - 1; i >= 0; i--) {
    if (chars[i] === '\n') return true
    if (chars[i] !== ' ' && chars[i] !== '\t') return false
  }
  return true
}

function nextCharDelay(chars: string[], typedIndex: number): number {
  const ch = chars[typedIndex]
  if (ch === '\n') {
    const prev = typedIndex > 0 ? chars[typedIndex - 1] : ''
    const next = typedIndex + 1 < chars.length ? chars[typedIndex + 1] : ''
    if (prev === '\n' || next === '\n') {
      return props.blankLinePause
    }
    return props.newlinePause
  }
  if (isLeadingIndentSpace(chars, typedIndex)) {
    return props.indentSpeed
  }
  const min = Math.max(1, Math.min(props.minSpeed, props.maxSpeed))
  const max = Math.max(min, props.maxSpeed)
  return Math.round(min + Math.random() * (max - min))
}

function finishImmediately(): void {
  clearStepTimer()
  typedLength.value = allGraphemes.value.length
  isTyping.value = false
  void nextTick(() => updateCursorPosition(true))
}

function scheduleNextChar(delay: number): void {
  clearStepTimer()
  stepTimer = setTimeout(() => {
    stepTimer = null
    const chars = allGraphemes.value
    if (typedLength.value >= chars.length) {
      isTyping.value = false
      void nextTick(() => updateCursorPosition(true))
      return
    }
    const currentIndex = typedLength.value
    typedLength.value = currentIndex + 1
    void nextTick(() => updateCursorPosition(false))

    if (typedLength.value >= chars.length) {
      isTyping.value = false
      return
    }
    scheduleNextChar(nextCharDelay(chars, currentIndex))
  }, delay)
}

function startTyping(withInitialDelay = true): void {
  clearStepTimer()
  if (!props.typewriter) return
  if (reduceMotion.value) {
    finishImmediately()
    return
  }
  const total = allGraphemes.value.length
  if (total === 0) {
    typedLength.value = 0
    isTyping.value = false
    void nextTick(() => updateCursorPosition(true))
    return
  }
  typedLength.value = 0
  isTyping.value = true
  lastCursorPos = null
  void nextTick(() => updateCursorPosition(true))
  scheduleNextChar(withInitialDelay ? Math.max(0, props.initialDelay) : 0)
}

function isRectNearViewportCenter(rect: DOMRectReadOnly): boolean {
  if (typeof window === 'undefined') return false
  if (rect.height <= 0 || window.innerHeight <= 0) return false
  const viewportHeight = window.innerHeight
  const viewportCenter = viewportHeight / 2
  const rectCenter = rect.top + rect.height / 2
  const inViewport = rect.bottom > viewportHeight * 0.15 && rect.top < viewportHeight * 0.85
  return inViewport && Math.abs(rectCenter - viewportCenter) <= viewportHeight * 0.28
}

function teardownVisibilityTriggers(): void {
  if (intersectionObserver) {
    intersectionObserver.disconnect()
    intersectionObserver = null
  }
  if (scrollListenerAttached && typeof window !== 'undefined') {
    window.removeEventListener('scroll', handleViewportCheck)
    window.removeEventListener('resize', handleViewportCheck)
    scrollListenerAttached = false
  }
}

function triggerReveal(): void {
  if (hasTriggered.value) return
  hasTriggered.value = true
  teardownVisibilityTriggers()
  startTyping(true)
}

function handleViewportCheck(): void {
  if (hasTriggered.value || !containerRef.value) return
  const rect = containerRef.value.getBoundingClientRect()
  if (isRectNearViewportCenter(rect)) {
    triggerReveal()
  }
}

function setupVisibilityTriggers(): void {
  if (!props.typewriter || hasTriggered.value) return
  if (reduceMotion.value) {
    hasTriggered.value = true
    finishImmediately()
    return
  }
  const el = containerRef.value
  if (!el) return

  // If the card is already centered on mount (tall screen / scroll restoration), start immediately.
  const initialRect = el.getBoundingClientRect()
  if (isRectNearViewportCenter(initialRect)) {
    triggerReveal()
    return
  }

  if (typeof IntersectionObserver !== 'undefined') {
    intersectionObserver = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (!entry.isIntersecting) continue
          const rect = entry.boundingClientRect
          if (
            entry.intersectionRatio >= 0.35 ||
            rect.height === 0 ||
            isRectNearViewportCenter(rect)
          ) {
            triggerReveal()
            break
          }
        }
      },
      {
        rootMargin: '-25% 0px -25% 0px',
        threshold: [0, 0.25, 0.35, 0.5],
      }
    )
    intersectionObserver.observe(el)
  } else {
    // Fallback for environments without IntersectionObserver
    triggerReveal()
    return
  }

  if (typeof window !== 'undefined' && !scrollListenerAttached) {
    window.addEventListener('scroll', handleViewportCheck, { passive: true })
    window.addEventListener('resize', handleViewportCheck, { passive: true })
    scrollListenerAttached = true
  }
}

function handleMotionPreferenceChange(event: MediaQueryListEvent): void {
  reduceMotion.value = event.matches
  if (reduceMotion.value && props.typewriter) {
    hasTriggered.value = true
    teardownVisibilityTriggers()
    finishImmediately()
  }
}

watch(
  () => [props.snippetKey, props.code] as const,
  ([nextKey], [prevKey]) => {
    if (!props.typewriter) return
    if (reduceMotion.value) {
      finishImmediately()
      return
    }
    if (nextKey !== prevKey) {
      if (hasTriggered.value) {
        startTyping(false)
      } else {
        typedLength.value = 0
        void nextTick(() => updateCursorPosition(true))
      }
      return
    }
    if (!hasTriggered.value) {
      typedLength.value = 0
      void nextTick(() => updateCursorPosition(true))
      return
    }
    // Same snippet updated asynchronously (e.g. siteName / baseUrl hydrated from settings):
    // keep completed text complete without restarting the animation unnecessarily.
    if (!isTyping.value) {
      typedLength.value = allGraphemes.value.length
      void nextTick(() => updateCursorPosition(true))
    } else if (typedLength.value > allGraphemes.value.length) {
      typedLength.value = allGraphemes.value.length
      isTyping.value = false
      void nextTick(() => updateCursorPosition(true))
    }
  }
)

onMounted(() => {
  if (!props.typewriter) return
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    motionMediaQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    reduceMotion.value = motionMediaQuery.matches
    motionMediaQuery.addEventListener?.('change', handleMotionPreferenceChange)
  }

  if (typeof ResizeObserver !== 'undefined' && typingLayerRef.value) {
    resizeObserver = new ResizeObserver(() => {
      updateCursorPosition(true)
    })
    resizeObserver.observe(typingLayerRef.value)
  }

  void nextTick(() => updateCursorPosition(true))
  setupVisibilityTriggers()
})

onBeforeUnmount(() => {
  clearStepTimer()
  teardownVisibilityTriggers()
  if (resizeObserver) {
    resizeObserver.disconnect()
    resizeObserver = null
  }
  if (motionMediaQuery) {
    motionMediaQuery.removeEventListener?.('change', handleMotionPreferenceChange)
    motionMediaQuery = null
  }
})
</script>

<style scoped>
.portal-code-caret {
  display: inline-block;
  width: 0;
  user-select: none;
}

.portal-code-cursor {
  position: absolute;
  top: 0;
  left: 0;
  pointer-events: none;
  user-select: none;
  white-space: pre;
  color: #fafafa;
  will-change: transform;
}

.portal-code-cursor--glide {
  transition: transform 65ms cubic-bezier(0.22, 1, 0.36, 1);
}

.portal-code-cursor__shape {
  display: inline-block;
  background-color: currentColor;
}

.portal-code-cursor--bar .portal-code-cursor__shape {
  width: max(2px, 0.13em);
  height: 1.15em;
  margin-left: 1px;
  vertical-align: -0.2em;
  border-radius: 1px;
}

.portal-code-cursor--underscore .portal-code-cursor__shape {
  width: 0.56em;
  height: max(2px, 0.12em);
  margin-left: 1px;
  vertical-align: -0.12em;
  border-radius: 1px;
}

.portal-code-cursor--block .portal-code-cursor__shape {
  width: 0.56em;
  height: 1.15em;
  margin-left: 1px;
  vertical-align: -0.2em;
  border-radius: 1px;
}

.portal-code-cursor--typing .portal-code-cursor__shape {
  opacity: 1;
  animation: none;
}

.portal-code-cursor--idle .portal-code-cursor__shape {
  animation: portal-code-cursor-blink 1.1s ease-in-out infinite;
}

@keyframes portal-code-cursor-blink {
  0%,
  35% {
    opacity: 1;
  }
  58%,
  72% {
    opacity: 0;
  }
  92%,
  100% {
    opacity: 1;
  }
}

@media (prefers-reduced-motion: reduce) {
  .portal-code-cursor--glide {
    transition: none;
  }
  .portal-code-cursor--idle .portal-code-cursor__shape {
    animation: none;
    opacity: 0.85;
  }
}
</style>
