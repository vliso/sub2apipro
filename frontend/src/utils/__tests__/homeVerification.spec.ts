import { afterEach, expect, it, vi } from 'vitest'
import { flushPromises } from '@vue/test-utils'
import { createHomeVerification } from '../homeVerification'

const tag = (code: string) =>
  '<meta name="google-site-verification" content="' + code + '" data-optimization-verification>'
const codes = () => Array.from(
  document.head.querySelectorAll<HTMLMetaElement>('[data-optimization-verification]'), (m) => m.content
)
const response = (code: string) => new Response(tag(code), { headers: { 'Content-Type': 'text/html' } })

afterEach(() => {
  vi.unstubAllGlobals()
  document.head.innerHTML = ''
  history.replaceState(null, '', '/')
})

it('retains the server head on first paint and limits provider codes to home', () => {
  document.head.innerHTML = tag('old')
  const read = vi.fn()
  vi.stubGlobal('fetch', read)
  const state = createHomeVerification()
  state.showHome(true)
  expect(codes()).toEqual(['old'])
  state.showHome(false)
  expect(codes()).toEqual([])
  state.showHome(true)
  state.showHome(true)
  expect(codes()).toEqual(['old'])
  expect(read).not.toHaveBeenCalled()
})

it('refreshes on save without publishing a stale result on a different route', async () => {
  history.replaceState(null, '', '/docs')
  const read = vi.fn().mockResolvedValueOnce(response('initial')).mockResolvedValueOnce(response('new'))
  vi.stubGlobal('fetch', read)
  const state = createHomeVerification()
  state.showHome(false)
  expect(read).not.toHaveBeenCalled()
  state.showHome(true)
  state.invalidate()
  state.showHome(false)
  await flushPromises()
  expect(codes()).toEqual([])
  state.showHome(true)
  expect(codes()).toEqual(['new'])
  expect(read).toHaveBeenCalledTimes(2)
})
