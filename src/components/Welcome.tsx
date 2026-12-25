import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import {
  clearRecent,
  openMenu,
  openProject,
  pickAndOpenFile,
  openNewProjectDialog,
  pickAndOpenProject,
  removeRecent,
  selectWelcome,
  setWelcomePage,
  setWelcomeQuery,
  toast,
} from "../actions";
import { getState, useApp, type WelcomePage } from "../store";
import type { Recent } from "../mygo";
import { Icon } from "../ui/Icon";
import { openAbout } from "../ui/Dialog";
import { Select } from "../ui/Select";
import { projectColorStyle, projectLetter } from "../ui/util";
import orbitMarkUrl from "../icons/orbit-mark.svg";

const PAGE_LABELS: Record<WelcomePage, string> = {
  projects: "项目",
  customize: "自定义",
};

function gearMenu(x: number, y: number): void {
  openMenu(
    x,
    y,
    [
      { label: "设置…", icon: "settings", action: () => toast("设置面板正在完善中") },
      { label: "按键映射…", icon: "terminal", action: () => toast("按键映射设置正在完善中") },
      { separator: true },
      { label: "按键映射参考", icon: "file", action: () => toast("按键映射参考暂不可用") },
      { label: "显示日志", icon: "terminal", action: () => toast("日志功能暂不可用") },
      { label: "检查更新", icon: "refresh", action: () => toast("当前已是最新版本") },
      { separator: true },
      { label: "关于 Orbit", icon: "help", action: openAbout },
    ],
    228,
  );
}

export function Welcome() {
  const s = useApp();
  return (
    <div className="oi-welcome">
      <aside className="oi-side">
        <div className="oi-brand">
          <span className="oi-brand-logo oi-orbit-logo" aria-hidden="true">
            <img src={orbitMarkUrl} alt="" draggable={false} />
          </span>
          <span className="oi-brand-text">
            <span className="oi-brand-name">Orbit</span>
            <span className="oi-brand-version">{s.version}</span>
          </span>
        </div>
        <p className="oi-tagline">受 IntelliJ IDEA 启发的开源 IDE</p>
        <nav className="oi-nav" aria-label="欢迎">
          {(Object.keys(PAGE_LABELS) as WelcomePage[]).map((p) => (
            <button
              key={p}
              type="button"
              className={`oi-nav-item ${s.welcomePage === p ? "is-selected" : ""}`}
              aria-current={s.welcomePage === p ? "page" : undefined}
              onClick={() => setWelcomePage(p)}
            >
              {PAGE_LABELS[p]}
            </button>
          ))}
        </nav>
        <div className="oi-side-spacer" />
        <div className="oi-side-foot">
          <button
            type="button"
            className="oi-gear"
            title="管理"
            aria-label="管理"
            onClick={(e) => {
              const r = e.currentTarget.getBoundingClientRect();
              gearMenu(r.left, r.top - 260);
            }}
          >
            <Icon name="settings" size={18} />
          </button>
        </div>
      </aside>
      <section className="oi-wcontent" aria-label={PAGE_LABELS[s.welcomePage]}>
        {s.welcomePage === "projects" ? <ProjectsPage /> : null}
        {s.welcomePage === "customize" ? <CustomizePage /> : null}
      </section>
    </div>
  );
}

/* ------------------------------------------------------------------ projects */

