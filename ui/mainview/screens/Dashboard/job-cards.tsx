import { useEffect, useRef, useState, type ReactNode } from "react"
import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion"
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { RecordingCardControls } from "@/components/recording-card-controls"
import { Card } from "@/components/ui/card"
import RecordingTimer, { formatElapsed } from "@/components/recording-timer"
import { STATUS_BADGE_CLASSES } from "@/components/ui/status-indicator"
import { cn, formatBytes, formatSpeed } from "@/lib/utils"
import { streamerInitials, streamerLabel } from "@shared/streamer-label"
import { platformDisplayName } from "@/data/supported-platforms"
import { getDaemonClient, type Activity, type StreamerView } from "@/lib/daemon"
import { refPayload } from "@shared/daemon/subjects"
import { appStore } from "@/state/app-state"
import { activityIndicator } from "./status"
import { ArrowDown, TriangleAlert } from "lucide-react"

import { activeJobPlatforms, visibleActiveJobs, cardPage, nextCardPage } from "./platform-jobs"

// isWriting marks the states whose live stats are current; processing/moving
// sessions retain their last flushed speed, which would inflate an aggregate.
function isWriting(s: StreamerView): boolean {
  return s.activity === "recording" || s.activity === "lagging"
}

// TotalSpeed subscribes to the store so only this strip fragment re-renders
// on stats ticks, and sums only actively-writing sessions.
function TotalSpeed({ ids }: { ids: string[] }) {
  const total = appStore((state) =>
    ids.reduce((sum, id) => sum + (state.statsById[id]?.speed ?? 0), 0),
  )
  return (
    <span className="flex items-center gap-0.5 text-xs text-muted-foreground tabular-nums">
      <ArrowDown className="size-3" />
      {formatSpeed(total)}
    </span>
  )
}

// Expanded/collapsed persists per device; first run starts expanded.
const EXPAND_KEY = "vlrec.activeJobsExpanded"

// RecordingTime is the large display: time elapsed since the Session
// started. This can differ from the live duration when recording started after 
// the stream did (e.g. a paused/resumed session, or recovery after lagging).
function RecordingTime({ id, frozen }: { id: string; frozen?: boolean }) {
  const durationMs = appStore((state) => state.statsById[id]?.durationMs)
  // durationMs is the muxer's media duration: it only advances when stats are
  // flushed. Anchor the start once from the first stats and let RecordingTimer
  // tick locally off the wall clock. Re-anchor only when durationMs
  // drops sharply (a new session resetting the duration).
  const startRef = useRef<number | null>(null)
  const prevDurationRef = useRef<number | null>(null)
  if (durationMs != null) {
    const restarted =
      prevDurationRef.current != null &&
      durationMs < prevDurationRef.current - 2000
    if (startRef.current == null || restarted) {
      startRef.current = Date.now() / 1000 - durationMs / 1000
    }
    prevDurationRef.current = durationMs
  }
  // Recording has stopped (post-processing): a locally ticking clock would
  // overcount, so freeze at the final media duration instead.
  const frozenMs = durationMs ?? prevDurationRef.current
  return (
    <div className="font-mono text-xl leading-none tabular-nums">
      {frozen ? (
        frozenMs != null ? formatElapsed(Math.floor(frozenMs / 1000)) : "—"
      ) : startRef.current != null ? (
        <RecordingTimer startUnixSec={startRef.current} />
      ) : (
        "—"
      )}
    </div>
  )
}

// formatCountdown renders seconds as M:SS, or H:MM:SS from an hour up.
function formatCountdown(totalSeconds: number): string {
  if (totalSeconds >= 3600) return formatElapsed(totalSeconds)
  const minutes = Math.floor(totalSeconds / 60)
  const seconds = totalSeconds % 60
  return `${minutes}:${seconds.toString().padStart(2, "0")}`
}

