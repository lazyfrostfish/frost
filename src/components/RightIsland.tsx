import { clearNotices, closeRight, dismissNotice, showRight, toast, toggleBottom, showLeft } from "../actions";
import { useApp, type Notice, type RightTool } from "../store";
import { Icon } from "../ui/Icon";

const TITLES: Record<RightTool, string> = {
  notifications: "通知",
  agents: "AI 助手",
  ai: "AI 助手",
  maven: "Maven",
  database: "数据库",
};

export function RightIsland() {
  const s = useApp();
  const title = TITLES[s.rightTool];
  return (
    <div className="oi-ri">
      <div className="oi-island-header">
        <span className="oi-island-title-plain">{title}</span>
        <div className="oi-island-actions">
          <button className="oi-icon-btn" title="隐藏" onClick={closeRight}>
            <Icon name="hide" size={16} />
          </button>
        </div>
      </div>
      <div className="oi-island-body">
        {s.rightTool === "agents" || s.rightTool === "ai" ? <AgentsPanel /> : null}
        {s.rightTool === "notifications" ? <NotificationsPanel /> : null}
        {s.rightTool === "maven" ? (
          <div className="oi-empty">
            <Icon name="toolwindow-maven" size={26} />
            <div className="oi-empty-title">没有 Maven 目标</div>
            <div className="oi-empty-sub">打开 pom.xml 项目以查看其生命周期。</div>
          </div>
        ) : null}
        {s.rightTool === "database" ? (
          <div className="oi-empty">
            <Icon name="toolwindow-database" size={26} />
            <div className="oi-empty-title">没有数据源</div>
            <div className="oi-empty-sub">连接数据库以浏览其结构。</div>
          </div>
        ) : null}
      </div>
    </div>
  );
}

const NOTICE_ICON: Record<Notice["severity"], string> = {
  error: "error",
  warning: "warning",
  success: "check",
  info: "info",
};

function NotificationsPanel() {
  const s = useApp();
  return (
    <div className="oi-notif">
      <div className="oi-notif-bar">
        <span className="oi-notif-timeline">时间线</span>
        <button className="oi-link" onClick={clearNotices} disabled={s.notices.length === 0}>
          全部清除
        </button>
      </div>
      {s.notices.length === 0 ? (
        <div className="oi-empty">
          <Icon name="toolwindow-notifications" size={26} />
          <div className="oi-empty-title">没有新通知</div>
          <div className="oi-empty-sub">构建、运行与工具窗口事件会显示在这里。</div>
        </div>
      ) : (
        <div className="oi-notif-list">
          {s.notices.map((n) => (
            <article className={`oi-notif-card is-${n.severity}`} key={n.id}>
              <Icon name={NOTICE_ICON[n.severity]} size={16} className="oi-notif-icon" />
              <div className="oi-notif-main">
                <div className="oi-notif-head">
                  <span className="oi-notif-title">{n.title}</span>
                  <span className="oi-notif-time">{n.time}</span>
                  <button className="oi-notif-x" title="关闭通知" onClick={() => dismissNotice(n.id)}>
                    <Icon name="close" size={12} />
                  </button>
                </div>
                {n.body ? <p className="oi-notif-body">{n.body}</p> : null}
                {n.source ? <div className="oi-notif-source">{n.source}</div> : null}
              </div>
            </article>
          ))}
        </div>
      )}
    </div>
  );
}

function AgentsPanel() {
  const prompts = [
    "解释选中的代码",
    "查找并修复当前文件中的问题",
    "为当前文件编写测试",
    "总结这个项目",
  ];
  return (
    <div className="oi-ri-agents">
      <div className="oi-ri-bubble">
        <Icon name="toolwindow-agents" size={16} className="oi-ri-spark" />
        <span>就当前项目提问。助手为预览版本，不会将提示发送到任何地方。</span>
      </div>
      <div className="oi-ri-prompts">
        {prompts.map((p) => (
          <button key={p} className="oi-ri-prompt" onClick={() => toast("此版本尚未连接 AI 助手")}>
            {p}
          </button>
        ))}
      </div>
      <div className="oi-ri-composer">
        <input className="oi-field-input" placeholder="向 AI 助手提问…" disabled />
        <button className="oi-btn-primary" disabled>
          发送
        </button>
      </div>
      <div className="oi-ri-quick">
        <button className="oi-ri-link" onClick={() => showLeft("structure")}>
          <Icon name="structure" size={14} />
          <span>查看代码结构</span>
        </button>
        <button className="oi-ri-link" onClick={() => toggleBottom("terminal")}>
          <Icon name="terminal" size={14} />
          <span>打开终端</span>
        </button>
      </div>
    </div>
  );
}
