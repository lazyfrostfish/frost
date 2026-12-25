import { useMemo, useState } from "react";
import {
  collapseAll,
  deleteEntry,
  newFileIn,
  newFolderIn,
  openAtLine,
  openFileTab,
  openMenu,
  refreshTree,
  renameEntry,
  selectTree,
  toggleDir,
} from "../actions";
import { useApp } from "../store";
import type { TreeEntry } from "../mygo";
import { Icon } from "../ui/Icon";
import { fileIconName, folderIconName } from "../ui/fileIcon";
import { projectColorStyle } from "../ui/util";
import { outline } from "./StructureView";
import { isInsideDir } from "./treeUtil";

const EXCLUDED = new Set(["node_modules", ".git", "dist", "build", "target", ".next", ".vs", "out", "vendor"]);

interface SpecialRow {
  key: string;
  label: string;
  icon: string;
  hint: string;
}

const SPECIAL_ROWS: SpecialRow[] = [
  { key: "external", label: "外部库", icon: "library-outline", hint: "未配置外部库" },
  { key: "scratches", label: "临时文件", icon: "file-new", hint: "暂无临时文件" },
  { key: "console", label: "数据库控制台", icon: "toolwindow-database", hint: "暂无数据库控制台" },
];

export function ProjectView() {
  const s = useApp();
  const [rootOpen, setRootOpen] = useState(true);
  const [special, setSpecial] = useState<Record<string, boolean>>({});
  if (!s.project) return null;

  const selectedDir = (): string => {
    if (!s.selected) return s.project!.root;
    const entry = findEntry(s.tree, s.selected);
    if (!entry) return s.project!.root;
    return entry.dir ? entry.path : parentDir(entry.path);
  };

  return (
    <div className="oi-pv" role="tree" aria-label="项目">
      <div className="oi-pv-head">
        <button
          className="oi-pv-head-main"
          title={s.project.root}
          aria-expanded={rootOpen}
          onClick={() => setRootOpen((v) => !v)}
        >
          <span className="oi-pv-monogram" style={projectColorStyle(s.project.name)}>
            {monogram(s.project.name)}
          </span>
          <span className="oi-pv-head-name">{s.project.name}</span>
          <Icon
            name={rootOpen ? "chevron-down" : "chevron-right"}
            size={14}
            className="oi-pv-head-chevron"
          />
        </button>
        <div className="oi-pv-head-actions">
          <button className="oi-icon-btn" title="新建文件" onClick={() => newFileIn(s.project!.root)}>
            <Icon name="file-new" size={15} />
          </button>
          <button className="oi-icon-btn" title="新建目录" onClick={() => newFolderIn(s.project!.root)}>
            <Icon name="plus" size={15} />
          </button>
          <button className="oi-icon-btn" title="刷新" onClick={() => void refreshTree()}>
            <Icon name="refresh" size={15} />
          </button>
          <button className="oi-icon-btn" title="全部折叠" onClick={collapseAll}>
            <Icon name="collapse-all" size={15} />
          </button>
        </div>
      </div>
      <div className="oi-pv-scroll">
        <div className="oi-pv-tree">
          {rootOpen ? (
            <div role="group">
              {s.tree.map((e) => (
                <TreeRow key={e.path} entry={e} depth={0} selectedDir={selectedDir} />
              ))}
              {s.tree.length === 0 ? <div className="oi-pv-empty">空项目</div> : null}
            </div>
          ) : null}
          {SPECIAL_ROWS.map((r) => {
            const open = !!special[r.key];
            return (
              <div key={r.key}>
                <div
                  className="oi-pv-row oi-pv-special"
                  role="treeitem"
                  aria-expanded={open}
                  onClick={() => setSpecial((v) => ({ ...v, [r.key]: !v[r.key] }))}
                >
                  <Icon name={open ? "chevron-down" : "chevron-right"} size={14} className="oi-pv-chevron" />
                  <Icon name={r.icon} size={16} />
                  <span className="oi-pv-name">{r.label}</span>
                </div>
                {open ? <div className="oi-pv-special-empty">{r.hint}</div> : null}
              </div>
            );
          })}
        </div>
      </div>
      <Outline />
    </div>
  );
}

function monogram(name: string): string {
  const parts = name.split(/[-_.\s]+/).filter(Boolean);
  if (parts.length === 0) return name.slice(0, 2).toUpperCase();
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[1][0]).toUpperCase();
}

