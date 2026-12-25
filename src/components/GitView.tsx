import { labelForStatus } from "./treeUtil";
import { openAtLine, refreshGit } from "../actions";
import { useApp } from "../store";
import { Icon } from "../ui/Icon";
import { fileIconName } from "../ui/fileIcon";

export function GitView() {
  const s = useApp();
  const git = s.git;

  if (!git || !git.isGit) {
    return (
      <div className="gv-root">
        <div className="gv-empty">
          <Icon name="branch" size={24} />
          <div>不是 Git 仓库</div>
          <div className="gv-empty-sub">当前项目未启用版本控制。</div>
        </div>
      </div>
    );
  }

  return (
    <div className="gv-root">
      <div className="gv-head">
        <Icon name="branch" size={16} />
        <span className="gv-branch">{git.branch || "HEAD"}</span>
        <span className="gv-count">{git.changed.length} 个更改</span>
        <button className="icon-btn" title="刷新" onClick={() => void refreshGit()}>
          <Icon name="refresh" size={16} />
        </button>
      </div>
      {git.changed.length === 0 ? (
        <div className="gv-empty">
          <div>工作区中没有更改</div>
        </div>
      ) : (
        <div className="gv-list">
          {git.changed.map((f) => (
            <button
              key={f.path}
              className="gv-row"
              title={f.path}
              onClick={() => void openAtLine(f.path, 1)}
            >
              <Icon name={fileIconName(f.rel)} size={16} />
              <span className="gv-rel">{f.rel}</span>
              <span className="gv-status" title={`Status: ${f.status}`}>
                {labelForStatus(f.status)}
              </span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
