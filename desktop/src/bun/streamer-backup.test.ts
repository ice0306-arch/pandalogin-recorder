import { expect, test } from "bun:test";
import { mkdtemp, readdir, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { runStreamerBackup, type BackupSession, type BackupUI } from "./streamer-backup";

async function fixture() {
  const dir = await mkdtemp(join(tmpdir(), "pandalogin-backup-"));
  const messages: Array<{ title: string; message: string; detail?: string }> = [];
  let selection: string[] = [dir];
  let confirm = 1;
  const ui: BackupUI = {
    home: dir,
    openFileDialog: async () => selection,
    showMessageBox: async (message) => { messages.push(message); return { response: confirm }; },
  };
  const calls: Array<{ subject: string; payload?: unknown }> = [];
  const session = {
    request: async (subject: string, payload?: any) => {
      calls.push({ subject, payload });
      if (subject === "streamer.backup_export") return { content: "[streamers]\nsoop=['saved']\n", count: 1 };
      if (payload?.preview) return { added: 2, skipped: 1 };
      return { added: 2, skipped: 1, backup_path: "automatic-recovery.toml" };
    },
  } as BackupSession;
  return { dir, messages, ui, session, calls, select: (files: string[]) => { selection = files; }, confirm: (value: number) => { confirm = value; }, close: () => rm(dir, { recursive: true, force: true }) };
}

test("native backup action writes a selected-folder TOML without credentials", async () => {
  const f = await fixture();
  try {
    await runStreamerBackup(f.session, f.ui, "streamer-backup-export");
    const files = await readdir(f.dir);
    expect(files).toHaveLength(1);
    expect(files[0]).toEndWith(".toml");
    expect(await Bun.file(join(f.dir, files[0]!)).text()).toContain("soop=['saved']");
    expect(f.calls.map((c) => c.subject)).toEqual(["streamer.backup_export"]);
    expect(f.messages[0]?.title).toBe("백업 완료");
  } finally { await f.close(); }
});

test("import previews before confirmation and applies only the selected content", async () => {
  const f = await fixture();
  try {
    const file = join(f.dir, "saved.toml");
    await Bun.write(file, "[streamers]\nsoop=['saved']\n");
    f.select([file]);
    await runStreamerBackup(f.session, f.ui, "streamer-backup-import");
    expect(f.calls).toHaveLength(2);
    expect(f.calls[0]?.payload).toMatchObject({ preview: true });
    expect(f.calls[1]?.payload).toMatchObject({ preview: false, content: "[streamers]\nsoop=['saved']\n" });
    expect(f.messages.at(-1)?.detail).toContain("automatic-recovery.toml");
  } finally { await f.close(); }
});

test("cancelled import does not mutate the daemon", async () => {
  const f = await fixture();
  try {
    const file = join(f.dir, "saved.toml"); await Bun.write(file, "[streamers]\n");
    f.select([file]); f.confirm(0);
    await runStreamerBackup(f.session, f.ui, "streamer-backup-import");
    expect(f.calls).toHaveLength(1);
    expect(f.calls[0]?.payload).toMatchObject({ preview: true });
  } finally { await f.close(); }
});

test("cancelled file selection does not export anything", async () => {
  const f = await fixture();
  try {
    f.select([]);
    await runStreamerBackup(f.session, f.ui, "streamer-backup-export");
    expect(f.calls).toEqual([]);
    expect(await readdir(f.dir)).toEqual([]);
  } finally { await f.close(); }
});

test("missing source file is explained without changing registrations", async () => {
  const f = await fixture();
  try {
    await runStreamerBackup(f.session, f.ui, "streamer-backup-original");
    expect(f.calls).toEqual([]);
    expect(f.messages[0]?.title).toBe("방송자 목록 작업 실패");
  } finally { await f.close(); }
});

test("diagnostic export saves the local report to the selected folder", async () => {
  const f = await fixture();
  try {
    const session = { request: async (subject: string) => {
      expect(subject).toBe("reports.local_export");
      return { content: JSON.stringify({ personal_revision: 7, streamers: [{ platform: "soop", status: "restricted" }] }) };
    } } as BackupSession;
    await runStreamerBackup(session, f.ui, "streamer-backup-diagnostics");
    const files = await readdir(f.dir);
    expect(files).toHaveLength(1);
    expect(files[0]).toStartWith("PandaLogin-diagnostics-");
    expect(await Bun.file(join(f.dir, files[0]!)).json()).toMatchObject({ personal_revision: 7 });
    expect(f.messages[0]?.title).toBe("진단 로그 저장 완료");
  } finally { await f.close(); }
});
