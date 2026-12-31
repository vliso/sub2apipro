import writeExcelFile, { type Row } from 'write-excel-file/universal-single-thread'

// Accumulate only the exported columns here. Keep XML generation and compression
// off the UI thread and allow cancellation by terminating this worker.
const rows: Row[] = []
self.onmessage = async ({ data }: MessageEvent<Row[] | null>) => {
  if (data !== null) {
    rows.push(...data)
    self.postMessage(null)
    return
  }
  try {
    self.postMessage(await writeExcelFile(rows, { sheet: 'Usage' }).toBlob())
  } catch {
    self.postMessage({ error: 'Workbook serialization failed' })
  }
}