function ProjectsPage() {
  const s = useApp();
  const inputRef = useRef<HTMLInputElement>(null);
  const query = s.welcomeQuery.trim().toLowerCase();
  const items = useMemo(() => {
    if (!query) return s.recent;
    return s.recent.filter(
      (r) => r.name.toLowerCase().includes(query) || r.path.toLowerCase().includes(query),
    );
  }, [s.recent, query]);

  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  useEffect(() => {
    if (s.welcomeSelected > items.length - 1) selectWelcome(Math.max(0, items.length - 1));
  }, [items.length, s.welcomeSelected]);

  if (s.recent.length === 0) return <Landing />;

  const current = Math.max(0, Math.min(s.welcomeSelected, items.length - 1));
  const open = (r: Recent) => {
    void openProject(r.path);
  };
  const keyDown = (e: React.KeyboardEvent<HTMLElement>) => {
    if (e.key === "ArrowDown") {
      e.preventDefault();
      selectWelcome(Math.min(items.length - 1, current + 1));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      selectWelcome(Math.max(0, current - 1));
    } else if (e.key === "Enter") {
      e.preventDefault();
      const r = items[current];
      if (r) open(r);
    } else if (e.key === "Delete" && e.target === inputRef.current) {
      const t = e.target as HTMLInputElement;
      if (t.selectionStart === t.value.length && t.selectionEnd === t.value.length) {
        const r = items[current];
        if (r) void removeRecent(r.path);
      }
    }
  };

  return (
    <div className="oi-projects" onKeyDown={keyDown}>
      <div className="oi-projects-head">
        <div className="oi-search">
          <Icon name="search" size={16} className="oi-search-icon" />
          <input
            ref={inputRef}
            className="oi-search-input"
            value={s.welcomeQuery}
            placeholder="搜索项目"
            aria-label="搜索项目"
            spellCheck={false}
            onChange={(e) => setWelcomeQuery(e.target.value)}
          />
          {s.welcomeQuery ? (
            <button className="oi-search-clear" title="清除" onClick={() => setWelcomeQuery("")}>
              <Icon name="close" size={14} />
            </button>
          ) : null}
        </div>
        <HeaderButtons />
      </div>
      <div className="oi-project-list" role="listbox" aria-label="最近的项目">
        {items.map((r, i) => (
          <div
            key={r.path}
            role="option"
            aria-selected={i === current}
            className={`oi-project ${i === current ? "is-selected" : ""}`}
            title={r.path}
            onClick={() => {
              selectWelcome(i);
              open(r);
            }}
            onContextMenu={(e) => {
              e.preventDefault();
              selectWelcome(i);
              openMenu(e.clientX, e.clientY, [
                { label: "打开", icon: "folder-open", action: () => open(r) },
                { label: "从最近项目中移除", icon: "close", action: () => void removeRecent(r.path) },
                { separator: true },
                { label: "复制路径", icon: "file", action: () => void navigator.clipboard?.writeText(r.path).catch(() => undefined) },
              ], 220);
            }}
          >
            <span className="oi-project-tile" style={projectColorStyle(r.path)}>
              {projectLetter(r.name)}
            </span>
            <span className="oi-project-text">
              <span className="oi-project-name">{r.name}</span>
              <span className="oi-project-path">{r.path}</span>
            </span>
            <button
              className="oi-project-more"
              title="项目操作"
              tabIndex={-1}
              onClick={(e) => {
                e.stopPropagation();
                const rect = e.currentTarget.getBoundingClientRect();
                selectWelcome(i);
                openMenu(rect.left, rect.bottom + 2, [
                  { label: "打开", icon: "folder-open", action: () => open(r) },
                  { label: "从最近项目中移除", icon: "close", action: () => void removeRecent(r.path) },
                  { separator: true },
                  { label: "在资源管理器中显示", icon: "folder", action: () => toast(r.path) },
                ], 210);
              }}
            >
              <Icon name="more" size={16} />
            </button>
          </div>
        ))}
        {items.length === 0 ? <div className="oi-nomatch">没有匹配的项目</div> : null}
      </div>
    </div>
  );
}

