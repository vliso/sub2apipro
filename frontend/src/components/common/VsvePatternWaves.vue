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
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useThemeMode } from '@/composables/useThemeMode'

type PatternType = 'dot' | 'square' | 'plus' | 'line'
type WaveType = 'silk' | 'swell' | 'ripple'
type FadeType = 'none' | 'edges' | 'center' | 'bottom' | 'top'

const props = withDefaults(
  defineProps<{
    pattern?: PatternType
    wave?: WaveType
    spacing?: number
    markSize?: number
    depth?: number
    light?: number
    shine?: number
    contrast?: number
    speed?: number
    scale?: number
    direction?: number
    color?: string
    backgroundColor?: string
    opacity?: number
    fade?: FadeType
    fadeSize?: number
    interactive?: boolean
    cursorSize?: number
    cursorStrength?: number
    intro?: boolean
  }>(),
  {
    pattern: 'dot',
    wave: 'silk',
    spacing: 9,
    markSize: 0.95,
    depth: 0.95,
    light: 0,
    shine: 0.8,
    contrast: 1.2,
    speed: 0.35,
    scale: 1,
    direction: 20,
    color: '',
    backgroundColor: 'transparent',
    opacity: 1,
    fade: 'edges',
    fadeSize: 0.5,
    interactive: true,
    cursorSize: 50,
    cursorStrength: 0.6,
    intro: true,
  }
)

const { isDark } = useThemeMode()
const containerRef = ref<HTMLElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)

const PATTERNS: Record<PatternType, number> = { dot: 0, square: 1, plus: 2, line: 3 }
const WAVES: Record<WaveType, number> = { silk: 0, swell: 1, ripple: 2 }
const FADES: Record<FadeType, number> = { none: 0, edges: 1, center: 2, bottom: 3, top: 4 }

const PASS_VERT_SRC = `#version 300 es
void main() {
  vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
  gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

const FIELD_FRAG_SRC = `#version 300 es
precision highp float;
precision highp int;
uniform vec2 uSize;
uniform float uDpr;
uniform vec2 uOrigin;
uniform vec2 uPitch;
uniform int uWave;
uniform float uTime;
uniform float uUnit;
uniform vec2 uHeading;
uniform float uAmp;
uniform float uDepth;
uniform vec3 uLight;
uniform float uShine;
uniform float uContrast;
uniform float uInk;
uniform float uOpacity;
uniform int uFade;
uniform float uFadeSize;
uniform float uAppear;
uniform sampler2D tRipple;
uniform float uRipple;
out vec4 fragColor;

const float FOLDS = 5.5;

uvec3 scramble(uvec3 v) {
  v = v * 1664525u + 1013904223u;
  v.x += v.y * v.z;
  v.y += v.z * v.x;
  v.z += v.x * v.y;
  v ^= v >> 16u;
  v.x += v.y * v.z;
  v.y += v.z * v.x;
  v.z += v.x * v.y;
  return v;
}

vec3 lattice(vec3 corner) {
  uvec3 h = scramble(uvec3(ivec3(corner) + 4096));
  return vec3(h & 65535u) / 32767.5 - 1.0;
}

float gradientNoise(vec3 p) {
  vec3 i = floor(p);
  vec3 f = p - i;
  vec3 u = f * f * f * (f * (f * 6.0 - 15.0) + 10.0);
  float n000 = dot(lattice(i), f);
  float n100 = dot(lattice(i + vec3(1.0, 0.0, 0.0)), f - vec3(1.0, 0.0, 0.0));
  float n010 = dot(lattice(i + vec3(0.0, 1.0, 0.0)), f - vec3(0.0, 1.0, 0.0));
  float n110 = dot(lattice(i + vec3(1.0, 1.0, 0.0)), f - vec3(1.0, 1.0, 0.0));
  float n001 = dot(lattice(i + vec3(0.0, 0.0, 1.0)), f - vec3(0.0, 0.0, 1.0));
  float n101 = dot(lattice(i + vec3(1.0, 0.0, 1.0)), f - vec3(1.0, 0.0, 1.0));
  float n011 = dot(lattice(i + vec3(0.0, 1.0, 1.0)), f - vec3(0.0, 1.0, 1.0));
  float n111 = dot(lattice(i + vec3(1.0, 1.0, 1.0)), f - vec3(1.0, 1.0, 1.0));
  return mix(
    mix(mix(n000, n100, u.x), mix(n010, n110, u.x), u.y),
    mix(mix(n001, n101, u.x), mix(n011, n111, u.x), u.y),
    u.z
  );
}

