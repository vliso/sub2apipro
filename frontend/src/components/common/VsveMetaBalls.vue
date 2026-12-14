<template>
  <div
    ref="containerRef"
    class="relative h-full w-full overflow-hidden select-none"
    @pointermove="handlePointerMove"
    @pointerleave="handlePointerLeave"
    @pointerdown="handlePointerBurst"
  >
    <canvas
      v-if="!useFallback"
      ref="canvasRef"
      class="block h-full w-full"
      aria-hidden="true"
    />

    <!-- Graceful SVG Gooey Metaballs fallback (SSR / WebGL unavailable / reduced motion) -->
    <div v-else class="flex h-full w-full items-center justify-center" aria-hidden="true">
      <svg class="h-full w-full max-w-[320px]" viewBox="0 0 260 160">
        <defs>
          <filter :id="filterId">
            <feGaussianBlur in="SourceGraphic" stdDeviation="6.5" result="blur" />
            <feColorMatrix
              in="blur"
              mode="matrix"
              values="1 0 0 0 0  0 1 0 0 0  0 0 1 0 0  0 0 0 24 -10"
              result="goo"
            />
            <feComposite in="SourceGraphic" in2="goo" operator="atop" />
          </filter>
        </defs>
        <g :filter="`url(#${filterId})`" :fill="fallbackFill">
          <circle cx="84" cy="72" r="14" class="vsve-goo-blob-a" />
          <circle cx="152" cy="88" r="17" class="vsve-goo-blob-b" />
          <circle cx="118" cy="48" r="10" class="vsve-goo-blob-c" />
          <circle cx="182" cy="54" r="9" class="vsve-goo-blob-d" />
          <circle cx="96" cy="116" r="11" class="vsve-goo-blob-e" />
        </g>
      </svg>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useThemeMode } from '@/composables/useThemeMode'

const props = withDefaults(
  defineProps<{
    ballCount?: number
    animationSize?: number
    speed?: number
    clumpFactor?: number
    enableMouseInteraction?: boolean
    globalPointer?: boolean
    cursorBallSize?: number
    stretch?: number
    color?: string
  }>(),
  {
    ballCount: 13,
    animationSize: 30,
    speed: 0.34,
    clumpFactor: 1.0,
    enableMouseInteraction: true,
    globalPointer: false,
    cursorBallSize: 2.35,
    stretch: 0.36,
    color: '',
  }
)

const { isDark } = useThemeMode()
const containerRef = ref<HTMLElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)
const useFallback = ref(false)
const filterId = `vsve-goo-${Math.random().toString(36).slice(2, 8)}`

const fallbackFill = computed(() => {
  if (props.color) return props.color
  return isDark.value ? '#ffffff' : '#09090b'
})

// Pointer state in world coordinates (updated every frame)
const pointer = {
  nx: 0,
  ny: 0,
  wx: 0,
  wy: 0,
  vx: 0,
  vy: 0,
  active: false,
  burst: 0,
}

function handlePointerMove(e: PointerEvent): void {
  if (!props.enableMouseInteraction || !containerRef.value) return
  const rect = containerRef.value.getBoundingClientRect()
  if (!rect.width || !rect.height) return
  pointer.nx = (e.clientX - rect.left) / rect.width - 0.5
  pointer.ny = 0.5 - (e.clientY - rect.top) / rect.height
  pointer.active = true
}

function handlePointerLeave(): void {
  pointer.active = false
}

function handlePointerBurst(): void {
  if (!props.enableMouseInteraction) return
  pointer.burst = 1.0
}

function parseHexColor(hex: string): [number, number, number] {
  const clean = hex.replace('#', '').trim()
  if (clean.length === 3) {
    return [
      parseInt(clean[0] + clean[0], 16) / 255,
      parseInt(clean[1] + clean[1], 16) / 255,
      parseInt(clean[2] + clean[2], 16) / 255,
    ]
  }
  if (clean.length === 6) {
    return [
      parseInt(clean.slice(0, 2), 16) / 255,
      parseInt(clean.slice(2, 4), 16) / 255,
      parseInt(clean.slice(4, 6), 16) / 255,
    ]
  }
  return isDark.value ? [1.0, 1.0, 1.0] : [0.035, 0.035, 0.043]
}

