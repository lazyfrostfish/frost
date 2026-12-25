import { useEffect, useMemo, useRef, useState } from "react";
import { closeDialog, createProject } from "../actions";
import { Service } from "../mygo";
import { setState, useApp, type DialogState } from "../store";
import { GENERATORS, generatorById } from "./generators";
import { Icon } from "./Icon";

export function DialogLayer() {
  const dialog = useApp().dialog;
  if (!dialog) return null;
  return (
    <div className="dialog-backdrop" onPointerDown={(e) => { if (e.target === e.currentTarget) closeDialog(); }}>
      {dialog.kind === "input" ? <InputDialog dialog={dialog} /> : null}
      {dialog.kind === "confirm" ? <ConfirmDialog dialog={dialog} /> : null}
      {dialog.kind === "about" ? <AboutDialog /> : null}
      {dialog.kind === "newProject" ? <NewProjectDialog /> : null}
    </div>
  );
}

function InputDialog({ dialog }: { dialog: Extract<DialogState, { kind: "input" }> }) {
  const [value, setValue] = useState(dialog.value);
  const ref = useRef<HTMLInputElement>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    const id = window.setTimeout(() => {
      ref.current?.focus();
      ref.current?.select();
    }, 0);
    return () => window.clearTimeout(id);
  }, []);

  const submit = async () => {
    const v = value.trim();
    if (!v || busy) return;
    setBusy(true);
    try {
      await dialog.onSubmit(v);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="dialog" role="dialog" aria-modal="true" aria-label={dialog.title}>
      <div className="dialog-title">{dialog.title}</div>
      <div className="dialog-body">
        <label className="dialog-label">
          <span>{dialog.label}</span>
          <input
            ref={ref}
            className="text-field dialog-field"
            value={value}
            spellCheck={false}
            onChange={(e) => setValue(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                e.preventDefault();
                void submit();
              }
            }}
          />
        </label>
      </div>
      <div className="dialog-actions">
        <button className="btn" onClick={closeDialog}>
          Cancel
        </button>
        <button className="btn btn-primary" disabled={!value.trim() || busy} onClick={() => void submit()}>
          {dialog.confirm}
        </button>
      </div>
    </div>
  );
}

