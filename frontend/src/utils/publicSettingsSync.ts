// Other tabs re-read the public endpoint. Never copy the admin response into storage.
const settingsChangedKey = 'vsve:public-settings:changed'

export function notifyPublicSettingsSaved() {
  // A storage event only reaches the other tabs.
  window.dispatchEvent(new Event('vsve:public-settings-saved'))
  try {
    window.localStorage.setItem(settingsChangedKey, String(Date.now()))
  } catch {
    // Storage may be disabled. The saving tab still refreshes its own settings.
  }
}

export function isPublicSettingsUpdate(event: StorageEvent) {
  return event.key === settingsChangedKey && !!event.newValue
}
