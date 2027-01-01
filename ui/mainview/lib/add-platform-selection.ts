// Device-local UI preference. Hiding an add option never changes registrations.
export const ADD_PLATFORMS_KEY = "pandalogin.addPlatforms.v1"
export const ADD_PLATFORMS_EVENT = "pandalogin:add-platforms"
export type AddPlatformSelection = string[] | null // null = all, [] = none

export function parseAddPlatforms(raw: string | null): AddPlatformSelection {
  if (!raw || raw.length > 64 * 1024) return null
  try {
    const value = JSON.parse(raw)
    if (value?.version !== 1) return null
    if (value.selected === null) return null
    if (!Array.isArray(value.selected) || value.selected.length > 512 || !value.selected.every((name: unknown) => typeof name === "string" && name.length > 0 && name.length <= 80)) return null
    return [...new Set<string>(value.selected)]
  } catch { return null }
}
export function readAddPlatforms(storage: Pick<Storage, "getItem">): AddPlatformSelection {
  try { return parseAddPlatforms(storage.getItem(ADD_PLATFORMS_KEY)) } catch { return null }
}
export function saveAddPlatforms(storage: Pick<Storage, "setItem">, selected: AddPlatformSelection): boolean {
  try { storage.setItem(ADD_PLATFORMS_KEY, JSON.stringify({ version: 1, selected })); return true } catch { return false }
}
export function visibleAddPlatforms<T extends { name: string }>(platforms: readonly T[], selected: AddPlatformSelection): T[] {
  return platforms.filter((p) => selected === null || selected.includes(p.name))
}
export function toggleAddPlatform(selected: AddPlatformSelection, names: string[], name: string, checked: boolean): string[] {
  const next = new Set(selected ?? names)
  if (checked) next.add(name)
  else next.delete(name)
  return [...next]
}
