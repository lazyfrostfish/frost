import { dirOf } from "../actions";
import { useApp } from "../store";
import { Icon } from "../ui/Icon";
import { fileIconName } from "../ui/fileIcon";
import { indentLabel } from "../ui/util";

export function StatusBar() {
  const s = useApp();
  const active = s.tabs[s.activeTab];
  const crumbs = active ? active.rel.split(/[\\/]/).filter(Boolean) : [];

  return (
    <footer className="oi-sb" aria-label="状态栏">
      <div className="oi-sb-left">
        {active ? (
          <>
            <span className="oi-sb-item oi-sb-crumb" title={s.project?.root ?? ""}>
              <Icon name="folder-source" size={15} />
              <span>{s.project?.name}</span>
            </span>
            {crumbs.map((c, i) => {
              const last = i === crumbs.length - 1;
              return (
                <span key={`${i}-${c}`} className={`oi-sb-item oi-sb-crumb ${last ? "is-file" : ""}`}>
                  <Icon name="chevron-right" size={12} className="oi-sb-sep" />
                  {last ? <Icon name={fileIconName(active.name)} size={14} /> : null}
                  <span>{c}</span>
                </span>
              );
            })}
          </>
        ) : (
          <span className="oi-sb-item" title={s.project?.root ?? ""}>
            <Icon name="folder-source" size={15} />
            <span>{s.project?.name}</span>
          </span>
        )}
      </div>

      <div className="oi-sb-spacer" />

      <div className="oi-sb-right">
        {s.problems.length > 0 ? (
          <span className="oi-sb-item" title="问题">
            <Icon name="error" size={14} />
            <span>{s.problems.length}</span>
          </span>
        ) : null}
        {active ? (
          <span className="oi-sb-item" title="光标位置">
            {active.cursor.line}:{active.cursor.col}
          </span>
        ) : null}
        <span className="oi-sb-item">LF</span>
        <span className="oi-sb-item">UTF-8</span>
        {active ? <span className="oi-sb-item">{indentLabel(active.lang)}</span> : null}
        <span className="oi-sb-item oi-sb-lock" title="只读状态">
          <Icon name="lock" size={14} />
        </span>
      </div>
    </footer>
  );
}

export { dirOf };
