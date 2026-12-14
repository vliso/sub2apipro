<template>
  <div
    ref="containerRef"
    class="pointer-events-none absolute inset-0 overflow-hidden"
    aria-hidden="true"
  >
    <canvas ref="canvasRef" class="block h-full w-full" />
  </div>
</template>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

const props = withDefaults(
  defineProps<{
    colors?: string[]
    colorSpread?: number
    colorSpeed?: number
    lines?: number
    layers?: number
    twist?: number
    direction?: 'clockwise' | 'counterclockwise'
    speed?: number
    spin?: number
    thickness?: number
    warp?: number
    streaks?: number
    depth?: number
    blur?: number
    glow?: number
    brightness?: number
    grain?: number
    fade?: number
    variation?: number
    opacity?: number
    intro?: boolean
    mouseInteraction?: boolean
    mouseStrength?: number
    clickBurst?: boolean
  }>(),
  {
    colors: () => ['#f2f5ff', '#7fb2ff', '#2f6bff'],
    colorSpread: 1,
    colorSpeed: 0.15,
    lines: 5,
    layers: 3,
    twist: 1,
    direction: 'clockwise',
    speed: 0.85,
    spin: 0.2,
    thickness: 1,
    warp: 0.5,
    streaks: 0.6,
    depth: 1,
    blur: 0.35,
    glow: 0.6,
    brightness: 0.95,
    grain: 0.02,
    fade: 0.18,
    variation: 0,
    opacity: 0.44,
    intro: true,
    mouseInteraction: true,
    mouseStrength: 0.9,
    clickBurst: true,
  }
)

const containerRef = ref<HTMLElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)

const VERT_SRC = `#version 300 es
void main() {
  vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
  gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

const SCENE_FRAG_SRC = `#version 300 es
precision highp float;
uniform vec2 uRes, uLook, uDrag;
uniform float uFocal, uTravel, uSpin, uTwist, uLines, uLayers, uWidth, uWarp, uWave, uReach, uBlur;
uniform float uSpread, uHue, uStreaks, uStreakPhase, uSeed, uColorCount, uIntro, uIntroHead;
uniform vec3 uColors[8];
uniform vec4 uPulses[3], uCursor;
out vec4 outColor;
const float TAU = 6.28318530718;

vec3 tint(float t) {
  float x = fract(t) * uColorCount, i = floor(x), f = x - i;
  f = f * f * (3.0 - 2.0 * f);
  return mix(uColors[int(i)], uColors[int(mod(i + 1.0, uColorCount))], f);
}
float hash(float n) { return fract(sin(n * 12.9898 + uSeed * 78.233) * 43758.5453); }

vec3 strand(float k, float d, float layer, float depth, float halfWidth, float edge, float lz) {
  float id = mod(k, uLines) + layer * 13.0;
  float h1 = hash(id), h2 = hash(id + 41.0);
  halfWidth *= 0.7 + 0.6 * hash(id + 7.0);
  float w = max(halfWidth, edge * 0.5);
  float t = clamp((w + edge - d) / (2.0 * edge), 0.0, 1.0);
  float body = t * t * (3.0 - 2.0 * t) * min(1.0, halfWidth / w);
  if (body <= 0.0) return vec3(0.0);
  body *= 1.0 - 0.35 * smoothstep(0.0, w + edge, d);
  float world = depth + uTravel;
  float band = pow(0.5 + 0.5 * sin(world * 1.1 + h1 * TAU + uStreakPhase), 6.0);
  float streak = mix(1.0, 0.3 + 2.6 * band, uStreaks);
  float strength = 0.35 + 0.65 * h2;
  float front = uIntro - h1 * 0.4;
  float reveal = smoothstep(front - 0.3, front, lz);
  float head = exp(-pow((lz - front) / 0.12, 2.0)) * uIntroHead;
  vec3 tone = tint(world * 0.06 * uSpread + uHue + h1 * 0.12);
  return tone * body * (strength * streak * reveal + head * 2.5);
}

float pulses(float lz) {
  float lift = 0.0;
  for (int k = 0; k < 3; k++) {
    vec4 pulse = uPulses[k];
    if (pulse.w <= 0.0) continue;
    float band = lz - pulse.x;
    lift += pulse.y * exp(-band * band / 0.05);
  }
  return lift;
}

