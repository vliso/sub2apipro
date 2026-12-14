import { expect, it } from 'vitest'
import { detectVendor } from '../catalogUtils'

it.each([
  ['deepseek-chat', 'openai', 'deepseek'], ['qwen3', 'openai', 'qwen'],
  ['claude-opus', 'gemini', 'anthropic'], ['custom', 'openai', 'openai'],
  ['custom', 'grok', 'xai'], ['unknown', 'custom', 'other'],
])('identifies %s over %s', (name, platform, vendor) => {
  expect(detectVendor(name, platform)).toBe(vendor)
})
