import { expect, test } from "bun:test"
import { activeJobPlatforms, visibleActiveJobs, cardPage, nextCardPage } from "./platform-jobs"

test("platform counts include active sessions only and support arbitrary platforms", () => {
  const jobs = [
    { platform: "soop", activity: "recording" },
    { platform: "soop", activity: "moving" },
    { platform: "pandalive", activity: "interrupted" },
    { platform: "soop", activity: "idle" },
    { platform: "another", activity: "processing" },
  ]
  expect(activeJobPlatforms(jobs)).toEqual([
    { platform: "another", count: 1 }, { platform: "pandalive", count: 1 }, { platform: "soop", count: 2 },
  ])
  expect(visibleActiveJobs(jobs, "pandalive")).toEqual([jobs[2]!])
  expect(visibleActiveJobs(jobs, "missing")).toEqual([])
  expect(visibleActiveJobs(jobs, "all")).toHaveLength(4)
})

test("all cards remain visible past ten and trouble keeps priority without mutating input", () => {
  const jobs = Array.from({ length: 26 }, (_, i) => ({ platform: i % 2 ? "soop" : "pandalive", activity: "recording", id: i }))
  jobs.push({ platform: "soop", activity: "lagging", id: 26 })
  const original = [...jobs]
  expect(visibleActiveJobs(jobs, "all")).toHaveLength(27)
  expect(visibleActiveJobs(jobs, "soop")).toHaveLength(14)
  expect(visibleActiveJobs(jobs, "soop")[0]?.id).toBe(26)
  expect(jobs).toEqual(original)
})

test("cards paginate in twelves without losing any active job", () => {
  for (const size of [0, 1, 12, 13, 24, 25, 27]) {
    const jobs = Array.from({ length: size }, (_, id) => ({ id }))
    const count = Math.max(1, Math.ceil(size / 12))
    const shown = []
    for (let index = 0; index < count; index++) {
      const page = cardPage(jobs, index)
      expect(page.items.length).toBeLessThanOrEqual(12)
      shown.push(...page.items)
    }
    expect(shown).toEqual(jobs)
    expect(nextCardPage(count - 1, count, 1)).toBe(0)
    expect(nextCardPage(0, count, -1)).toBe(count - 1)
  }
})

test("shrinking lists and invalid page indices clamp safely", () => {
  expect(cardPage([1], 5).index).toBe(0)
  expect(cardPage([1], -1).index).toBe(0)
  expect(cardPage([1], Number.NaN).index).toBe(0)
  expect(cardPage(Array.from({ length: 13 }), 9).index).toBe(1)
})

test("stopped cards leave the active strip after actual processing finishes", () => {
 const jobs=[
  {platform:"soop",activity:"monitoring",stoppedByUser:true},
  {platform:"pandalive",activity:"processing",stoppedByUser:true},
  {platform:"soop",activity:"moving",stoppedByUser:true},
 ]
 expect(visibleActiveJobs(jobs,"all")).toEqual([jobs[1]!,jobs[2]!])
 expect(activeJobPlatforms(jobs)).toEqual([{platform:"pandalive",count:1},{platform:"soop",count:1}])
})