function resolveBlobColor(): [number, number, number] {
  if (props.color) return parseHexColor(props.color)
  return isDark.value ? [1.0, 1.0, 1.0] : [0.035, 0.035, 0.043]
}

interface BallSpec {
  phase: number
  speedMul: number
  orbitRx: number
  orbitRy: number
  radius: number
  freqX: number
  freqY: number
  tilt: number
  // Live physics state for smooth cursor repulsion & velocity stretch
  x: number
  y: number
  vx: number
  vy: number
  offsetX: number
  offsetY: number
}

const MAX_BALLS = 24

const VERT_SRC = `
attribute vec2 a_pos;
void main() {
  gl_Position = vec4(a_pos, 0.0, 1.0);
}
`

// Authentic React Bits Meta Balls shader:
// - World-space coordinate p = (gl_FragCoord - 0.5 * res) * u_scale (height = animationSize)
// - Anisotropic 2x2 symmetric shape matrix per ball for organic travel stretch & wobble
// - Classic inverse-square potential with uThreshold = 1.3
// - Analytic gradient anti-aliasing for vector-crisp liquid edges
const FRAG_SRC = `
precision highp float;

uniform vec2 u_res;
uniform float u_scale;
uniform vec3 u_color;
uniform int u_count;
uniform vec3 u_balls[${MAX_BALLS}];   // xy = world center, z = r^2
uniform vec3 u_shapes[${MAX_BALLS}];  // symmetric 2x2 inverse stretch matrix (m00, m01, m11)
uniform vec3 u_cursor;                // xy = cursor world pos, z = r^2
uniform vec3 u_cursorShape;           // symmetric 2x2 matrix for cursor blob

void main() {
  vec2 p = (gl_FragCoord.xy - 0.5 * u_res) * u_scale;

  float field = 0.0;
  vec2 grad = vec2(0.0);

  for (int i = 0; i < ${MAX_BALLS}; i++) {
    if (i >= u_count) break;
    vec3 b = u_balls[i];
    vec3 s = u_shapes[i];

    vec2 d = p - b.xy;
    vec2 q = vec2(s.x * d.x + s.y * d.y, s.y * d.x + s.z * d.y);
    float qq = max(dot(q, q), b.z * 1e-4 + 1e-6);
    float v = b.z / qq;
    field += v;

    // Analytic gradient: d/dp (r^2 / |M d|^2) = -2 * (v / qq) * (M^T * q)
    vec2 mq = vec2(s.x * q.x + s.y * q.y, s.y * q.x + s.z * q.y);
    grad += (-2.0 * v / qq) * mq;
  }

  if (u_cursor.z > 0.0001) {
    vec2 d = p - u_cursor.xy;
    vec3 cs = u_cursorShape;
    vec2 q = vec2(cs.x * d.x + cs.y * d.y, cs.y * d.x + cs.z * d.y);
    float qq = max(dot(q, q), u_cursor.z * 1e-4 + 1e-6);
    float v = u_cursor.z / qq;
    field += v;

    vec2 mq = vec2(cs.x * q.x + cs.y * q.y, cs.y * q.x + cs.z * q.y);
    grad += (-2.0 * v / qq) * mq;
  }

  const float threshold = 1.3;
  float slope = max(length(grad) * u_scale, 1e-5);
  float alpha = field > 3.0 * threshold
    ? 1.0
    : clamp((field - threshold) / slope + 0.5, 0.0, 1.0);

  if (alpha < 0.004) discard;
  gl_FragColor = vec4(u_color, alpha);
}
`

let rafId: number | null = null
let resizeObserver: ResizeObserver | null = null
let gl: WebGLRenderingContext | null = null
let uColorLoc: WebGLUniformLocation | null = null

function compileShader(context: WebGLRenderingContext, type: number, source: string): WebGLShader | null {
  const shader = context.createShader(type)
  if (!shader) return null
  context.shaderSource(shader, source)
  context.compileShader(shader)
  if (!context.getShaderParameter(shader, context.COMPILE_STATUS)) {
    context.deleteShader(shader)
    return null
  }
  return shader
}

