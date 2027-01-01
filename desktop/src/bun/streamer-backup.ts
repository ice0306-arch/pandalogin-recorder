// Native app-menu backup/import flow. The daemon owns parsing and atomic
// merging; the desktop writes/reads only the file the user selected.
export type BackupSession = {
  request<T>(subject: string, payload?: unknown, timeout?: number): Promise<T>;
};
type Message = { type?: "info" | "question" | "error"; title: string; message: string; detail?: string; buttons?: string[]; defaultId?: number; cancelId?: number };
export type BackupUI = {
  home: string;
  openFileDialog(options: { startingFolder: string; allowedFileTypes: string; canChooseFiles: boolean; canChooseDirectory: boolean; allowsMultipleSelection: boolean }): Promise<string[]>;
  showMessageBox(options: Message): Promise<{ response: number }>;
};
type Snapshot = { content: string; count: number };
type ImportResult = { added: number; skipped: number; backup_path?: string };
const MAX_BACKUP_SIZE = 256 * 1024;
let busy = false;

export const streamerBackupMenu = {
  label: "방송자 목록",
  submenu: [
    { label: "진단 로그 저장…", action: "streamer-backup-diagnostics" },
    { label: "백업 저장…", action: "streamer-backup-export" },
    { label: "백업 가져오기…", action: "streamer-backup-import" },
    { label: "원본 VODlabs 목록 가져오기…", action: "streamer-backup-original" },
  ],
};

export async function runStreamerBackup(session: BackupSession, ui: BackupUI, action: string): Promise<void> {
  if (!streamerBackupMenu.submenu.some((item) => item.action === action)) return;
  if (busy) return;
  busy = true;
  try {
    if (action === "streamer-backup-diagnostics") {
      const folders = await ui.openFileDialog({ startingFolder: ui.home, allowedFileTypes: "*", canChooseFiles: false, canChooseDirectory: true, allowsMultipleSelection: false });
      if (!folders?.[0]) return;
      const report = await session.request<{ content: string }>("reports.local_export", {}, 15000);
      const path = `${folders[0]}/PandaLogin-diagnostics-${new Date().toISOString().replace(/[:.]/g, "-")}.json`;
      const fd = await import("node:fs/promises").then((fs) => fs.open(path, "wx", 0o600));
      try { await fd.writeFile(report.content, "utf8"); await fd.sync(); } finally { await fd.close(); }
      await ui.showMessageBox({ title: "진단 로그 저장 완료", message: "현재 방송 상태와 최근 로그를 저장했습니다.", detail: `${path}\n\n쿠키·로그인 토큰과 URL은 제거됩니다. 방송자 ID와 상태는 포함됩니다. 파일은 자동 전송되지 않습니다.` });
      return;
    }
    if (action === "streamer-backup-export") {
      const folders = await ui.openFileDialog({ startingFolder: ui.home, allowedFileTypes: "*", canChooseFiles: false, canChooseDirectory: true, allowsMultipleSelection: false });
      if (!folders?.[0]) return;
      const snapshot = await session.request<Snapshot>("streamer.backup_export", {});
      const stamp = new Date().toISOString().replace(/[:.]/g, "-");
      const path = `${folders[0]}/PandaLogin-streamers-${stamp}.toml`;
      // exclusive creation avoids replacing a user's existing backup.
      const fd = await import("node:fs/promises").then((fs) => fs.open(path, "wx", 0o600));
      try { await fd.writeFile(snapshot.content, "utf8"); await fd.sync(); } finally { await fd.close(); }
      await ui.showMessageBox({ title: "백업 완료", message: `${snapshot.count}개 방송자의 등록 목록을 저장했습니다.`, detail: `${path}\n\n태그·방송자별 설정이 포함됩니다. 로그인 정보와 녹화 영상은 포함되지 않습니다.` });
      return;
    }
    let path: string;
    if (action === "streamer-backup-original") {
      path = `${ui.home}/Library/Application Support/vodlabs/recorder/streamers.toml`;
    } else {
      const files = await ui.openFileDialog({ startingFolder: ui.home, allowedFileTypes: "toml", canChooseFiles: true, canChooseDirectory: false, allowsMultipleSelection: false });
      if (!files?.[0]) return;
      path = files[0];
    }
    const file = Bun.file(path);
    if (!(await file.exists())) throw new Error("목록 파일을 찾지 못했습니다. ‘백업 가져오기’에서 저장한 TOML 파일을 선택해 주세요.");
    if (file.size > MAX_BACKUP_SIZE) throw new Error("256KB 이하의 방송자 목록 파일을 선택해 주세요.");
    const content = await file.text();
    const preview = await session.request<ImportResult>("streamer.backup_import", { content, preview: true });
    if (preview.added === 0) {
      await ui.showMessageBox({ title: "가져오기", message: "추가할 새 방송자가 없습니다.", detail: `이미 등록된 항목 ${preview.skipped}개는 그대로 유지합니다.` });
      return;
    }
    const choice = await ui.showMessageBox({
      type: "question", title: "방송자 목록 가져오기", message: `새 방송자 ${preview.added}개를 추가할까요?`,
      detail: `중복 ${preview.skipped}개는 건너뜁니다.\n기존 항목의 설정은 유지하고, 새 항목은 녹화를 꺼둔 상태로 추가합니다.\n변경 전 목록도 자동으로 백업합니다.`,
      buttons: ["취소", "가져오기"], defaultId: 0, cancelId: 0,
    });
    if (choice.response !== 1) return;
    const result = await session.request<ImportResult>("streamer.backup_import", { content, preview: false }, 15000);
    await ui.showMessageBox({ title: "가져오기 완료", message: `${result.added}개 추가, 중복 ${result.skipped}개 건너뜀`, detail: `목록이 갱신되면 원하는 방송자의 녹화를 켜 주세요.\n\n변경 전 자동 백업:\n${result.backup_path || "변경 없음"}` });
  } catch (err) {
    await ui.showMessageBox({ type: "error", title: "방송자 목록 작업 실패", message: err instanceof Error ? err.message : "목록을 처리할 수 없습니다." });
  } finally { busy = false; }
}