// ResumeLine stands in for the stats line on an interrupted recording: how long
// it waits for recording to restart before it is finished as it stands, and a
// way to finish it now.
function ResumeLine({ s }: { s: StreamerView }) {
  const [now, setNow] = useState(() => Date.now() / 1000)
  const [finishing, setFinishing] = useState(false)
  useEffect(() => {
    const interval = setInterval(() => setNow(Date.now() / 1000), 1000)
    return () => clearInterval(interval)
  }, [])
  const left = s.resumeBy != null ? Math.max(0, Math.floor(s.resumeBy - now)) : null
  return (
    <div className="mt-1 flex items-center justify-between gap-2 text-xs text-muted-foreground">
      <span
        className="truncate tabular-nums"
        title="Recording that restarts in time continues in the same VOD. After that, the VOD is finished as it stands."
      >
        {left != null ? `Resumes within ${formatCountdown(left)}` : "Waiting to resume"}
      </span>
      <Button
        variant="outline"
        size="xs"
        disabled={finishing}
        title="Finish this VOD now instead of waiting for recording to restart"
        onClick={() => {
          setFinishing(true)
          getDaemonClient()
            .finishRecording(refPayload(s))
            .catch(() => setFinishing(false))
        }}
      >
        Finish
      </Button>
    </div>
  )
}

// StatsLine subscribes to only its own streamer's live stats, so a stats tick
// re-renders just this line rather than the card.
function StatsLine({
  id,
  lastLiveStart,
}: {
  id: string
  lastLiveStart: number | null
}) {
  const stats = appStore((state) => state.statsById[id])
  return (
    <div className="mt-1 flex items-center justify-between text-xs text-muted-foreground tabular-nums">
      <span>{formatBytes(stats?.totalBytes ?? 0)}</span>
      <span>{formatSpeed(stats?.speed ?? 0)}</span>
      <span className="text-right">
        {lastLiveStart != null ? (
          <RecordingTimer startUnixSec={lastLiveStart} />
        ) : (
          "—"
        )}
      </span>
    </div>
  )
}

// ActivityBadge spells out a card's activity in its tier color, matching the
// table's Status column and the row indicator's dot.
function ActivityBadge({
  activity,
  children,
}: {
  activity: Activity
  children: ReactNode
}) {
  return (
    <Badge
      variant="secondary"
      className={cn(
        "font-normal",
        STATUS_BADGE_CLASSES[activityIndicator(activity).state],
      )}
    >
      {children}
    </Badge>
  )
}

