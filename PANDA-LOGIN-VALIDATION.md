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

## DMG packaging follow-up

A real UDIF DMG was subsequently produced using the official v0.0.44 Apple Silicon application as the native runtime shell. The desktop login module at v0.0.44 matches the source base. The new helper is transpiled from the edited TypeScript source and the equivalent guarded modifications are applied to the compiled login module; unexpected patterns fail packaging. The Go backend and a native Go application launcher are bundled. Application identity is changed to PandaLogin Recorder / local.pandalogin.recorder, the official install icon is removed, and official automatic updates are disabled. No terminal or runtime download is needed by the installed app.

The app is re-signed ad-hoc with apple-codesign 0.29.0, not Developer ID signed or notarized. CodeDirectory page hashes were checked for all 11 Mach-O binaries, including the launcher's Info.plist and resource manifest special slots. All sealed resource hashes matched. The compiled JavaScript bundle parsed successfully with Bun. The disk image is created with an HFS+ filesystem and UDIF compression; a decode/encode round trip is checked byte for byte and embedded app files are compared after extraction. These are static integrity checks, not macOS runtime or Gatekeeper validation.

The previous whole-project GUI build limitation remains: native GUI compilation from source could not be completed in this Linux environment. Reusing the pinned official native binaries avoids that build step. Real macOS installation/launch, login and recording still require testing on a Mac.

## v2 authenticated playback route

In v1, general broadcasts could record and the PandaLive account could be Active while an authenticated broadcast remained restricted. That establishes that basic recording works, but does not prove whether the account has the required viewing rights or where authentication was lost.

For v2, signed-in PandaLive status checks and URL re-signs resolve directly through its first-party `member/bj` and `live/play` API using the locally stored session. They no longer depend on the cloud adapter setting `auth_platform`. Unsigned checks and other platforms keep the existing route. The recording headers contain no account cookie. Requests use the existing HTTP/proxy transport, refuse redirects and never log response bodies or credentials. Platform denials remain denied, with a sanitized `pandalive_reason` code for diagnosis.

New fixture-based tests cover the direct authenticated playback path, cookie isolation, offline broadcasters, malformed playback responses, login/age/password/payment denials, redirects, and status/re-sign integration without a cloud request. `go vet ./...` and `go test ./...` passed after these changes. The new Apple Silicon engine built successfully. No real broadcast or user credentials were used in these tests. Actual v2 authenticated playback still needs verification on the user's Mac. Existing app settings are preserved; the old app must be fully quit before replacing it.

## v3 registration membership

Unregistered SOOP broadcasters could appear in Streamers, not merely in the recording archive. Code review found that the personal profile shares the upstream cloud identity store with the official app, while cached initial states and pushed notifications were accepted without a local subscription membership check. Actual installation settings files and logs have not been inspected, so identity sharing is a possible source of the observed rows rather than a confirmed account-level diagnosis.

v3 filters subscription responses against the actual requested identities (including legacy URL-to-key mappings), filters initial state to the accepted subscription set, and ignores pushed notifications for unregistered/removed broadcasters. Updates required to finish an already active recording remain allowed. No identity, credentials, registration file, or recording is deleted or migrated; the cloud identity format remains unchanged. The official app and personal app should not run simultaneously against that shared identity. Existing personal PandaLive logins and configured broadcasters remain in the same folders.

Regression tests cover unrelated SOOP subscriptions, legacy URL resolution, unregistered notifications producing neither rows nor recording/status work, initial snapshots containing unregistered broadcasters, and the existing in-flight recording/removal behavior. The full cloud package passed after the fix.

## v4 방송자 목록 메뉴

로컬 API를 통한 TOML 내보내기, 미리보기, 중복 제외 병합과 변경 전 자동 백업을 추가했습니다. 신규 항목 녹화는 기본 해제됩니다. 파서·원자적 저장·API·데스크톱 메뉴 흐름을 자동 테스트합니다. macOS 실제 네이티브 대화상자와 설치 실행은 이 Linux 빌드 환경에서 검증하지 못했습니다.

## v5 플랫폼별 카드

기존 네이티브 UI의 카드 컴포넌트와 호출 지점만 고정 SHA-256 확인 후 소스 TSX에서 다시 컴파일합니다. 플랫폼별 카드 개수와 정렬·필터 테스트, 27개 카드의 전체/플랫폼별 렌더 트리 및 버튼 콜백 검증, UI showcase 프로덕션 빌드와 기존 로그인·백업 회귀 테스트를 통과했습니다. 녹화 엔진은 v4와 동일합니다. 실제 macOS 네이티브 실행은 미검증입니다.

## v6 SOOP 복구

