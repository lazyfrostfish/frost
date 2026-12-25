import { useEffect, useMemo, useRef, useState, type KeyboardEvent as ReactKeyboardEvent } from "react";
import {
  activateTab,
  dirOf,
  requestCloseTab,
  setTabCursor,
  toast,
  updateTabText,
} from "../actions";
import { useApp, type Tab } from "../store";
import { Icon } from "../ui/Icon";
import { escapeHtml, highlight } from "../ui/highlight";
import { fileIconName } from "../ui/fileIcon";
import { langCode } from "../ui/util";

const LH = 22;
const PAD_Y = 6;

const SYM_RE =
  /^\s*(?:export\s+)?(?:default\s+)?(?:pub(?:\([^)]*\))?\s+)?(?:public|private|protected|static|final|abstract|async|unsafe|data|open|sealed|inner\s+)?(?:func|fn|def|function|class|struct|impl|interface|trait|enum|type|mod|module|object|record)\s+(?:<[^>]*>\s*)?(?:\([^)]*\)\s*)?([A-Za-z_$][\w$]*)/;
const ARROW_RE = /^\s*(?:export\s+)?(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*(?::[^=]+)?=\s*(?:async\s*)?(?:\([^)]*\)|[A-Za-z_$][\w$]*)\s*=>/;
const MD_RE = /^\s{0,3}#{1,6}\s+(.+?)\s*#*\s*$/;

function enclosingSymbol(lines: string[], cursorLine: number, lang: string): string {
  const c = langCode(lang);
  for (let i = Math.min(lines.length, cursorLine) - 1; i >= 0; i--) {
    const line = lines[i];
    if (c === "md") {
      const m = line.match(MD_RE);
      if (m) return m[1];
      continue;
    }
    const m = line.match(SYM_RE);
    if (m) return m[1];
    const a = line.match(ARROW_RE);
    if (a) return a[1];
  }
  return "";
}

export function EditorArea() {
  const s = useApp();
  const active = s.tabs[s.activeTab];
  const hasTabs = s.tabs.length > 0;

  return (
    <section className="oi-island oi-editor-island" aria-label="编辑器">
      {hasTabs ? (
        <>
          <div className="oi-ed-tabs">
            <div className="oi-ed-tab-scroll" role="tablist">
              {s.tabs.map((t, i) => (
                <TabItem key={t.path} tab={t} index={i} active={i === s.activeTab} />
              ))}
            </div>
            <div className="oi-ed-tabs-actions">
              {active && active.issues.length > 0 ? (
                <button
                  className="oi-icon-btn"
                  title={`${active.issues.length} 个问题`}
                  onClick={() => toast(`${active.name} 中有 ${active.issues.length} 个问题`)}
                >
                  <Icon name="warning" size={16} />
                  <span className="oi-ed-issues-count">{active.issues.length}</span>
                </button>
              ) : null}
              <button className="oi-icon-btn" title="向右拆分" onClick={() => toast("暂不支持拆分编辑器")}>
                <Icon name="split" size={16} />
              </button>
              <button className="oi-icon-btn" title="更多操作" onClick={() => toast("暂无更多编辑器操作")}>
                <Icon name="more" size={16} />
              </button>
            </div>
          </div>
          {active ? <CodeEditor key={active.path} tab={active} index={s.activeTab} /> : null}
        </>
      ) : (
        <EmptyEditor />
      )}
    </section>
  );
}

function TabItem({ tab, index, active }: { tab: Tab; index: number; active: boolean }) {
  return (
    <div
      role="tab"
      aria-selected={active}
      className={`oi-ed-tab ${active ? "is-active" : ""} ${tab.dirty ? "is-dirty" : ""}`}
      title={tab.path}
      onClick={() => activateTab(index)}
      onMouseDown={(e) => {
        if (e.button === 1) {
          e.preventDefault();
          requestCloseTab(index);
        }
      }}
    >
      <Icon name={fileIconName(tab.name)} size={16} />
      <span className="oi-ed-tab-name">{tab.name}</span>
      <button
        className="oi-ed-tab-close"
        title="关闭"
        onClick={(e) => {
          e.stopPropagation();
          requestCloseTab(index);
        }}
      >
        <Icon name="close" size={12} />
      </button>
    </div>
  );
}

