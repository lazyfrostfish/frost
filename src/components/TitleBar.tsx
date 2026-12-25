import { useEffect, useRef, useState } from "react";
import { currentWindow, isMyGo } from "mygo-runtime";
import {
  activateTab,
  closeAllTabs,
  closeProject,
  minimizeWindow,
  openMenu,
  openNewProjectDialog,
  pickAndOpenFile,
  pickAndOpenProject,
  openProject,
  refreshGit,
  runActiveConfig,
  runCommand,
  saveActive,
  saveAll,
  selectBottomTool,
  selectRunConfig,
  showLeft,
  showRight,
  stopRun,
  toast,
  toggleBottom,
  toggleMaximizeWindow,
  closeWindow,
} from "../actions";
import { setState, useApp, type AppState, type MenuEntry } from "../store";
import { Icon } from "../ui/Icon";
import { openAbout } from "../ui/Dialog";
import { runConfigIcon, projectColorStyle, projectLetter } from "../ui/util";
import type { Recent } from "../mygo";

interface TitleBarProps {
  minimal?: boolean;
  title?: string;
}

function trackMaximized(): boolean {
  const [maximized, setMaximized] = useState(false);
  useEffect(() => {
    let alive = true;
    const check = () => {
      if (!isMyGo()) return;
      void currentWindow
        .isMaximized()
        .then((v: boolean) => {
          if (alive) setMaximized(v);
        })
        .catch(() => undefined);
    };
    check();
    window.addEventListener("resize", check);
    return () => {
      alive = false;
      window.removeEventListener("resize", check);
    };
  }, []);
  return maximized;
}

function WindowControls() {
  const maximized = trackMaximized();
  return (
    <div className="oi-win-controls">
      <button className="oi-win-btn" title="最小化" aria-label="最小化" onClick={minimizeWindow}>
        <Icon name="window-minimize" size={16} />
      </button>
      <button
        className="oi-win-btn"
        title={maximized ? "向下还原" : "最大化"}
        aria-label={maximized ? "向下还原" : "最大化"}
        onClick={toggleMaximizeWindow}
      >
        <Icon name={maximized ? "window-restore" : "window-maximize"} size={16} />
      </button>
      <button className="oi-win-btn oi-win-close" title="关闭" aria-label="关闭" onClick={closeWindow}>
        <Icon name="window-close" size={16} />
      </button>
    </div>
  );
}

const TOP_MENUS = ["文件(F)", "编辑(E)", "视图(V)", "导航(N)", "代码(C)", "重构(R)", "构建(B)", "运行(U)", "Git(S)", "工具(T)", "窗口(W)", "帮助(H)"];

function buildCommand(s: AppState, kind: string): string {
  const cfg = s.runConfigs[s.runConfigIndex] ?? s.runConfigs[0];
  switch (cfg?.kind) {
    case "go":
      return "go build ./...";
    case "npm":
      return "npm run build";
    case "maven":
      return "mvn -q package";
    case "cargo":
      return "cargo build";
    default:
      return "make";
  }
}

function recentEntries(s: AppState): MenuEntry[] {
  if (s.recent.length === 0) return [{ label: "（无最近项目）", disabled: true }];
  return s.recent.slice(0, 10).map((r) => ({
    label: r.name,
    icon: "folder",
    action: () => void openProject(r.path),
  }));
}

function toolWindowEntries(s: AppState): MenuEntry[] {
  const L = s.leftVisible;
  const R = s.rightVisible;
  const B = s.bottomVisible;
  return [
    { label: "项目", icon: "toolwindow-project", shortcut: "Ctrl+P", checked: L && s.leftTool === "project", action: () => showLeft("project") },
    { label: "版本控制", icon: "toolwindow-commit", checked: L && s.leftTool === "git", action: () => showLeft("git") },
    { label: "结构", icon: "toolwindow-structure", checked: L && s.leftTool === "structure", action: () => showLeft("structure") },
    { label: "搜索", icon: "toolwindow-find", shortcut: "Ctrl+F", checked: L && s.leftTool === "search", action: () => showLeft("search") },
    { separator: true },
    { label: "终端", icon: "toolwindow-terminal", shortcut: "Ctrl+`", checked: B && s.bottomTool === "terminal", action: () => toggleBottom("terminal") },
    { label: "运行", icon: "toolwindow-run", checked: B && s.bottomTool === "run", action: () => toggleBottom("run") },
    { label: "问题", icon: "toolwindow-problems", checked: B && s.bottomTool === "problems", action: () => toggleBottom("problems") },
    { label: "TODO 项", icon: "toolwindow-todo", checked: B && s.bottomTool === "todos", action: () => toggleBottom("todos") },
    { label: "Git", icon: "toolwindow-git", checked: B && s.bottomTool === "git", action: () => toggleBottom("git") },
    { separator: true },
    { label: "通知", icon: "bell", checked: R && s.rightTool === "notifications", action: () => showRight("notifications") },
    { label: "AI 助手", icon: "toolwindow-agents", checked: R && (s.rightTool === "agents" || s.rightTool === "ai"), action: () => showRight("agents") },
  ];
}

