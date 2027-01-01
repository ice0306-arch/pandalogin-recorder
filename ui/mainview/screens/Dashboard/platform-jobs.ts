// Shared by the source UI and the pinned native bundle's reviewed UI patch.
type Job = { platform: string; activity: string; stoppedByUser?: boolean }
const priorities: Record<string, number> = {
  paused: 3, lagging: 0, interrupted: 1, moving_retrying: 2,
  recording: 4, processing: 5, moving: 6,
}
export function activeJobPlatforms(streamers: readonly Job[]) {
  const counts = new Map<string, number>()
  for (const s of streamers) {
    if (s.platform && (s.stoppedByUser || Object.hasOwn(priorities, s.activity))) {
      counts.set(s.platform, (counts.get(s.platform) ?? 0) + 1)
    }
  }
  return [...counts].sort(([a], [b]) => a.localeCompare(b)).map(([platform, count]) => ({ platform, count }))
}
export function visibleActiveJobs<T extends Job>(streamers: readonly T[], platform: string) {
  return streamers.filter((s) => (s.stoppedByUser || Object.hasOwn(priorities, s.activity)) &&
    (platform === "all" || s.platform === platform))
    .sort((a, b) => (a.stoppedByUser ? 4 : priorities[a.activity]!) - (b.stoppedByUser ? 4 : priorities[b.activity]!))
}

export const JOB_CARD_PAGE_SIZE = 12

export function cardPage<T>(items: readonly T[], requestedPage: number) {
  const count = Math.max(1, Math.ceil(items.length / JOB_CARD_PAGE_SIZE))
  const index = Math.min(count - 1, Math.max(0, Number.isFinite(requestedPage) ? Math.floor(requestedPage) : 0))
  return { index, count, items: items.slice(index * JOB_CARD_PAGE_SIZE, (index + 1) * JOB_CARD_PAGE_SIZE) }
}

export function nextCardPage(index: number, count: number, direction: -1 | 1) {
  return count > 1 ? (index + direction + count) % count : 0
}