float surface(vec2 p, float t) {
  if (uWave == 0) {
    vec2 side = vec2(-uHeading.y, uHeading.x);
    float u = dot(p, uHeading);
    float v = dot(p, side);
    float bend = gradientNoise(vec3(v * 0.85, u * 0.3, t * 0.05)) * 1.7 + 0.4 * sin(v * 1.6 + t * 0.2);
    float phase = u * FOLDS + bend - t * 0.45;
    float swell = 0.6 + 0.4 * gradientNoise(vec3(u * 0.55 + 3.0, v * 0.45, t * 0.04));
    float fold = sin(phase) + 0.32 * sin(2.0 * phase + 1.3);
    float ripple = 0.16 * sin(u * FOLDS * 2.5 + bend * 1.9 - t * 0.9 + 2.1);
    return (fold + ripple) * swell;
  }
  if (uWave == 1) {
    float bend = gradientNoise(vec3(p * 0.6, t * 0.05)) * 0.6;
    float phase = dot(p, uHeading) * 15.0 + bend * 2.2 - t * 1.4;
    float swell = sin(phase) + 0.3 * sin(2.0 * phase - 0.8);
    float roll = 0.75 + 0.25 * gradientNoise(vec3(p * 0.9 + 11.0, t * 0.05));
    return 0.8 * swell * roll;
  }
  float r = length(p + uHeading * 1.2);
  float bend = gradientNoise(vec3(p * 1.2, t * 0.05)) * 0.1;
  return sin((r + bend) * 9.0 - t * 1.8) * (0.45 + 0.55 * exp(-(r - 0.6) * 0.8));
}

float heightAt(vec2 css) {
  float h = surface((css - 0.5 * uSize) / uUnit, uTime) * uAmp;
  if (uRipple > 0.0) h += texture(tRipple, css / uSize).r * uRipple;
  return h;
}

void main() {
  vec2 cell = floor(gl_FragCoord.xy);
  vec2 center = uOrigin + (cell + 0.5) * uPitch;
  vec2 css = center / uDpr;
  vec2 uv = css / uSize;
  float e = max(uPitch.y / uDpr, 4.0);
  float h = heightAt(css);
  float hx = (heightAt(css + vec2(e, 0.0)) - heightAt(css - vec2(e, 0.0))) / (2.0 * e);
  float hy = (heightAt(css + vec2(0.0, e)) - heightAt(css - vec2(0.0, e))) / (2.0 * e);
  vec2 grad = vec2(hx, hy) * uUnit * uDepth * 0.4;
  vec3 n = normalize(vec3(-grad, 1.0));

  float diffuse = clamp(dot(n, uLight), 0.0, 1.0);
  vec3 halfway = normalize(uLight + vec3(0.0, 0.0, 1.0));
  float spec = pow(clamp(dot(n, halfway), 0.0, 1.0), 160.0) * uShine * 1.15;
  float hollow = 0.7 + 0.3 * clamp(h * 0.5 + 0.5, 0.0, 1.0);
  float tone = clamp(diffuse * hollow * 0.78 + spec, 0.0, 1.0);
  tone = clamp((tone - 0.42) * uContrast + 0.42, 0.0, 1.0);

  float level = uInk > 0.5 ? pow(clamp(1.0 - tone / 0.46, 0.0, 1.0), 2.4) * 0.72 : pow(tone, 2.2);
  float emphasis = uInk > 0.5 ? smoothstep(0.55, 0.95, level) : clamp(spec * 1.6, 0.0, 1.0);

  float fade = 1.0;
  vec2 c = uv * 2.0 - 1.0;
  if (uFade == 1) {
    fade = 1.0 - smoothstep(1.0 - uFadeSize, 1.18, length(c));
  } else if (uFade == 2) {
    fade = mix(0.05, 1.0, smoothstep(0.08, 0.08 + uFadeSize, length(c * vec2(1.0, 1.35))));
  } else if (uFade == 3) {
    fade = smoothstep(0.0, uFadeSize, uv.y);
  } else if (uFade == 4) {
    fade = smoothstep(0.0, uFadeSize, 1.0 - uv.y);
  }

  float reach = length(css - 0.5 * uSize) / max(0.5 * length(uSize), 1.0);
  float appear = smoothstep(reach - 0.05, reach + 0.3, uAppear * 1.35);

  float alpha = uOpacity * fade * appear * (0.22 + 0.78 * level);
  float lift = clamp(h * uDepth * 0.42, -0.48, 0.48);
  fragColor = vec4(level, alpha, emphasis, lift + 0.5);
}
`

const RIPPLE_FRAG_SRC = `#version 300 es
precision highp float;
uniform sampler2D tState;
uniform vec2 uTexel;
uniform vec2 uSize;
uniform vec2 uFrom;
uniform vec2 uTo;
uniform float uRadius;
uniform float uImpulse;
uniform float uDamping;
out vec4 fragColor;