function NewProjectDialog() {
  const s = useApp();
  const [generator, setGenerator] = useState("empty");
  const [query, setQuery] = useState("");
  const [name, setName] = useState("untitled");
  const [parent, setParent] = useState(() => s.home || s.project?.root || "");
  const [gitInit, setGitInit] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const nameRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    const id = window.setTimeout(() => {
      nameRef.current?.focus();
      nameRef.current?.select();
    }, 0);
    return () => window.clearTimeout(id);
  }, []);

  const q = query.trim().toLowerCase();
  const groups = useMemo(
    () =>
      GENERATORS.map((g) => ({
        label: g.label,
        items: q ? g.items.filter((i) => i.label.toLowerCase().includes(q)) : g.items,
      })).filter((g) => g.items.length > 0),
    [q],
  );
  const current = generatorById(generator);
  const separator = parent.includes("\\") || /^[A-Za-z]:/.test(parent) ? "\\" : "/";
  const target = !parent ? name.trim() : `${parent.replace(/[\/]+$/, "")}${separator}${name.trim()}`;

  const browse = async () => {
    try {
      const picked = await Service.pickProject();
      if (picked) setParent(picked);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  const create = async () => {
    const clean = name.trim();
    if (!clean || !parent.trim() || busy) return;
    setBusy(true);
    setError("");
    try {
      await createProject(parent.trim(), clean, gitInit);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const canCreate = !!name.trim() && !!parent.trim() && !/[\/:*?"<>|]/.test(name.trim());

  return (
    <div
      className="np-dialog"
      role="dialog"
      aria-modal="true"
      aria-label="新建项目"
      onKeyDown={(e) => {
        if (e.key === "Enter" && !e.shiftKey && canCreate && !busy) {
          e.preventDefault();
          void create();
        }
      }}
    >
      <div className="np-head">
        <span className="np-title">新建项目</span>
        <button className="oi-icon-btn np-close" title="关闭" onClick={closeDialog}>
          <Icon name="close" size={14} />
        </button>
      </div>
      <div className="np-body">
        <div className="np-side">
          <div className="np-search">
            <Icon name="search" size={14} className="np-search-icon" />
            <input
              className="np-search-input"
              value={query}
              placeholder="搜索"
              aria-label="搜索项目类型"
              spellCheck={false}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
          <div className="np-list">
            {groups.map((g) => (
              <div className="np-group" key={g.label}>
                <div className="np-group-label">{g.label}</div>
                {g.items.map((it) => (
                  <button
                    key={it.id}
                    className={`np-item ${generator === it.id ? "is-selected" : ""}`}
                    onClick={() => setGenerator(it.id)}
                  >
                    <Icon name={it.icon} size={16} />
                    <span className="np-item-label">{it.label}</span>
                  </button>
                ))}
              </div>
            ))}
            {groups.length === 0 ? <div className="np-nomatch">没有匹配的项目类型</div> : null}
          </div>
        </div>
        <div className="np-main">
          <div className="np-heading">{current.label}</div>
          <p className="np-hint">{current.hint}</p>
          <label className="np-field">
            <span className="np-field-label">名称:</span>
            <input
              ref={nameRef}
              className="np-input"
              value={name}
              spellCheck={false}
              onChange={(e) => setName(e.target.value)}
            />
          </label>
          <label className="np-field">
            <span className="np-field-label">位置:</span>
            <span className="np-path">
              <input
                className="np-input"
                value={parent}
                spellCheck={false}
                onChange={(e) => setParent(e.target.value)}
              />
              <button className="np-browse" title="选择位置…" onClick={() => void browse()}>
                <Icon name="folder-open" size={14} />
              </button>
            </span>
          </label>
          <div className="np-target">项目将创建在: {target}</div>
          <label className="np-check">
            <input type="checkbox" checked={gitInit} onChange={(e) => setGitInit(e.target.checked)} />
            <span className={`oi-check-box ${gitInit ? "is-on" : ""}`} aria-hidden="true">
              {gitInit ? <Icon name="check" size={12} /> : null}
            </span>
            <span className="np-check-label">创建 Git 仓库</span>
          </label>
          <div className="np-footer">
            {error ? <span className="np-error">{error}</span> : null}
            <button className="btn btn-primary np-create" disabled={!canCreate || busy} onClick={() => void create()}>
              {busy ? "正在创建…" : "创建"}
            </button>
            <button className="btn" onClick={closeDialog}>
              取消
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}

function ConfirmDialog({ dialog }: { dialog: Extract<DialogState, { kind: "confirm" }> }) {
  const [busy, setBusy] = useState(false);
  const confirm = async () => {
    if (busy) return;
    setBusy(true);
    try {
      await dialog.onConfirm();
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="dialog" role="dialog" aria-modal="true" aria-label={dialog.title}>
      <div className="dialog-title">{dialog.title}</div>
      <div className="dialog-body">
        <p className="dialog-message">{dialog.message}</p>
      </div>
      <div className="dialog-actions">
        <button className="btn" onClick={closeDialog}>
          Cancel
        </button>
        <button className={`btn ${dialog.danger ? "btn-danger" : "btn-primary"}`} disabled={busy} onClick={() => void confirm()}>
          {dialog.confirm}
        </button>
      </div>
    </div>
  );
}

function AboutDialog() {
  const s = useApp();
  return (
    <div className="dialog dialog-about" role="dialog" aria-modal="true" aria-label="About Orbit">
      <div className="dialog-title">About Orbit</div>
      <div className="dialog-body about-body">
        <span className="about-logo oi-orbit-logo" aria-hidden="true"><img src={new URL("../icons/orbit-mark.svg", import.meta.url).href} alt="" /></span>
        <div>
          <div className="about-name">Orbit</div>
          <div className="about-version">Version {s.version}</div>
        </div>
        <p className="dialog-message">
          A lightweight IDE with a JetBrains-style workbench. Built with mygo and React.
        </p>
        <p className="dialog-message about-platform">Platform: {s.platform}</p>
      </div>
      <div className="dialog-actions">
        <button className="btn btn-primary" onClick={closeDialog}>
          <>OK</>
        </button>
      </div>
    </div>
  );
}

export function openAbout(): void {
  setState({ dialog: { kind: "about" } });
}

export { Icon };