function menuFor(label: string, s: AppState): { items: MenuEntry[]; minWidth: number } {
  const key = label.slice(0, label.indexOf("("));
  const configs: MenuEntry[] = s.runConfigs.map((c, i) => ({
    label: c.label,
    checked: i === s.runConfigIndex,
    action: () => {
      selectRunConfig(i);
      void runCommand(c.command, c.label);
    },
  }));
  switch (key) {
    case "文件":
      return {
        minWidth: 250,
        items: [
          {
            label: "新建",
            icon: "plus",
            children: [
              { label: "文件", icon: "file-new", action: () => void pickAndOpenFile() },
              { label: "项目…", icon: "folder", action: openNewProjectDialog },
              { label: "目录…", icon: "folder-open", disabled: true },
            ],
          },
          { label: "打开…", icon: "folder-open", shortcut: "Ctrl+O", action: () => void pickAndOpenProject() },
          { label: "打开文件…", icon: "file", action: () => void pickAndOpenFile() },
          { label: "在新窗口中打开…", disabled: true },
          { label: "最近打开", icon: "history", children: recentEntries(s) },
          { label: "附加项目…", disabled: true },
          { separator: true },
          { label: "打开工作区…", disabled: true },
          { label: "管理工作区…", disabled: true },
          { separator: true },
          { label: "关闭项目", icon: "close", action: () => void closeProject() },
          { label: "重命名项目…", disabled: true },
          { separator: true },
          { label: "远程开发…", icon: "remote", disabled: true },
          { label: "在容器中重新打开", disabled: true },
          { label: "断开与远程主机的连接", disabled: true },
          { label: "停止远程后端", disabled: true },
          { label: "重新加载环境", disabled: true },
          { separator: true },
          { label: "另存为…", shortcut: "Ctrl+Shift+S", action: () => void saveActive() },
          { label: "全部保存", shortcut: "Ctrl+S", action: () => void saveAll() },
          { label: "将文件另存为模板…", disabled: true },
          { label: "导出为 HTML…", disabled: true },
          { label: "从磁盘全部重新加载", icon: "refresh", action: () => toast("已从磁盘重新加载") },
          { label: "文件属性", disabled: true },
          { separator: true },
          { label: "项目结构…", shortcut: "Ctrl+Alt+Shift+S", disabled: true },
          { label: "清除缓存…", disabled: true },
          { separator: true },
          { label: "管理 IDE 设置", children: [{ label: "设置…", icon: "settings", disabled: true }] },
          { label: "新项目设置", children: [{ label: "设置…", icon: "settings", disabled: true }] },
        ],
      };
    case "编辑":
      return {
        minWidth: 230,
        items: [
          { label: "撤消", icon: "revert", shortcut: "Ctrl+Z", action: () => document.execCommand("undo") },
          { label: "重做", icon: "refresh", shortcut: "Ctrl+Shift+Z", action: () => document.execCommand("redo") },
          { separator: true },
          { label: "剪切", shortcut: "Ctrl+X", action: () => document.execCommand("cut") },
          { label: "复制", shortcut: "Ctrl+C", action: () => document.execCommand("copy") },
          { label: "粘贴", shortcut: "Ctrl+V", action: () => document.execCommand("paste") },
          { separator: true },
          { label: "查找", icon: "search", shortcut: "Ctrl+F", action: () => showLeft("search") },
          { label: "全选", shortcut: "Ctrl+A", action: () => document.execCommand("selectAll") },
        ],
      };
    case "视图":
      return {
        minWidth: 240,
        items: [
          { label: "工具窗口", icon: "toolwindow-project", children: toolWindowEntries(s) },
          { label: "外观", children: [{ label: "Islands 深色", checked: true, action: () => undefined }, { label: "Islands 浅色", disabled: true }] },
          { label: "全屏模式", disabled: true },
          { label: "状态栏", checked: true, disabled: true },
        ],
      };
    case "导航":
      return {
        minWidth: 240,
        items: [
          { label: "转到文件…", shortcut: "Ctrl+Shift+N", disabled: true },
          { label: "转到符号…", icon: "structure", disabled: true },
          { label: "转到行/列…", shortcut: "Ctrl+G", disabled: true },
          { separator: true },
          { label: "上一个标签页", action: () => { if (s.tabs.length > 1) activateTab((s.activeTab - 1 + s.tabs.length) % s.tabs.length); } },
          { label: "下一个标签页", action: () => { if (s.tabs.length > 1) activateTab((s.activeTab + 1) % s.tabs.length); } },
          { separator: true },
          { label: "结构", icon: "toolwindow-structure", action: () => showLeft("structure") },
        ],
      };
    case "代码":
      return {
        minWidth: 230,
        items: [
          { label: "生成…", shortcut: "Alt+Insert", disabled: true },
          { label: "覆盖方法…", disabled: true },
          { separator: true },
          { label: "格式化代码", shortcut: "Ctrl+Alt+L", disabled: true },
          { label: "优化导入", shortcut: "Ctrl+Alt+O", disabled: true },
          { separator: true },
          { label: "重新格式化文件", disabled: true },
        ],
      };
    case "重构":
      return {
        minWidth: 230,
        items: [
          { label: "重命名…", shortcut: "Shift+F6", disabled: true },
          { label: "更改签名…", disabled: true },
          { label: "提取/引入", disabled: true },
          { label: "内联…", disabled: true },
        ],
      };
    case "构建":
      return {
        minWidth: 220,
        items: [
          { label: "构建项目", icon: "toolwindow-build", shortcut: "Ctrl+F9", action: () => void runCommand(buildCommand(s, "build"), "构建项目") },
          { label: "重新构建项目", disabled: true },
          { separator: true },
          { label: "显示构建输出", icon: "terminal", action: () => selectBottomTool("run") },
        ],
      };
    case "运行":
      return {
        minWidth: 240,
        items: [
          { label: "运行", icon: "run", shortcut: "F5", action: () => void runActiveConfig() },
          { label: "调试", icon: "debug", shortcut: "F9", action: () => toast("调试器在此版本中不可用") },
          { label: "停止", icon: "stop", shortcut: "Shift+F5", action: stopRun },
          { separator: true },
          { label: "运行配置", children: configs.length ? configs : [{ label: "（无配置）", disabled: true }] },
          { label: "显示运行输出", icon: "terminal", action: () => selectBottomTool("run") },
        ],
      };
    case "Git":
      return {
        minWidth: 230,
        items: [
          { label: "提交…", icon: "commit", action: () => { void refreshGit(); showLeft("git"); } },
          { label: "刷新", icon: "refresh", action: () => void refreshGit() },
          { separator: true },
          { label: "拉取…", icon: "git-pull", disabled: true },
          { label: "推送…", icon: "git-push", disabled: true },
          { label: "获取…", icon: "git-fetch", disabled: true },
          { separator: true },
          { label: "显示更改", icon: "toolwindow-git", action: () => toggleBottom("git") },
        ],
      };
    case "工具":
      return {
        minWidth: 220,
        items: [
          { label: "终端", icon: "toolwindow-terminal", shortcut: "Ctrl+`", action: () => toggleBottom("terminal") },
          { separator: true },
          { label: "数据库", icon: "toolwindow-database", disabled: true },
        ],
      };
    case "窗口":
      return {
        minWidth: 230,
        items: [
          {
            label: "布局",
            children: [
              {
                label: "恢复默认布局",
                icon: "refresh",
                action: () => setState({ leftVisible: true, leftTool: "project", leftSize: 270, rightVisible: false, bottomVisible: false }),
              },
            ],
          },
          {
            label: "编辑器标签页",
            children: [
              { label: "关闭所有", icon: "close", action: closeAllTabs },
            ],
          },
        ],
      };
    case "帮助":
      return {
        minWidth: 220,
        items: [
          { label: "文档", disabled: true },
          { label: "键盘快捷键", disabled: true },
          { label: "发行说明", disabled: true },
          { separator: true },
          { label: "关于 Orbit", icon: "help", action: openAbout },
        ],
      };
    default:
      return { minWidth: 220, items: [] };
  }
}