function HeaderButtons() {
  return (
    <div className="oi-head-actions" role="group" aria-label="项目操作">
      <button className="oi-btn" onClick={openNewProjectDialog} title="新建项目">
        <Icon name="plus" size={16} />
        <span className="oi-btn-label">新建项目</span>
      </button>
      <button className="oi-btn" onClick={() => void pickAndOpenProject()} title="打开 (Ctrl+O)">
        <Icon name="folder-open" size={16} />
        <span className="oi-btn-label">打开</span>
      </button>
      <button className="oi-btn" title="克隆仓库" onClick={() => toast("克隆仓库需要 Git 凭据，暂未启用")}>
        <Icon name="branch" size={16} />
        <span className="oi-btn-label">克隆仓库</span>
      </button>
      <button className="oi-btn" title="远程开发" onClick={() => toast("远程开发暂未启用")}>
        <Icon name="remote" size={16} />
        <span className="oi-btn-label">远程开发</span>
      </button>
      <button
        className="oi-icon-btn"
        title="更多操作"
        aria-label="更多操作"
        onClick={(e) => {
          const r = e.currentTarget.getBoundingClientRect();
          openMenu(
            Math.max(8, r.right - 236),
            r.bottom + 4,
            [
              { label: "新建文件", icon: "file-new", action: () => void pickAndOpenFile() },
              { label: "打开文件", icon: "file", action: () => void pickAndOpenFile() },
              { separator: true },
              { label: "新建工作区…", icon: "plus", action: () => toast("工作区暂未启用") },
              { label: "打开工作区…", icon: "folder-open", action: () => toast("工作区暂未启用") },
              { separator: true },
              { label: "从 JetBrains IDE 导入最近项目…", icon: "refresh", disabled: true },
              { separator: true },
              { label: "清除最近项目", icon: "close", action: () => void clearRecent() },
            ],
            236,
          );
        }}
      >
        <Icon name="more" size={16} />
      </button>
    </div>
  );
}

function Landing() {
  return (
    <div className="oi-landing">
      <div className="oi-landing-title">欢迎使用 Orbit</div>
      <p className="oi-landing-text">
        新建项目、打开磁盘上的文件夹，或从版本控制克隆仓库。
        <br />
        也可以将文件夹拖放到此窗口。
      </p>
      <div className="oi-landing-actions">
        <button className="oi-landing-action" onClick={() => void pickAndOpenFile()}>
          <span className="oi-landing-icon">
            <Icon name="file-new" size={20} />
          </span>
          <span>新建文件</span>
        </button>
        <button className="oi-landing-action" onClick={openNewProjectDialog}>
          <span className="oi-landing-icon">
            <Icon name="plus" size={20} />
          </span>
          <span>新建项目</span>
        </button>
        <button className="oi-landing-action" onClick={() => void pickAndOpenProject()}>
          <span className="oi-landing-icon">
            <Icon name="folder-open" size={20} />
          </span>
          <span>打开</span>
        </button>
        <button className="oi-landing-action" onClick={() => void pickAndOpenFile()}>
          <span className="oi-landing-icon">
            <Icon name="file" size={20} />
          </span>
          <span>打开文件</span>
        </button>
        <button className="oi-landing-action" onClick={() => toast("克隆仓库需要 Git 凭据，暂未启用")}>
          <span className="oi-landing-icon">
            <Icon name="branch" size={20} />
          </span>
          <span>克隆仓库</span>
        </button>
        <button className="oi-landing-action" onClick={() => toast("远程开发暂未启用")}>
          <span className="oi-landing-icon">
            <Icon name="remote" size={20} />
          </span>
          <span>远程开发</span>
        </button>
      </div>
      <div className="oi-landing-hint">
        <span>打开文件夹</span>
        <kbd className="oi-kbd">Ctrl+O</kbd>
      </div>
    </div>
  );
}

/* ------------------------------------------------------------------ customize */

interface Appearance {
  theme: string;
  sync: boolean;
  accent: string;
  fontSize: number;
  keymap: string;
  reopen: boolean;
}

const APPEARANCE_KEY = "orbit.appearance";
const ACCENTS = [
  { value: "#3b82f6", label: "蓝色" },
  { value: "#2bc0a0", label: "青色" },
  { value: "#8b5cf6", label: "紫色" },
  { value: "#f59e4b", label: "橙色" },
];