// JobCard surfaces one active job for a streamer: recording, post-processing,
// or moving the finished VOD to its destination. Shows the streamer's avatar
// and identity alongside the real-time stats (elapsed time, bytes written,
// speed). The username acts as a link into the table below, filtering it to
// that streamer; `filtering` means the table is already narrowed to this
// username, so the same click clears it again.
function JobCard({
  s,
  filtering,
  onUsernameClick,
}: {
  s: StreamerView
  filtering: boolean
  onUsernameClick: (username: string, platform: string) => void
}) {
  const recording = s.activity === "recording"
  const lagging = s.activity === "lagging"
  const live_paused = s.activity === "paused"
  const processing = s.activity === "processing"
  const moving = s.activity === "moving"
  const movingRetry = s.activity === "moving_retrying"
  const blockedNoSpace = s.activity === "blocked_no_space"
  const interrupted = s.activity === "interrupted"
  const label = streamerLabel(s)
  return (
    <RecordingCardControls s={s}>
    <Card className="gap-0 p-3">
      <div className="flex items-center gap-2.5">
        <Avatar className="size-9 shrink-0">
          {s.avatarUrl && <AvatarImage src={s.avatarUrl} alt={label} />}
          <AvatarFallback className="text-xs">
            {streamerInitials(label)}
          </AvatarFallback>
        </Avatar>
        <div className="min-w-0 flex-1">
          {/* The card filters the table by username, which the table's accessor
              matches alongside the label, and by platform so the dropdown
              names what the table is showing. */}
          <button
            type="button"
            title={
              filtering
                ? "Clear the table filter"
                : `Show only ${label} in the table`
            }
            className="block w-full truncate text-left font-medium leading-tight hover:underline"
            onClick={() =>
              onUsernameClick(filtering ? "" : s.username, s.platform)
            }
          >
            <bdi>{label}</bdi>
          </button>
          <p className="truncate text-xs text-muted-foreground" title={s.username}>
            ID: <bdi>{s.username}</bdi>
          </p>
          <p className="truncate text-xs text-muted-foreground">
            {platformDisplayName(s.platform)}
          </p>
        </div>
      </div>

      <div className="mt-2.5 flex items-center justify-between">
        <RecordingTime
          id={`${s.platform}/${s.username}`}
          frozen={processing || moving || movingRetry || interrupted || s.stoppedByUser}
        />
        {recording && (
          // Standard badge; the pulsing red dot is the app's recording motif —
          // the only red on the badge. Soft breathe (opacity fade), calm enough
          // to repeat across a full grid; solid under reduced motion.
          <Badge variant="outline" className="gap-1.5">
            <span className="size-2 rounded-full bg-red-500 motion-safe:animate-rec-breathe" />
            REC
          </Badge>
        )}
        {lagging && <ActivityBadge activity="lagging">Lagging</ActivityBadge>}
        {live_paused && (
          <ActivityBadge activity="paused">Live Paused</ActivityBadge>
        )}
        {processing && (
          <ActivityBadge activity="processing">Processing</ActivityBadge>
        )}
        {moving && <ActivityBadge activity="moving">Moving</ActivityBadge>}
        {movingRetry && (
          <ActivityBadge activity="moving_retrying">
            Moving (retrying)
          </ActivityBadge>
        )}
        {blockedNoSpace && (
          <ActivityBadge activity="blocked_no_space">
            No disk space
          </ActivityBadge>
        )}
        {interrupted && (
          <ActivityBadge activity="interrupted">Interrupted</ActivityBadge>
        )}
      </div>

      {interrupted ? (
        <ResumeLine s={s} />
      ) : (
        <StatsLine
          id={`${s.platform}/${s.username}`}
          lastLiveStart={s.lastLiveStart}
        />
      )}
    </Card>
    </RecordingCardControls>
  )
}

