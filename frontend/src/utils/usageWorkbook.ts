import type { Row } from 'write-excel-file/universal-single-thread'

export function createUsageWorkbook(signal: AbortSignal) {
  const worker = new Worker(new URL('./usageWorkbook.worker.ts', import.meta.url), { type: 'module' })

  // Wait for each batch before requesting the next one, including worker startup.
  async function send(rows: Row[] | null) {
    signal.throwIfAborted()
    let abort: () => void
    const result = new Promise<Blob | null>((resolve, reject) => {
      abort = () => reject(signal.reason)
      signal.addEventListener('abort', abort, { once: true })
      worker.onerror = worker.onmessageerror = () => reject(new Error('Usage export worker failed'))
      worker.onmessage = ({ data }) => {
        if (data === null || data instanceof Blob) resolve(data)
        else reject(new Error('Usage workbook generation failed'))
      }
      worker.postMessage(rows)
    })
    return result.finally(() => signal.removeEventListener('abort', abort))
  }

  return {
    append: (rows: Row[]) => send(rows),
    async finish() {
      const blob = await send(null)
      if (!blob) throw new Error('Missing usage workbook')
      return blob
    },
    close: () => worker.terminate()
  }
}
