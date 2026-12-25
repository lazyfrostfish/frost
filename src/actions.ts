import { Channel, currentWindow, isMyGo } from "mygo-runtime";
import { Service, type FileInfo, type RunLine, type State as Boot, type TreeEntry } from "./mygo";
import type { State } from "./mygo";
import {
  getState,
  setState,
  type BottomTool,
  type LeftTool,
  type MenuEntry,
  type RightTool,
  type RunConfig,
  type Tab,
  type Notice,
  type TerminalLine,
  type TerminalTab,
  type WelcomePage,
} from "./store";

export const useMyGo = isMyGo;

const SEP_RE = /[\\/]/;

export function join(a: string, b: string): string {
  const sep = a.includes("\\") ? "\\" : "/";
  return a.replace(/[\\/]+$/, "") + sep + b.replace(/^[\\/]+/, "");
}
export function dirOf(p: string): string {
  const i = Math.max(p.lastIndexOf("/"), p.lastIndexOf("\\"));
  return i > 0 ? p.slice(0, i) : p;
}
export function baseOf(p: string): string {
  const i = Math.max(p.lastIndexOf("/"), p.lastIndexOf("\\"));
  return i >= 0 ? p.slice(i + 1) : p;
}
export function isInside(path: string, parent: string): boolean {
  return path === parent || path.startsWith(parent.replace(/[\\/]+$/, "") + (parent.includes("\\") ? "\\" : "/"));
}

export function errorText(e: unknown): string {
  if (e && typeof e === "object" && "message" in e) {
    const m = String((e as { message?: unknown }).message ?? "");
    if (m) return m;
  }
  return String(e);
}

// ---------------------------------------------------------------- toast

let toastTimer: number | undefined;
export function toast(message: string): void {
  setState({ toast: message });
  window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => setState({ toast: null }), 3600);
}

// ---------------------------------------------------------------- boot

function applyBoot(st: Boot): void {
  setState({
    project: st.project,
    tree: st.tree,
    recent: st.recent,
    home: st.home,
    version: st.version,
    platform: st.platform,
  });
}

export async function init(): Promise<void> {
  try {
    const st = await Service.bootstrap();
    applyBoot(st);
    setState({ ready: true });
    if (st.project) {
      setState({ expanded: firstLevel(st.tree), leftTool: "project", leftVisible: true });
      await afterOpen(st.project.root);
    } else {
      void refreshRecentMeta();
    }
  } catch (e) {
    setState({ ready: true });
    toast(errorText(e));
  }
}

function firstLevel(tree: TreeEntry[]): Record<string, boolean> {
  const exp: Record<string, boolean> = {};
  for (const e of tree) if (e.dir && !e.name.startsWith(".")) exp[e.path] = true;
  return exp;
}

async function afterOpen(root: string): Promise<void> {
  const s = getState();
  const configs = await detectRunConfigs(root, s.tree);
  setState({
    runConfigs: configs,
    runConfigIndex: 0,
    problems: [],
    runLines: [],
    running: false,
  });
  void refreshGit();
  void refreshTodos();
}

function enterProject(st: State): void {
  applyBoot(st);
  setState({
    tabs: [],
    activeTab: -1,
    selected: "",
    expanded: firstLevel(st.tree),
    leftTool: "project",
    leftVisible: true,
    rightVisible: false,
    bottomVisible: false,
    bottomTool: "terminal",
    terminals: [],
    activeTerminal: 0,
    welcomeQuery: "",
    dialog: null,
    menu: null,
    search: { query: "", caseSensitive: false, results: [], active: 0, loading: false },
    problems: [],
    todos: [],
    runLines: [],
    running: false,
  });
}

export async function openProject(path: string, file?: string): Promise<void> {
  try {
    const st = await Service.openProject(path);
    enterProject(st);
    if (!st.project) return;
    await afterOpen(st.project.root);
    if (file) await openFileTab(file);
  } catch (e) {
    toast(errorText(e));
  }
}

export function openNewProjectDialog(): void {
  setState({ dialog: { kind: "newProject" }, menu: null });
}

