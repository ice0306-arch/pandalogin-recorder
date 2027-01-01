import { expect, test } from "bun:test"
import { mediaUrls } from "./media-urls"
test("recording preview keeps the authenticated media prefix and uses identity only", () => {
 const urls=mediaUrls("http://127.0.0.1:1234/private-prefix/")
 const preview=new URL(urls.recordingPreview("soop","fixture_channel"))
 expect(preview.pathname).toBe("/private-prefix/api/recording/preview.mp4")
 expect(preview.searchParams.get("platform")).toBe("soop")
 expect(preview.searchParams.get("username")).toBe("fixture_channel")
 expect(preview.searchParams.has("dir")).toBe(false)
})
