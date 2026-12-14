<template>
  <div
    ref="rootRef"
    class="vsve-tech-text relative overflow-hidden rounded-xl px-2 py-2 -mx-2 transition-colors"
    :class="{ 'vsve-tech-text--hovered': isHovered }"
    @pointerenter="handlePointerEnter"
    @pointermove="handlePointerMove"
    @pointerleave="handlePointerLeave"
    @click="handleClickKick"
  >
    <!-- Blueprint Dashed Frame & Alignment Guides (visible softly on hover) -->
    <svg
      v-if="!reducedMotion"
      class="pointer-events-none absolute inset-0 h-full w-full transition-opacity duration-300"
      :class="isHovered ? 'opacity-100' : 'opacity-0'"
      aria-hidden="true"
    >
      <rect
        x="1"
        y="1"
        width="calc(100% - 2px)"
        height="calc(100% - 2px)"
        rx="10"
        fill="none"
        stroke="rgba(250, 250, 250, 0.16)"
        stroke-width="1"
        stroke-dasharray="4 3"
      />
      <!-- Floating decorative blueprint specks -->
      <circle
        v-for="s in speckDots"
        :key="s.id"
        :cx="`${s.x}%`"
        :cy="`${s.y}%`"
        :r="s.r"
        fill="rgba(250, 250, 250, 0.24)"
      />
    </svg>

    <!-- Intro One-Shot Technical Scan Beam -->
    <div
      v-if="!reducedMotion && showIntroScan"
      class="vsve-tech-scan-beam pointer-events-none absolute inset-y-0 w-24"
      aria-hidden="true"
    />

    <!-- Click Kick Ripple Pulse -->
    <span
      v-if="kickRipple.active"
      class="vsve-tech-kick pointer-events-none absolute rounded-full border border-dashed border-white/50"
      :style="{ left: `${kickRipple.x}px`, top: `${kickRipple.y}px` }"
      aria-hidden="true"
    />

    <!-- Micro Coordinate Readout (subtle blueprint HUD on hover) -->
    <span
      v-if="!reducedMotion"
      class="pointer-events-none absolute right-2 top-1 font-mono text-[10px] tracking-wider text-white/35 transition-opacity duration-200"
      :class="isHovered ? 'opacity-100' : 'opacity-0'"
      aria-hidden="true"
    >
      {{ coordLabel }}
    </span>

    <!-- Layer 1: Crisp Legible Base Copy with Technical Keyword Dashed Tokens -->
    <p class="relative z-10 text-sm leading-relaxed text-[#a1a1aa] sm:text-base">
      <template v-for="(token, idx) in tokenizedText" :key="idx">
        <span
          v-if="token.highlight"
          class="inline-block rounded px-1 -mx-0.5 font-mono text-[0.92em] transition-colors duration-200"
          :class="
            isHovered
              ? 'border border-dashed border-white/30 bg-white/[0.04] text-[#e4e4e7]'
              : 'border border-transparent text-[#d4d4d8]'
          "
        >{{ token.text }}</span>
        <template v-else>{{ token.text }}</template>
      </template>
    </p>

    <!-- Layer 2: Area Reveal Bright Blueprint Overlay Masked Around Cursor -->
    <p
      v-if="!reducedMotion && isHovered"
      class="pointer-events-none absolute inset-0 z-20 px-2 py-2 text-sm leading-relaxed text-white sm:text-base"
      :style="revealMaskStyle"
      aria-hidden="true"
    >
      <template v-for="(token, idx) in tokenizedText" :key="`ov-${idx}`">
        <span
          v-if="token.highlight"
          class="inline-block rounded border border-dashed border-white/55 bg-white/[0.08] px-1 -mx-0.5 font-mono text-[0.92em] text-white"
        >{{ token.text }}</span>
        <template v-else>{{ token.text }}</template>
      </template>
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref, type CSSProperties } from 'vue'

/**
 * VSVE Tech Text — Readable CJK + Latin adaptation of ReactBits TechText.
 * Preserves blueprint dashed framing, area-radius cursor reveal, floating specks,
 * intro scan line, and clickKick ripple while keeping multi-line body text 100% legible.
 */

const props = withDefaults(
  defineProps<{
    text: string
    highlights?: string[]
    reach?: number
    specks?: number
  }>(),
  {
    highlights: () => ['OpenAI', 'Anthropic', 'Gemini', 'Token', '低延迟'],
    reach: 95,
    specks: 12,
  }
)

const rootRef = ref<HTMLElement | null>(null)
const isHovered = ref(false)
const reducedMotion = ref(false)
const showIntroScan = ref(false)

const pointer = reactive({
  x: 0,
  y: 0,
})