void main() {
  vec2 uv = gl_FragCoord.xy * uTexel;
  vec2 state = texture(tState, uv).rg;
  float left = texture(tState, uv - vec2(uTexel.x, 0.0)).r;
  float right = texture(tState, uv + vec2(uTexel.x, 0.0)).r;
  float below = texture(tState, uv - vec2(0.0, uTexel.y)).r;
  float above = texture(tState, uv + vec2(0.0, uTexel.y)).r;
  float next = ((left + right + below + above) * 0.5 - state.g) * uDamping;
  vec2 p = uv * uSize;
  vec2 segment = uTo - uFrom;
  float along = clamp(dot(p - uFrom, segment) / max(dot(segment, segment), 1e-4), 0.0, 1.0);
  float d = length(p - uFrom - segment * along) / uRadius;
  next -= uImpulse * exp(-d * d * 2.0);
  fragColor = vec4(next, state.r, 0.0, 1.0);
}
`

const MARK_FRAG_SRC = `#version 300 es
precision highp float;
precision highp int;
uniform sampler2D tField;
uniform vec2 uOrigin;
uniform vec2 uPitch;
uniform vec2 uGrid;
uniform int uPattern;
uniform float uMarkSize;
uniform float uStroke;
uniform vec3 uColor;
uniform vec3 uAccent;
uniform vec4 uBackground;
out vec4 fragColor;

float box(vec2 p, vec2 b, float r) {
  vec2 q = abs(p) - b + r;
  return length(max(q, 0.0)) + min(max(q.x, q.y), 0.0) - r;
}

float coverage(vec2 local, float level) {
  float span = uPitch.y * uMarkSize;
  float area = max(sqrt(level), 0.14);
  if (uPattern == 0) {
    return clamp(0.5 - (length(local) - 0.5 * span * area), 0.0, 1.0);
  }
  if (uPattern == 1) {
    float extent = 0.5 * span * area;
    return clamp(0.5 - box(local, vec2(extent), extent * 0.3), 0.0, 1.0);
  }
  float arm = 0.5 * span * mix(0.3, 1.0, level);
  float width = 0.5 * uStroke;
  return clamp(0.5 - min(box(local, vec2(arm, width), width), box(local, vec2(width, arm), width)), 0.0, 1.0);
}

vec4 lineInk(vec2 rel) {
  float fx = rel.x / uPitch.x - 0.5;
  float c0 = clamp(floor(fx), 0.0, uGrid.x - 1.0);
  float c1 = min(c0 + 1.0, uGrid.x - 1.0);
  float t = clamp(fx - c0, 0.0, 1.0);
  float row = floor(rel.y / uPitch.y);
  vec4 ink = vec4(0.0);
  for (int k = -1; k <= 1; k++) {
    float cy = row + float(k);
    if (cy < 0.0 || cy >= uGrid.y) continue;
    vec4 a = texelFetch(tField, ivec2(int(c0), int(cy)), 0);
    vec4 b = texelFetch(tField, ivec2(int(c1), int(cy)), 0);
    vec4 f = mix(a, b, t);
    if (f.g < 0.002) continue;
    float y = (cy + 0.5 + f.a - 0.5) * uPitch.y;
    float slope = (b.a - a.a) * uPitch.y / uPitch.x;
    float thickness = max(uStroke, uPitch.y * uMarkSize * f.r);
    float d = abs(rel.y - y) / sqrt(1.0 + slope * slope) - 0.5 * thickness;
    float alpha = clamp(0.5 - d, 0.0, 1.0) * f.g;
    if (alpha > ink.a) ink = vec4(mix(uColor, uAccent, f.b) * alpha, alpha);
  }
  return ink;
}