// Compute symmetric 2x2 matrix for velocity-aligned stretch + subtle wobble
function writeShapeMatrix(
  out: Float32Array,
  offset: number,
  vx: number,
  vy: number,
  stretchStrength: number
): void {
  const speed = Math.hypot(vx, vy)
  if (speed < 0.05 || stretchStrength <= 0.001) {
    out[offset] = 1
    out[offset + 1] = 0
    out[offset + 2] = 1
    return
  }
  const elong = 1 + Math.min(0.42, speed * 0.045 * stretchStrength)
  const invMajor = 1 / elong
  const invMinor = elong // preserve area
  const nx = vx / speed
  const ny = vy / speed
  // R * diag(invMajor, invMinor) * R^T
  out[offset] = invMajor * nx * nx + invMinor * ny * ny
  out[offset + 1] = (invMajor - invMinor) * nx * ny
  out[offset + 2] = invMajor * ny * ny + invMinor * nx * nx
}

onMounted(() => {
  if (typeof window === 'undefined') {
    useFallback.value = true
    return
  }
  const prefersReduced =
    window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (prefersReduced) {
    useFallback.value = true
    return
  }

  const canvas = canvasRef.value
  const container = containerRef.value
  if (!canvas || !container) {
    useFallback.value = true
    return
  }

  const context = canvas.getContext('webgl', {
    alpha: true,
    antialias: true,
    premultipliedAlpha: false,
  })
  if (!context) {
    useFallback.value = true
    return
  }
  gl = context

  const vs = compileShader(gl, gl.VERTEX_SHADER, VERT_SRC)
  const fs = compileShader(gl, gl.FRAGMENT_SHADER, FRAG_SRC)
  if (!vs || !fs) {
    useFallback.value = true
    return
  }

  const program = gl.createProgram()
  if (!program) {
    useFallback.value = true
    return
  }
  gl.attachShader(program, vs)
  gl.attachShader(program, fs)
  gl.linkProgram(program)
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
    useFallback.value = true
    return
  }
  gl.useProgram(program)

  const buffer = gl.createBuffer()
  gl.bindBuffer(gl.ARRAY_BUFFER, buffer)
  gl.bufferData(
    gl.ARRAY_BUFFER,
    new Float32Array([-1, -1, 1, -1, -1, 1, -1, 1, 1, -1, 1, 1]),
    gl.STATIC_DRAW
  )

  const posLoc = gl.getAttribLocation(program, 'a_pos')
  gl.enableVertexAttribArray(posLoc)
  gl.vertexAttribPointer(posLoc, 2, gl.FLOAT, false, 0, 0)

  const uResLoc = gl.getUniformLocation(program, 'u_res')
  const uScaleLoc = gl.getUniformLocation(program, 'u_scale')
  uColorLoc = gl.getUniformLocation(program, 'u_color')
  const uCountLoc = gl.getUniformLocation(program, 'u_count')
  const uBallsLoc = gl.getUniformLocation(program, 'u_balls')
  const uShapesLoc = gl.getUniformLocation(program, 'u_shapes')
  const uCursorLoc = gl.getUniformLocation(program, 'u_cursor')
  const uCursorShapeLoc = gl.getUniformLocation(program, 'u_cursorShape')

  const count = Math.min(MAX_BALLS, Math.max(5, props.ballCount))
  // Deterministic golden-angle seeded distribution so droplets spread cleanly into 4-7 visible blobs
  const specs: BallSpec[] = Array.from({ length: count }, (_, idx) => {
    const frac = (x: number) => x - Math.floor(x)
    const s1 = frac(Math.sin((idx + 1) * 12.9898) * 43758.5453)
    const s2 = frac(Math.sin((idx + 1) * 78.233) * 19341.231)
    const s3 = frac(Math.sin((idx + 1) * 39.425) * 61234.789)
    const s4 = frac(Math.sin((idx + 1) * 91.173) * 28419.517)

    // Mix of small satellite droplets (0.75-1.15) and medium primary blobs (1.25-1.85)
    const isPrimary = idx < Math.max(3, Math.floor(count * 0.42))
    const radius = isPrimary ? 1.3 + s3 * 0.55 : 0.72 + s3 * 0.48

    // Generous orbital radii in world units (canvas height = 30 -> y in [-15, 15])
    const orbitRx = (4.6 + s1 * 6.4) * props.clumpFactor
    const orbitRy = (3.8 + s2 * 5.4) * props.clumpFactor

    return {
      phase: (idx / count) * Math.PI * 2 + s4 * 1.1,
      speedMul: (idx % 2 === 0 ? 1 : -1) * (0.55 + s4 * 0.75),
      orbitRx,
      orbitRy,
      radius,
      freqX: 0.68 + (idx % 3) * 0.24,
      freqY: 0.76 + ((idx + 1) % 3) * 0.22,
      tilt: (s1 - 0.5) * 1.4,
      x: 0,
      y: 0,
      vx: 0,
      vy: 0,
      offsetX: 0,
      offsetY: 0,
    }
  })

  const ballData = new Float32Array(MAX_BALLS * 3)
  const shapeData = new Float32Array(MAX_BALLS * 3)
  const cursorShapeData = new Float32Array(3)

  function syncSize(): void {
    if (!canvas || !container || !gl) return
    const dpr = Math.min(window.devicePixelRatio || 1, 2)
    const w = Math.max(1, Math.floor(container.clientWidth * dpr))
    const h = Math.max(1, Math.floor(container.clientHeight * dpr))
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w
      canvas.height = h
      gl.viewport(0, 0, w, h)
    }
  }

  syncSize()
  if (typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(syncSize)
    resizeObserver.observe(container)
  }

  if (props.globalPointer && props.enableMouseInteraction) {
    window.addEventListener('pointermove', handlePointerMove, { passive: true })
    window.addEventListener('pointerdown', handlePointerBurst, { passive: true })
    window.addEventListener('blur', handlePointerLeave)
  }

  const startTime = performance.now()
  let lastTime = startTime
  let cursorRadiusCurr = props.cursorBallSize * 0.7

  function render(now: number): void {
    if (!gl || !canvas) return
    const dt = Math.min(0.05, Math.max(0.001, (now - lastTime) / 1000))
    lastTime = now

    const elapsedSec = (now - startTime) / 1000
    const t = elapsedSec * props.speed

    // Organic budding intro over ~1.1s (matches React Bits intro feel)
    const intro = Math.min(1, elapsedSec / 1.1)
    const easeIntro = 1 - Math.pow(1 - intro, 3)

    const aspect = canvas.width / Math.max(1, canvas.height)
    const scale = props.animationSize / Math.max(1, canvas.height)
    const worldW = props.animationSize * aspect
    const xSpread = Math.min(1.55, Math.max(1.0, aspect * 0.72))

    // Cursor blob target: follows mouse when hovering, gently orbits when idle
    const targetCx = pointer.active
      ? pointer.nx * worldW
      : Math.cos(t * 0.62) * 5.2 * xSpread * easeIntro
    const targetCy = pointer.active
      ? pointer.ny * props.animationSize
      : Math.sin(t * 0.85) * 4.2 * easeIntro

    const prevWx = pointer.wx
    const prevWy = pointer.wy
    const smooth = pointer.active ? 0.14 : 0.05
    pointer.wx += (targetCx - pointer.wx) * smooth
    pointer.wy += (targetCy - pointer.wy) * smooth
    pointer.vx = (pointer.wx - prevWx) / dt
    pointer.vy = (pointer.wy - prevWy) / dt

    const targetCursorR = pointer.active ? props.cursorBallSize : props.cursorBallSize * 0.72
    cursorRadiusCurr += (targetCursorR - cursorRadiusCurr) * 0.1
    pointer.burst *= Math.pow(0.08, dt)

    const burstBoost = pointer.burst * 4.2

    for (let i = 0; i < count; i++) {
      const s = specs[i]
      const angle = t * s.speedMul + s.phase
      const rx = (s.orbitRx * xSpread + burstBoost) * easeIntro
      const ry = (s.orbitRy + burstBoost * 0.75) * easeIntro

      const baseX = Math.cos(angle * s.freqX + s.tilt) * rx
      const baseY = Math.sin(angle * s.freqY - s.tilt) * ry

      // Close-range cursor core repulsion (pushes droplets aside so user can slice through them)
      if (pointer.active) {
        const dx = baseX + s.offsetX - pointer.wx
        const dy = baseY + s.offsetY - pointer.wy
        const dist = Math.hypot(dx, dy)
        const repulseRange = props.cursorBallSize + s.radius + 2.4
        if (dist > 0.001 && dist < repulseRange) {
          const push = (1 - dist / repulseRange) * 0.9
          s.offsetX += (dx / dist) * push
          s.offsetY += (dy / dist) * push
        }
      }

      // Spring-damp repulsion offset back toward natural orbit
      const damp = Math.pow(0.06, dt)
      s.offsetX *= damp
      s.offsetY *= damp

      const nx = baseX + s.offsetX
      const ny = baseY + s.offsetY
      const nvx = (nx - s.x) / dt
      const nvy = (ny - s.y) / dt
      s.vx += (nvx - s.vx) * 0.25
      s.vy += (nvy - s.vy) * 0.25
      s.x = nx
      s.y = ny

      const wobble = 1 + Math.sin(elapsedSec * 1.9 + s.phase * 2.0) * 0.055
      const r = s.radius * wobble * (0.55 + 0.45 * easeIntro)

      ballData[i * 3] = s.x
      ballData[i * 3 + 1] = s.y
      ballData[i * 3 + 2] = r * r

      writeShapeMatrix(shapeData, i * 3, s.vx, s.vy, props.stretch)
    }

    writeShapeMatrix(cursorShapeData, 0, pointer.vx, pointer.vy, props.stretch * 0.85)

    const [cr, cg, cb] = resolveBlobColor()
    gl.clearColor(0, 0, 0, 0)
    gl.clear(gl.COLOR_BUFFER_BIT)
    gl.uniform2f(uResLoc, canvas.width, canvas.height)
    gl.uniform1f(uScaleLoc, scale)
    gl.uniform3f(uColorLoc, cr, cg, cb)
    gl.uniform1i(uCountLoc, count)
    gl.uniform3fv(uBallsLoc, ballData)
    gl.uniform3fv(uShapesLoc, shapeData)
    gl.uniform3f(
      uCursorLoc,
      pointer.wx,
      pointer.wy,
      cursorRadiusCurr * cursorRadiusCurr * easeIntro
    )
    gl.uniform3fv(uCursorShapeLoc, cursorShapeData)
    gl.drawArrays(gl.TRIANGLES, 0, 6)

    rafId = requestAnimationFrame(render)
  }

  rafId = requestAnimationFrame(render)
})