void main() {
  float px = 1.0 / uRes.y;
  vec2 screen = (gl_FragCoord.xy - 0.5 * uRes) * px;
  vec2 toCursor = screen - uCursor.xy;
  float spot = dot(toCursor, toCursor);
  float near = exp(-spot / 0.04);
  vec2 uv = screen - toCursor * uCursor.w * near - uDrag * exp(-spot / 0.08) - uLook;
  float r = max(length(uv), 1e-3), angle = atan(uv.y, uv.x), lr = log(r);
  float wave = uWarp * (0.55 * sin(lr * 1.9 + uWave) + 0.3 * sin(lr * 3.7 - uWave * 1.37 + 2.1));
  float slope = uWarp * (1.045 * cos(lr * 1.9 + uWave) + 1.11 * cos(lr * 3.7 - uWave * 1.37 + 2.1));
  float cursor = 1.0 + uCursor.z * near;
  vec3 light = vec3(0.0);
  for (int i = 0; i < 4; i++) {
    float layer = float(i);
    if (layer >= uLayers) break;
    float share = layer / max(uLayers - 1.0, 1.0);
    float radius = pow(1.8, layer);
    float depth = radius * uFocal / r;
    float far = 1.0 - smoothstep(uReach * 0.12, uReach, depth);
    if (far <= 0.0) continue;
    float lz = log(depth);
    float twist = uTwist * mix(1.0, 1.3, share);
    float bend = slope - twist;
    float gap = r * TAU / (uLines * sqrt(1.0 + bend * bend)) / px;
    float dense = smoothstep(2.5, 7.0, gap);
    float spin = uSpin * mix(1.0, 0.5, share) + hash(layer + 91.0) * TAU;
    float phase = (angle - twist * lz - spin - wave) * uLines / TAU;
    float nearest = floor(phase + 0.5);
    float offset = phase - nearest;
    float halfWidth = uWidth * r / radius / px;
    float soft = uBlur * 0.016 * max(log(1.6 / depth), 0.0) / px;
    float edge = sqrt(soft * soft + 0.36);
    float lift = pulses(lz);
    float weight = far * dense * mix(1.0, 0.55, share) * cursor;
    vec3 lit = strand(nearest, abs(offset) * gap, layer, depth, halfWidth, edge, lz);
    lit += strand(nearest + sign(offset), (1.0 - abs(offset)) * gap, layer, depth, halfWidth, edge, lz);
    light += (lit * (1.0 + lift) + vec3(dot(lit, vec3(0.3333))) * lift * 0.8) * weight;
  }
  outColor = vec4(light, 1.0);
}
`

const DOWN_FRAG_SRC = `#version 300 es
precision highp float;
uniform sampler2D uSource;
uniform vec2 uTexel;
uniform float uExposure;
out vec4 outColor;

vec3 pick(vec2 uv) {
  vec3 c = texture(uSource, uv).rgb * uExposure;
  float peak = max(c.r, max(c.g, c.b));
  return c * smoothstep(0.3, 1.4, peak);
}

void main() {
  vec2 uv = gl_FragCoord.xy * 2.0 * uTexel;
  vec2 h = 0.5 * uTexel;
  vec3 sum =
    pick(uv + vec2(-h.x, -h.y)) +
    pick(uv + vec2( h.x, -h.y)) +
    pick(uv + vec2(-h.x,  h.y)) +
    pick(uv + vec2( h.x,  h.y));
  outColor = vec4(sum * 0.25, 1.0);
}
`

const SHRINK_FRAG_SRC = `#version 300 es
precision highp float;
uniform sampler2D uSource;
uniform vec2 uTexel;
out vec4 outColor;

void main() {
  vec2 uv = gl_FragCoord.xy * 2.0 * uTexel;
  vec2 h = 0.5 * uTexel;
  vec3 sum =
    texture(uSource, uv + vec2(-h.x, -h.y)).rgb +
    texture(uSource, uv + vec2( h.x, -h.y)).rgb +
    texture(uSource, uv + vec2(-h.x,  h.y)).rgb +
    texture(uSource, uv + vec2( h.x,  h.y)).rgb;
  outColor = vec4(sum * 0.25, 1.0);
}
`

const BLUR_FRAG_SRC = `#version 300 es
precision highp float;
uniform sampler2D uSource;
uniform vec2 uStep;
uniform vec2 uRes;
out vec4 outColor;

void main() {
  vec2 uv = gl_FragCoord.xy / uRes;
  vec3 c = texture(uSource, uv).rgb * 0.2270270;
  c += texture(uSource, uv + uStep * 1.3846154).rgb * 0.3162162;
  c += texture(uSource, uv - uStep * 1.3846154).rgb * 0.3162162;
  c += texture(uSource, uv + uStep * 3.2307692).rgb * 0.0702703;
  c += texture(uSource, uv - uStep * 3.2307692).rgb * 0.0702703;
  outColor = vec4(c, 1.0);
}
`

const UP_FRAG_SRC = `#version 300 es
precision highp float;
uniform sampler2D uBase;
uniform sampler2D uSource;
uniform vec2 uRes;
out vec4 outColor;

