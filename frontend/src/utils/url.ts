/**
 * 验证并规范化 URL
 * 默认只接受绝对 URL（以 http:// 或 https:// 开头），可按需允许相对路径
 * @param value 用户输入的 URL
 * @returns 规范化后的 URL，如果无效则返回空字符串
 */
type SanitizeOptions = {
  allowRelative?: boolean
  allowDataUrl?: boolean
}

const SAFE_RASTER_DATA_IMAGE_RE =
  /^data:image\/(?:png|jpe?g|gif|webp|avif|x-icon|vnd\.microsoft\.icon);base64,[a-z0-9+/=\s]+$/i

function hasControlChar(value: string): boolean {
  for (let i = 0; i < value.length; i += 1) {
    const code = value.charCodeAt(i)
    if (code <= 0x1f || code === 0x7f) {
      return true
    }
  }
  return false
}

function isSafeRelativeAppPath(trimmed: string): boolean {
  if (
    !trimmed.startsWith('/') ||
    trimmed.startsWith('//') ||
    trimmed.includes('\\') ||
    trimmed.includes('://') ||
    hasControlChar(trimmed)
  ) {
    return false
  }
  try {
    return new URL(trimmed, 'https://app.invalid').origin === 'https://app.invalid'
  } catch {
    return false
  }
}

/**
 * 净化登录/OAuth 回调后的站内相对重定向路径，阻止 //evil.com、/\evil.com 及控制字符绕过。
 */
export function sanitizeAuthRedirect(
  path: string | null | undefined,
  fallback = '/dashboard',
): string {
  const trimmed = (path ?? '').trim()
  if (!trimmed || !isSafeRelativeAppPath(trimmed)) {
    return fallback
  }
  return trimmed
}

export function sanitizeUrl(value: string, options: SanitizeOptions = {}): string {
  const trimmed = value.trim()
  if (!trimmed || hasControlChar(trimmed)) {
    return ''
  }

  if (options.allowRelative && isSafeRelativeAppPath(trimmed)) {
    return trimmed
  }

  // 允许安全光栅图片类型的 base64 data URL（显式拦截 data:image/svg+xml 等可包含脚本的格式）
  if (options.allowDataUrl && SAFE_RASTER_DATA_IMAGE_RE.test(trimmed)) {
    return trimmed
  }

  // 只接受绝对 URL，不使用 base URL 来避免相对路径被解析为当前域名
  // 检查是否以 http:// 或 https:// 开头
  if (!trimmed.match(/^https?:\/\//i)) {
    return ''
  }

  try {
    const parsed = new URL(trimmed)
    const protocol = parsed.protocol.toLowerCase()
    if (protocol !== 'http:' && protocol !== 'https:') {
      return ''
    }
    return parsed.toString()
  } catch {
    return ''
  }
}
