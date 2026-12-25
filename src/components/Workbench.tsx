import { type CSSProperties, type PointerEvent as ReactPointerEvent } from "react";
import {
  collapseAll,
  expandAll,
  newFileIn,
  openMenu,
  refreshGit,
  refreshTree,
  setResizer,
  showLeft,
  showNotices,
  showRight,
  toggleBottom,
  toggleLeft,
} from "../actions";
import { getState, useApp, type LeftTool, type RightTool } from "../store";
import { Icon } from "../ui/Icon";
import { BottomIsland } from "./BottomIsland";
import { EditorArea } from "./EditorArea";
import { GitView } from "./GitView";
import { ProjectView } from "./ProjectView";
import { RightIsland } from "./RightIsland";
import { SearchView } from "./SearchView";
import { StructureView } from "./StructureView";

const LEFT_META: Record<LeftTool, { title: string; icon: string }> = {
  project: { title: "项目", icon: "toolwindow-project" },
  git: { title: "版本控制", icon: "toolwindow-commit" },
  structure: { title: "结构", icon: "toolwindow-structure" },
  search: { title: "搜索", icon: "toolwindow-find" },
};

const RIGHT_STRIPE: { id: RightTool; title: string; icon: string; cls?: string }[] = [
  { id: "notifications", title: "通知", icon: "bell" },
  { id: "agents", title: "AI 助手", icon: "toolwindow-agents" },
  { id: "ai", title: "AI 聊天", icon: "toolwindow-agents" },
];

function leftToolEntries() {
  const s = getState();
  const open = s.leftVisible;
  return [
    { label: "项目", icon: "toolwindow-project", shortcut: "Ctrl+P", checked: open && s.leftTool === "project", action: () => showLeft("project") },
    { label: "版本控制", icon: "toolwindow-commit", checked: open && s.leftTool === "git", action: () => showLeft("git") },
    { label: "结构", icon: "toolwindow-structure", checked: open && s.leftTool === "structure", action: () => showLeft("structure") },
    { label: "搜索", icon: "toolwindow-find", shortcut: "Ctrl+F", checked: open && s.leftTool === "search", action: () => showLeft("search") },
  ];
}