서버가 반환한 SOOP 구독을 로컬 목록에 복구하고, 개인 앱에서 원본 SOOP 목록을 첫 실행 시 자동 병합합니다. 기존 등록 우선·원본 읽기 전용·자동 복구 백업·반복 실행 및 삭제 항목 재수입 방지·원본 녹화 옵션 보존·SOOP 외 무관한 구독 거부를 합성 파일/로컬 서버로 테스트합니다. SOOP 실제 계정의 19금 restricted 오류 해결은 확인하지 않았습니다. 실제 macOS 실행은 미검증입니다.

## v7 진단 로그

SOOP 조회 경로는 v6과 같습니다. 파일 로그 환경 변수 적용, 로컬 진단 API의 상태 화이트리스트·로그 크기 제한·쿠키/인증/비밀번호/URL 제거, 앱 폴더 선택 후 진단 JSON 저장 흐름을 테스트합니다. 진단 파일은 네트워크로 전송하지 않습니다. 실제 맥 메뉴 실행은 미검증입니다.

## v8 UI와 아이콘

12개 페이지 분할·첫/마지막 순환·플랫폼 변경 시 페이지 초기화·항목 감소 시 페이지 보정·전체 통계 유지를 테스트했습니다. 플랫폼 표시 선택 저장/재시작/동시 대화상자 동기화, 숨긴 플랫폼의 오등록 방지, 저장소 비활성화 처리도 확인합니다. 공유 UI 프로덕션 빌드와 실제 배포 JS 번들의 계약 검사(`node scripts/test-personal-ui.cjs APP_PATH`)를 실행합니다. 개인 아이콘은 생성한 PNG에서 macOS ICNS로 변환해 번들 메타데이터와 리소스에 포함합니다. 실제 macOS Finder/Dock 표시와 네이티브 UI 실행은 이 Linux 환경에서 검증하지 못했습니다.

## v9 로컬 영상 미리보기와 방송별 종료

미리보기는 이미 녹화된 로컬 HLS/TS만 읽습니다. 외부 URI·키·심볼릭 링크를 거부하고 FFmpeg 프로토콜을 file/pipe로 제한합니다. 단일 인코더·낮은 우선순위·1개 스레드·480×270 상자·초당 10프레임·10초·2MB 출력 상한·15초 생성 제한·작은 캐시를 사용합니다. API는 기존 미디어 인증/루프백 비밀 경로 아래에 있고 임의 경로를 받지 않습니다. 합성 영상과 무음 오디오 입력으로 TS/HLS/fMP4 형식의 실제 클립 생성 및 오디오 제거를 검증했습니다.

수동 종료는 영구 record 규칙을 변경하지 않고 방송별 중지 키를 KV에 저장합니다. 종료된 방송의 재시작 방지, restricted/unknown/paused에서 대기 유지, offline/새 시작 시간에서 해제, 프로세스 재시작 후 대기 유지, 명시적 다시 녹화와 종료 중 중복 작업 거부를 테스트합니다. 세션 중지 사유는 파일을 마무리하게 하며 중단 재개 체크포인트로 남기지 않습니다.

배포 번들 계약 검사에서 종료/다시 녹화가 토글 대신 전용 API를 호출하는지, 미디어 URL이 로컬 보호 경로에 연결되는지 확인합니다. macOS 실제 UI 및 디코딩 동작은 이 Linux 환경에서 미검증입니다.

## v10 식별 정보와 완료 카드

녹화 카드와 방송자 목록에 실제 ID를 표시하고, 수동 중지 후 실제 작업이 없는 카드를 상단에서 제외합니다. 처리·이동 상태는 계속 표시하며 다시 녹화는 방송자 목록으로 옮깁니다. 배포 JS 계약 검사에서 카드 제거/처리 카드 유지, 목록의 전용 재녹화 API 연결, ID 표시 및 기존 12개 순환 페이지를 확인합니다.

사용자가 제공한 v9 진단 로그에는 수동 종료된 네 세션의 FFmpeg 성공, 미리보기 및 vod.json 생성 완료가 기록됐고, 사용자는 보관함 중간에서 영상을 찾았다고 확인했습니다. 기존 Newest 정렬은 시작 시각 기준입니다. 이 제보로 후처리 실패는 확인되지 않았으며 v10에 후처리 엔진 변경은 포함하지 않습니다. 실제 Mac UI 실행은 Linux 빌드 환경에서 검증하지 못했습니다.

v10 검사: 관련 Bun 테스트 55개 통과, 변경된 카드 제어/플랫폼 목록의 strict TypeScript 검사 통과, `go test ./internal/vlapi` 통과. 배포 JS 계약 검사 및 공유 UI 프로덕션 빌드 통과.
