import { useEffect, useMemo, useRef } from "react";
import { openAtLine, runSearch, setSearchQuery, toggleSearchCase } from "../actions";
import { useApp } from "../store";
import { Icon } from "../ui/Icon";

export function SearchView() {
  const s = useApp();
  const inputRef = useRef<HTMLInputElement>(null);
  const { query, caseSensitive, results, loading, active } = s.search;

  useEffect(() => {
    const id = window.setTimeout(() => inputRef.current?.focus(), 0);
    return () => window.clearTimeout(id);
  }, []);

  useEffect(() => {
    const id = window.setTimeout(() => {
      void runSearch(query);
    }, 250);
    return () => window.clearTimeout(id);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [query, caseSensitive]);

  const grouped = useMemo(() => {
    const map = new Map<string, typeof results>();
    for (const r of results) {
      const list = map.get(r.rel);
      if (list) list.push(r);
      else map.set(r.rel, [r]);
    }
    return Array.from(map.entries());
  }, [results]);

  return (
    <div className="sv-root">
      <div className="sv-field-row">
        <label className="sv-field">
          <Icon name="search" size={14} />
          <input
            ref={inputRef}
            className="sv-input"
            placeholder="在项目中搜索"
            value={query}
            spellCheck={false}
            onChange={(e) => setSearchQuery(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") void runSearch(query);
              if (e.key === "Escape") setSearchQuery("");
            }}
          />
        </label>
        <button
          className={`icon-btn ${caseSensitive ? "is-active" : ""}`}
          title="区分大小写"
          onClick={toggleSearchCase}
        >
          <span className="sv-case">Aa</span>
        </button>
      </div>

      <div className="sv-summary">
        {loading ? (
          <span>正在搜索…</span>
        ) : query.trim() ? (
          <span>
            {grouped.length} 个文件中共 {results.length} 处匹配
          </span>
        ) : (
          <span className="sv-hint">输入内容以搜索文件</span>
        )}
      </div>

      <div className="sv-results">
        {grouped.map(([rel, hits]) => (
          <div key={rel} className="sv-file">
            <div className="sv-file-head">
              <Icon name="file" size={16} />
              <span className="sv-file-name">{rel}</span>
              <span className="sv-file-count">{hits.length}</span>
            </div>
            {hits.map((h, i) => {
              const idx = results.indexOf(h);
              const before = h.text.slice(0, h.matchStart);
              const match = h.text.slice(h.matchStart, h.matchEnd);
              const after = h.text.slice(h.matchEnd);
              return (
                <button
                  key={`${h.path}:${h.line}:${i}`}
                  className={`sv-hit ${idx === active ? "is-active" : ""}`}
                  title={`${rel}:${h.line}`}
                  onClick={() => void openAtLine(h.path, h.line)}
                >
                  <span className="sv-hit-line">{h.line}</span>
                  <span className="sv-hit-text">
                    {before}
                    <mark className="sv-mark">{match}</mark>
                    {after}
                  </span>
                </button>
              );
            })}
          </div>
        ))}
        {!loading && query.trim() && results.length === 0 ? (
          <div className="sv-empty">没有匹配项</div>
        ) : null}
      </div>
    </div>
  );
}