export async function createProject(parent: string, name: string, gitInit: boolean): Promise<void> {
  try {
    const st = await Service.createProject(parent, name, gitInit);
    enterProject(st);
    if (!st.project) return;
    await afterOpen(st.project.root);
    addNotice({
      severity: "success",
      title: `项目 ${st.project.name} 已创建`,
      body: st.project.root,
      source: "新建项目",
    });
  } catch (e) {
    const message = errorText(e);
    toast(message);
    throw e;
  }
}

export async function pickAndOpenProject(): Promise<void> {
  try {
    const p = await Service.pickProject();
    if (p) await openProject(p);
  } catch (e) {
    toast(errorText(e));
  }
}

export async function pickAndOpenFile(): Promise<void> {
  try {
    const f = await Service.pickFile();
    if (!f || !f.path) return;
    if (getState().project) {
      await openFileTab(f.path);
    } else if (f.dir) {
      await openProject(f.dir, f.path);
    }
  } catch (e) {
    toast(errorText(e));
  }
}

export async function closeProject(): Promise<void> {
  try {
    const st = await Service.closeProject();
    applyBoot(st);
    setState({
      tabs: [],
      activeTab: -1,
      selected: "",
      expanded: {},
      leftVisible: false,
      rightVisible: false,
      bottomVisible: false,
      terminals: [],
      activeTerminal: 0,
      git: null,
      problems: [],
      todos: [],
      dialog: null,
      menu: null,
      welcomePage: "projects",
    });
  } catch (e) {
    toast(errorText(e));
  }
}

// ---------------------------------------------------------------- run configs

async function detectRunConfigs(root: string, tree: TreeEntry[]): Promise<RunConfig[]> {
  const names = new Set(tree.map((t) => t.name));
  const configs: RunConfig[] = [];
  if (names.has("go.mod")) {
    configs.push({ label: "go run .", command: "go run .", kind: "go" });
    configs.push({ label: "go test ./...", command: "go test ./...", kind: "go" });
  }
  if (names.has("package.json")) {
    try {
      const f = await Service.readFile(join(root, "package.json"));
      const pkg = JSON.parse(f.text) as { scripts?: Record<string, string> };
      const scripts = pkg.scripts ?? {};
      const pick = scripts.dev ? "dev" : scripts.start ? "start" : Object.keys(scripts)[0];
      if (pick) configs.push({ label: `npm run ${pick}`, command: `npm run ${pick}`, kind: "npm" });
      if (scripts.test) configs.push({ label: "npm test", command: "npm test", kind: "npm" });
    } catch {
      /* not readable as json */
    }
  }
  if (names.has("pom.xml")) configs.push({ label: "mvn test", command: "mvn test", kind: "maven" });
  if (names.has("gradlew") || names.has("build.gradle") || names.has("build.gradle.kts"))
    configs.push({ label: names.has("gradlew") ? "gradlew build" : "gradle build", command: names.has("gradlew") ? "gradlew build" : "gradle build", kind: "gradle" });
  if (names.has("Cargo.toml")) configs.push({ label: "cargo run", command: "cargo run", kind: "cargo" });
  if (configs.length === 0) configs.push({ label: "Run", command: "", kind: "none" });
  return configs;
}

export function selectRunConfig(i: number): void {
  const s = getState();
  if (i >= 0 && i < s.runConfigs.length) setState({ runConfigIndex: i });
}

// ---------------------------------------------------------------- tabs

const diagTimers = new Map<string, number>();

export async function openFileTab(path: string): Promise<void> {
  const s = getState();
  if (!s.project) return;
  const existing = s.tabs.findIndex((t) => t.path === path);
  if (existing >= 0) {
    setState({ activeTab: existing, selected: path });
    return;
  }
  try {
    const f: FileInfo = await Service.readFile(path);
    const tab: Tab = {
      path: f.path,
      rel: f.rel,
      name: f.name,
      dir: dirOf(f.path),
      lang: f.lang,
      text: f.text,
      saved: f.text,
      lines: f.lines,
      issues: [],
      dirty: false,
      cursor: { line: 1, col: 1 },
    };
    const exp: Record<string, boolean> = { ...getState().expanded };
    const root = getState().project!.root;
    let d = dirOf(f.path);
    while (d.length >= root.length && d.length > 0) {
      exp[d] = true;
      const up = dirOf(d);
      if (up === d) break;
      d = up;
    }
    const cur = getState();
    setState({
      tabs: [...cur.tabs, tab],
      activeTab: cur.tabs.length,
      selected: f.path,
      expanded: exp,
    });
    void runDiagnostics(f.path);
  } catch (e) {
    toast(errorText(e));
  }
}

