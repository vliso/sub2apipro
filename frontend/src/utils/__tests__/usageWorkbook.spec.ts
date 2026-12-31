import { afterEach, describe, expect, it, vi } from 'vitest'
import { createUsageWorkbook } from '../usageWorkbook'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.resetModules()
})

describe('usage workbook', () => {
  it('serializes batches with the real writer into a compressed Excel blob', async () => {
    const worker = { postMessage: vi.fn(), onmessage: vi.fn() }
    vi.stubGlobal('self', worker)
    await import('../usageWorkbook.worker')
    await worker.onmessage({ data: [['Model', 'Cost']] })
    await worker.onmessage({ data: [['模型', 0.00000041]] })
    await worker.onmessage({ data: null })
    expect(worker.postMessage.mock.calls.slice(0, 2)).toEqual([[null], [null]])
    const file = worker.postMessage.mock.calls[2][0] as Blob
    expect(file.type).toBe('application/vnd.openxmlformats-officedocument.spreadsheetml.sheet')
    const header = await new Promise<Uint8Array>((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(new Uint8Array(reader.result as ArrayBuffer))
      reader.onerror = () => reject(reader.error)
      reader.readAsArrayBuffer(file.slice(0, 10))
    })
    expect(Array.from(header.slice(0, 4))).toEqual([0x50, 0x4b, 0x03, 0x04])
    expect(Array.from(header.slice(8, 10))).toEqual([8, 0])
  })

  it('can abort while the worker is compressing a workbook', async () => {
    const worker = { postMessage: vi.fn(), terminate: vi.fn(), onmessage: vi.fn() }
    vi.stubGlobal('Worker', vi.fn(function () { return worker }))
    const controller = new AbortController()
    const book = createUsageWorkbook(controller.signal)
    const writing = book.append([['header']])
    worker.onmessage({ data: null })
    await writing
    const pending = book.finish()
    controller.abort()
    await expect(pending).rejects.toMatchObject({ name: 'AbortError' })
    book.close()
    expect(worker.terminate).toHaveBeenCalledOnce()
  })
})
