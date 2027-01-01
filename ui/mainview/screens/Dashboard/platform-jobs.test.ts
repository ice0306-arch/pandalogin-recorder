import { expect, test } from "bun:test"
import { activeJobPlatforms, visibleActiveJobs } from "./platform-jobs"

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