export async function openAtLine(path: string, line: number): Promise<void> {
  await openFileTab(path);
  setState({ gotoLine: { path, line: Math.max(1, line), tick: Date.now() } });
}

export function activateTab(i: number): void {
  const t = getState().tabs[i];
  setState({ activeTab: i, selected: t?.path ?? getState().selected });
}

export function updateTabText(i: number, text: string): void {
  const s = getState();
  const t = s.tabs[i];
  if (!t) return;
  const tabs = s.tabs.slice();
  tabs[i] = { ...t, text, lines: text.split("\n").length, dirty: text !== t.saved };
  setState({ tabs });
  window.clearTimeout(diagTimers.get(t.path));
  diagTimers.set(
    t.path,
    window.setTimeout(() => {
      void runDiagnostics(t.path);
    }, 350),
  );
}

export function setTabCursor(i: number, line: number, col: number): void {
  const s = getState();
  const t = s.tabs[i];
  if (!t || (t.cursor.line === line && t.cursor.col === col)) return;
  const tabs = s.tabs.slice();
  tabs[i] = { ...t, cursor: { line, col } };
  setState({ tabs });
}

export async function runDiagnostics(path: string): Promise<void> {
  const tab = getState().tabs.find((t) => t.path === path);
  if (!tab || tab.lang !== "go") return;
  try {
    const list = await Service.diagnostics(path, tab.text);
    setState((s) => {
      const idx = s.tabs.findIndex((t) => t.path === path);
      if (idx < 0) return {};
      const tabs = s.tabs.slice();
      tabs[idx] = { ...tabs[idx], issues: list };
      return { tabs };
    });
  } catch {
    /* diagnostics is best-effort */
  }
}

export async function saveTab(i: number): Promise<void> {
  const t = getState().tabs[i];
  if (!t || !t.dirty) return;
  try {
    await Service.saveFile(t.path, t.text);
    setState((s) => {
      const idx = s.tabs.findIndex((x) => x.path === t.path);
      if (idx < 0) return {};
      const tabs = s.tabs.slice();
      tabs[idx] = { ...tabs[idx], saved: tabs[idx].text, dirty: false };
      return { tabs };
    });
  } catch (e) {
    toast(errorText(e));
  }
}

export async function saveActive(): Promise<void> {
  const s = getState();
  if (s.activeTab >= 0) await saveTab(s.activeTab);
}

export async function saveAll(): Promise<void> {
  const paths = getState().tabs.filter((t) => t.dirty).map((t) => t.path);
  for (const p of paths) {
    const i = getState().tabs.findIndex((t) => t.path === p);
    if (i >= 0) await saveTab(i);
  }
}

function dropTabsUnder(prefix: string): void {
  setState((s) => {
    const keep = s.tabs.filter((t) => !isInside(t.path, prefix));
    if (keep.length === s.tabs.length) return {};
    const activePath = s.tabs[s.activeTab]?.path;
    let active = keep.findIndex((t) => t.path === activePath);
    if (active < 0) active = Math.min(s.activeTab, keep.length - 1);
    return { tabs: keep, activeTab: active };
  });
}

export function doCloseTab(path: string): void {
  setState((s) => {
    const i = s.tabs.findIndex((t) => t.path === path);
    if (i < 0) return {};
    const tabs = s.tabs.filter((_, k) => k !== i);
    let active = s.activeTab;
    if (active === i) active = Math.min(i, tabs.length - 1);
    else if (active > i) active--;
    return { tabs, activeTab: active };
  });
}