const kickRipple = reactive({
  active: false,
  x: 0,
  y: 0,
})
let kickTimer: ReturnType<typeof setTimeout> | null = null
let introTimer: ReturnType<typeof setTimeout> | null = null

// Deterministic subtle blueprint speck positions (no hydration flicker)
const speckDots = computed(() =>
  Array.from({ length: props.specks }, (_, i) => ({
    id: i,
    x: ((i * 37 + 11) % 92) + 4,
    y: ((i * 53 + 17) % 82) + 9,
    r: i % 3 === 0 ? 1.2 : 0.85,
  }))
)

interface TextToken {
  text: string
  highlight: boolean
}

const tokenizedText = computed<TextToken[]>(() => {
  const source = props.text || ''
  const terms = props.highlights.filter((w) => w.trim().length > 0)
  if (!source || terms.length === 0) {
    return [{ text: source, highlight: false }]
  }

  const escaped = terms
    .slice()
    .sort((a, b) => b.length - a.length)
    .map((w) => w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
  const pattern = new RegExp(`(${escaped.join('|')})`, 'gi')
  const parts = source.split(pattern)

  return parts
    .filter((p) => p.length > 0)
    .map((part) => ({
      text: part,
      highlight: terms.some((t) => t.toLowerCase() === part.toLowerCase()),
    }))
})

const coordLabel = computed(() => {
  const x = String(Math.max(0, Math.round(pointer.x))).padStart(3, '0')
  const y = String(Math.max(0, Math.round(pointer.y))).padStart(3, '0')
  return `${x}:${y}`
})

const revealMaskStyle = computed<CSSProperties>(() => {
  const mask = `radial-gradient(circle ${props.reach}px at ${pointer.x}px ${pointer.y}px, rgba(0, 0, 0, 1) 0%, rgba(0, 0, 0, 0.72) 48%, transparent 100%)`
  return {
    maskImage: mask,
    WebkitMaskImage: mask,
  }
})

function updateLocalPointer(e: PointerEvent): void {
  const el = rootRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  pointer.x = e.clientX - rect.left
  pointer.y = e.clientY - rect.top
}

function handlePointerEnter(e: PointerEvent): void {
  if (reducedMotion.value || e.pointerType === 'touch') return
  updateLocalPointer(e)
  isHovered.value = true
}

function handlePointerMove(e: PointerEvent): void {
  if (reducedMotion.value || e.pointerType === 'touch') return
  updateLocalPointer(e)
  if (!isHovered.value) isHovered.value = true
}

function handlePointerLeave(): void {
  isHovered.value = false
}

function handleClickKick(e: MouseEvent): void {
  if (reducedMotion.value || !rootRef.value) return
  const rect = rootRef.value.getBoundingClientRect()
  kickRipple.x = e.clientX - rect.left
  kickRipple.y = e.clientY - rect.top
  kickRipple.active = false
  if (kickTimer) clearTimeout(kickTimer)
  requestAnimationFrame(() => {
    kickRipple.active = true
    kickTimer = setTimeout(() => {
      kickRipple.active = false
    }, 520)
  })
}

onMounted(() => {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    reducedMotion.value = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  }
  if (!reducedMotion.value) {
    showIntroScan.value = true
    introTimer = setTimeout(() => {
      showIntroScan.value = false
    }, 850)
  }
})

onBeforeUnmount(() => {
  if (kickTimer) clearTimeout(kickTimer)
  if (introTimer) clearTimeout(introTimer)
})
</script>

<style scoped>
.vsve-tech-scan-beam {
  background: linear-gradient(
    90deg,
    transparent 0%,
    rgba(250, 250, 250, 0.08) 55%,
    rgba(250, 250, 250, 0.35) 95%,
    transparent 100%
  );
  border-right: 1px dashed rgba(250, 250, 250, 0.45);
  animation: vsveTechScan 0.78s cubic-bezier(0.22, 1, 0.36, 1) forwards;
}

@keyframes vsveTechScan {
  0% {
    left: -96px;
    opacity: 0;
  }
  15% {
    opacity: 1;
  }
  85% {
    opacity: 0.9;
  }
  100% {
    left: 100%;
    opacity: 0;
  }
}

.vsve-tech-kick {
  width: 16px;
  height: 16px;
  margin-left: -8px;
  margin-top: -8px;
  animation: vsveTechKick 0.5s cubic-bezier(0.22, 1, 0.36, 1) forwards;
}

@keyframes vsveTechKick {
  0% {
    transform: scale(0.6);
    opacity: 0.85;
  }
  100% {
    transform: scale(9.5);
    opacity: 0;
  }
}
</style>
