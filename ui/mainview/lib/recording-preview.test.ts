import { expect, test } from "bun:test"
import { startRecordingPreview, type PreviewFetch, type PreviewTimer } from "./recording-preview"
const flush = async () => { for (let i = 0; i < 12; i++) await Promise.resolve() }
function fixture() {
  let next = 0
  const timers = new Map<number, { fn: () => void; ms: number }>()
  const frames: string[] = [], errors: string[] = [], revoked: string[] = []
  const client = { prepareMedia: async () => true, recordingPreviewUrl: () => "http://127.0.0.1/private/api/recording/preview.mp4?platform=soop&username=fixture" }
  const settings = {
    client, platform: "soop", username: "fixture", onFrame: (url: string) => frames.push(url), onError: (message: string) => errors.push(message),
    createURL: (_blob: Blob) => `blob:fixture-${frames.length}`, revokeURL: (url: string) => revoked.push(url),
    schedule: (fn: () => void, ms: number) => { const id = ++next; timers.set(id, { fn, ms }); return id as unknown as PreviewTimer },
    unschedule: (id: PreviewTimer) => { timers.delete(id as unknown as number) },
  }
  const tick = () => { const first = timers.entries().next().value!; timers.delete(first[0]); first[1].fn(); return first[1].ms }
  return { settings, timers, frames, errors, revoked, tick }
}

test("brief hover makes no media request and closes without a timer", () => {
  const f = fixture(); let requests = 0
  const dispose = startRecordingPreview({ ...f.settings, fetcher: (async () => { requests++; return new Response() }) as PreviewFetch })
  dispose(); expect(f.timers.size).toBe(0); expect(requests).toBe(0)
})
test("only the local preview is fetched, refreshed and revoked on leave", async () => {
  const f = fixture(); let requests = 0
  const dispose = startRecordingPreview({ ...f.settings, fetcher: (async (url) => {
    expect(String(url)).toStartWith("http://127.0.0.1/private/api/recording/preview.mp4")
    requests++; return new Response(new Blob(["synthetic-mp4"], { type: "video/mp4" }))
  }) as PreviewFetch })
  expect(f.tick()).toBe(350); await flush(); expect(f.frames).toHaveLength(1)
  expect(f.tick()).toBe(10000); await flush(); expect(f.frames).toHaveLength(2)
  expect(requests).toBe(2); expect(f.revoked).toEqual(["blob:fixture-0"])
  dispose(); expect(f.timers.size).toBe(0); expect(f.revoked).toEqual(["blob:fixture-0", "blob:fixture-1"])
})
test("leaving aborts a pending request and ignores a late response", async () => {
  const f = fixture(); let signal: AbortSignal | undefined; let answer: (response: Response) => void = () => {}
  const dispose = startRecordingPreview({ ...f.settings, fetcher: ((_url, init) => {
    signal = init?.signal as AbortSignal
    return new Promise<Response>((resolve) => { answer = resolve })
  }) as PreviewFetch })
  f.tick(); await flush(); dispose(); expect(signal?.aborted).toBe(true)
  answer(new Response(new Blob(["synthetic-mp4"]))); await flush()
  expect(f.frames).toEqual([]); expect(f.errors).toEqual([]); expect(f.timers.size).toBe(0)
})