export function ToolWindows() {
  const s = useApp();
  const leftOpen = s.leftVisible && !!s.project;
  const rightOpen = s.rightVisible && !!s.project;
  const bottomOpen = s.bottomVisible && !!s.project;
  const unread = s.notices.filter((n) => !n.read).length;

  const style = {
    "--oi-left": leftOpen ? `${s.leftSize}px` : "0px",
    "--oi-gl": leftOpen ? "6px" : "0px",
    "--oi-right": rightOpen ? `${s.rightSize}px` : "0px",
    "--oi-gr": rightOpen ? "6px" : "0px",
    "--oi-bottom": bottomOpen ? `${s.bottomSize}px` : "0px",
    "--oi-gb": bottomOpen ? "6px" : "0px",
  } as CSSProperties;

  const leftActive = (id: LeftTool) => leftOpen && s.leftTool === id;
  const rightActive = (id: RightTool) => rightOpen && s.rightTool === id;
  const bottomActive = (id: string) => bottomOpen && s.bottomTool === id;

  return (
    <div className="oi-workbench">
      <aside className="oi-stripe oi-stripe-left" aria-label="左侧工具窗口">
        <div className="oi-stripe-group">
          <button
            className={`oi-stripe-btn ${leftActive("project") ? "is-active" : ""}`}
            title="项目 (Ctrl+P)"
            aria-label="项目"
            onClick={() => showLeft("project")}
          >
            <Icon name="toolwindow-project" size={20} />
          </button>
          <button
            className={`oi-stripe-btn ${leftActive("git") ? "is-active" : ""}`}
            title="版本控制"
            aria-label="版本控制"
            onClick={() => showLeft("git")}
          >
            <Icon name="toolwindow-commit" size={20} />
          </button>
          <span className="oi-stripe-sep" />
          <button
            className={`oi-stripe-btn ${leftActive("structure") ? "is-active" : ""}`}
            title="结构"
            aria-label="结构"
            onClick={() => showLeft("structure")}
          >
            <Icon name="toolwindow-structure" size={20} />
          </button>
          <button
            className="oi-stripe-btn"
            title="更多工具窗口"
            aria-label="更多工具窗口"
            onClick={(e) => {
              const r = e.currentTarget.getBoundingClientRect();
              openMenu(
                r.right + 6,
                r.top,
                [
                  ...leftToolEntries(),
                  { separator: true },
                  { label: "终端", icon: "toolwindow-terminal", shortcut: "Ctrl+`", checked: bottomActive("terminal"), action: () => toggleBottom("terminal") },
                  { label: "运行", icon: "toolwindow-run", checked: bottomActive("run"), action: () => toggleBottom("run") },
                  { label: "问题", icon: "toolwindow-problems", checked: bottomActive("problems"), action: () => toggleBottom("problems") },
                  { label: "TODO 项", icon: "toolwindow-todo", checked: bottomActive("todos"), action: () => toggleBottom("todos") },
                  { label: "Git", icon: "toolwindow-git", checked: bottomActive("git"), action: () => toggleBottom("git") },
                  { separator: true },
                  { label: "通知", icon: "bell", checked: rightActive("notifications"), action: () => showRight("notifications") },
                  { label: "AI 助手", icon: "toolwindow-agents", checked: rightActive("agents") || rightActive("ai"), action: () => showRight("agents") },
                ],
                236,
              );
            }}
          >
            <Icon name="more-horizontal" size={20} />
          </button>
        </div>
        <div className="oi-stripe-spacer" />
        <div className="oi-stripe-group oi-stripe-bottom">
          <button
            className={`oi-stripe-btn ${bottomActive("run") ? "is-active" : ""}`}
            title="运行"
            aria-label="运行"
            onClick={() => toggleBottom("run")}
          >
            <Icon name="run" size={20} />
          </button>
          <button
            className={`oi-stripe-btn ${bottomActive("terminal") ? "is-active" : ""}`}
            title="终端 (Ctrl+`)"
            aria-label="终端"
            onClick={() => toggleBottom("terminal")}
          >
            <Icon name="toolwindow-terminal" size={20} />
          </button>
          <button
            className={`oi-stripe-btn ${bottomActive("problems") ? "is-active" : ""}`}
            title="问题"
            aria-label="问题"
            onClick={() => toggleBottom("problems")}
          >
            <Icon name="problems" size={20} />
          </button>
          <button
            className={`oi-stripe-btn ${bottomActive("git") ? "is-active" : ""}`}
            title="Git"
            aria-label="Git"
            onClick={() => toggleBottom("git")}
          >
            <Icon name="branch" size={20} />
          </button>
        </div>
      </aside>

      <div className="oi-grid" style={style}>
        {leftOpen ? (
          <section className="oi-island oi-left-island" aria-label={LEFT_META[s.leftTool].title}>
            <LeftHeader />
            <div className="oi-island-body">
              {s.leftTool === "project" ? <ProjectView /> : null}
              {s.leftTool === "search" ? <SearchView /> : null}
              {s.leftTool === "git" ? <GitView /> : null}
              {s.leftTool === "structure" ? <StructureView /> : null}
            </div>
          </section>
        ) : null}

        {leftOpen ? <Resizer which="left" /> : null}

        <div className="oi-editor-host">
          <EditorArea />
        </div>

        {rightOpen ? <Resizer which="right" /> : null}

        {rightOpen ? (
          <section className="oi-island oi-right-island" aria-label="右侧工具窗口">
            <RightIsland />
          </section>
        ) : null}

        {bottomOpen ? <Resizer which="bottom" /> : null}

        {bottomOpen ? (
          <section className="oi-island oi-bottom-island" aria-label="底部工具窗口">
            <BottomIsland />
          </section>
        ) : null}
      </div>

      <aside className="oi-stripe oi-stripe-right" aria-label="右侧工具窗口">
        <div className="oi-stripe-group">
          {RIGHT_STRIPE.slice(0, 1).map((r) => (
            <button
              key={r.id}
              className={`oi-stripe-btn ${rightActive(r.id) ? "is-active" : ""}`}
              title={r.title}
              aria-label={r.title}
              onClick={showNotices}
            >
              <Icon name={r.icon} size={20} />
              {unread > 0 ? <span className="oi-stripe-badge">{unread > 9 ? "9+" : unread}</span> : null}
            </button>
          ))}
          {RIGHT_STRIPE.slice(1, 2).map((r) => (
            <button
              key={r.id}
              className={`oi-stripe-btn ${rightActive(r.id) || rightActive("ai") ? "is-active" : ""}`}
              title={r.title}
              aria-label={r.title}
              onClick={() => showRight(r.id)}
            >
              <Icon name={r.icon} size={20} />
            </button>
          ))}
          {RIGHT_STRIPE.slice(2, 3).map((r) => (
            <button
              key={r.id}
              className={`oi-stripe-btn ${rightActive(r.id) ? "is-active" : ""}`}
              title={r.title}
              aria-label={r.title}
              onClick={() => showRight(r.id)}
            >
              <span className="oi-ai-circle" aria-hidden="true">
                <span />
              </span>
            </button>
          ))}
        </div>
      </aside>
    </div>
  );
}