function ProjectPopup({
  pos,
  onClose,
}: {
  pos: { left: number; top: number; width: number };
  onClose: () => void;
}) {
  const s = useApp();
  const ref = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const onDown = (e: PointerEvent) => {
      if (!ref.current?.contains(e.target as Node)) onClose();
    };
    const onBlur = () => onClose();
    window.addEventListener("pointerdown", onDown, true);
    window.addEventListener("blur", onBlur);
    window.addEventListener("resize", onBlur);
    return () => {
      window.removeEventListener("pointerdown", onDown, true);
      window.removeEventListener("blur", onBlur);
      window.removeEventListener("resize", onBlur);
    };
  }, [onClose]);

  const openRec = (r: Recent) => {
    onClose();
    void openProject(r.path);
  };

  return (
    <div
      ref={ref}
      className="oi-popup oi-projpop"
      role="menu"
      style={{ left: Math.max(8, pos.left), top: pos.top, minWidth: Math.max(236, pos.width) }}
    >
      <button className="oi-popup-item" onClick={() => { onClose(); openNewProjectDialog(); }}>
        <Icon name="plus" size={16} />
        <span>新建项目…</span>
      </button>
      <button className="oi-popup-item" onClick={() => { onClose(); void pickAndOpenProject(); }}>
        <Icon name="folder-open" size={16} />
        <span>打开…</span>
      </button>
      <button className="oi-popup-item" onClick={() => { onClose(); toast("克隆仓库需要 Git 凭据，暂未启用"); }}>
        <Icon name="branch" size={16} />
        <span>克隆仓库…</span>
      </button>
      <button className="oi-popup-item" onClick={() => { onClose(); toast("远程开发暂未启用"); }}>
        <Icon name="remote" size={16} />
        <span>远程开发…</span>
      </button>
      <div className="oi-popup-sep" />
      <div className="oi-popup-label">打开的项目</div>
      {s.project ? (
        <button className="oi-popup-project" onClick={() => onClose()}>
          <span className="oi-proj-tile" style={projectColorStyle(s.project.name)}>
            {projectLetter(s.project.name)}
          </span>
          <span className="oi-proj-text">
            <span className="oi-proj-name">{s.project.name}</span>
            <span className="oi-proj-path">{s.project.root}</span>
          </span>
        </button>
      ) : null}
      <div className="oi-popup-sep" />
      <div className="oi-popup-label">最近的项目</div>
      {s.recent.length === 0 ? (
        <div className="oi-popup-empty">暂无最近项目</div>
      ) : (
        s.recent.slice(0, 6).map((r) => (
          <button key={r.path} className="oi-popup-project" onClick={() => openRec(r)} title={r.path}>
            <span className="oi-proj-tile" style={projectColorStyle(r.path)}>
              {projectLetter(r.name)}
            </span>
            <span className="oi-proj-text">
              <span className="oi-proj-name">{r.name}</span>
              <span className="oi-proj-path">{r.path}</span>
            </span>
          </button>
        ))
      )}
    </div>
  );
}