function loadAppearance(): Appearance {
  try {
    const raw = localStorage.getItem(APPEARANCE_KEY);
    if (raw) return { ...defaultAppearance(), ...(JSON.parse(raw) as Partial<Appearance>) };
  } catch {
    /* ignore */
  }
  return defaultAppearance();
}

function defaultAppearance(): Appearance {
  return { theme: "islands-dark", sync: false, accent: "#3b82f6", fontSize: 14, keymap: "windows", reopen: true };
}

function CustomizePage() {
  const [v, setV] = useState<Appearance>(loadAppearance);
  const update = (patch: Partial<Appearance>) => {
    setV((prev) => {
      const next = { ...prev, ...patch };
      try {
        localStorage.setItem(APPEARANCE_KEY, JSON.stringify(next));
      } catch {
        /* ignore */
      }
      if (patch.accent) document.documentElement.style.setProperty("--accent", patch.accent);
      return next;
    });
  };

  return (
    <div className="oi-customize">
      <Section title="颜色主题">
        <Field label="主题">
          <Select value={v.theme} onChange={(theme) => update({ theme })} disabled={v.sync}
            options={[
              { value: "islands-dark", label: "Islands 深色" },
              { value: "islands-light", label: "Islands 浅色" },
              { value: "dark", label: "深色" },
              { value: "light", label: "浅色" },
            ]} />
          <Checkbox checked={v.sync} label="与操作系统同步" onChange={(sync) => update({ sync })} />
        </Field>
        <Field label="强调色">
          <div className="oi-swatches" role="radiogroup" aria-label="强调色">
            {ACCENTS.map((a) => (
              <button
                key={a.value}
                type="button"
                role="radio"
                aria-checked={v.accent === a.value}
                aria-label={a.label}
                title={a.label}
                className={`oi-swatch ${v.accent === a.value ? "is-selected" : ""}`}
                style={{ background: a.value }}
                onClick={() => update({ accent: a.value })}
              />
            ))}
          </div>
        </Field>
      </Section>

      <Section title="辅助功能">
        <Field label="IDE 字体">
          <Select
            value={String(v.fontSize)}
            onChange={(raw) => update({ fontSize: Number(raw) })}
            options={[10, 11, 12, 13, 14, 15, 16, 17, 18].map((n) => ({ value: String(n), label: String(n) }))}
          />
        </Field>
      </Section>

      <Section title="按键映射">
        <Field label="按键映射">
          <Select
            value={v.keymap}
            onChange={(keymap) => update({ keymap })}
            options={[
              { value: "windows", label: "Windows" },
              { value: "macos", label: "macOS" },
              { value: "linux", label: "Linux" },
            ]}
          />
          <button type="button" className="oi-link" onClick={() => toast("按键映射编辑器暂未启用")}>
            配置…
          </button>
        </Field>
      </Section>

      <Section title="启动">
        <Checkbox checked={v.reopen} label="启动时重新打开上一个项目" onChange={(reopen) => update({ reopen })} />
      </Section>

      <button type="button" className="oi-link oi-all-settings" onClick={() => toast("完整设置面板正在完善中")}>
        所有设置…
      </button>
    </div>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="oi-section" aria-label={title}>
      <h2 className="oi-section-title">{title}</h2>
      <div className="oi-section-body">{children}</div>
    </section>
  );
}

function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="oi-field">
      <span className="oi-field-label">{label}</span>
      <div className="oi-field-control">{children}</div>
    </div>
  );
}

function Checkbox({ checked, label, onChange }: { checked: boolean; label: string; onChange: (v: boolean) => void }) {
  return (
    <label className="oi-check">
      <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} />
      <span className={`oi-check-box ${checked ? "is-on" : ""}`} aria-hidden="true">
        {checked ? <Icon name="check" size={12} /> : null}
      </span>
      <span className="oi-check-label">{label}</span>
    </label>
  );
}

export { getState };
