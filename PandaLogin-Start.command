#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")"
PROJECT_DIR="$PWD"
trap 'code=$?; if [ "$code" -ne 0 ]; then echo; echo "실행에 실패했습니다. 위 오류 내용을 알려주세요."; if [ -t 0 ]; then read -r -p "Enter 키를 누르면 닫힙니다." _answer; fi; fi' EXIT

if [ "$(uname -s)" != Darwin ] || [ "$(uname -m)" != arm64 ]; then
  echo "이 실행 파일은 Apple Silicon 맥의 기본 터미널에서 실행해 주세요."
  exit 1
fi
MAC_MAJOR="$(sw_vers -productVersion | cut -d. -f1)"
if [ "$MAC_MAJOR" -lt 14 ]; then
  echo "macOS 14 이상이 필요합니다."
  exit 1
fi
if ! xcode-select -p >/dev/null 2>&1; then
  echo "처음 한 번 Apple 개발 도구가 필요합니다. 터미널에서 아래 명령을 실행해 설치한 뒤 다시 열어주세요."
  echo "xcode-select --install"
  exit 1
fi
if [ ! -x "$PROJECT_DIR/vlrecd" ]; then
  echo "같은 폴더에 M칩용 vlrecd가 필요합니다. 제공된 패키지를 전체 압축 해제해 주세요."
  exit 1
fi

# Keep the personal build's settings and daemon separate from the installed app.
export VLREC_CONFIG_DIR="$HOME/Library/Application Support/PandaLogin Personal/config"
export VLREC_CACHE_DIR="$HOME/Library/Caches/PandaLogin Personal"
export VLREC_DAEMON_PORT=14222
export VLREC_NATS_URL=nats://127.0.0.1:14222
export VLREC_APP_LOCK_PORT=47616
export VLREC_DAEMON_PATH="$PROJECT_DIR/vlrecd"
export VLREC_DEV_SPAWN_DAEMON=1
export ELECTROBUN_APP_VERSION=0.0.44

TOOLS_DIR="$PROJECT_DIR/.personal-tools"
mkdir -p "$TOOLS_DIR"
BUN_BIN="$TOOLS_DIR/bun-darwin-aarch64/bun"
if [ ! -x "$BUN_BIN" ]; then
  echo "첫 실행 준비: Bun 1.4.4를 다운로드합니다."
  curl --fail --location --retry 2 --connect-timeout 20 --max-time 180 \
    https://github.com/oven-sh/bun/releases/download/bun-v1.4.4/bun-darwin-aarch64.zip \
    -o "$TOOLS_DIR/bun.zip"
  (cd "$TOOLS_DIR" && echo 'c240d7f0ccb90c263a849fcdb09b7ee62630d921348ed6aafda86b9d577bc510  bun.zip' | shasum -a 256 -c -)
  unzip -oq "$TOOLS_DIR/bun.zip" -d "$TOOLS_DIR"
fi
export PATH="$(dirname "$BUN_BIN"):$PATH"
echo "개인용 팬더티비 로그인 수정판을 준비합니다. 첫 실행은 몇 분 걸릴 수 있습니다."
echo "완성된 설치 앱이 아닌 개발 실행판입니다. 실행 중에는 이 터미널을 열어 두세요."
"$BUN_BIN" install --frozen-lockfile
"$BUN_BIN" run start
