import { mount, flushPromises, type VueWrapper } from '@vue/test-utils'
import { beforeEach, afterEach, it, expect, vi } from 'vitest'
import { createI18n } from 'vue-i18n'
import DataTable from '@/components/common/DataTable.vue'
import ModelBrandsView from '../ModelBrandsView.vue'
import { builtinBrands, type ModelBrand } from '@/utils/modelBrand'
import { loadModelBrands, saveModelBrands, listChannelModelIds } from '@/api/admin/modelBrands'
import zh from '@/i18n/locales/zh/admin/modelBrands'

vi.mock('@/api/admin/modelBrands', () => ({
  loadModelBrands: vi.fn(), saveModelBrands: vi.fn(), listChannelModelIds: vi.fn(),
}))
const app = vi.hoisted(() => ({ showError: vi.fn(), showSuccess: vi.fn() }))
vi.mock('@/stores/app', () => ({ useAppStore: () => app }))

const gemini = builtinBrands.find(item => item.id === 'gemini')!
const custom: ModelBrand = { ...gemini, name: 'Example', id: 'custom-example', aliases: ['example-model'], light_png: 'data:image/png;base64,AA==' }
let wrapper: VueWrapper
beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(loadModelBrands).mockResolvedValue([])
  vi.mocked(saveModelBrands).mockImplementation(async items => items)
  vi.mocked(listChannelModelIds).mockResolvedValue(['example-99', 'example-99', 'gemini-3-pro'])
})

afterEach(() => {
  wrapper.unmount()
  vi.unstubAllGlobals()
})

async function open(items: ModelBrand[] = []) {
  vi.mocked(loadModelBrands).mockResolvedValue(items)
  wrapper = mount(ModelBrandsView, {
    global: {
      plugins: [createI18n({ legacy: false, locale: 'zh', missingWarn: false, fallbackWarn: false, messages: { zh: { admin: zh } } })],
      stubs: { AppLayout: { template: '<div><slot /></div>' }, teleport: true },
    },
  })
  await flushPromises()
}
async function click(text: string) {
  const button = wrapper.findAll('button').find(btn => btn.text() === text)
  expect(button, text).toBeDefined()
  await button!.trigger('click')
  await flushPromises()
}
async function submit() {
  await wrapper.get('form').trigger('submit')
  await flushPromises()
}

it('keeps the matching identifier and actions pinned when switching between brand and model lists', async () => {
  await open()
  const expectPinned = (key: string) => {
    const table = wrapper.getComponent(DataTable)
    expect(table.props()).toMatchObject({ stickyThrough: key, stickyActionsColumn: true, compact: true })
    expect(table.props('columns')[0]?.key).toBe(key)
  }
  expectPinned('name')
  await click('未识别模型')
  expectPinned('id')
  expect(wrapper.get('tbody tr').text()).toContain('example-99')
})

it('loads unknown IDs on demand and assigns an exact alias without mutating the builtin', async () => {
  await open()
  expect(listChannelModelIds).not.toHaveBeenCalled()
  await click('未识别模型')
  expect(wrapper.findAll('tbody tr')).toHaveLength(1)
  expect(wrapper.text()).not.toContain('gemini-3-pro')
  await click('关联品牌')
  wrapper.getComponent({ name: 'Select' }).vm.$emit('change', 'gemini')
  await flushPromises()
  expect(wrapper.get('output').text()).toBe('Gemini')
  expect(gemini.aliases).toEqual([])
  await submit()
  expect(saveModelBrands).toHaveBeenCalledWith([{ ...gemini, aliases: ['example-99'] }])
  expect(wrapper.text()).toContain('渠道定价中没有未识别的模型')
})

it('keeps the draft on failure, checks duplicate rules and previews normalized prefixes', async () => {
  await open([custom])
  await wrapper.get('input[type=search]').setValue('gemini')
  await click('common.edit')
  await wrapper.get('#aliases').setValue(' EXAMPLE-MODEL ')
  await submit()
  expect(wrapper.get('[role=alert]').text()).toContain('其他品牌')
  expect(saveModelBrands).not.toHaveBeenCalled()
  await wrapper.get('#aliases').setValue(' New-Model \nnew-model')
  await wrapper.get('#prefixes').setValue(' NEW- ')
  await wrapper.get('#match-brand').setValue('new-42')
  expect(wrapper.get('output').text()).toBe('Gemini')
  vi.mocked(saveModelBrands).mockRejectedValueOnce(new Error())
  await submit()
  expect(app.showError).toHaveBeenCalled()
  expect(wrapper.find('form').exists()).toBe(true)
  await submit()
  expect(saveModelBrands).toHaveBeenLastCalledWith([custom, { ...gemini, aliases: ['new-model'], prefixes: ['new-'] }])
  expect(wrapper.find('form').exists()).toBe(false)
})

it('confirms restore and delete separately and retains other overrides', async () => {
  await open([custom, { ...gemini, prefixes: ['other-'] }])
  await click('恢复内置')
  expect(saveModelBrands).not.toHaveBeenCalled()
  await click('common.confirm')
  expect(saveModelBrands).toHaveBeenCalledWith([custom])
  await click('common.delete')
  await click('common.cancel')
  expect(saveModelBrands).toHaveBeenCalledTimes(1)
  await click('common.delete')
  await click('common.confirm')
  expect(saveModelBrands).toHaveBeenLastCalledWith([])
})

it('requires a PNG, rejects an impostor, and previews both themes before saving', async () => {
  await open()
  await click('新增品牌')
  await wrapper.get('#brand-name').setValue('New brand')
  await submit()
  expect(wrapper.text()).toContain('请先上传浅色图标')
  const input = wrapper.get('#light_png')
  async function upload(data: string) {
    const file = new File([Uint8Array.from(data, char => char.charCodeAt(0))], 'icon.png', { type: 'image/png' })
    Object.defineProperty(input.element, 'files', { configurable: true, value: [file] })
    await input.trigger('change')
  }
  await upload('bad')
  await vi.waitFor(() => expect(wrapper.text()).toContain('请上传有效的 PNG'))
  vi.stubGlobal('Image', class { decode = vi.fn().mockResolvedValue(undefined) })
  await upload('\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x20\x00\x00\x00\x20')
  await vi.waitFor(() => expect(wrapper.findAll('form svg image')).toHaveLength(2))
  await submit()
  expect(saveModelBrands).toHaveBeenLastCalledWith([expect.objectContaining({
    id: expect.stringMatching(/^custom-/), name: 'New brand', light_png: expect.stringMatching(/^data:image\/png/),
  })])
})

it('distinguishes channel read errors from an empty inventory and retries', async () => {
  await open()
  vi.mocked(listChannelModelIds).mockRejectedValueOnce(new Error())
  await click('未识别模型')
  expect(wrapper.text()).toContain('渠道模型加载失败')
  await click('common.refresh')
  expect(wrapper.text()).toContain('example-99')
})
