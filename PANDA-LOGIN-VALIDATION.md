# Validation

Base source: `615535c9cbbae9672ac38bc73d812169dbeb6925` (latest release tag in its history: `v0.0.44`).

Completed on Linux:

- `go vet ./...`: passed with Go 1.26.12.
- `go test ./...`: passed with Go 1.26.12. No account or live stream used.
- Focused desktop login and proxy coverage tests: 38 passed, 0 failed.
- New PandaLive helper and its tests: strict TypeScript check passed.
- Full Bun suite: 354 passed, 2 failed. Both failures are existing ProxyGate relay tests and reproduce on an unmodified checkout at the base commit (22 passed, 2 failed when running that file alone). They also reproduce with Bun 1.4.4 and 1.5.0 in this environment.
- `bash -n PandaLogin-Start.command`: passed.
- `git diff --check`: passed.
- `GOOS=darwin GOARCH=arm64 ./scripts/build.sh`: succeeded. `file` identifies both `vlrecd` and `vod` as Mach-O 64-bit arm64 executables. FFmpeg was downloaded and checksum-verified by the upstream script.

Not completed:

- Whole-project TypeScript check and GUI build: the required Electrobun SDK projection could not be prepared. The build tool first hit download failures; manually obtaining its official pinned runtime progressed to `TrustedTemporaryDirectoryUnavailable` in the Cloud environment. The SDK-dependent whole-project type check consequently reports missing Electrobun declarations. No placeholder declarations were added to mask this.
- Running the Mach-O binaries or GUI on macOS.
- Account login, adult account verification, authenticated recording, simultaneous real recordings, or service-side support for authenticated PandaLive requests.

The public PandaLive site and an unauthenticated `login_info` response were inspected to establish that guests receive `sessKey` and `result: true` while `loginInfo.userInfo.isLogin` is false. No password or user cookie was supplied. The new automated tests use local fixtures.

The download is a personal development launch package with source and prebuilt backend binaries, not a tested macOS installer. It builds the GUI on the user's Mac.
