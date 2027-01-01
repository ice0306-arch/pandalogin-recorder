import { useEffect, useState } from "react"
import { Button } from "@/components/ui/button"
import { platformDisplayName } from "@/data/supported-platforms"
import {
  ADD_PLATFORMS_EVENT, ADD_PLATFORMS_KEY, readAddPlatforms, saveAddPlatforms,
  visibleAddPlatforms, toggleAddPlatform, type AddPlatformSelection,
} from "@/lib/add-platform-selection"

export function usePersonalAddPlatforms<T extends { name: string }>(allPlatforms: readonly T[]) {
  const [selection, setSelection] = useState<AddPlatformSelection>(() => {
    try { return readAddPlatforms(window.localStorage) } catch { return null }
  })
  const [persistenceError, setPersistenceError] = useState(false)
  useEffect(() => {
    const storageChanged = (event: StorageEvent) => {
      if (event.key === ADD_PLATFORMS_KEY || event.key === null) {
        try { setSelection(readAddPlatforms(window.localStorage)) } catch { /* keep this visit's choice */ }
      }
    }
    const localChanged = (event: Event) => setSelection((event as CustomEvent<AddPlatformSelection>).detail)
    window.addEventListener("storage", storageChanged)
    window.addEventListener(ADD_PLATFORMS_EVENT, localChanged)
    return () => {
      window.removeEventListener("storage", storageChanged)
      window.removeEventListener(ADD_PLATFORMS_EVENT, localChanged)
    }
  }, [])
  function updateSelection(next: AddPlatformSelection) {
    setSelection(next)
    let saved = false
    try { saved = saveAddPlatforms(window.localStorage, next) } catch { /* storage can be unavailable */ }
    setPersistenceError(!saved)
    window.dispatchEvent(new CustomEvent(ADD_PLATFORMS_EVENT, { detail: next }))
  }
  return { platforms: visibleAddPlatforms(allPlatforms, selection), selection, updateSelection, persistenceError }
}

export function PlatformVisibilityOptions({ allPlatforms, selection, updateSelection, persistenceError }: {
  allPlatforms: readonly { name: string }[]
  selection: AddPlatformSelection
  updateSelection: (selection: AddPlatformSelection) => void
  persistenceError: boolean
}) {
  const visible = visibleAddPlatforms(allPlatforms, selection)
  const names = allPlatforms.map((p) => p.name)
  return (
    <details className="rounded-md border p-3">
      <summary className="cursor-pointer text-sm font-medium">
        플랫폼 표시 설정 <span className="text-xs text-muted-foreground">({visible.length}/{allPlatforms.length})</span>
      </summary>
      <div className="space-y-3 pt-3">
        <p className="text-xs text-muted-foreground">아이디 추가·팔로우 가져오기에 표시할 플랫폼을 선택합니다. 기존 등록과 녹화는 그대로 유지됩니다.</p>
        <div className="flex flex-wrap gap-2">
          <Button size="sm" variant="outline" onClick={() => updateSelection(null)}>전체 선택</Button>
          <Button size="sm" variant="outline" onClick={() => updateSelection(names.filter((name) => name === "soop" || name === "pandalive"))}>SOOP·팬더티비만</Button>
          <Button size="sm" variant="outline" onClick={() => updateSelection([])}>선택 해제</Button>
        </div>
        <fieldset className="grid max-h-48 grid-cols-2 gap-2 overflow-y-auto">
          <legend className="sr-only">표시할 플랫폼</legend>
          {allPlatforms.map(({ name }) => (
            <label key={name} className="flex items-center gap-2 text-sm">
              <input type="checkbox" checked={selection === null || selection.includes(name)}
                onChange={(event) => updateSelection(toggleAddPlatform(selection, names, name, event.target.checked))} />
              {name === "pandalive" ? "팬더티비" : platformDisplayName(name)}
            </label>
          ))}
        </fieldset>
        {visible.length === 0 && <p className="text-xs text-muted-foreground">표시할 플랫폼을 선택해 주세요. URL로 추가하는 기능은 계속 사용할 수 있습니다.</p>}
        {persistenceError && <p role="alert" className="text-xs text-destructive">설정을 저장하지 못했습니다. 이번 실행 중에만 적용됩니다.</p>}
      </div>
    </details>
  )
}