export function requestCloseTab(i: number): void {
  const t = getState().tabs[i];
  if (!t) return;
  if (!t.dirty) {
    doCloseTab(t.path);
    return;
  }
  setState({
    dialog: {
      kind: "confirm",
      title: "Close Editor",
      message: `Do you want to close ${t.name} without saving the changes?`,
      confirm: "Close Without Saving",
      danger: true,
      onConfirm: () => {
        doCloseTab(t.path);
        setState({ dialog: null });
      },
    },
  });
}

export function closeOthers(i: number): void {
  const tabs = getState().tabs;
  const keep = tabs[i];
  if (!keep) return;
  setState({ tabs: [keep], activeTab: 0, menu: null });
}

export function closeAllTabs(): void {
  setState({ tabs: [], activeTab: -1, menu: null });
}

// ---------------------------------------------------------------- tree

export function toggleDir(path: string): void {
  setState((s) => ({ expanded: { ...s.expanded, [path]: !s.expanded[path] } }));
}

export function expandAll(): void {
  const exp = { ...getState().expanded };
  const walk = (list: TreeEntry[]) => {
    for (const e of list) {
      if (e.dir) {
        exp[e.path] = true;
        if (e.children) walk(e.children);
      }
    }
  };
  walk(getState().tree);
  setState({ expanded: exp });
}

export function collapseAll(): void {
  const exp: Record<string, boolean> = {};
  for (const e of getState().tree) if (e.dir) exp[e.path] = false;
  setState({ expanded: exp });
}

export function selectTree(path: string): void {
  setState({ selected: path });
}

export async function refreshTree(): Promise<void> {
  try {
    const st = await Service.refresh();
    setState({ project: st.project, tree: st.tree, recent: st.recent });
    void refreshGit();
  } catch (e) {
    toast(errorText(e));
  }
}

export function newFileIn(dir: string): void {
  setState({
    dialog: {
      kind: "input",
      title: "New File",
      label: "File name",
      value: "",
      confirm: "Create",
      onSubmit: async (name) => {
        try {
          const st = await Service.createFile(dir, name);
          setState((s) => ({
            project: st.project,
            tree: st.tree,
            recent: st.recent,
            expanded: { ...s.expanded, [dir]: true },
            dialog: null,
          }));
          await openFileTab(join(dir, name));
        } catch (e) {
          toast(errorText(e));
        }
      },
    },
  });
}

export function newFolderIn(dir: string): void {
  setState({
    dialog: {
      kind: "input",
      title: "New Folder",
      label: "Folder name",
      value: "",
      confirm: "Create",
      onSubmit: async (name) => {
        try {
          const st = await Service.createDir(dir, name);
          setState((s) => ({
            project: st.project,
            tree: st.tree,
            recent: st.recent,
            expanded: { ...s.expanded, [dir]: true },
            dialog: null,
          }));
        } catch (e) {
          toast(errorText(e));
        }
      },
    },
  });
}

export function renameEntry(entry: TreeEntry): void {
  setState({
    dialog: {
      kind: "input",
      title: entry.dir ? "Rename Folder" : "Rename File",
      label: "New name",
      value: entry.name,
      confirm: "Rename",
      onSubmit: async (value) => {
        const name = value.trim();
        if (!name || name === entry.name) {
          setState({ dialog: null });
          return;
        }
        try {
          const st = await Service.rename(entry.path, join(dirOf(entry.path), name));
          setState({ project: st.project, tree: st.tree, recent: st.recent, dialog: null });
          dropTabsUnder(entry.path);
        } catch (e) {
          toast(errorText(e));
        }
      },
    },
  });
}

export function deleteEntry(entry: TreeEntry): void {
  setState({
    dialog: {
      kind: "confirm",
      title: entry.dir ? "Delete Folder" : "Delete File",
      message: `Delete ${entry.dir ? "folder" : "file"} "${entry.name}"? This cannot be undone.`,
      confirm: "Delete",
      danger: true,
      onConfirm: async () => {
        try {
          const st = await Service.delete(entry.path);
          setState({ project: st.project, tree: st.tree, recent: st.recent, dialog: null });
          dropTabsUnder(entry.path);
        } catch (e) {
          toast(errorText(e));
        }
      },
    },
  });
}

