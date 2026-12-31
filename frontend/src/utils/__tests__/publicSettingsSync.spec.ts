import { describe, expect, it, vi } from 'vitest'
import { isPublicSettingsUpdate, notifyPublicSettingsSaved } from '../publicSettingsSync'

describe('public settings across tabs', () => {
  it('publishes only a timestamp and ignores unrelated writes and removals', () => {
    const write = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {})
    try {
      notifyPublicSettingsSaved()
      expect(write).toHaveBeenCalledTimes(1)
      const [key, newValue] = write.mock.calls[0]
      expect(newValue).toMatch(/^\d+$/)
      expect(isPublicSettingsUpdate(new StorageEvent('storage', { key, newValue }))).toBe(true)
      expect(isPublicSettingsUpdate(new StorageEvent('storage', { key }))).toBe(false)
      expect(isPublicSettingsUpdate(new StorageEvent('storage', { key: 'theme', newValue }))).toBe(false)
    } finally {
      write.mockRestore()
    }
  })

  it('does not interrupt saving when storage is unavailable', () => {
    const write = vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new DOMException('disabled')
    })
    try {
      expect(notifyPublicSettingsSaved).not.toThrow()
    } finally {
      write.mockRestore()
    }
  })
})
