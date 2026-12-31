# PandaLogin Recorder

Apple Silicon 맥에서 사용하는 **비상업적 개인용 방송 녹화 수정판**입니다. [VodLabs Recorder](https://github.com/vodlabs-io/recorder)를 기반으로 팬더티비 로그인과 인증된 방송 조회를 추가하고, 등록하지 않은 방송자가 목록에 섞일 수 있는 경로를 수정했습니다.

**이 프로젝트는 VodLabs의 공식 제품이 아닙니다.** 원본 코드와 커밋 이력을 보존하며, [PolyForm Noncommercial 1.0.0](LICENSE)을 따릅니다. 상업적 이용 조건은 [원본 라이선스 안내](LICENSING.md)를 확인하세요.

## 다운로드와 설치

[릴리스 페이지](https://github.com/ice0306-arch/pandalogin-recorder/releases) (v4 DMG는 작업 대화의 첨부 파일로 제공됩니다.)

- **지원 환경:** macOS 14 이상, Apple Silicon(M1/M2/M3/M4 등).
- 녹화를 마친 뒤 기존 앱을 메뉴의 **Quit**로 완전히 종료합니다. 창 닫기만으로는 종료되지 않습니다.
- DMG를 열고 `PandaLogin Recorder.app`을 Applications로 옮깁니다. 기존 수정판은 교체할 수 있습니다.
- 실행 후 앱 메뉴에 **v4**가 표시되는지 확인합니다. 최초 로그인은 Accounts → PandaLive에서 진행합니다.

개인 빌드는 Apple Developer ID 서명·공증을 받지 않았습니다. 첫 실행이 차단되면 macOS의 개인정보 보호 및 보안 설정에서 실행 허용 항목을 확인하세요.

앱에는 수정된 녹화 엔진과 실행에 필요한 런타임이 포함됩니다. 터미널이나 Go/Bun 설치는 필요하지 않습니다. 방송 조회에는 인터넷이 필요합니다.

## 주요 변경

| 버전 | 변경 내용 |
| --- | --- |
| v1 | 팬더티비 로그인 창과 쿠키 저장 지원. 게스트도 받는 `sessKey`만으로 로그인 성공을 판단하지 않고 실제 로그인 상태 확인 |
| v2 | 저장된 계정으로 팬더티비의 방송 조회·재생 API를 로컬 엔진에서 직접 호출. 계정 쿠키를 미디어 CDN에 전달하지 않음 |
| v4 | 앱 메뉴에서 목록 백업·가져오기, 중복 제외 병합과 변경 전 자동 백업 |
| v3 | 서버 등록 응답·초기 상태·실시간 알림을 현재 등록 목록과 대조. 미등록 방송자의 표시와 녹화 대기열 진입 방지 |

여러 방송을 동시에 녹화하는 기존 구조는 유지합니다. 플랫폼이 요구하는 성인 인증·유료 이용·비밀번호 등 시청 권한 제한도 그대로 적용됩니다. 방송자 목록 백업 메뉴는 한국어이며 기존 설정 UI는 영어입니다.

## 데이터 저장

공식 앱과 별도의 개인 설정 폴더를 사용합니다.

- 설정·방송자 목록·로그인: `~/Library/Application Support/PandaLogin Personal/config`
- 캐시·로그: `~/Library/Caches/PandaLogin Personal`
- 기본 녹화 폴더: `~/Downloads/recordings`

수정판 간 업데이트에서는 개인 설정을 유지합니다. 공식 앱의 기존 목록은 **방송자 목록 → 원본 VODlabs 목록 가져오기…**에서 수동으로 병합할 수 있습니다. 공식 앱과 개인 수정판이 클라우드 연결 식별정보를 공유할 수 있으므로 동시에 실행하지 마세요. 자동 업데이트는 꺼 두었습니다.

## 검증 범위

- `go vet ./...`, `go test ./...` 통과.
- 로그인 관련 데스크톱 회귀 테스트와 신규 팬더티비/방송자 목록 테스트 통과.
- M칩용 엔진 교차 컴파일, 앱 리소스·실행 파일 해시 및 DMG 압축 해제 후 무결성 검사 완료.
- v2 팬더티비 실제 녹화 성공이 확인됐습니다. **v4의 실제 맥 동작 전체를 검증한 것은 아닙니다.**

[검증 기록](PANDA-LOGIN-VALIDATION.md)과 [한국어 사용 안내](PANDA-LOGIN-README.ko.md)에 한계와 변경 사항을 정리했습니다. GitHub Actions는 Go 전체 검사와 데스크톱 로그인 회귀 테스트를 실행합니다.

## 소스와 빌드

원본 이력에 개인 수정 커밋을 추가한 독립 저장소입니다. 원본의 코드 기여자를 유지합니다.

- 원본 저장소: https://github.com/vodlabs-io/recorder
- 원본 기준 커밋: `615535c9cbbae9672ac38bc73d812169dbeb6925`
- 재사용한 macOS 네이티브 런타임: 공식 `v0.0.44` Apple Silicon 배포본
- 원본 문서: [README.upstream.md](README.upstream.md), [CONTRIBUTING.md](CONTRIBUTING.md)

Go 엔진은 태그를 포함한 전체 체크아웃에서 `./scripts/build.sh`로 빌드합니다. macOS 개인 실행기는 `cmd/personal-launcher`, 데스크톱 로그인 번들 적용 스크립트는 `scripts/patch-personal-macos-bundle.py`에 있습니다. DMG는 공식 네이티브 런타임을 재사용하고 수정 코드와 엔진을 결합한 후 ad-hoc 서명한 빌드입니다. 플랫폼 지원 일부는 원본의 비공개 클라우드 서비스에 의존하며, 팬더티비 인증 조회는 v2부터 직접 처리합니다.

원본의 릴리스·네이티브 빌드·CLA 워크플로는 참고용으로 `.github/upstream-workflows`에 보존했습니다. 이 저장소에서는 실행되지 않습니다. 여기서 변경안을 올리는 것은 원본 프로젝트에 기여하거나 원본 CLA에 서명한 것으로 간주되지 않습니다.

## 라이선스와 출처

Required Notice: Copyright © 2026 VodLabs (https://vodlabs.io)

[LICENSE](LICENSE), [LICENSING.md](LICENSING.md), [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)를 함께 배포합니다. 녹화물의 보관·공유에는 원저작자와 플랫폼의 권리를 존중하세요.

## 앱에서 방송자 목록 백업·가져오기 (v4)

macOS 상단 메뉴 **방송자 목록 → 백업 저장…**에서 저장할 폴더를 선택합니다. TOML 파일에 등록 목록·태그·방송자별 설정이 저장되며 로그인 정보나 영상은 포함되지 않습니다.

**백업 가져오기…**로 파일을 선택하거나 **원본 VODlabs 목록 가져오기…**로 공식 앱에 남아 있는 목록을 읽을 수 있습니다. 추가·중복 개수를 확인한 뒤 가져오면 기존 항목은 유지하고 새 항목만 합칩니다. 새 항목은 녹화가 꺼진 상태로 추가됩니다. 변경 직전 목록은 자동으로 별도 백업하며 완료 창에 경로를 표시합니다. 원본 목록은 변경하지 않습니다.