// ---------------------------------------------------------------- git / search / todos / problems

export async function refreshGit(): Promise<void> {
  if (!getState().project) return;
  try {
    const git = await Service.git();
    setState({ git });
  } catch {
    /* not a git repo */
  }
}

let searchSeq = 0;

export async function runSearch(query?: string): Promise<void> {
  const s = getState();
  const q = query ?? s.search.query;
  setState((st) => ({ search: { ...st.search, query: q } }));
  if (!q.trim() || !s.project) {
    setState((st) => ({ search: { ...st.search, results: [], loading: false } }));
    return;
  }
  const seq = ++searchSeq;
  setState((st) => ({ search: { ...st.search, loading: true } }));
  try {
    const results = await Service.search(q, s.search.caseSensitive);
    if (seq === searchSeq) setState((st) => ({ search: { ...st.search, results, loading: false, active: 0 } }));
  } catch (e) {
    if (seq === searchSeq) setState((st) => ({ search: { ...st.search, loading: false } }));
    toast(errorText(e));
  }
}

export function setSearchQuery(q: string): void {
  setState((st) => ({ search: { ...st.search, query: q } }));
}

export function toggleSearchCase(): void {
  const s = getState();
  setState({ search: { ...s.search, caseSensitive: !s.search.caseSensitive } });
  void runSearch();
}

export async function refreshTodos(): Promise<void> {
  if (!getState().project) return;
  try {
    const todos = await Service.todos();
    setState({ todos });
  } catch {
    /* ignore */
  }
}

export async function refreshProblems(): Promise<void> {
  const s = getState();
  if (!s.project) return;
  for (const t of s.tabs) if (t.lang === "go") await runDiagnostics(t.path);
  let list = getState().tabs.flatMap((t) => t.issues);
  const hasGo = s.tree.some((t) => t.name === "go.mod");
  if (hasGo) {
    try {
      const vet = await Service.vet("");
      list = [...list, ...vet];
    } catch {
      /* vet is optional */
    }
  }
  setState({ problems: list });
}

// ---------------------------------------------------------------- bottom panel

let lineSeq = 1000;
function mkLine(stream: TerminalLine["stream"], text: string): TerminalLine {
  return { id: ++lineSeq, stream, text };
}

export function clearTerminalScreen(): void {
  const active = getState().activeTerminal;
  if (active === 0) return;
  void Service.terminalWrite(String(active), "\x0c").catch(() => undefined);
}

/** Base tab label for a shell id; ssh sessions all report as "SSH". */
function terminalBaseLabel(shell: string): string {
  if (shell === "cmd") return "cmd";
  if (shell === "wsl") return "wsl";
  if (shell.startsWith("ssh:")) return "SSH";
  return "本地";
}

export function newTerminalSession(shell = "powershell"): void {
  setState((st) => {
    const seq = st.termSeq + 1;
    const base = terminalBaseLabel(shell);
    const taken = st.terminals.filter((t) => t.label === base || t.label.startsWith(`${base} (`)).length;
    const tab: TerminalTab = { id: seq, label: taken === 0 ? base : `${base} (${taken + 1})`, shell };
    return {
      termSeq: seq,
      terminals: [...st.terminals, tab],
      activeTerminal: seq,
      bottomVisible: true,
      bottomTool: "terminal",
    };
  });
}

export function closeTerminalSession(id: number): void {
  void Service.terminalClose(String(id)).catch(() => undefined);
  setState((st) => {
    const i = st.terminals.findIndex((t) => t.id === id);
    if (i < 0) return {};
    const terminals = st.terminals.filter((t) => t.id !== id);
    let active = st.activeTerminal;
    if (active === id) {
      const neighbour = terminals[i - 1] ?? terminals[i];
      active = neighbour ? neighbour.id : 0;
    }
    return { terminals, activeTerminal: active };
  });
}

export function closeAllTerminals(): void {
  for (const t of getState().terminals) void Service.terminalClose(String(t.id)).catch(() => undefined);
  setState({ terminals: [], activeTerminal: 0, menu: null });
}

export function setActiveTerminal(id: number): void {
  setState({ activeTerminal: id });
}