function EmptyEditor() {
  const s = useApp();
  return (
    <div className="oi-ed-empty">
      <div className="oi-ed-empty-inner">
        <div className="oi-ed-empty-title">打开文件以开始编辑</div>
        <ul className="oi-ed-hints">
          <li className="oi-ed-hint">
            <span className="oi-ed-keys">Ctrl+P</span>
            <span>项目视图</span>
          </li>
          <li className="oi-ed-hint">
            <span className="oi-ed-keys">Ctrl+F</span>
            <span>在项目中搜索</span>
          </li>
          <li className="oi-ed-hint">
            <span className="oi-ed-keys">Ctrl+O</span>
            <span>打开项目</span>
          </li>
          <li className="oi-ed-hint">
            <span className="oi-ed-keys">Ctrl+`</span>
            <span>切换终端</span>
          </li>
        </ul>
        <div className="oi-ed-empty-sub">
          {s.project ? `${s.project.name} — 在“项目”工具窗口中双击文件` : ""}
        </div>
      </div>
    </div>
  );
}

function CodeEditor({ tab, index }: { tab: Tab; index: number }) {
  const s = useApp();
  const taRef = useRef<HTMLTextAreaElement>(null);
  const [scroll, setScroll] = useState({ top: 0, left: 0 });
  const text = tab.text;
  const html = useMemo(() => highlight(text, tab.lang), [text, tab.lang]);
  const lines = useMemo(() => text.split("\n"), [text]);
  const lineCount = lines.length;
  const cursorLine = Math.max(1, Math.min(lineCount, tab.cursor.line));
  const symbol = useMemo(() => enclosingSymbol(lines, cursorLine, tab.lang), [lines, cursorLine, tab.lang]);

  const updateCursor = () => {
    const ta = taRef.current;
    if (!ta) return;
    const pos = ta.selectionStart ?? 0;
    const before = text.slice(0, pos);
    const ls = before.split("\n");
    setTabCursor(index, ls.length, ls[ls.length - 1].length + 1);
  };

  // Reveal a specific line after "go to problem" / "go to line" navigation.
  useEffect(() => {
    const g = s.gotoLine;
    if (!g || g.path !== tab.path) return;
    const ta = taRef.current;
    if (!ta) return;
    const all = text.split("\n");
    const line = Math.max(1, Math.min(all.length, g.line));
    let pos = 0;
    for (let i = 0; i < line - 1; i++) pos += all[i].length + 1;
    ta.focus();
    ta.setSelectionRange(pos, pos);
    ta.scrollTop = Math.max(0, (line - 1) * LH + PAD_Y - 120);
    setScroll({ top: ta.scrollTop, left: ta.scrollLeft });
    const before = text.slice(0, pos).split("\n");
    setTabCursor(index, before.length, before[before.length - 1].length + 1);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [s.gotoLine?.tick, tab.path]);

  const onKeyDown = (e: ReactKeyboardEvent<HTMLTextAreaElement>) => {
    const ta = e.currentTarget;
    if (e.key === "Tab" && !e.ctrlKey && !e.altKey && !e.metaKey) {
      e.preventDefault();
      const start = ta.selectionStart;
      const end = ta.selectionEnd;
      const insert = langCode(tab.lang) === "go" ? "\t" : "  ";
      const next = text.slice(0, start) + insert + text.slice(end);
      updateTabText(index, next);
      requestAnimationFrame(() => {
        const t = taRef.current;
        if (!t) return;
        t.selectionStart = t.selectionEnd = start + insert.length;
        updateCursor();
      });
      return;
    }
    if (e.key === "Enter" && !e.altKey) {
      e.preventDefault();
      const start = ta.selectionStart;
      const end = ta.selectionEnd;
      const lineStart = text.lastIndexOf("\n", start - 1) + 1;
      const lineText = text.slice(lineStart, start);
      const indent = /^[ \t]*/.exec(lineText)?.[0] ?? "";
      const extra = /[{\[(]\s*$/.test(lineText) ? (langCode(tab.lang) === "go" ? "\t" : "  ") : "";
      const insert = "\n" + indent + extra;
      const next = text.slice(0, start) + insert + text.slice(end);
      updateTabText(index, next);
      requestAnimationFrame(() => {
        const t = taRef.current;
        if (!t) return;
        const p = start + insert.length;
        t.selectionStart = t.selectionEnd = p;
        updateCursor();
      });
    }
  };

  const gutterWidth = Math.max(2, String(lineCount).length) * 8 + 34;
  const currentTop = PAD_Y + (cursorLine - 1) * LH - scroll.top;

  return (
    <div className="oi-ed-wrap">
      <div className="oi-ed-body">
        <div
          className="oi-ed-current-line"
          aria-hidden="true"
          style={{ top: currentTop, height: LH }}
        />
        <div className="oi-ed-gutter" style={{ width: gutterWidth }} aria-hidden="true">
          <div className="oi-ed-gutter-inner" style={{ transform: `translateY(${-scroll.top}px)` }}>
            {Array.from({ length: lineCount }, (_, i) => (
              <div key={i} className={`oi-ed-line-num ${i + 1 === cursorLine ? "is-current" : ""}`}>
                {i + 1}
              </div>
            ))}
          </div>
        </div>
        <div className="oi-ed-code">
          <pre
            className="oi-ed-pre"
            aria-hidden="true"
            style={{ transform: `translate(${-scroll.left}px, ${-scroll.top}px)` }}
          >
            <code dangerouslySetInnerHTML={{ __html: html + "\n" }} />
          </pre>
          <textarea
            ref={taRef}
            className="oi-ed-input"
            value={text}
            spellCheck={false}
            autoCapitalize="off"
            autoCorrect="off"
            wrap="off"
            onChange={(e) => {
              updateTabText(index, e.target.value);
              requestAnimationFrame(updateCursor);
            }}
            onScroll={(e) => {
              const t = e.currentTarget;
              setScroll({ top: t.scrollTop, left: t.scrollLeft });
            }}
            onKeyDown={onKeyDown}
            onKeyUp={updateCursor}
            onClick={updateCursor}
            onSelect={updateCursor}
          />
        </div>
        {symbol ? (
          <div className="oi-ed-symbol-chip" aria-hidden="true">
            {symbol}
          </div>
        ) : null}
      </div>
    </div>
  );
}

export { dirOf, escapeHtml };
