import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import PlaygroundMarkdown from '../PlaygroundMarkdown.vue'

describe('PlaygroundMarkdown security sanitization', () => {
  it('adds target=_blank rel=noopener noreferrer to external links and referrerpolicy=no-referrer to images', () => {
    const wrapper = mount(PlaygroundMarkdown, {
      props: {
        content: '[docs](https://example.com/guide) ![pic](https://cdn.example.com/a.png)',
      },
    })

    const link = wrapper.get('a')
    expect(link.attributes('href')).toBe('https://example.com/guide')
    expect(link.attributes('target')).toBe('_blank')
    expect(link.attributes('rel')).toBe('noopener noreferrer')

    const img = wrapper.get('img')
    expect(img.attributes('src')).toBe('https://cdn.example.com/a.png')
    expect(img.attributes('referrerpolicy')).toBe('no-referrer')
  })

  it('strips forms, inputs, styles, and protocol-relative URIs', () => {
    const wrapper = mount(PlaygroundMarkdown, {
      props: {
        content: '<style>body{display:none}</style><form><input name="pwd"/></form>[bad](//evil.example/x)',
      },
    })

    expect(wrapper.find('style').exists()).toBe(false)
    expect(wrapper.find('form').exists()).toBe(false)
    expect(wrapper.find('input').exists()).toBe(false)
    const link = wrapper.find('a')
    expect(link.exists() ? link.attributes('href') : undefined).toBeUndefined()
  })
})
