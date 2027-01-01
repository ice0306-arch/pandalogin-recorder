import { expect, test } from "bun:test"
import { ADD_PLATFORMS_KEY, parseAddPlatforms, readAddPlatforms, saveAddPlatforms, toggleAddPlatform, visibleAddPlatforms } from "./add-platform-selection"
const platforms = [{ name: "soop" }, { name: "pandalive" }, { name: "youtube" }]

test("defaults to all and round-trips an explicit subset across restarts", () => {
  const data = new Map<string, string>()
  const storage = { getItem: (key: string) => data.get(key) ?? null, setItem: (key: string, value: string) => { data.set(key, value) } }
  expect(readAddPlatforms(storage)).toBeNull()
  expect(saveAddPlatforms(storage, ["soop", "pandalive"])).toBe(true)
  expect(readAddPlatforms(storage)).toEqual(["soop", "pandalive"])
  expect(visibleAddPlatforms(platforms, readAddPlatforms(storage))).toEqual(platforms.slice(0, 2))
  expect(data.has(ADD_PLATFORMS_KEY)).toBe(true)
})

test("none is kept distinct from all; filtering does not mutate registrations", () => {
  const before = JSON.stringify(platforms)
  expect(visibleAddPlatforms(platforms, [])).toEqual([])
  expect(parseAddPlatforms('{"version":1,"selected":[]}')).toEqual([])
  expect(visibleAddPlatforms(platforms, null)).toEqual(platforms)
  expect(toggleAddPlatform(null, platforms.map((p) => p.name), "youtube", false)).toEqual(["soop", "pandalive"])
  expect(toggleAddPlatform(["soop"], [], "pandalive", true)).toEqual(["soop", "pandalive"])
  expect(JSON.stringify(platforms)).toBe(before)
})

test("new and unavailable platforms respect an explicit choice", () => {
  expect(visibleAddPlatforms([...platforms, { name: "new" }], ["soop", "temporarily-unavailable"])).toEqual([{ name: "soop" }])
  expect(parseAddPlatforms('{"version":1,"selected":["soop","soop"]}')).toEqual(["soop"])
})

test("malformed or unavailable storage cannot break add-streamer", () => {
  for (const raw of ["bad", "[]", '{"version":9,"selected":[]}', '{"version":1,"selected":[12]}']) expect(parseAddPlatforms(raw)).toBeNull()
  expect(readAddPlatforms({ getItem: () => { throw new Error("blocked") } })).toBeNull()
  expect(saveAddPlatforms({ setItem: () => { throw new Error("blocked") } }, [])).toBe(false)
})
