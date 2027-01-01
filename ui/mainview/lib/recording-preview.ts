export type PreviewTimer = number | ReturnType<typeof setTimeout>
export type PreviewFetch = (url: string, init?: RequestInit) => Promise<Response>
export type PreviewSource = {
  prepareMedia(): Promise<boolean>
  recordingPreviewUrl(platform: string, username: string): string
}
// The only request is to the daemon's authenticated media listener, never the
// platform. Disposing aborts the HTTP request (and its server-side encoder).
export function startRecordingPreview(options: {
  client: PreviewSource; platform: string; username: string
  onFrame: (url: string) => void; onError: (message: string) => void
  fetcher?: PreviewFetch; createURL?: (blob: Blob) => string; revokeURL?: (url: string) => void
  schedule?: (fn: () => void, ms: number) => PreviewTimer
  unschedule?: (id: PreviewTimer) => void
}) {
  const schedule = options.schedule ?? setTimeout
  const unschedule = options.unschedule ?? ((id: PreviewTimer) => clearTimeout(id))
  const fetcher: PreviewFetch = options.fetcher ?? ((url, init) => fetch(url, init))
  const createURL = options.createURL ?? ((blob: Blob) => URL.createObjectURL(blob))
  const revokeURL = options.revokeURL ?? ((url: string) => URL.revokeObjectURL(url))
  let active = true, current = ""
  let request: AbortController | null = null
  let timer: PreviewTimer | null = null
  async function load() {
    if (!active) return
    request = new AbortController()
    let delay = 10000
    try {
      if (!(await options.client.prepareMedia()) || !active) return
      const url = options.client.recordingPreviewUrl(options.platform, options.username)
      if (!url) throw new Error("unavailable")
      const response = await fetcher(url, { signal: request.signal, cache: "no-store" })
      if (response.status === 415) {
        if (active) options.onError("이 녹화 형식은 아직 동영상 미리보기를 지원하지 않습니다.")
        delay = 60000
        return
      }
      if (!response.ok) throw new Error("not ready")
      const blob = await response.blob()
      if (blob.size === 0 || blob.size > 2 * 1024 * 1024) throw new Error("invalid preview")
      if (!active) return
      const next = createURL(blob), previous = current
      current = next
      options.onFrame(next)
      if (previous) revokeURL(previous)
    } catch {
      if (active) options.onError("녹화 장면을 준비 중입니다. 잠시 뒤 다시 확인해 주세요.")
      delay = 5000
    } finally {
      request = null
      if (active) timer = schedule(() => { void load() }, delay)
    }
  }
  timer = schedule(() => { void load() }, 350)
  return () => {
    active = false
    if (timer !== null) unschedule(timer)
    request?.abort()
    if (current) revokeURL(current)
    current = ""
  }
}
