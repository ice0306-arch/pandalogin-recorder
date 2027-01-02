import { useEffect, useRef, useState, type ReactNode } from "react"
import { createPortal } from "react-dom"
import { Button } from "@/components/ui/button"
import { getDaemonClient, type StreamerView } from "@/lib/daemon"
import { startRecordingPreview } from "@/lib/recording-preview"

// A stopped session leaves the active strip; its registered streamer keeps
// this action so stopping once never requires toggling the automatic rule.
export function ResumeRecordingButton({ s, disabled = false }: { s: StreamerView; disabled?: boolean }) {
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  const running = s.activity === "recording" || s.activity === "lagging" || s.activity === "paused"
  if (!s.stoppedByUser) return null
  async function resume() {
    setPending(true); setError("")
    try { await getDaemonClient().resumeCurrentRecording({ platform: s.platform, username: s.username }) }
    catch (err) { setError(err instanceof Error ? err.message : "녹화를 다시 시작하지 못했습니다.") }
    finally { setPending(false) }
  }
  return <div className="shrink-0">
    <Button size="xs" variant="outline" disabled={disabled || pending || running || !s.record}
      title={s.record ? "이번 방송 녹화 중지를 해제하고 새 파일로 녹화합니다" : "자동 녹화를 켠 뒤 다시 녹화할 수 있습니다"}
      onClick={() => void resume()}>{pending ? "요청 중…" : "다시 녹화"}</Button>
    {error && <p role="alert" className="max-w-48 whitespace-normal text-xs text-destructive">{error}</p>}
  </div>
}

export function RecordingCardControls({ s, children }: { s: StreamerView; children: ReactNode }) {
  const writing = s.activity === "recording" || s.activity === "lagging"
  const running = writing || s.activity === "paused"
  const enabled = writing && !s.stoppedByUser
  const [hovered, setHovered] = useState(false)
  const [frame, setFrame] = useState("")
  const [previewError, setPreviewError] = useState("")
  const [pending, setPending] = useState(false)
  const [error, setError] = useState("")
  const [position, setPosition] = useState({ left: 0, top: 0 })
  const box = useRef<HTMLDivElement>(null)
  const video = useRef<HTMLVideoElement>(null)
  const stopPreview = useRef<(() => void) | null>(null)
  const client = getDaemonClient()
  useEffect(() => {
    if (!hovered || !enabled) return
    const bounds = box.current?.getBoundingClientRect()
    if (bounds) setPosition({ left: Math.max(8, Math.min(bounds.left, window.innerWidth - 328)), top: bounds.top > 224 ? bounds.top - 216 : Math.min(bounds.bottom + 8, window.innerHeight - 216) })
    const dispose = startRecordingPreview({ client, platform: s.platform, username: s.username,
      onFrame: (url) => { setFrame(url); setPreviewError("") }, onError: setPreviewError })
    stopPreview.current = dispose
    return () => { dispose(); stopPreview.current = null }
  }, [hovered, enabled, s.platform, s.username])
  function closePreview() {
    stopPreview.current?.()
    setHovered(false); setFrame(""); setPreviewError("")
    video.current?.pause()
  }
  async function stopRecording() {
    closePreview(); setPending(true); setError("")
    try {
      const ref = { platform: s.platform, username: s.username }
      await client.stopCurrentRecording(ref)
    } catch (err) { setError(err instanceof Error ? err.message : "녹화 상태를 변경하지 못했습니다.") }
    finally { setPending(false) }
  }
  return <div ref={box} tabIndex={enabled ? 0 : undefined}
    onPointerEnter={() => enabled && setHovered(true)} onPointerLeave={closePreview}
    onFocus={(event) => { if (event.target === event.currentTarget && enabled) setHovered(true) }}
    onBlur={(event) => { if (!event.currentTarget.contains(event.relatedTarget)) closePreview() }}
    onKeyDown={(event) => { if (event.key === "Escape") closePreview() }}
    aria-label={enabled ? `${s.displayName || s.username} ID: ${s.username} 녹화 카드. 포커스하면 무음 미리보기` : undefined}>
    {children}
    {running && <div className="flex items-center justify-between gap-2 px-1 py-2">
      {s.stoppedByUser
        ? <span className="text-xs text-muted-foreground">녹화 종료 중…</span>
        : <><span className="text-xs text-muted-foreground">마우스를 올리면 무음 미리보기</span>
          <Button size="xs" variant="outline" disabled={pending} title="이번 방송만 중지하고 다음 방송은 자동 녹화합니다" onClick={() => void stopRecording()}>{pending ? "종료 중…" : "녹화 종료"}</Button></>}
    </div>}
    {error && <p role="alert" className="px-1 text-xs text-destructive">{error}</p>}
    {hovered && enabled && createPortal(<div role="tooltip" className="pointer-events-none fixed z-50 overflow-hidden rounded-lg border bg-background p-2 shadow-xl" style={{ left: position.left, top: position.top, width: 320 }}>
      <p className="mb-1 truncate text-xs text-muted-foreground">{s.displayName || s.username} · ID: {s.username} · 최근 녹화 장면 · 무음</p>
      {frame ? <video ref={video} src={frame} muted autoPlay loop playsInline disablePictureInPicture className="aspect-video w-full bg-black object-contain" />
        : <div className="flex aspect-video items-center justify-center bg-muted px-3 text-center text-xs text-muted-foreground">{previewError || "미리보기 준비 중…"}</div>}
    </div>, document.body)}
  </div>
}
