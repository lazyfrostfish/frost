import { useSyncExternalStore } from "react";
import type { GitInfo, IssueInfo, Project, Recent, SearchHit, TodoItem, TreeEntry } from "./mygo";

export interface Tab {
  path: string;
  rel: string;
  name: string;
  dir: string;
  lang: string;
  text: string;
  saved: string;
  lines: number;
  issues: IssueInfo[];
  dirty: boolean;
  cursor: { line: number; col: number };
}

export type BottomTool = "problems" | "terminal" | "run" | "todos" | "git";

export interface MenuEntry {
  label?: string;
  icon?: string;
  shortcut?: string;
  action?: () => void;
  disabled?: boolean;
  separator?: boolean;
  checked?: boolean;
  children?: MenuEntry[];
}

export interface MenuState {
  x: number;
  y: number;
  items: MenuEntry[];
  minWidth?: number;
}

export interface RunConfig {
  label: string;
  command: string;
  kind: string;
}

export interface Notice {
  id: number;
  severity: "info" | "warning" | "error" | "success";
  title: string;
  body?: string;
  source?: string;
  time: string;
  read: boolean;
}

export interface TerminalTab {
  id: number;
  label: string;
  shell: string;
}

export interface TerminalLine {
  id: number;
  stream: "stdout" | "stderr" | "input" | "system";
  text: string;
}

export type DialogState =
  | {
      kind: "input";
      title: string;
      label: string;
      value: string;
      confirm: string;
      onSubmit: (value: string) => void | Promise<void>;
    }
  | {
      kind: "confirm";
      title: string;
      message: string;
      confirm: string;
      danger?: boolean;
      onConfirm: () => void | Promise<void>;
    }
  | { kind: "about" }
  | { kind: "newProject" };

export type LeftTool = "project" | "git" | "structure" | "search";
export type RightTool = "notifications" | "agents" | "ai" | "maven" | "database";
export type WelcomePage = "projects" | "customize";

export interface AppState {
  ready: boolean;
  project: Project | null;
  tree: TreeEntry[];
  recent: Recent[];
  home: string;
  version: string;
  platform: string;

  welcomePage: WelcomePage;
  welcomeQuery: string;
  welcomeSelected: number;

  tabs: Tab[];
  activeTab: number;
  expanded: Record<string, boolean>;
  selected: string;

  leftTool: LeftTool;
  leftVisible: boolean;
  leftSize: number;
  rightVisible: boolean;
  rightTool: RightTool;
  rightSize: number;
  bottomVisible: boolean;
  bottomTool: BottomTool;
  bottomTabs: BottomTool[];
  bottomSize: number;

  git: GitInfo | null;
  problems: IssueInfo[];
  todos: TodoItem[];
  search: { query: string; caseSensitive: boolean; results: SearchHit[]; loading: boolean; active: number };

  terminals: TerminalTab[];
  activeTerminal: number;
  termSeq: number;
  notices: Notice[];
  noticesOpen: boolean;
  runLines: TerminalLine[];
  runConfigs: RunConfig[];
  runConfigIndex: number;
  running: boolean;
  runningLabel: string;

  dialog: DialogState | null;
  menu: MenuState | null;
  toast: string | null;
  maximized: boolean;
  lineSeq: number;
  gotoLine: { path: string; line: number; tick: number } | null;
}

export const initialState: AppState = {
  ready: false,
  project: null,
  tree: [],
  recent: [],
  home: "",
  version: "1.0.0",
  platform: "windows",

  welcomePage: "projects",
  welcomeQuery: "",
  welcomeSelected: 0,

  tabs: [],
  activeTab: -1,
  expanded: {},
  selected: "",

  leftTool: "project",
  leftVisible: false,
  leftSize: 270,
  rightVisible: false,
  rightTool: "agents",
  rightSize: 300,
  bottomVisible: false,
  bottomTool: "terminal",
  bottomTabs: ["problems", "terminal", "run", "todos", "git"],
  bottomSize: 280,

  git: null,
  problems: [],
  todos: [],
  search: { query: "", caseSensitive: false, results: [], loading: false, active: 0 },

  terminals: [],
  activeTerminal: 0,
  termSeq: 0,
  notices: [],
  noticesOpen: false,
  runLines: [],
  runConfigs: [],
  runConfigIndex: 0,
  running: false,
  runningLabel: "",

  dialog: null,
  menu: null,
  toast: null,
  maximized: false,
  lineSeq: 1,
  gotoLine: null,
};

let state: AppState = initialState;
const listeners = new Set<() => void>();

export function getState(): AppState {
  return state;
}

export function setState(patch: Partial<AppState> | ((s: AppState) => Partial<AppState>)): void {
  const next = typeof patch === "function" ? patch(state) : patch;
  state = { ...state, ...next };
  listeners.forEach((l) => l());
}

function subscribe(cb: () => void): () => void {
  listeners.add(cb);
  return () => listeners.delete(cb);
}

export function useApp(): AppState {
  return useSyncExternalStore(subscribe, getState);
}