function Outline() {
  const s = useApp();
  const [open, setOpen] = useState(true);
  const tab = s.activeTab >= 0 ? s.tabs[s.activeTab] : undefined;
  const symbols = useMemo(
    () => (tab ? outline(tab.text, tab.lang).slice(0, 300) : []),
    [tab?.path, tab?.text, tab?.lang],
  );

  return (
    <div className={`oi-outline ${open ? "" : "is-closed"}`}>
      <div className="oi-outline-head">
        <button className="oi-outline-toggle" aria-expanded={open} onClick={() => setOpen((v) => !v)}>
          <Icon name={open ? "chevron-down" : "chevron-right"} size={14} />
          <span>大纲</span>
        </button>
        <button
          className="oi-icon-btn"
          title="更多操作"
          onClick={(e) => {
            const r = e.currentTarget.getBoundingClientRect();
            openMenu(r.right - 196, r.bottom + 4, [
              { label: "排序方式", icon: "sort", disabled: true },
              { label: "全部折叠", icon: "collapse-all", disabled: true },
              { label: "全部展开", icon: "expand-all", disabled: true },
            ], 196);
          }}
        >
          <Icon name="more" size={14} />
        </button>
      </div>
      {open ? (
        <div className="oi-outline-list">
          {!tab ? (
            <div className="oi-outline-empty">打开文件以查看大纲</div>
          ) : symbols.length === 0 ? (
            <div className="oi-outline-empty">没有可显示的结构</div>
          ) : (
            symbols.map((sym) => (
              <button
                key={`${sym.line}:${sym.name}`}
                className="oi-outline-row"
                style={{ paddingLeft: 10 + sym.depth * 12 }}
                title={`${sym.name} — 第 ${sym.line} 行`}
                onClick={() => void openAtLine(tab.path, sym.line)}
              >
                <Icon name={sym.kind === "heading" ? "file-md" : "structure"} size={14} />
                <span className="oi-outline-name">{sym.name}</span>
                <span className="oi-outline-line">{sym.line}</span>
              </button>
            ))
          )}
        </div>
      ) : null}
    </div>
  );
}

function findEntry(entries: TreeEntry[], path: string): TreeEntry | null {
  for (const e of entries) {
    if (e.path === path) return e;
    if (e.children) {
      const hit = findEntry(e.children, path);
      if (hit) return hit;
    }
  }
  return null;
}

function parentDir(p: string): string {
  const i = Math.max(p.lastIndexOf("/"), p.lastIndexOf("\\"));
  return i > 0 ? p.slice(0, i) : p;
}

function TreeRow({
  entry,
  depth,
  selectedDir,
}: {
  entry: TreeEntry;
  depth: number;
  selectedDir: () => string;
}) {
  const s = useApp();
  const expanded = !!s.expanded[entry.path];
  const selected = s.selected === entry.path;
  const isDir = entry.dir || !!entry.children;
  const excluded = EXCLUDED.has(entry.name);

  const onClick = () => selectTree(entry.path);
  const onDoubleClick = () => {
    if (isDir) toggleDir(entry.path);
    else void openFileTab(entry.path);
  };

  const onContext = (e: React.MouseEvent) => {
    e.preventDefault();
    selectTree(entry.path);
    const dir = isDir ? entry.path : parentDir(entry.path);
    const isRoot = entry.path === s.project?.root;
    openMenu(
      e.clientX,
      e.clientY,
      [
        ...(!isDir
          ? [{ label: "打开", icon: "file", action: () => void openFileTab(entry.path) }]
          : []),
        { label: "新建文件…", icon: "file-new", action: () => newFileIn(dir) },
        { label: "新建目录…", icon: "plus", action: () => newFolderIn(dir) },
        { separator: true },
        { label: "重命名…", icon: "refresh", shortcut: "Shift+F6", disabled: isRoot, action: () => renameEntry(entry) },
        { label: "删除…", icon: "close", shortcut: "Delete", disabled: isRoot, action: () => deleteEntry(entry) },
        { separator: true },
        { label: "复制路径", icon: "file", action: () => void navigator.clipboard?.writeText(entry.path).catch(() => undefined) },
        { label: "在资源管理器中显示", icon: "folder", disabled: true },
      ],
      226,
    );
  };

  return (
    <div role="treeitem" aria-expanded={isDir ? expanded : undefined} aria-selected={selected}>
      <div
        className={`oi-pv-row ${selected ? "is-selected" : ""} ${excluded ? "is-excluded" : ""}`}
        title={entry.path}
        onClick={onClick}
        onDoubleClick={onDoubleClick}
        onContextMenu={onContext}
      >
        <span className="oi-pv-guides" aria-hidden="true">
          {Array.from({ length: depth }).map((_, i) => (
            <span className="oi-pv-guide" key={i} />
          ))}
        </span>
        {isDir ? (
          <button
            className="oi-pv-chevron-btn"
            tabIndex={-1}
            aria-label={expanded ? "折叠" : "展开"}
            onClick={(e) => {
              e.stopPropagation();
              toggleDir(entry.path);
            }}
          >
            <Icon name={expanded ? "chevron-down" : "chevron-right"} size={14} className="oi-pv-chevron" />
          </button>
        ) : (
          <span className="oi-pv-chevron-space" />
        )}
        <Icon
          name={isDir ? folderIconName(entry.name, expanded) : fileIconName(entry.name)}
          size={16}
        />
        <span className="oi-pv-name">{entry.name}</span>
        {!isDir && s.tabs.some((t) => t.path === entry.path) ? <span className="oi-pv-open-dot" /> : null}
      </div>
      {isDir && expanded && entry.children ? (
        <div role="group">
          {entry.children.map((c) => (
            <TreeRow key={c.path} entry={c} depth={depth + 1} selectedDir={selectedDir} />
          ))}
        </div>
      ) : null}
    </div>
  );
}

export { isInsideDir };
