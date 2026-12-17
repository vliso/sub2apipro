<template>
  <pre class="overflow-x-auto font-mono text-xs leading-relaxed text-[#e4e4e7]"><code><span v-for="(part, index) in parts" :key="index" :class="part.style">{{ part.text }}</span></code></pre>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ code: string }>()

// Only the short, local SDK and HTTP examples use this lexer. Keep every byte of
// whitespace and render text nodes so configured URLs and site names stay text.
const token = /#[^\r\n]*|https?:\/\/[^\s"'\\]+|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|\b(?:from|import|const|let|new|await|async|export|true|false|null|True|False|None|POST|GET|curl)\b|\b[A-Za-z_][\w-]*(?=\s*[:=(])|\b\d+(?:\.\d+)?\b/g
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
</script>