/** Settings live on the welcome overlay, which only renders without a project. */
export function openSettings(): void {
  setState({ menu: null });
  if (getState().project) {
    toast("设置面板正在完善中");
    return;
  }
  setWelcomePage("customize");
}

function openSshSessionDialog(): void {
  setState({
    menu: null,
    dialog: {
      kind: "input",
      title: "SSH 会话",
      label: "主机 (user@host)",
      value: "",
      confirm: "连接",
      onSubmit: (value) => {
        const host = value.trim();
        setState({ dialog: null });
        if (!host) return;
        newTerminalSession(`ssh:${host}`);
      },
    },
  });
}

export function newTerminalMenu(x: number, y: number): void {
  openMenu(
    x,
    y,
    [
      { label: "PowerShell", icon: "terminal", action: () => newTerminalSession("powershell") },
      { label: "cmd", icon: "terminal", action: () => newTerminalSession("cmd") },
      { label: "WSL", icon: "terminal", action: () => newTerminalSession("wsl") },
      { separator: true },
      { label: "SSH 会话…", icon: "server", action: openSshSessionDialog },
      { separator: true },
      { label: "设置", icon: "settings", shortcut: "Ctrl+Alt+S", action: openSettings },
    ],
    220,
  );
}

export function terminalSessionMenu(x: number, y: number): void {
  const s = getState();
  openMenu(
    x,
    y,
    [
      { label: "新建终端", icon: "plus", action: () => newTerminalSession() },
      { label: "关闭此终端", icon: "close", disabled: s.activeTerminal === 0, action: () => closeTerminalSession(s.activeTerminal) },
      { label: "关闭全部终端", icon: "trash", disabled: s.terminals.length === 0, action: closeAllTerminals },
    ],
    180,
  );
}

let noticeSeq = 0;

export function addNotice(notice: Omit<Notice, "id" | "time" | "read">): void {
  const time = new Date().toLocaleTimeString("zh-CN", { hour: "2-digit", minute: "2-digit" });
  setState((st) => ({
    notices: [{ ...notice, id: (noticeSeq += 1), time, read: false }, ...st.notices].slice(0, 50),
  }));
}

export function dismissNotice(id: number): void {
  setState((st) => ({ notices: st.notices.filter((n) => n.id !== id) }));
}

export function clearNotices(): void {
  setState({ notices: [] });
}

export function showNotices(): void {
  const s = getState();
  if (s.rightVisible && s.rightTool === "notifications") {
    setState({ rightVisible: false });
    return;
  }
  setState({
    rightVisible: true,
    rightTool: "notifications",
    notices: s.notices.map((n) => (n.read ? n : { ...n, read: true })),
  });
}

export function showLeft(tool: LeftTool): void {
  const s = getState();
  if (s.leftVisible && s.leftTool === tool) {
    setState({ leftVisible: false });
    return;
  }
  setState({ leftTool: tool, leftVisible: true });
  if (tool === "git") void refreshGit();
  if (tool === "search") void runSearch();
}

export function showRight(tool: RightTool): void {
  const s = getState();
  if (s.rightVisible && s.rightTool === tool) {
    setState({ rightVisible: false });
    return;
  }
  setState({ rightTool: tool, rightVisible: true });
}

export function toggleBottom(tool: BottomTool): void {
  const s = getState();
  if (!s.project) return;
  if (s.bottomVisible && s.bottomTool === tool) {
    setState({ bottomVisible: false });
    return;
  }
  selectBottomTool(tool);
}

export function selectBottomTool(tool: BottomTool): void {
  if (!getState().project) return;
  if (tool === "terminal" && getState().terminals.length === 0) {
    setState({ bottomVisible: true, bottomTool: "terminal" });
    newTerminalSession("powershell");
    return;
  }
  setState({ bottomVisible: true, bottomTool: tool });
  if (tool === "problems") void refreshProblems();
  if (tool === "todos") void refreshTodos();
}

let runChannel: Channel<RunLine> | null = null;

function runConfig(): RunConfig | undefined {
  const s = getState();
  return s.runConfigs[s.runConfigIndex] ?? s.runConfigs[0];
}

