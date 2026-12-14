export const BUILTIN_AVATAR_PATHS = [
  '/avatars/tx01.jpg',
  '/avatars/tx02.jpg',
  '/avatars/tx03.jpg',
  '/avatars/tx04.jpg',
  '/avatars/tx05.jpg',
] as const

export type BuiltinAvatarPath = (typeof BUILTIN_AVATAR_PATHS)[number]

export function isBuiltinAvatarPath(value: string): value is BuiltinAvatarPath {
  const trimmed = value.trim()
  return (BUILTIN_AVATAR_PATHS as readonly string[]).includes(trimmed)
}

export function pickRandomBuiltinAvatar(exclude?: string | null): BuiltinAvatarPath {
  const normalizedExclude = (exclude || '').trim()
  const candidates = BUILTIN_AVATAR_PATHS.filter((item) => item !== normalizedExclude)
  const pool = candidates.length > 0 ? candidates : BUILTIN_AVATAR_PATHS
  const idx = Math.floor(Math.random() * pool.length)
  return pool[idx] ?? BUILTIN_AVATAR_PATHS[0]
}