function LeftHeader() {
  const s = useApp();
  const meta = LEFT_META[s.leftTool];
  const titleMenu = (e: React.MouseEvent<HTMLButtonElement>) => {
    const r = e.currentTarget.getBoundingClientRect();
    openMenu(
      r.left,
      r.bottom + 2,
      [
        { label: "项目", icon: "toolwindow-project", shortcut: "Ctrl+P", checked: s.leftTool === "project", action: () => showLeft("project") },
        { label: "版本控制", icon: "toolwindow-commit", checked: s.leftTool === "git", action: () => showLeft("git") },
        { label: "结构", icon: "toolwindow-structure", checked: s.leftTool === "structure", action: () => showLeft("structure") },
        { label: "搜索", icon: "toolwindow-find", shortcut: "Ctrl+F", checked: s.leftTool === "search", action: () => showLeft("search") },
      ],
      210,
    );
  };

  return (
    <div className="oi-island-header">
      <button className="oi-island-title-btn" title={`${meta.title} 工具窗口`} onClick={titleMenu}>
        <span>{meta.title}</span>
        <Icon name="chevron-down" size={14} className="oi-title-chevron" />
      </button>
      <div className="oi-island-actions">
        {s.leftTool === "project" && s.project ? (
          <>
            <button className="oi-icon-btn" title="新建文件" onClick={() => newFileIn(s.project!.root)}>
              <Icon name="file-new" size={16} />
            </button>
            <button className="oi-icon-btn" title="全部展开" onClick={expandAll}>
              <Icon name="expand-all" size={16} />
            </button>
            <button className="oi-icon-btn" title="全部折叠" onClick={collapseAll}>
              <Icon name="collapse-all" size={16} />
            </button>
            <button className="oi-icon-btn" title="刷新" onClick={() => void refreshTree()}>
              <Icon name="refresh" size={16} />
            </button>
          </>
        ) : null}
        {s.leftTool === "git" ? (
          <button className="oi-icon-btn" title="刷新" onClick={() => void refreshGit()}>
            <Icon name="refresh" size={16} />
          </button>
        ) : null}
        <button className="oi-icon-btn" title="隐藏" onClick={toggleLeft}>
          <Icon name="hide" size={16} />
        </button>
      </div>
    </div>
  );
}

function Resizer({ which }: { which: "left" | "right" | "bottom" }) {
  const onPointerDown = (e: ReactPointerEvent<HTMLDivElement>) => {
    e.preventDefault();
    const s = getState();
    const startX = e.clientX;
    const startY = e.clientY;
    const startVal = which === "left" ? s.leftSize : which === "right" ? s.rightSize : s.bottomSize;

    const move = (ev: PointerEvent) => {
      if (which === "bottom") setResizer("bottom", startVal - (ev.clientY - startY));
      else if (which === "left") setResizer("left", startVal + (ev.clientX - startX));
      else setResizer("right", startVal - (ev.clientX - startX));
    };
    const up = () => {
      window.removeEventListener("pointermove", move);
      window.removeEventListener("pointerup", up);
      window.removeEventListener("pointercancel", up);
      document.body.classList.remove("is-resizing");
      document.body.style.cursor = "";
    };
    document.body.classList.add("is-resizing");
    document.body.style.cursor = which === "bottom" ? "row-resize" : "col-resize";
    window.addEventListener("pointermove", move);
    window.addEventListener("pointerup", up);
    window.addEventListener("pointercancel", up);
  };

  if (which === "bottom") {
    return (
      <div
        className="oi-resizer is-h"
        role="separator"
        aria-orientation="horizontal"
        onPointerDown={onPointerDown}
      />
    );
  }

  return (
    <div
      className={`oi-resizer is-v ${which === "left" ? "is-left" : "is-right"}`}
      role="separator"
      aria-orientation="vertical"
      onPointerDown={onPointerDown}
    />
  );
}
