import { afterEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import { BRAND_ICONS } from '@/components/icons/brandIcons'
import ModelIcon from '@/components/common/ModelIcon.vue'
import { detectVendor, getVendorLabel } from '@/components/modelPlaza/catalogUtils'
import { installSnapshot, refreshModelBrands } from '@/api/modelBrands'
import { loadModelBrands, saveModelBrands } from '@/api/admin/modelBrands'
import { applyModelBrands, builtinBrands, matchBrand, resolveModelBrand, validateBrands } from '../modelBrand'

const gemini = builtinBrands.find(b => b.id === 'gemini')!
const client = vi.hoisted(() => ({ get: vi.fn(), put: vi.fn() }))
vi.mock('@/api/client', () => ({ apiClient: client }))
const claude = builtinBrands.find(b => b.id === 'claude')!
const custom = { ...gemini, id: 'custom-demo', name: 'Beta', vendor: 'DemoLab',
  light_png: 'data:image/png;base64,AA==', dark_png: 'data:image/png;base64,AQ==',
  aliases: ['lab-v2-pro'], prefixes: ['lab-'] }

afterEach(() => {
  applyModelBrands([])
  vi.unstubAllGlobals()
})

describe('brand configuration', () => {
  it('discards a stale admin read after saving, including the editor result', async () => {
    let finish!: (res: { data: { items: never[] } }) => void
    client.get.mockReturnValueOnce(new Promise(resolve => { finish = resolve }))
    const pending = loadModelBrands()
    client.put.mockResolvedValueOnce({ data: { items: [custom] } })
    await saveModelBrands([custom])
    finish({ data: { items: [] } })
    expect(await pending).toEqual([custom])
    expect(resolveModelBrand('lab-1')).toBe(custom.id)
  })

  it.each(['mimo', 'flux', 'kling', 'gemini'])('preserves catalog grouping for edits to %s', id => {
    const item = builtinBrands.find(b => b.id === id)!
    const model = id + '-2'
    const original = detectVendor(model, 'openai')
    applyModelBrands([{ ...item, aliases: ['other-name'] }])
    expect(detectVendor(model, 'openai')).toBe(original)
    expect(detectVendor('other-name', 'openai')).toBe(original)
    applyModelBrands([{ ...item, vendor: 'NewVendor' }])
    expect(detectVendor(model, 'openai')).toBe('brand:NewVendor')
  })

  it('breaks equal-length prefix ties in configuration order and skips empty rules', () => {
    const full = { ...gemini, prefixes: ['abc'] }
    const short = { ...claude, prefixes: ['', 'xyz'] }
    expect(matchBrand('abc/xyz', [full, short])).toBe(full)
    expect(matchBrand('abc/xyz', [short, full])).toBe(short)
    expect(matchBrand('unknown', [short])).toBeNull()
  })

  it('lists every local asset exactly once', () => {
    expect(builtinBrands.map(b => b.id).sort()).toEqual(Object.keys(BRAND_ICONS).sort())
  })

  it('prioritizes full IDs, exact aliases, longest prefix and then builtins', () => {
    const items = [custom, { ...gemini, prefixes: ['lab-v2'] }, { ...claude, aliases: ['special/lab-v2-pro'] }]
    expect(matchBrand('SPECIAL/LAB-v2-pro', items)?.id).toBe('claude')
    expect(matchBrand('proxy/lab-v2-pro', items)?.id).toBe(custom.id)
    expect(matchBrand('lab-v2-large', items)?.id).toBe('gemini')
    expect(matchBrand('lab-7', items)?.id).toBe(custom.id)
    expect(matchBrand('lab-7')).toBeNull()
    expect(matchBrand('google/gemini-2', items)?.id).toBe('gemini')
  })

  it('rejects conflicts, wildcards, unknown keys and remote image URLs', () => {
    expect(validateBrands([custom, { ...claude, aliases: [' LAB-V2-pro '] }])).toBe('duplicate')
    expect(validateBrands([{ ...custom, prefixes: ['lab*'] }])).toBe('invalid')
    expect(validateBrands([{ ...custom, id: 'imaginary' }])).toBe('invalid')
    expect(validateBrands([{ ...custom, light_png: 'https://example.test/a.png' }])).toBe('invalid')
    expect(validateBrands([{ ...custom, light_png: '' }])).toBe('invalid')
  })

  it('reactively updates both themes, vendor grouping and reset', async () => {
    const view = mount(ModelIcon, { props: { model: 'lab-2' } })
    installSnapshot([custom])
    await nextTick()
    expect(view.findAll('image').map(img => img.attributes('href'))).toEqual([custom.light_png, custom.dark_png])
    expect(getVendorLabel(detectVendor('lab-2', 'openai'))).toBe('DemoLab')
    installSnapshot([])
    await nextTick()
    expect(view.find('[data-brand]').exists()).toBe(false)
    expect(detectVendor('lab-2', 'openai')).toBe('openai')
    view.unmount()
  })

  it('keeps an in-flight anonymous response from reverting an admin save', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, json: async () => ({ code: 0, data: { items: [] } }) }))
    const pending = refreshModelBrands()
    installSnapshot([custom])
    await pending
    expect(resolveModelBrand('lab-42')).toBe(custom.id)
  })
})
