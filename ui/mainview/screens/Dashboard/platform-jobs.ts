// Shared by the source UI and the pinned native bundle's reviewed UI patch.
type Job = { platform: string; activity: string }
const priorities: Record<string, number> = {
  lagging: 0, interrupted: 1, moving_retrying: 2,
  recording: 4, processing: 5, moving: 6,
}
export function activeJobPlatforms(streamers: readonly Job[]) {
  const counts = new Map<string, number>()
  for (const s of streamers) {
    if (s.platform && Object.hasOwn(priorities, s.activity)) {
      counts.set(s.platform, (counts.get(s.platform) ?? 0) + 1)
    }
  }
  return [...counts].sort(([a], [b]) => a.localeCompare(b)).map(([platform, count]) => ({ platform, count }))
}
export function visibleActiveJobs<T extends Job>(streamers: readonly T[], platform: string) {
  return streamers.filter((s) => Object.hasOwn(priorities, s.activity) &&
    (platform === "all" || s.platform === platform))
    .sort((a, b) => priorities[a.activity]! - priorities[b.activity]!)
}