watch(isDark, () => {
  if (gl && uColorLoc) {
    const [cr, cg, cb] = resolveBlobColor()
    gl.uniform3f(uColorLoc, cr, cg, cb)
  }
})

onBeforeUnmount(() => {
  if (props.globalPointer && props.enableMouseInteraction && typeof window !== 'undefined') {
    window.removeEventListener('pointermove', handlePointerMove)
    window.removeEventListener('pointerdown', handlePointerBurst)
    window.removeEventListener('blur', handlePointerLeave)
  }
  if (rafId !== null) cancelAnimationFrame(rafId)
  resizeObserver?.disconnect()
  resizeObserver = null
  gl = null
})
</script>

<style scoped>
@keyframes vsveGooDriftA {
  0%, 100% { transform: translate(0, 0); }
  50% { transform: translate(28px, -12px); }
}
@keyframes vsveGooDriftB {
  0%, 100% { transform: translate(0, 0); }
  50% { transform: translate(-26px, -10px); }
}
@keyframes vsveGooDriftC {
  0%, 100% { transform: translate(0, 0); }
  50% { transform: translate(22px, 24px); }
}
@keyframes vsveGooDriftD {
  0%, 100% { transform: translate(0, 0); }
  50% { transform: translate(-24px, 22px); }
}
@keyframes vsveGooDriftE {
  0%, 100% { transform: translate(0, 0); }
  50% { transform: translate(26px, -22px); }
}

.vsve-goo-blob-a { animation: vsveGooDriftA 3.2s ease-in-out infinite; }
.vsve-goo-blob-b { animation: vsveGooDriftB 3.6s ease-in-out infinite; }
.vsve-goo-blob-c { animation: vsveGooDriftC 2.9s ease-in-out infinite; }
.vsve-goo-blob-d { animation: vsveGooDriftD 3.9s ease-in-out infinite; }
.vsve-goo-blob-e { animation: vsveGooDriftE 3.4s ease-in-out infinite; }

@media (prefers-reduced-motion: reduce) {
  .vsve-goo-blob-a,
  .vsve-goo-blob-b,
  .vsve-goo-blob-c,
  .vsve-goo-blob-d,
  .vsve-goo-blob-e {
    animation: none;
  }
}
</style>