void main() {
  vec2 uv = gl_FragCoord.xy / uRes;
  vec3 c = texture(uBase, uv).rgb + texture(uSource, uv).rgb;
  outColor = vec4(c, 1.0);
}
`

const COMPOSITE_FRAG_SRC = `#version 300 es
precision highp float;
uniform sampler2D uScene;
uniform sampler2D uBloom;
uniform vec2 uRes;
uniform float uExposure;
uniform float uGlow;
uniform float uFade;
uniform float uGrain;
uniform float uFrame;
uniform float uOpacity;
out vec4 outColor;

float feather(float x, float margin) {
  if (margin <= 0.0001) return 1.0;
  float edge = min(x, 1.0 - x);
  float t = clamp(edge / margin, 0.0, 1.0);
  return t * t * t * (t * (t * 6.0 - 15.0) + 10.0);
}

float h31(vec3 p) {
  p = fract(p * 0.1031);
  p += dot(p, p.yzx + 33.33);
  return fract((p.x + p.y) * p.z);
}

void main() {
  vec2 uv = gl_FragCoord.xy / uRes;
  vec3 c = texture(uScene, uv).rgb * uExposure + texture(uBloom, uv).rgb * uGlow;
  vec3 col = (1.0 - exp(-c)) * feather(uv.x, uFade * 0.34) * feather(uv.y, uFade * 0.44);
  if (uGrain > 0.0001) {
    float n = h31(vec3(floor(gl_FragCoord.xy), uFrame)) - 0.5;
    col = clamp(col + n * uGrain * (0.25 + col), 0.0, 1.0);
  }
  float alpha = max(col.r, max(col.g, col.b));
  outColor = vec4(col, alpha) * uOpacity;
}
`

interface TargetFBO {
  fbo: WebGLFramebuffer
  tex: WebGLTexture
  w: number
  h: number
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
  return [0.95, 0.96, 1.0]
}

function createProgram(gl: WebGL2RenderingContext, vsSrc: string, fsSrc: string): WebGLProgram | null {
  const vs = gl.createShader(gl.VERTEX_SHADER)
  const fs = gl.createShader(gl.FRAGMENT_SHADER)
  if (!vs || !fs) return null
  gl.shaderSource(vs, vsSrc)
  gl.compileShader(vs)
  if (!gl.getShaderParameter(vs, gl.COMPILE_STATUS)) {
    gl.deleteShader(vs)
    gl.deleteShader(fs)
    return null
  }
  gl.shaderSource(fs, fsSrc)
  gl.compileShader(fs)
  if (!gl.getShaderParameter(fs, gl.COMPILE_STATUS)) {
    gl.deleteShader(vs)
    gl.deleteShader(fs)
    return null
  }
  const prog = gl.createProgram()
  if (!prog) return null
  gl.attachShader(prog, vs)
  gl.attachShader(prog, fs)
  gl.linkProgram(prog)
  gl.deleteShader(vs)
  gl.deleteShader(fs)
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
    gl.deleteProgram(prog)
    return null
  }
  return prog
}

let cleanupFn: (() => void) | null = null

onMounted(() => {
  const container = containerRef.value
  const canvas = canvasRef.value
  if (!container || !canvas || typeof window === 'undefined') return

  const prefersReduced =
    window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches

  const gl = canvas.getContext('webgl2', {
    alpha: true,
    antialias: false,
    depth: false,
    stencil: false,
    premultipliedAlpha: true,
    powerPreference: 'high-performance',
  })
  if (!gl) return

  // Check half-float render target support (fallback safely to RGBA8)
  const hasFloatFbo = Boolean(gl.getExtension('EXT_color_buffer_float'))
  const hasHalfFloatFbo = hasFloatFbo || Boolean(gl.getExtension('EXT_color_buffer_half_float'))
  let useHalfFloat = hasHalfFloatFbo

  const vao = gl.createVertexArray()
  gl.bindVertexArray(vao)

  const sceneProg = createProgram(gl, VERT_SRC, SCENE_FRAG_SRC)
  const downProg = createProgram(gl, VERT_SRC, DOWN_FRAG_SRC)
  const shrinkProg = createProgram(gl, VERT_SRC, SHRINK_FRAG_SRC)
  const blurProg = createProgram(gl, VERT_SRC, BLUR_FRAG_SRC)
  const upProg = createProgram(gl, VERT_SRC, UP_FRAG_SRC)
  const compProg = createProgram(gl, VERT_SRC, COMPOSITE_FRAG_SRC)
  if (!sceneProg || !downProg || !shrinkProg || !blurProg || !upProg || !compProg) return

  // Uniform locations
  const uScene = {
    res: gl.getUniformLocation(sceneProg, 'uRes'),
    look: gl.getUniformLocation(sceneProg, 'uLook'),
    drag: gl.getUniformLocation(sceneProg, 'uDrag'),
    focal: gl.getUniformLocation(sceneProg, 'uFocal'),
    travel: gl.getUniformLocation(sceneProg, 'uTravel'),
    spin: gl.getUniformLocation(sceneProg, 'uSpin'),
    twist: gl.getUniformLocation(sceneProg, 'uTwist'),
    lines: gl.getUniformLocation(sceneProg, 'uLines'),
    layers: gl.getUniformLocation(sceneProg, 'uLayers'),
    width: gl.getUniformLocation(sceneProg, 'uWidth'),
    warp: gl.getUniformLocation(sceneProg, 'uWarp'),
    wave: gl.getUniformLocation(sceneProg, 'uWave'),
    reach: gl.getUniformLocation(sceneProg, 'uReach'),
    blur: gl.getUniformLocation(sceneProg, 'uBlur'),
    spread: gl.getUniformLocation(sceneProg, 'uSpread'),
    hue: gl.getUniformLocation(sceneProg, 'uHue'),
    streaks: gl.getUniformLocation(sceneProg, 'uStreaks'),
    streakPhase: gl.getUniformLocation(sceneProg, 'uStreakPhase'),
    seed: gl.getUniformLocation(sceneProg, 'uSeed'),
    colorCount: gl.getUniformLocation(sceneProg, 'uColorCount'),
    intro: gl.getUniformLocation(sceneProg, 'uIntro'),
    introHead: gl.getUniformLocation(sceneProg, 'uIntroHead'),
    colors: gl.getUniformLocation(sceneProg, 'uColors'),
    pulses: gl.getUniformLocation(sceneProg, 'uPulses'),
    cursor: gl.getUniformLocation(sceneProg, 'uCursor'),
  }
  const uDown = {
    source: gl.getUniformLocation(downProg, 'uSource'),
    texel: gl.getUniformLocation(downProg, 'uTexel'),
    exposure: gl.getUniformLocation(downProg, 'uExposure'),
  }
  const uShrink = {
    source: gl.getUniformLocation(shrinkProg, 'uSource'),
    texel: gl.getUniformLocation(shrinkProg, 'uTexel'),
  }
  const uBlur = {
    source: gl.getUniformLocation(blurProg, 'uSource'),
    step: gl.getUniformLocation(blurProg, 'uStep'),
    res: gl.getUniformLocation(blurProg, 'uRes'),
  }
  const uUp = {
    base: gl.getUniformLocation(upProg, 'uBase'),
    source: gl.getUniformLocation(upProg, 'uSource'),
    res: gl.getUniformLocation(upProg, 'uRes'),
  }
  const uComp = {
    scene: gl.getUniformLocation(compProg, 'uScene'),
    bloom: gl.getUniformLocation(compProg, 'uBloom'),
    res: gl.getUniformLocation(compProg, 'uRes'),
    exposure: gl.getUniformLocation(compProg, 'uExposure'),
    glow: gl.getUniformLocation(compProg, 'uGlow'),
    fade: gl.getUniformLocation(compProg, 'uFade'),
    grain: gl.getUniformLocation(compProg, 'uGrain'),
    frame: gl.getUniformLocation(compProg, 'uFrame'),
    opacity: gl.getUniformLocation(compProg, 'uOpacity'),
  }

  let sceneTarget: TargetFBO | null = null
  let mipA: TargetFBO[] = []
  let mipB: TargetFBO[] = []

  function makeFBO(w: number, h: number): TargetFBO | null {
    const tex = gl!.createTexture()
    const fbo = gl!.createFramebuffer()
    if (!tex || !fbo) return null
    gl!.bindTexture(gl!.TEXTURE_2D, tex)
    gl!.texParameteri(gl!.TEXTURE_2D, gl!.TEXTURE_MIN_FILTER, gl!.LINEAR)
    gl!.texParameteri(gl!.TEXTURE_2D, gl!.TEXTURE_MAG_FILTER, gl!.LINEAR)
    gl!.texParameteri(gl!.TEXTURE_2D, gl!.TEXTURE_WRAP_S, gl!.CLAMP_TO_EDGE)
    gl!.texParameteri(gl!.TEXTURE_2D, gl!.TEXTURE_WRAP_T, gl!.CLAMP_TO_EDGE)

    const internalFmt = useHalfFloat ? gl!.RGBA16F : gl!.RGBA8
    const type = useHalfFloat ? gl!.HALF_FLOAT : gl!.UNSIGNED_BYTE
    gl!.texImage2D(gl!.TEXTURE_2D, 0, internalFmt, w, h, 0, gl!.RGBA, type, null)

    gl!.bindFramebuffer(gl!.FRAMEBUFFER, fbo)
    gl!.framebufferTexture2D(gl!.FRAMEBUFFER, gl!.COLOR_ATTACHMENT0, gl!.TEXTURE_2D, tex, 0)
    const status = gl!.checkFramebufferStatus(gl!.FRAMEBUFFER)
    if (status !== gl!.FRAMEBUFFER_COMPLETE && useHalfFloat) {
      useHalfFloat = false
      gl!.texImage2D(gl!.TEXTURE_2D, 0, gl!.RGBA8, w, h, 0, gl!.RGBA, gl!.UNSIGNED_BYTE, null)
    }
    gl!.bindFramebuffer(gl!.FRAMEBUFFER, null)
    return { fbo, tex, w, h }
  }

  function destroyFBOs() {
    const all = [sceneTarget, ...mipA, ...mipB]
    for (const t of all) {
      if (!t) continue
      gl!.deleteFramebuffer(t.fbo)
      gl!.deleteTexture(t.tex)
    }
    sceneTarget = null
    mipA = []
    mipB = []
  }

  function rebuildFBOs(w: number, h: number) {
    destroyFBOs()
    sceneTarget = makeFBO(w, h)
    let mw = w
    let mh = h
    for (let i = 0; i < 4; i++) {
      mw = Math.max(2, Math.floor(mw / 2))
      mh = Math.max(2, Math.floor(mh / 2))
      const a = makeFBO(mw, mh)
      const b = makeFBO(mw, mh)
      if (a && b) {
        mipA.push(a)
        mipB.push(b)
      }
    }
  }

  function syncSize() {
    const rect = container!.getBoundingClientRect()
    const dpr = Math.min(window.devicePixelRatio || 1, 2)
    const w = Math.min(2400, Math.max(2, Math.floor(rect.width * dpr)))
    const h = Math.min(2400, Math.max(2, Math.floor(rect.height * dpr)))
    if (canvas!.width !== w || canvas!.height !== h || !sceneTarget) {
      canvas!.width = w
      canvas!.height = h
      rebuildFBOs(w, h)
    }
  }

  // Palette buffer (up to 8 colors)
  const colorList = (props.colors.length > 0 ? props.colors : ['#f2f5ff', '#7fb2ff', '#2f6bff']).slice(0, 8)
  const colorBuf = new Float32Array(8 * 3)
  colorList.forEach((hex, idx) => {
    const [r, g, b] = parseHexColor(hex)
    colorBuf[idx * 3] = r
    colorBuf[idx * 3 + 1] = g
    colorBuf[idx * 3 + 2] = b
  })

  // Animation & interaction physics state (matches React Bits Line Spiral)
  const state = {
    elapsed: 0,
    travel: 0,
    spin: 0,
    hue: 0,
    wave: 0,
    streak: 0,
    intro: props.intro ? 0 : 2.4,
    surge: 0,
    lookX: 0,
    lookY: 0,
    lookVx: 0,
    lookVy: 0,
    cursorTargetX: 0,
    cursorTargetY: 0,
    cursorX: 0,
    cursorY: 0,
    trailX: 0,
    trailY: 0,
    cursorGlow: 0,
    cursorEnergy: 0,
    cursorInside: false,
    frame: 0,
    pulses: [] as number[], // pulse ages in seconds (max 3)
  }

  const pulseBuf = new Float32Array(3 * 4)

  function onPointerMove(e: PointerEvent) {
    if (!props.mouseInteraction || !container) return
    const rect = container.getBoundingClientRect()
    if (!rect.width || !rect.height) return
    const inside =
      e.clientX >= rect.left &&
      e.clientX <= rect.right &&
      e.clientY >= rect.top &&
      e.clientY <= rect.bottom
    state.cursorInside = inside
    if (!inside) return
    const nx = (e.clientX - rect.left - rect.width * 0.5) / rect.height
    const ny = (rect.height * 0.5 - (e.clientY - rect.top)) / rect.height
    const dx = nx - state.cursorTargetX
    const dy = ny - state.cursorTargetY
    state.cursorEnergy = Math.min(1, state.cursorEnergy + Math.hypot(dx, dy) * 3.5)
    state.cursorTargetX = nx
    state.cursorTargetY = ny
  }

  function onPointerDown(e: PointerEvent) {
    if (!props.clickBurst || !container) return
    const rect = container.getBoundingClientRect()
    const inside =
      e.clientX >= rect.left &&
      e.clientX <= rect.right &&
      e.clientY >= rect.top &&
      e.clientY <= rect.bottom
    if (!inside) return
    state.pulses.push(0)
    if (state.pulses.length > 3) state.pulses.shift()
    state.surge = Math.min(1.5, state.surge + 0.75)
  }

  function onPointerLeave() {
    state.cursorInside = false
  }

  window.addEventListener('pointermove', onPointerMove, { passive: true })
  window.addEventListener('pointerdown', onPointerDown, { passive: true })
  window.addEventListener('blur', onPointerLeave)

  let isVisible = true
  let intersectionObserver: IntersectionObserver | null = null
  if (typeof IntersectionObserver !== 'undefined') {
    intersectionObserver = new IntersectionObserver(
      (entries) => {
        isVisible = entries[0]?.isIntersecting ?? true
      },
      { threshold: 0.01 }
    )
    intersectionObserver.observe(container)
  }

  const resizeObserver = typeof ResizeObserver !== 'undefined' ? new ResizeObserver(syncSize) : null
  resizeObserver?.observe(container)
  syncSize()

  const turn = props.direction === 'counterclockwise' ? 1 : -1
  const seed = Math.abs(Math.round(props.variation))
  const reach = 12 * Math.max(0.2, Math.min(3, props.depth))
  const logReach = Math.log(reach)
  const exposure = 2.6 * Math.max(0, props.brightness)
  const glowAmount = Math.max(0, Math.min(3, props.glow)) * 0.6
  const clampedLines = Math.max(1, Math.min(24, props.lines))
  const clampedLayers = Math.max(1, Math.min(4, props.layers))
  const clampedStrength = Math.max(0, Math.min(3, props.mouseStrength))

  let rafId: number | null = null
  let lastTime = performance.now()

  function drawPass(target: TargetFBO | null, w: number, h: number) {
    gl!.bindFramebuffer(gl!.FRAMEBUFFER, target ? target.fbo : null)
    gl!.viewport(0, 0, w, h)
    gl!.drawArrays(gl!.TRIANGLES, 0, 3)
  }

  function renderFrame(now: number) {
    rafId = requestAnimationFrame(renderFrame)
    if (!isVisible || document.hidden || !sceneTarget || mipA.length < 4) {
      lastTime = now
      return
    }

    const rawDt = Math.min(0.05, Math.max(0.001, (now - lastTime) / 1000))
    lastTime = now
    const dt = prefersReduced ? 0 : rawDt

    state.elapsed += dt
    state.frame = (state.frame + 1) % 1024
    if (state.intro < 2.4) {
      state.intro = Math.min(2.4, state.intro + (prefersReduced ? 2.4 : dt))
    }

    const ramp = Math.min(1, Math.max(0, state.intro / 2.4))
    const easedIntro = 1 - Math.pow(1 - ramp, 3)

    state.surge *= Math.exp(-dt / 0.5)
    const pace = props.speed * (0.4 + 0.6 * ramp * ramp) * (1 + state.surge * 3)
    state.travel += dt * pace * 1.6
    state.spin += dt * props.spin * (1 + state.surge * 2)
    state.hue += dt * props.colorSpeed * 0.1
    state.wave += dt * (0.45 + Math.abs(props.speed) * 0.2)
    state.streak += dt * (0.8 + state.surge * 2)

    // Spring-damped gentle camera drift
    const aspect = canvas!.width / Math.max(1, canvas!.height)
    const goalX = Math.sin(state.elapsed * 0.21) * 0.025 * aspect
    const goalY = Math.sin(state.elapsed * 0.17 + 1.3) * 0.025
    state.lookVx += (24 * (goalX - state.lookX) - 9 * state.lookVx) * dt
    state.lookVy += (24 * (goalY - state.lookY) - 9 * state.lookVy) * dt
    state.lookX += state.lookVx * dt
    state.lookY += state.lookVy * dt

    // Smooth cursor + lagged wake drag
    const cursorEase = 1 - Math.exp(-dt / 0.06)
    const trailEase = 1 - Math.exp(-dt / 0.22)
    state.cursorX += (state.cursorTargetX - state.cursorX) * cursorEase
    state.cursorY += (state.cursorTargetY - state.cursorY) * cursorEase
    state.trailX += (state.cursorX - state.trailX) * trailEase
    state.trailY += (state.cursorY - state.trailY) * trailEase
    const glowTarget = state.cursorInside ? 1 : 0
    state.cursorGlow += (glowTarget - state.cursorGlow) * (1 - Math.exp(-dt / 0.18))
    state.cursorEnergy *= Math.exp(-dt / 0.25)

    let dragX = (state.cursorX - state.trailX) * 0.7
    let dragY = (state.cursorY - state.trailY) * 0.7
    const maxDrag = 0.032 * Math.min(clampedStrength, 2) * state.cursorGlow
    const dragLen = Math.hypot(dragX, dragY)
    if (dragLen > maxDrag && dragLen > 1e-6) {
      dragX = (dragX / dragLen) * maxDrag
      dragY = (dragY / dragLen) * maxDrag
    }

    // Update radial click pulses
    for (let i = state.pulses.length - 1; i >= 0; i--) {
      state.pulses[i] += dt
      if (state.pulses[i] >= 2.2) state.pulses.splice(i, 1)
    }
    pulseBuf.fill(0)
    for (let k = 0; k < 3; k++) {
      const age = state.pulses[k]
      if (age === undefined) continue
      const life = 1 - age / 2.2
      pulseBuf[k * 4] = logReach - age * 1.9
      pulseBuf[k * 4 + 1] = 6 * life * life
      pulseBuf[k * 4 + 2] = 0
      pulseBuf[k * 4 + 3] = 1
    }

    const uIntroVal = ramp >= 1 ? -20 : logReach + 0.4 - easedIntro * (logReach + 1.6)
    const uIntroHeadVal = ramp >= 1 ? 0 : 1 - easedIntro

    gl!.disable(gl!.BLEND)

    // Pass 1: SCENE
    gl!.useProgram(sceneProg)
    gl!.uniform2f(uScene.res, sceneTarget.w, sceneTarget.h)
    gl!.uniform2f(uScene.look, state.lookX, state.lookY)
    gl!.uniform2f(uScene.drag, dragX, dragY)
    gl!.uniform1f(uScene.focal, 0.9)
    gl!.uniform1f(uScene.travel, state.travel + (seed % 37) * 1.7)
    gl!.uniform1f(uScene.spin, (state.spin + (seed % 17) * 0.37) * turn)
    gl!.uniform1f(uScene.twist, props.twist * 2.6 * turn)
    gl!.uniform1f(uScene.lines, clampedLines)
    gl!.uniform1f(uScene.layers, clampedLayers)
    gl!.uniform1f(uScene.width, 0.0075 * props.thickness)
    gl!.uniform1f(uScene.warp, props.warp * 0.4)
    gl!.uniform1f(uScene.wave, state.wave + (seed % 23) * 0.61)
    gl!.uniform1f(uScene.reach, reach)
    gl!.uniform1f(uScene.blur, props.blur)
    gl!.uniform1f(uScene.spread, props.colorSpread)
    gl!.uniform1f(uScene.hue, state.hue + (seed % 11) * 0.09)
    gl!.uniform1f(uScene.streaks, props.streaks)
    gl!.uniform1f(uScene.streakPhase, state.streak + (seed % 13) * 0.83)
    gl!.uniform1f(uScene.seed, (seed % 29) * 0.173)
    gl!.uniform1f(uScene.colorCount, colorList.length)
    gl!.uniform1f(uScene.intro, uIntroVal)
    gl!.uniform1f(uScene.introHead, uIntroHeadVal)
    gl!.uniform3fv(uScene.colors, colorBuf)
    gl!.uniform4fv(uScene.pulses, pulseBuf)
    gl!.uniform4f(
      uScene.cursor,
      state.cursorX,
      state.cursorY,
      state.cursorGlow * clampedStrength * (0.25 + 0.45 * state.cursorEnergy),
      state.cursorGlow * Math.min(0.3, 0.12 * clampedStrength)
    )
    drawPass(sceneTarget, sceneTarget.w, sceneTarget.h)

    // Pass 2: DOWN (level 0 bright threshold downsample)
    gl!.useProgram(downProg)
    gl!.activeTexture(gl!.TEXTURE0)
    gl!.bindTexture(gl!.TEXTURE_2D, sceneTarget.tex)
    gl!.uniform1i(uDown.source, 0)
    gl!.uniform2f(uDown.texel, 1 / sceneTarget.w, 1 / sceneTarget.h)
    gl!.uniform1f(uDown.exposure, exposure)
    drawPass(mipA[0], mipA[0].w, mipA[0].h)

    // Pass 3: SHRINK (levels 1..3)
    gl!.useProgram(shrinkProg)
    gl!.uniform1i(uShrink.source, 0)
    for (let i = 1; i < 4; i++) {
      gl!.bindTexture(gl!.TEXTURE_2D, mipA[i - 1].tex)
      gl!.uniform2f(uShrink.texel, 1 / mipA[i - 1].w, 1 / mipA[i - 1].h)
      drawPass(mipA[i], mipA[i].w, mipA[i].h)
    }

    // Pass 4: Separable Gaussian BLUR at each mip level (H -> V)
    gl!.useProgram(blurProg)
    gl!.uniform1i(uBlur.source, 0)
    for (let i = 0; i < 4; i++) {
      const a = mipA[i]
      const b = mipB[i]
      gl!.bindTexture(gl!.TEXTURE_2D, a.tex)
      gl!.uniform2f(uBlur.step, 1 / a.w, 0)
      gl!.uniform2f(uBlur.res, a.w, a.h)
      drawPass(b, b.w, b.h)

      gl!.bindTexture(gl!.TEXTURE_2D, b.tex)
      gl!.uniform2f(uBlur.step, 0, 1 / a.h)
      gl!.uniform2f(uBlur.res, a.w, a.h)
      drawPass(a, a.w, a.h)
    }

    // Pass 5: Additive UP pyramid (level 2 -> 0)
    gl!.useProgram(upProg)
    gl!.uniform1i(uUp.base, 0)
    gl!.uniform1i(uUp.source, 1)
    for (let i = 2; i >= 0; i--) {
      const base = mipA[i]
      const smaller = mipA[i + 1]
      const dst = mipB[i]
      gl!.activeTexture(gl!.TEXTURE0)
      gl!.bindTexture(gl!.TEXTURE_2D, base.tex)
      gl!.activeTexture(gl!.TEXTURE1)
      gl!.bindTexture(gl!.TEXTURE_2D, smaller.tex)
      gl!.uniform2f(uUp.res, dst.w, dst.h)
      drawPass(dst, dst.w, dst.h)
      // Swap so mipA[i] holds the accumulated upsampled result
      mipA[i] = dst
      mipB[i] = base
    }

    // Pass 6: COMPOSITE to canvas
    gl!.useProgram(compProg)
    gl!.activeTexture(gl!.TEXTURE0)
    gl!.bindTexture(gl!.TEXTURE_2D, sceneTarget.tex)
    gl!.uniform1i(uComp.scene, 0)
    gl!.activeTexture(gl!.TEXTURE1)
    gl!.bindTexture(gl!.TEXTURE_2D, mipA[0].tex)
    gl!.uniform1i(uComp.bloom, 1)
    gl!.uniform2f(uComp.res, canvas!.width, canvas!.height)
    gl!.uniform1f(uComp.exposure, exposure)
    gl!.uniform1f(uComp.glow, glowAmount)
    gl!.uniform1f(uComp.fade, props.fade)
    gl!.uniform1f(uComp.grain, props.grain)
    gl!.uniform1f(uComp.frame, state.frame)
    gl!.uniform1f(uComp.opacity, Math.max(0, Math.min(1, props.opacity)))
    drawPass(null, canvas!.width, canvas!.height)
  }

  rafId = requestAnimationFrame(renderFrame)

  cleanupFn = () => {
    if (rafId !== null) cancelAnimationFrame(rafId)
    window.removeEventListener('pointermove', onPointerMove)
    window.removeEventListener('pointerdown', onPointerDown)
    window.removeEventListener('blur', onPointerLeave)
    resizeObserver?.disconnect()
    intersectionObserver?.disconnect()
    destroyFBOs()
    gl.deleteProgram(sceneProg)
    gl.deleteProgram(downProg)
    gl.deleteProgram(shrinkProg)
    gl.deleteProgram(blurProg)
    gl.deleteProgram(upProg)
    gl.deleteProgram(compProg)
    if (vao) gl.deleteVertexArray(vao)
  }
})

onBeforeUnmount(() => {
  cleanupFn?.()
  cleanupFn = null
})
</script>
