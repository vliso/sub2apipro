import { describe, expect, it, vi } from 'vitest'
import { consumeSSE } from '../playgroundStream'

function stream(text: string, bytewise = false) {
  const bytes = new TextEncoder().encode(text)
  return new ReadableStream<Uint8Array>({ start(controller) {
    if (bytewise) for (const byte of bytes) controller.enqueue(new Uint8Array([byte]))
    else controller.enqueue(bytes)
    controller.close()
  } })
}
describe('Playground SSE', () => {
  it('decodes UTF-8 across chunks and flushes the final event without newline', async () => {
    const chunks: unknown[] = []
    await consumeSSE(stream('data: {"choices":[{"delta":{"content":"你好😀"}}]}\r\n\r\ndata: {"usage":{"total_tokens":9}}', true), (chunk) => chunks.push(chunk))
    expect(chunks).toEqual([{ choices: [{ delta: { content: '你好😀' } }] }, { usage: { total_tokens: 9 } }])
  })
  it('rejects HTTP-200 error events and releases the reader', async () => {
    const body = stream('data: {"error":{"message":"quota exceeded","type":"insufficient_quota"}}\n\ndata: [DONE]\n\n')
    await expect(consumeSSE(body, vi.fn())).rejects.toThrow('quota exceeded')
    expect(body.locked).toBe(false)
  })
  it('ends immediately at DONE and cancels an open stream', async () => {
    const cancel = vi.fn()
    const body = new ReadableStream<Uint8Array>({ start(controller) { controller.enqueue(new TextEncoder().encode('data: [DONE]\n\n')) }, cancel })
    await consumeSSE(body, vi.fn())
    expect(cancel).toHaveBeenCalledOnce()
  })
  it('handles a long line across thousands of fragments and CR-only event separators', async () => {
    const content = 'x'.repeat(512 * 1024)
    const bytes = new TextEncoder().encode(`data: {"choices":[{"delta":{"content":"${content}"}}]}\r\rdata: [DONE]\r\r`)
    const body = new ReadableStream<Uint8Array>({ start(controller) {
      for (let i = 0; i < bytes.length; i += 128) controller.enqueue(bytes.subarray(i, i + 128))
      controller.close()
    } })
    const onChunk = vi.fn()
    await consumeSSE(body, onChunk)
    expect(onChunk).toHaveBeenCalledOnce()
    expect(onChunk).toHaveBeenCalledWith({ choices: [{ delta: { content } }] })
  })

  it.each([
    ['{"message":"offline"}', 'offline'],
    ['"offline"', 'offline'],
    ['{"error":{"message":"failed"}}', 'failed'],
    ['{}', 'Stream error'],
    ['', 'Stream error'],
  ])('rejects explicit error %s even after a valid chunk', async (payload, message) => {
    const onChunk = vi.fn()
    const body = stream('data: {"choices":[]}\n\nevent: error\ndata: ' + payload + '\n\ndata: [DONE]\n\n', true)
    await expect(consumeSSE(body, onChunk)).rejects.toThrow(message)
    expect(onChunk).toHaveBeenCalledOnce()
    expect(body.locked).toBe(false)
  })

  it('bounds an unterminated event', async () => {
    await expect(consumeSSE(stream('data: ' + 'x'.repeat(8 * 1024 * 1024)), vi.fn())).rejects.toThrow('SSE event is too large')
  })

  it('throws on non-JSON event: error payloads instead of silently dropping them', async () => {
    const body = stream('event: error\ndata: upstream gateway timeout\n\n')
    await expect(consumeSSE(body, vi.fn())).rejects.toThrow('upstream gateway timeout')
    expect(body.locked).toBe(false)
  })
})