export async function runActiveConfig(): Promise<void> {
  const cfg = runConfig();
  if (!cfg) return;
  if (getState().running) {
    stopRun();
    return;
  }
  if (!cfg.command) {
    toast("No run command for this project");
    return;
  }
  await runCommand(cfg.command, cfg.label);
}

export async function runCommand(command: string, label = "Run"): Promise<void> {
  const s = getState();
  if (!s.project) return;
  if (runChannel) {
    runChannel.close();
    runChannel = null;
  }
  setState({
    bottomVisible: true,
    bottomTool: "run",
    running: true,
    runningLabel: label,
    runLines: [mkLine("system", `> ${command}`), mkLine("system", `cd ${s.project.root}`)],
  });
  const ch = new Channel<RunLine>((line) => {
    setState((st) => ({
      runLines: [...st.runLines, mkLine(line.stream === "stderr" ? "stderr" : "stdout", line.text)],
    }));
  });
  runChannel = ch;
  try {
    await Service.run(s.project.root, command, ch);
    setState((st) => ({ runLines: [...st.runLines, mkLine("system", "Process finished with exit code 0")] }));
  } catch (e) {
    const message = errorText(e);
    setState((st) => ({
      runLines: [...st.runLines, mkLine("stderr", message), mkLine("system", "Process finished")],
    }));
    if (!/closed/i.test(message)) {
      addNotice({ severity: "error", title: `${label} 运行失败`, body: message, source: command });
    }
  } finally {
    if (runChannel === ch) runChannel = null;
    setState({ running: false });
  }
}

export function stopRun(): void {
  if (runChannel) {
    runChannel.close();
    runChannel = null;
  }
  setState((st) => ({ running: false, runLines: [...st.runLines, mkLine("system", "Stopped")] }));
}

export function clearProblems(): void {
  setState({ problems: [] });
}

// ---------------------------------------------------------------- welcome

export function setWelcomePage(p: WelcomePage): void {
  setState({ welcomePage: p, menu: null, welcomeSelected: 0 });
}

export function setWelcomeQuery(q: string): void {
  setState({ welcomeQuery: q, welcomeSelected: 0 });
}

export function selectWelcome(i: number): void {
  setState({ welcomeSelected: i });
}

export async function removeRecent(path: string): Promise<void> {
  try {
    applyBoot(await Service.removeRecent(path));
  } catch (e) {
    toast(errorText(e));
  }
}

export async function clearRecent(): Promise<void> {
  try {
    applyBoot(await Service.clearRecent());
  } catch (e) {
    toast(errorText(e));
  }
}

async function refreshRecentMeta(): Promise<void> {
  // nothing to load beyond the bootstrap payload today
}

// ---------------------------------------------------------------- menus, dialogs, window

export function openMenu(x: number, y: number, items: MenuEntry[], minWidth?: number): void {
  setState({ menu: { x, y, items, minWidth } });
}

export function closeMenu(): void {
  setState({ menu: null });
}

export function closeDialog(): void {
  setState({ dialog: null });
}

export function minimizeWindow(): void {
  if (isMyGo()) void currentWindow.minimize().catch(() => {});
}

export function toggleMaximizeWindow(): void {
  if (isMyGo()) void currentWindow.toggleMaximize().catch(() => {});
}

export function closeWindow(): void {
  if (isMyGo()) void currentWindow.close().catch(() => {});
}

export function setResizer(which: "left" | "right" | "bottom", value: number): void {
  if (which === "left") setState({ leftSize: Math.min(620, Math.max(180, value)) });
  else if (which === "right") setState({ rightSize: Math.min(620, Math.max(200, value)) });
  else setState({ bottomSize: Math.min(800, Math.max(120, value)) });
}

export function toggleLeft(): void {
  setState({ leftVisible: !getState().leftVisible });
}

export function closeBottom(): void {
  setState({ bottomVisible: false });
}

export function closeRight(): void {
  setState({ rightVisible: false });
}

