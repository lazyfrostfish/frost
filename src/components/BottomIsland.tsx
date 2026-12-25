import { useEffect, useRef } from "react";
import {
  clearProblems,
  clearTerminalScreen,
  closeBottom,
  closeTerminalSession,
  newTerminalMenu,
  newTerminalSession,
  openAtLine,
  openMenu,
  refreshProblems,
  refreshTodos,
  runActiveConfig,
  setActiveTerminal,
  stopRun,
  terminalSessionMenu,
} from "../actions";
import { useApp, type BottomTool, type TerminalTab } from "../store";
import { Icon } from "../ui/Icon";
import { GitView } from "./GitView";
import { TerminalView } from "./TerminalView";

const TITLES: Record<BottomTool, string> = {
  problems: "问题",
  terminal: "终端",
  run: "运行",
  todos: "TODO",
  git: "Git",
};

export function BottomIsland() {
  const s = useApp();
  const tool = s.bottomTool;
  const root = s.project?.root ?? "";

  return (
    <div className="oi-bi">
      <div className="oi-island-header oi-bi-header">
        <div className="oi-bi-head-left">
          <span className="oi-bi-title">{TITLES[tool]}</span>
          {tool === "terminal" ? (
            <div className="oi-term-tabs" role="tablist">
              {s.terminals.map((t) => (
                <TerminalTabItem key={t.id} tab={t} active={s.activeTerminal === t.id} />
              ))}
              <button
                className="oi-term-add"
                title="新建终端"
                onClick={(e) => {
                  const r = e.currentTarget.getBoundingClientRect();
                  newTerminalMenu(r.left, r.bottom + 4);
                }}
              >
                <Icon name="plus" size={14} />
              </button>
              <button
                className="oi-term-add"
                title="终端选项"
                onClick={(e) => {
                  const r = e.currentTarget.getBoundingClientRect();
                  terminalSessionMenu(r.left - 140, r.bottom + 4);
                }}
              >
                <Icon name="chevron-down" size={14} />
              </button>
            </div>
          ) : null}
          {tool === "run" && s.running ? (
            <span className="oi-bi-running">
              <span className="oi-bi-running-dot" />
              <span>{s.runningLabel || "运行中"}</span>
            </span>
          ) : null}
          {tool === "problems" && s.problems.length > 0 ? (
            <span className="oi-bi-count">{s.problems.length} 个问题</span>
          ) : null}
          {tool === "todos" && s.todos.length > 0 ? (
            <span className="oi-bi-count">{s.todos.length} 个 TODO</span>
          ) : null}
        </div>
        <div className="oi-island-actions oi-bi-actions">
          {tool === "run" ? (
            <>
              <button className="oi-icon-btn" title="重新运行" onClick={() => void runActiveConfig()}>
                <Icon name="rerun" size={16} />
              </button>
              <button className="oi-icon-btn" title="停止" disabled={!s.running} onClick={stopRun}>
                <Icon name="stop" size={16} />
              </button>
            </>
          ) : null}
          {tool === "problems" ? (
            <button className="oi-icon-btn" title="重新检查" onClick={() => void refreshProblems()}>
              <Icon name="refresh" size={16} />
            </button>
          ) : null}
          {tool === "todos" ? (
            <button className="oi-icon-btn" title="刷新" onClick={() => void refreshTodos()}>
              <Icon name="refresh" size={16} />
            </button>
          ) : null}
          {tool === "terminal" ? (
            <button className="oi-icon-btn" title="清屏" onClick={clearTerminalScreen}>
              <Icon name="trash" size={16} />
            </button>
          ) : null}
          <button className="oi-icon-btn" title="更多操作" onClick={(e) => moreMenu(e)}>
            <Icon name="more" size={16} />
          </button>
          <button className="oi-icon-btn" title="隐藏" onClick={closeBottom}>
            <Icon name="hide" size={16} />
          </button>
        </div>
      </div>
      <div className="oi-island-body oi-bi-body">
        {s.project
          ? s.terminals.map((t) => (
              <div key={t.id} className={`oi-term-wrap ${tool === "terminal" && s.activeTerminal === t.id ? "" : "is-hidden"}`}>
                <TerminalView id={t.id} shell={t.shell} root={root} visible={tool === "terminal" && s.activeTerminal === t.id} />
              </div>
            ))
          : null}
        {tool === "terminal" && s.terminals.length === 0 ? (
          <div className="oi-term-empty">
            <span>尚未打开终端</span>
            <button className="oi-term-empty-btn" onClick={() => newTerminalSession()}>
              新建终端
            </button>
          </div>
        ) : null}
        {tool === "problems" ? <ProblemsPanel /> : null}
        {tool === "run" ? <RunPanel /> : null}
        {tool === "todos" ? <TodosPanel /> : null}
        {tool === "git" ? (
          <div className="oi-bi-git">
            <GitView />
          </div>
        ) : null}
      </div>
    </div>
  );
}