// JobCards renders active jobs — in-progress recordings, post-processing,
// and moving finished VODs to their destination — above the table. The
// accordion header doubles as an always-visible summary strip — count, total
// write speed, and an anomaly alert — so the collapsed state stays
// glanceable and tells the user when expanding is worth it. Expansion
// reveals the full grid, problem cards first. It renders nothing when no
// streamer has an active card so the dashboard collapses cleanly to just the
// table.
export function JobCards({
  streamers,
  usernameFilter,
  platformFilter,
  onPlatformChange,
  onUsernameClick,
}: {
  streamers: StreamerView[]
  usernameFilter: string
  platformFilter: string
  onPlatformChange: (platform: string) => void
  onUsernameClick: (username: string, platform: string) => void
}) {
  const [expanded, setExpanded] = useState(
    () => localStorage.getItem(EXPAND_KEY) !== "collapsed",
  )
  const [page, setPage] = useState({ platform: platformFilter, index: 0 })
  const groups = activeJobPlatforms(streamers)
  const recording = visibleActiveJobs(streamers, platformFilter)
  const cards = cardPage(recording, page.platform === platformFilter ? page.index : 0)
  useEffect(() => {
    setPage((previous) => previous.platform === platformFilter && previous.index === cards.index
      ? previous : { platform: platformFilter, index: cards.index })
  }, [platformFilter, cards.index])
  const total = groups.reduce((sum, group) => sum + group.count, 0)
  if (total === 0) return null

  const writingIds = recording
    .filter(isWriting)
    .map((s) => `${s.platform}/${s.username}`)
  const laggingCount = recording.filter((s) => s.activity === "lagging").length
  const interruptedCount = recording.filter(
    (s) => s.activity === "interrupted",
  ).length
  const retryingCount = recording.filter(
    (s) => s.activity === "moving_retrying",
  ).length

  return (
    <div>
      <div role="group" aria-label="녹화 카드 플랫폼" className="flex flex-wrap items-center gap-2 py-4">
        {[{ platform: "all", count: total }, ...groups].map(({ platform, count }) => (
          <Button key={platform} size="sm" variant={platformFilter === platform ? "secondary" : "outline"}
            aria-pressed={platformFilter === platform} onClick={() => onPlatformChange(platform)}>
            {platform === "all" ? "전체" : platform === "pandalive" ? "팬더티비" : platformDisplayName(platform)}
            <Badge variant="secondary" className="tabular-nums">{count}</Badge>
          </Button>
        ))}
      </div>
      <Accordion
        value={expanded ? ["recordings"] : []}
        onValueChange={(value) => {
          const open = value.length > 0
          setExpanded(open)
          localStorage.setItem(EXPAND_KEY, open ? "expanded" : "collapsed")
        }}
      >
        <AccordionItem value="recordings">
          <AccordionTrigger className="hover:no-underline">
            <span className="flex items-center gap-2.5">
              <span className="group-hover/accordion-trigger:underline">
                녹화·처리 중
              </span>
              <Badge variant="secondary" className="tabular-nums">
                {recording.length}
              </Badge>
              {writingIds.length > 0 && <TotalSpeed ids={writingIds} />}
              {/* Anomaly alert: only rendered when something needs attention,
                  so its mere presence is the signal. */}
              {(laggingCount > 0 || interruptedCount > 0 || retryingCount > 0) && (
                <span className="flex items-center gap-1 text-xs font-medium text-amber-500">
                  <TriangleAlert className="size-3.5" />
                  {[
                    laggingCount > 0 && `${laggingCount} lagging`,
                    interruptedCount > 0 && `${interruptedCount} interrupted`,
                    retryingCount > 0 && `${retryingCount} move retrying`,
                  ]
                    .filter(Boolean)
                    .join(" · ")}
                </span>
              )}
            </span>
          </AccordionTrigger>
          <AccordionContent>
            {cards.count > 1 && (
              <nav aria-label="녹화 카드 페이지" className="flex items-center justify-end gap-2 py-2">
                <span aria-live="polite" className="text-xs text-muted-foreground tabular-nums">
                  {cards.index + 1} / {cards.count}
                </span>
                <Button variant="outline" size="icon-sm" aria-label="이전 녹화 카드"
                  title={cards.index === 0 ? "마지막 페이지로" : "이전 페이지"}
                  onClick={() => setPage({ platform: platformFilter, index: nextCardPage(cards.index, cards.count, -1) })}>‹</Button>
                <Button variant="outline" size="icon-sm" aria-label="다음 녹화 카드"
                  title={cards.index === cards.count - 1 ? "처음 페이지로" : "다음 페이지"}
                  onClick={() => setPage({ platform: platformFilter, index: nextCardPage(cards.index, cards.count, 1) })}>›</Button>
              </nav>
            )}
            {recording.length === 0 && <p className="py-4 text-muted-foreground">이 플랫폼에서 녹화·처리 중인 방송이 없습니다.</p>}
            <div className="grid gap-2.5 grid-cols-[repeat(auto-fill,220px)]">
              {cards.items.map((s) => (
                <JobCard
                  key={`${s.platform}/${s.username}`}
                  s={s}
                  // Matched the way the table matches it — case-insensitively —
                  // so a card counts as filtered whenever its own username is
                  // what narrowed the table.
                  filtering={
                    usernameFilter.toLowerCase() === s.username.toLowerCase()
                  }
                  onUsernameClick={onUsernameClick}
                />
              ))}
            </div>
          </AccordionContent>
        </AccordionItem>
      </Accordion>
    </div>
  )
}

export default JobCards