export function showLauncher(kind: "project" | "vcs" | "run"): void {
  const s = getState();
  const rect = (id: string) => document.getElementById(id)?.getBoundingClientRect();
  if (kind === "project") {
    const r = rect("tb-project");
    const x = r?.left ?? 60;
    const y = (r?.bottom ?? 40) + 4;
    const items: MenuEntry[] = [
      { label: "New Project…", icon: "plus", action: () => void pickAndOpenProject() },
      { label: "Open…", icon: "folder-open", shortcut: "Ctrl+O", action: () => void pickAndOpenProject() },
      { separator: true },
    ];
    if (s.recent.length > 0) {
      items.push({ label: "Recent Projects", icon: "refresh", disabled: true });
      for (const r2 of s.recent.slice(0, 8)) {
        items.push({ label: r2.name, action: () => void openProject(r2.path) });
      }
      items.push({ separator: true });
    }
    items.push({ label: "Close Project", icon: "close", action: () => void closeProject() });
    openMenu(x, y, items, 240);
  } else if (kind === "vcs") {
    const r = rect("tb-vcs");
    const x = r?.left ?? 160;
    const y = (r?.bottom ?? 40) + 4;
    const git = s.git;
    const items: MenuEntry[] = [
      { label: git?.isGit ? `Git: ${git.branch || "HEAD"}` : "No Git repository", icon: "branch", disabled: true },
      { separator: true },
      { label: "Refresh", icon: "refresh", action: () => void refreshGit() },
      { label: "Show Changes", icon: "commit", action: () => showLeft("git") },
      { separator: true },
      { label: "Close Project", action: () => void closeProject() },
    ];
    openMenu(x, y, items, 250);
  } else {
    const r = rect("tb-run");
    const x = r?.left ?? window.innerWidth / 2;
    const y = (r?.bottom ?? 40) + 4;
    const items: MenuEntry[] = [];
    s.runConfigs.forEach((c, i) => {
      items.push({
        label: c.label,
        checked: i === s.runConfigIndex,
        action: () => {
          selectRunConfig(i);
          void runCommand(c.command, c.label);
        },
      });
    });
    if (s.running) items.push({ label: "Stop", icon: "stop", action: () => stopRun() });
    items.push({ separator: true });
    items.push({ label: "Show Run Output", icon: "terminal", action: () => selectBottomTool("run") });
    openMenu(x, y, items, 240);
  }
}

export function saveAllTabs(): void {
  void saveAll();
}

/** Keyboard shortcuts shared by the whole workbench. */
export async function handleShortcut(e: KeyboardEvent): Promise<boolean> {
  const mod = e.ctrlKey || e.metaKey;
  const s = getState();
  if (e.key === "Escape") {
    if (s.menu) {
      closeMenu();
      return true;
    }
    if (s.dialog) {
      closeDialog();
      return true;
    }
    return false;
  }
  if (mod && e.altKey && e.key.toLowerCase() === "s") {
    e.preventDefault();
    openSettings();
    return true;
  }
  if (mod && e.shiftKey && (e.key === "~" || e.key === "`" || e.key === "5")) {
    e.preventDefault();
    if (s.project) newTerminalSession();
    return true;
  }
  if (mod && e.key.toLowerCase() === "s") {
    e.preventDefault();
    if (e.shiftKey) await saveAll();
    else await saveActive();
    return true;
  }
  if (mod && e.key.toLowerCase() === "o") {
    e.preventDefault();
    await pickAndOpenProject();
    return true;
  }
  if (mod && e.key.toLowerCase() === "p") {
    e.preventDefault();
    if (s.project) setState({ leftVisible: true, leftTool: "project" });
    return true;
  }
  if (mod && e.key.toLowerCase() === "f") {
    e.preventDefault();
    if (s.project) {
      setState({ leftVisible: true, leftTool: "search" });
      void runSearch();
    }
    return true;
  }
  if (mod && e.key === "`") {
    e.preventDefault();
    toggleBottom("terminal");
    return true;
  }
  if (e.key === "F5" || (mod && e.key === "F5")) {
    e.preventDefault();
    await runActiveConfig();
    return true;
  }
  if (mod && e.shiftKey && e.key.toLowerCase() === "f5") {
    e.preventDefault();
    stopRun();
    return true;
  }
  return false;
}

export { SEP_RE };