function TerminalTabItem({ tab, active }: { tab: TerminalTab; active: boolean }) {
  return (
    <div
      role="tab"
      aria-selected={active}
      className={`oi-term-tab ${active ? "active" : ""}`}
      title={tab.shell}
      onClick={() => setActiveTerminal(tab.id)}
      onMouseDown={(e) => {
        if (e.button === 1) {
          e.preventDefault();
          closeTerminalSession(tab.id);
        }
      }}
    >
      <span className="oi-term-tab-label">{tab.label}</span>
      <button
        className="x"
        title="关闭终端"
        onClick={(e) => {
          e.stopPropagation();
          closeTerminalSession(tab.id);
        }}
      >
        <Icon name="close" size={10} />
      </button>
    </div>
  );
}

function moreMenu(e: React.MouseEvent) {
  const r = (e.currentTarget as HTMLElement).getBoundingClientRect();
  openMenu(r.left - 120, r.bottom + 4, [
    { label: "全部折叠", icon: "collapse-all", action: () => undefined },
    { label: "全部展开", icon: "expand-all", action: () => undefined },
    { separator: true },
    { label: "清除全部", icon: "trash", action: clearProblems },
  ]);
}

function ProblemsPanel() {
  const s = useApp();
  if (s.problems.length === 0) {
    return <div className="bi-empty">未检测到问题</div>;
  }
  return (
    <div className="bi-list">
      {s.problems.map((p, i) => (
        <button
          key={`${p.path}:${p.line}:${p.col}:${i}`}
          className="bi-problem"
          title={`${p.rel}:${p.line}:${p.col}`}
          onClick={() => void openAtLine(p.path, p.line)}
        >
          <Icon name={p.severity === "error" ? "error" : "warning"} size={16} />
          <span className="bi-problem-msg">{p.message}</span>
          <span className="bi-problem-loc">
            {p.rel}:{p.line}
          </span>
        </button>
      ))}
    </div>
  );
}

function RunPanel() {
  const s = useApp();
  const scrollRef = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const el = scrollRef.current;
    if (el) el.scrollTop = el.scrollHeight;
  }, [s.runLines.length]);

  if (s.runLines.length === 0) {
    return (
      <div className="bi-empty">
        暂无运行输出 — 按 <span className="bi-kbd">F5</span> 或使用标题栏中的运行按钮。
      </div>
    );
  }
  return (
    <div className="term-root">
      <div className="term-lines" ref={scrollRef}>
        {s.runLines.map((l) => (
          <div key={l.id} className={`term-line term-${l.stream}`}>
            {l.text}
          </div>
        ))}
      </div>
    </div>
  );
}

function TodosPanel() {
  const s = useApp();
  if (s.todos.length === 0) {
    return <div className="bi-empty">项目中未发现 TODO 注释</div>;
  }
  return (
    <div className="bi-list">
      {s.todos.map((t, i) => (
        <button
          key={`${t.path}:${t.line}:${i}`}
          className="bi-todo"
          title={`${t.rel}:${t.line}`}
          onClick={() => void openAtLine(t.path, t.line)}
        >
          <span className={`bi-todo-kind ${t.kind.toUpperCase() === "FIXME" ? "is-fixme" : ""}`}>{t.kind.toUpperCase()}</span>
          <span className="bi-todo-text">{t.text}</span>
          <span className="bi-problem-loc">
            {t.rel}:{t.line}
          </span>
        </button>
      ))}
    </div>
  );
}