export function TitleBar({ minimal, title }: TitleBarProps) {
  const s = useApp();
  const [menuBar, setMenuBar] = useState<string | null>(null);
  const [projPop, setProjPop] = useState<{ left: number; top: number; width: number } | null>(null);
  const menuBtnRefs = useRef<Record<string, HTMLButtonElement | null>>({});
  const prevMenuRef = useRef(s.menu);

  // Leave menu-bar mode whenever the dropdown closes (Esc, outside click, item action).
  useEffect(() => {
    const had = prevMenuRef.current;
    prevMenuRef.current = s.menu;
    if (had && !s.menu) setMenuBar(null);
  }, [s.menu]);

  // When entering menu-bar mode, open the first dropdown under its title.
  useEffect(() => {
    if (!menuBar || s.menu) return;
    const btn = menuBtnRefs.current[menuBar];
    if (!btn) return;
    const r = btn.getBoundingClientRect();
    const { items, minWidth } = menuFor(menuBar, s);
    openMenu(r.left, r.bottom, items, minWidth);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [menuBar]);

  if (minimal) {
    return (
      <header className="oi-tb oi-tb-minimal">
        <span className="oi-tb-title">{title ?? ""}</span>
        <span className="oi-tb-spacer" />
        <WindowControls />
      </header>
    );
  }

  const cfg = s.runConfigs[s.runConfigIndex] ?? s.runConfigs[0];

  const switchTop = (label: string) => {
    if (label === menuBar) return;
    setMenuBar(label);
    const btn = menuBtnRefs.current[label];
    if (btn) {
      const r = btn.getBoundingClientRect();
      const { items, minWidth } = menuFor(label, s);
      openMenu(r.left, r.bottom, items, minWidth);
    }
  };

  const hamburger = () => {
    if (menuBar !== null) {
      setMenuBar(null);
      return;
    }
    setMenuBar(TOP_MENUS[0]);
  };

  const altMenuBar = menuBar !== null;

  return (
    <header className={`oi-tb ${altMenuBar ? "is-menubar" : ""}`}>
      {!altMenuBar ? (
        <button className="oi-tb-btn" title="主菜单" aria-label="主菜单" onClick={hamburger}>
          <Icon name="main-menu" size={18} />
        </button>
      ) : null}

      {altMenuBar ? (
        <>
          <nav className="oi-menubar" aria-label="主菜单栏">
            {TOP_MENUS.map((label) => (
              <button
                key={label}
                ref={(el) => {
                  menuBtnRefs.current[label] = el;
                }}
                className={`oi-menubar-item ${menuBar === label ? "is-open" : ""}`}
                onPointerEnter={() => {
                  if (menuBar !== null && menuBar !== label) switchTop(label);
                }}
                onClick={() => switchTop(label)}
              >
                {label}
              </button>
            ))}
          </nav>
          <span className="oi-tb-spacer" />
        </>
      ) : (
        <>
          <button
            id="tb-project"
            className="oi-tb-widget oi-tb-project"
            title={s.project?.root ?? ""}
            onClick={(e) => {
              const r = e.currentTarget.getBoundingClientRect();
              setProjPop({ left: r.left, top: r.bottom + 4, width: 250 });
            }}
          >
            {s.project ? (
              <>
                <span className="oi-tb-tile" style={projectColorStyle(s.project.name)}>
                  {projectLetter(s.project.name)}
                </span>
                <span className="oi-tb-widget-text">{s.project.name}</span>
                <Icon name="chevron-down" size={14} className="oi-tb-chevron" />
              </>
            ) : (
              <>
                <span className="oi-tb-widget-text">选择项目</span>
                <Icon name="chevron-down" size={14} className="oi-tb-chevron" />
              </>
            )}
          </button>

          {s.git?.isGit ? (
            <button
              id="tb-vcs"
              className="oi-tb-widget oi-tb-vcs"
              title={s.git.branch || "HEAD"}
              onClick={(e) => {
                const r = e.currentTarget.getBoundingClientRect();
                openMenu(
                  r.left,
                  r.bottom + 4,
                  [
                    { label: "提交…", icon: "commit", action: () => { void refreshGit(); showLeft("git"); } },
                    { label: "刷新", icon: "refresh", action: () => void refreshGit() },
                    { separator: true },
                    { label: `当前分支：${s.git?.branch || "HEAD"}`, icon: "branch", disabled: true },
                    { separator: true },
                    { label: "显示更改", icon: "toolwindow-git", action: () => showLeft("git") },
                  ],
                  230,
                );
              }}
            >
              <span className="oi-tb-widget-text">版本控制</span>
              <Icon name="chevron-down" size={14} className="oi-tb-chevron" />
            </button>
          ) : null}

          <span className="oi-tb-spacer" />

          <div className="oi-tb-center">
            <button
              id="tb-run"
              className="oi-tb-widget oi-run-widget"
              title="运行配置"
              onClick={(e) => {
                const r = e.currentTarget.getBoundingClientRect();
                const items: MenuEntry[] = s.runConfigs.map((c, i) => ({
                  label: c.label,
                  icon: runConfigIcon(c.kind),
                  checked: i === s.runConfigIndex,
                  action: () => {
                    selectRunConfig(i);
                    void runCommand(c.command, c.label);
                  },
                }));
                if (items.length === 0) items.push({ label: "（无运行配置）", disabled: true });
                if (s.running) items.push({ label: "停止", icon: "stop", action: stopRun });
                items.push({ separator: true });
                items.push({ label: "显示运行输出", icon: "terminal", action: () => selectBottomTool("run") });
                openMenu(r.left, r.bottom + 4, items, 240);
              }}
            >
              <Icon name={cfg ? runConfigIcon(cfg.kind) : "toolwindow-run"} size={16} className="oi-run-kind" />
              <span className="oi-tb-widget-text">{cfg ? cfg.label : "选择配置"}</span>
              <Icon name="chevron-down" size={14} className="oi-tb-chevron" />
            </button>
            <button
              className="oi-tb-btn oi-run-btn"
              title={s.running ? "重新运行 (F5)" : "运行 (F5)"}
              aria-label="运行"
              onClick={() => void runActiveConfig()}
            >
              <Icon name="run" size={18} />
            </button>
            <button
              className="oi-tb-btn oi-debug-btn"
              title="调试"
              aria-label="调试"
              onClick={() => toast("调试器在此版本中不可用")}
            >
              <Icon name="debug" size={18} />
            </button>
            <button
              className="oi-tb-btn"
              title="更多运行操作"
              aria-label="更多运行操作"
              onClick={(e) => {
                const r = e.currentTarget.getBoundingClientRect();
                openMenu(
                  r.left - 180,
                  r.bottom + 4,
                  [
                    ...s.runConfigs.map((c, i) => ({ label: c.label, icon: runConfigIcon(c.kind), checked: i === s.runConfigIndex, action: () => { selectRunConfig(i); void runCommand(c.command, c.label); } })),
                    { separator: true },
                    { label: "停止", icon: "stop", shortcut: "Shift+F5", disabled: !s.running, action: stopRun },
                    { label: "显示运行输出", icon: "terminal", action: () => selectBottomTool("run") },
                  ],
                  240,
                );
              }}
            >
              <Icon name="more" size={18} />
            </button>
          </div>

          <span className="oi-tb-spacer" />

          <button
            className="oi-tb-widget oi-task-widget"
            title="新建任务"
            onClick={(e) => {
              const r = e.currentTarget.getBoundingClientRect();
              openMenu(
                r.right - 220,
                r.bottom + 4,
                [
                  { label: "新建任务…", icon: "toolwindow-agents", action: () => { showRight("agents"); toast("AI 任务面板已打开"); } },
                  { label: "任务历史", icon: "history", disabled: true },
                ],
                220,
              );
            }}
          >
            <Icon name="toolwindow-agents" size={16} className="oi-task-icon" />
            <span className="oi-tb-widget-text">新建任务</span>
            <Icon name="chevron-down" size={14} className="oi-tb-chevron" />
          </button>

          <span className="oi-tb-sep" />

          <button
            className="oi-tb-btn"
            title="搜索 (Ctrl+F)"
            aria-label="搜索"
            onClick={() => showLeft("search")}
          >
            <Icon name="search" size={18} />
          </button>
          <button
            className="oi-tb-btn"
            title="设置"
            aria-label="设置"
            onClick={(e) => {
              const r = e.currentTarget.getBoundingClientRect();
              openMenu(
                Math.max(8, r.right - 216),
                r.bottom + 4,
                [
                  { label: "设置…", icon: "settings", disabled: true },
                  { label: "按键映射…", disabled: true },
                          { separator: true },
                  { label: "关于 Orbit", icon: "help", action: openAbout },
                ],
                216,
              );
            }}
          >
            <Icon name="settings" size={18} />
          </button>
        </>
      )}

      <WindowControls />

      {projPop ? <ProjectPopup pos={projPop} onClose={() => setProjPop(null)} /> : null}
    </header>
  );
}

export { toggleMaximizeWindow };