void main() {
  vec2 rel = gl_FragCoord.xy - uOrigin;
  vec4 background = vec4(uBackground.rgb * uBackground.a, uBackground.a);
  vec4 ink = vec4(0.0);
  if (uPattern == 3) {
    ink = lineInk(rel);
  } else {
    float cx = floor(rel.x / uPitch.x);
    float row = floor(rel.y / uPitch.y);
    if (cx >= 0.0 && cx < uGrid.x) {
      for (int k = -1; k <= 1; k++) {
        float cy = row + float(k);
        if (cy < 0.0 || cy >= uGrid.y) continue;
        vec4 f = texelFetch(tField, ivec2(int(cx), int(cy)), 0);
        if (f.g < 0.002) continue;
        vec2 center = (vec2(cx, cy) + 0.5) * uPitch + vec2(0.0, (f.a - 0.5) * uPitch.y);
        float alpha = coverage(rel - center, f.r) * f.g;
        if (alpha > ink.a) ink = vec4(mix(uColor, uAccent, f.b) * alpha, alpha);
      }
    }
  }
  fragColor = ink + background * (1.0 - ink.a);
}
`

interface TargetFBO {
  fbo: WebGLFramebuffer
  tex: WebGLTexture
  w: number
  h: number
}

function parseColorRGBA(input: string, fallback: [number, number, number, number]): [number, number, number, number] {
  const s = (input || '').trim().toLowerCase()
  if (!s || s === 'transparent') return [0, 0, 0, 0]
  const hex = s.replace('#', '')
  if (hex.length === 3) {
    return [
      parseInt(hex[0] + hex[0], 16) / 255,
      parseInt(hex[1] + hex[1], 16) / 255,
      parseInt(hex[2] + hex[2], 16) / 255,
      1,
    ]
  }
  if (hex.length === 6) {
    return [
      parseInt(hex.slice(0, 2), 16) / 255,
      parseInt(hex.slice(2, 4), 16) / 255,
      parseInt(hex.slice(4, 6), 16) / 255,
      1,
    ]
  }
  return fallback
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
let refreshColorsFn: (() => void) | null = null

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

  const hasFloatFbo =
    Boolean(gl.getExtension('EXT_color_buffer_float')) ||
    Boolean(gl.getExtension('EXT_color_buffer_half_float'))

  const vao = gl.createVertexArray()
  gl.bindVertexArray(vao)

  const fieldProg = createProgram(gl, PASS_VERT_SRC, FIELD_FRAG_SRC)
  const rippleProg = createProgram(gl, PASS_VERT_SRC, RIPPLE_FRAG_SRC)
  const markProg = createProgram(gl, PASS_VERT_SRC, MARK_FRAG_SRC)
  if (!fieldProg || !rippleProg || !markProg) return

  const uField = {
    size: gl.getUniformLocation(fieldProg, 'uSize'),
    dpr: gl.getUniformLocation(fieldProg, 'uDpr'),
    origin: gl.getUniformLocation(fieldProg, 'uOrigin'),
    pitch: gl.getUniformLocation(fieldProg, 'uPitch'),
    wave: gl.getUniformLocation(fieldProg, 'uWave'),
    time: gl.getUniformLocation(fieldProg, 'uTime'),
    unit: gl.getUniformLocation(fieldProg, 'uUnit'),
    heading: gl.getUniformLocation(fieldProg, 'uHeading'),
    amp: gl.getUniformLocation(fieldProg, 'uAmp'),
    depth: gl.getUniformLocation(fieldProg, 'uDepth'),
    light: gl.getUniformLocation(fieldProg, 'uLight'),
    shine: gl.getUniformLocation(fieldProg, 'uShine'),
    contrast: gl.getUniformLocation(fieldProg, 'uContrast'),
    ink: gl.getUniformLocation(fieldProg, 'uInk'),
    opacity: gl.getUniformLocation(fieldProg, 'uOpacity'),
    fade: gl.getUniformLocation(fieldProg, 'uFade'),
    fadeSize: gl.getUniformLocation(fieldProg, 'uFadeSize'),
    appear: gl.getUniformLocation(fieldProg, 'uAppear'),
    rippleTex: gl.getUniformLocation(fieldProg, 'tRipple'),
    ripple: gl.getUniformLocation(fieldProg, 'uRipple'),
  }
  const uRipple = {
    state: gl.getUniformLocation(rippleProg, 'tState'),
    texel: gl.getUniformLocation(rippleProg, 'uTexel'),
    size: gl.getUniformLocation(rippleProg, 'uSize'),
    from: gl.getUniformLocation(rippleProg, 'uFrom'),
    to: gl.getUniformLocation(rippleProg, 'uTo'),
    radius: gl.getUniformLocation(rippleProg, 'uRadius'),
    impulse: gl.getUniformLocation(rippleProg, 'uImpulse'),
    damping: gl.getUniformLocation(rippleProg, 'uDamping'),
  }
  const uMark = {
    field: gl.getUniformLocation(markProg, 'tField'),
    origin: gl.getUniformLocation(markProg, 'uOrigin'),
    pitch: gl.getUniformLocation(markProg, 'uPitch'),
    grid: gl.getUniformLocation(markProg, 'uGrid'),
    pattern: gl.getUniformLocation(markProg, 'uPattern'),
    markSize: gl.getUniformLocation(markProg, 'uMarkSize'),
    stroke: gl.getUniformLocation(markProg, 'uStroke'),
    color: gl.getUniformLocation(markProg, 'uColor'),
    accent: gl.getUniformLocation(markProg, 'uAccent'),
    background: gl.getUniformLocation(markProg, 'uBackground'),
  }

  let fieldTarget: TargetFBO | null = null
  let rippleA: TargetFBO | null = null
  let rippleB: TargetFBO | null = null
  let rippleSupported = hasFloatFbo

  let cssW = 1
  let cssH = 1
  let dpr = 1
  let pitchX = 9
  let pitchY = 9
  let cols = 1
  let rows = 1
  let originX = 0
  let originY = 0

  function makeFBO(w: number, h: number, halfFloat: boolean, nearest: boolean): TargetFBO | null {
    const tex = gl!.createTexture()
    const fbo = gl!.createFramebuffer()
    if (!tex || !fbo) return null
    gl!.bindTexture(gl!.TEXTURE_2D, tex)
    const filt = nearest ? gl!.NEAREST : gl!.LINEAR
    gl!.texParameteri(gl!.TEXTURE_2D, gl!.TEXTURE_MIN_FILTER, filt)
    gl!.texParameteri(gl!.TEXTURE_2D, gl!.TEXTURE_MAG_FILTER, filt)
    gl!.texParameteri(gl!.TEXTURE_2D, gl!.TEXTURE_WRAP_S, gl!.CLAMP_TO_EDGE)
    gl!.texParameteri(gl!.TEXTURE_2D, gl!.TEXTURE_WRAP_T, gl!.CLAMP_TO_EDGE)

    const internalFmt = halfFloat ? gl!.RGBA16F : gl!.RGBA8
    const type = halfFloat ? gl!.HALF_FLOAT : gl!.UNSIGNED_BYTE
    gl!.texImage2D(gl!.TEXTURE_2D, 0, internalFmt, w, h, 0, gl!.RGBA, type, null)

    gl!.bindFramebuffer(gl!.FRAMEBUFFER, fbo)
    gl!.framebufferTexture2D(gl!.FRAMEBUFFER, gl!.COLOR_ATTACHMENT0, gl!.TEXTURE_2D, tex, 0)
    const ok = gl!.checkFramebufferStatus(gl!.FRAMEBUFFER) === gl!.FRAMEBUFFER_COMPLETE
    gl!.bindFramebuffer(gl!.FRAMEBUFFER, null)
    if (!ok) {
      gl!.deleteFramebuffer(fbo)
      gl!.deleteTexture(tex)
      return null
    }
    return { fbo, tex, w, h }
  }

  function clearFBO(target: TargetFBO | null) {
    if (!target) return
    gl!.bindFramebuffer(gl!.FRAMEBUFFER, target.fbo)
    gl!.viewport(0, 0, target.w, target.h)
    gl!.clearColor(0, 0, 0, 0)
    gl!.clear(gl!.COLOR_BUFFER_BIT)
    gl!.bindFramebuffer(gl!.FRAMEBUFFER, null)
  }

  function destroyFBOs() {
    for (const t of [fieldTarget, rippleA, rippleB]) {
      if (!t) continue
      gl!.deleteFramebuffer(t.fbo)
      gl!.deleteTexture(t.tex)
    }
    fieldTarget = null
    rippleA = null
    rippleB = null
  }

  const patternIndex = PATTERNS[props.pattern] ?? 0
  const waveIndex = WAVES[props.wave] ?? 0
  const fadeIndex = FADES[props.fade] ?? 1

  function syncSize() {
    const rect = container!.getBoundingClientRect()
    cssW = Math.max(2, Math.floor(rect.width))
    cssH = Math.max(2, Math.floor(rect.height))
    const budgetDpr = Math.sqrt(4.5e6 / Math.max(1, cssW * cssH))
    dpr = Math.min(window.devicePixelRatio || 1, 2, budgetDpr)
    const cw = Math.max(2, Math.floor(cssW * dpr))
    const ch = Math.max(2, Math.floor(cssH * dpr))

    if (canvas!.width === cw && canvas!.height === ch && fieldTarget) return

    canvas!.width = cw
    canvas!.height = ch
    const effDpr = cw / cssW

    const spacingClamped = Math.max(4, Math.min(120, props.spacing))
    pitchY = Math.max(4, Math.round(spacingClamped * effDpr))
    pitchX = patternIndex === 3 ? Math.max(2, Math.round(pitchY / 4)) : pitchY
    cols = Math.min(4096, Math.ceil(cw / pitchX) + 1)
    rows = Math.min(4096, Math.ceil(ch / pitchY) + 2)
    originX = Math.floor((cw - cols * pitchX) / 2)
    originY = Math.floor((ch - rows * pitchY) / 2)

    destroyFBOs()
    fieldTarget = makeFBO(cols, rows, false, true)
    if (rippleSupported) {
      const rw = Math.max(4, Math.min(512, Math.ceil(cssW / 8)))
      const rh = Math.max(4, Math.min(512, Math.ceil(cssH / 8)))
      rippleA = makeFBO(rw, rh, true, false)
      rippleB = makeFBO(rw, rh, true, false)
      if (!rippleA || !rippleB) {
        rippleSupported = false
      } else {
        clearFBO(rippleA)
        clearFBO(rippleB)
      }
    }
  }

  // Theme-reactive color & ink computation (matches official luminance ink logic)
  let colorRGB: [number, number, number] = [0.09, 0.09, 0.11]
  let accentRGB: [number, number, number] = [0.06, 0.06, 0.08]
  let bgRGBA: [number, number, number, number] = [0, 0, 0, 0]
  let isInkMode = true

  function computeColors() {
    const chosenHex = props.color || (isDark.value ? '#ffffff' : '#18181b')
    const c = parseColorRGBA(chosenHex, isDark.value ? [1, 1, 1, 1] : [0.09, 0.09, 0.11, 1])
    bgRGBA = parseColorRGBA(props.backgroundColor, [0, 0, 0, 0])
    const lum = (rgba: [number, number, number, number]) =>
      0.2126 * rgba[0] + 0.7152 * rgba[1] + 0.0722 * rgba[2]
    isInkMode = bgRGBA[3] > 0.02 ? lum(c) < lum(bgRGBA) : lum(c) < 0.5
    const tint = isInkMode ? 0 : 1
    const blend = isInkMode ? 0.35 : 0.55
    colorRGB = [c[0], c[1], c[2]]
    accentRGB = [
      c[0] + (tint - c[0]) * blend,
      c[1] + (tint - c[1]) * blend,
      c[2] + (tint - c[2]) * blend,
    ]
  }
  computeColors()
  refreshColorsFn = computeColors

  // Interactive pointer ripple state
  const pointer = {
    x: 0,
    y: 0,
    lastX: 0,
    lastY: 0,
    inside: false,
    burst: 0,
    lastActiveMs: -99999,
  }

  function onPointerMove(e: PointerEvent) {
    if (!props.interactive || !container) return
    const rect = container.getBoundingClientRect()
    const inside =
      e.clientX >= rect.left &&
      e.clientX <= rect.right &&
      e.clientY >= rect.top &&
      e.clientY <= rect.bottom
    if (!inside) {
      pointer.inside = false
      return
    }
    const lx = e.clientX - rect.left
    const ly = e.clientY - rect.top
    if (!pointer.inside) {
      pointer.lastX = lx
      pointer.lastY = ly
    }
    pointer.x = lx
    pointer.y = ly
    pointer.inside = true
    pointer.lastActiveMs = performance.now()
  }

  function onPointerDown(e: PointerEvent) {
    if (!props.interactive || !container) return
    const rect = container.getBoundingClientRect()
    const inside =
      e.clientX >= rect.left &&
      e.clientX <= rect.right &&
      e.clientY >= rect.top &&
      e.clientY <= rect.bottom
    if (!inside) return
    pointer.x = e.clientX - rect.left
    pointer.y = e.clientY - rect.top
    pointer.lastX = pointer.x
    pointer.lastY = pointer.y
    pointer.inside = true
    pointer.burst = 1.2
    pointer.lastActiveMs = performance.now()
  }

  window.addEventListener('pointermove', onPointerMove, { passive: true })
  window.addEventListener('pointerdown', onPointerDown, { passive: true })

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

  const headingRad = (props.direction * Math.PI) / 180
  const headingX = Math.cos(headingRad)
  const headingY = Math.sin(headingRad)
  const lightClamped = Math.max(-90, Math.min(90, props.light))
  const lightRad = ((props.direction + 180 + lightClamped) * Math.PI) / 180
  const lightX = Math.cos(lightRad) * 0.78
  const lightY = Math.sin(lightRad) * 0.78
  const lightZ = 0.62
  const waveUnit = 520 * Math.max(0.2, Math.min(5, props.scale))
  const cursorRadius = Math.max(8, Math.min(400, props.cursorSize))

  let time = 0
  let introClock = props.intro && !prefersReduced ? 0 : 1
  let rippleClock = 0
  let wasRippleLive = false
  let lastTime = performance.now()
  let rafId: number | null = null

  function renderFrame(now: number) {
    rafId = requestAnimationFrame(renderFrame)
    if (!isVisible || document.hidden || !fieldTarget) {
      lastTime = now
      return
    }

    const dt = Math.min(0.05, Math.max(1 / 240, (now - lastTime) / 1000))
    lastTime = now

    if (!prefersReduced && props.speed !== 0) {
      time += dt * props.speed
    }
    introClock = props.intro && !prefersReduced ? Math.min(1, introClock + dt / 2) : 1
    const appearT = Math.min(1, Math.max(0, introClock / 0.75))
    const appear = 1 - Math.pow(1 - appearT, 3)
    const rise = Math.min(1, Math.max(0, (introClock - 0.1) / 0.9))
    const amp = rise * rise * (3 - 2 * rise)

    const rippleLive =
      props.interactive &&
      rippleSupported &&
      Boolean(rippleA && rippleB) &&
      now - pointer.lastActiveMs < 5000

    gl!.disable(gl!.BLEND)

    // Pass 1: 2D wave-equation ripple ping-pong (60 Hz fixed substeps)
    if (rippleLive && rippleA && rippleB) {
      wasRippleLive = true
      rippleClock = Math.min(rippleClock + dt * 60, 4)
      const moved = Math.hypot(pointer.x - pointer.lastX, pointer.y - pointer.lastY)
      let impulse =
        (pointer.inside ? Math.min(moved / 14, 1) * 0.35 * props.cursorStrength : 0) +
        pointer.burst * props.cursorStrength
      pointer.burst = 0

      gl!.useProgram(rippleProg)
      gl!.uniform1i(uRipple.state, 0)
      gl!.uniform2f(uRipple.texel, 1 / rippleA.w, 1 / rippleA.h)
      gl!.uniform2f(uRipple.size, cssW, cssH)
      gl!.uniform2f(uRipple.from, pointer.lastX, cssH - pointer.lastY)
      gl!.uniform2f(uRipple.to, pointer.x, cssH - pointer.y)
      gl!.uniform1f(uRipple.radius, cursorRadius)
      gl!.uniform1f(uRipple.damping, 0.975)

      let src: TargetFBO = rippleA
      let dst: TargetFBO = rippleB
      while (rippleClock >= 1) {
        rippleClock -= 1
        gl!.uniform1f(uRipple.impulse, impulse)
        impulse = 0
        gl!.activeTexture(gl!.TEXTURE0)
        gl!.bindTexture(gl!.TEXTURE_2D, src.tex)
        gl!.bindFramebuffer(gl!.FRAMEBUFFER, dst.fbo)
        gl!.viewport(0, 0, dst.w, dst.h)
        gl!.drawArrays(gl!.TRIANGLES, 0, 3)
        const tmp = src
        src = dst
        dst = tmp
      }
      rippleA = src
      rippleB = dst
      pointer.lastX = pointer.x
      pointer.lastY = pointer.y
    } else if (wasRippleLive) {
      wasRippleLive = false
      clearFBO(rippleA)
      clearFBO(rippleB)
    }

    const effDpr = canvas!.width / cssW

    // Pass 2: Grid heightfield + Phong silk shading
    gl!.useProgram(fieldProg)
    gl!.uniform2f(uField.size, cssW, cssH)
    gl!.uniform1f(uField.dpr, effDpr)
    gl!.uniform2f(uField.origin, originX, originY)
    gl!.uniform2f(uField.pitch, pitchX, pitchY)
    gl!.uniform1i(uField.wave, waveIndex)
    gl!.uniform1f(uField.time, time)
    gl!.uniform1f(uField.unit, waveUnit)
    gl!.uniform2f(uField.heading, headingX, headingY)
    gl!.uniform1f(uField.amp, amp)
    gl!.uniform1f(uField.depth, props.depth)
    gl!.uniform3f(uField.light, lightX, lightY, lightZ)
    gl!.uniform1f(uField.shine, props.shine)
    gl!.uniform1f(uField.contrast, props.contrast)
    gl!.uniform1f(uField.ink, isInkMode ? 1 : 0)
    gl!.uniform1f(uField.opacity, props.opacity)
    gl!.uniform1i(uField.fade, fadeIndex)
    gl!.uniform1f(uField.fadeSize, props.fadeSize)
    gl!.uniform1f(uField.appear, appear)
    gl!.activeTexture(gl!.TEXTURE0)
    gl!.bindTexture(gl!.TEXTURE_2D, rippleA ? rippleA.tex : fieldTarget.tex)
    gl!.uniform1i(uField.rippleTex, 0)
    gl!.uniform1f(uField.ripple, rippleLive ? 0.32 : 0)

    gl!.bindFramebuffer(gl!.FRAMEBUFFER, fieldTarget.fbo)
    gl!.viewport(0, 0, fieldTarget.w, fieldTarget.h)
    gl!.drawArrays(gl!.TRIANGLES, 0, 3)

    // Pass 3: Halftone mark compositing to screen
    const stroke = patternIndex === 3 ? 0.9 * effDpr : Math.max(1.1 * effDpr, pitchY * 0.08)
    gl!.useProgram(markProg)
    gl!.activeTexture(gl!.TEXTURE0)
    gl!.bindTexture(gl!.TEXTURE_2D, fieldTarget.tex)
    gl!.uniform1i(uMark.field, 0)
    gl!.uniform2f(uMark.origin, originX, originY)
    gl!.uniform2f(uMark.pitch, pitchX, pitchY)
    gl!.uniform2f(uMark.grid, cols, rows)
    gl!.uniform1i(uMark.pattern, patternIndex)
    gl!.uniform1f(uMark.markSize, props.markSize)
    gl!.uniform1f(uMark.stroke, stroke)
    gl!.uniform3f(uMark.color, colorRGB[0], colorRGB[1], colorRGB[2])
    gl!.uniform3f(uMark.accent, accentRGB[0], accentRGB[1], accentRGB[2])
    gl!.uniform4f(uMark.background, bgRGBA[0], bgRGBA[1], bgRGBA[2], bgRGBA[3])

    gl!.bindFramebuffer(gl!.FRAMEBUFFER, null)
    gl!.viewport(0, 0, canvas!.width, canvas!.height)
    gl!.drawArrays(gl!.TRIANGLES, 0, 3)
  }

  rafId = requestAnimationFrame(renderFrame)

  cleanupFn = () => {
    if (rafId !== null) cancelAnimationFrame(rafId)
    window.removeEventListener('pointermove', onPointerMove)
    window.removeEventListener('pointerdown', onPointerDown)
    resizeObserver?.disconnect()
    intersectionObserver?.disconnect()
    destroyFBOs()
    gl.deleteProgram(fieldProg)
    gl.deleteProgram(rippleProg)
    gl.deleteProgram(markProg)
    if (vao) gl.deleteVertexArray(vao)
  }
})

watch(isDark, () => {
  refreshColorsFn?.()
})

onBeforeUnmount(() => {
  cleanupFn?.()
  cleanupFn = null
  refreshColorsFn = null
})
</script>
