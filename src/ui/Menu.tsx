import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { closeMenu } from "../actions";
import { useApp, type MenuEntry } from "../store";
import { Icon } from "./Icon";

export function MenuLayer() {
  const menu = useApp().menu;
  useEffect(() => {
    if (!menu) return;
    const down = (e: PointerEvent) => {
      const t = e.target as HTMLElement | null;
      if (t && t.closest("[data-menu-root]")) return;
      closeMenu();
    };
    window.addEventListener("pointerdown", down, true);
    window.addEventListener("resize", closeMenu);
    window.addEventListener("blur", closeMenu);
    return () => {
      window.removeEventListener("pointerdown", down, true);
      window.removeEventListener("resize", closeMenu);
      window.removeEventListener("blur", closeMenu);
    };
  }, [menu]);
  if (!menu) return null;
  return <MenuPanel x={menu.x} y={menu.y} items={menu.items} minWidth={menu.minWidth} />;
}

function MenuPanel({ x, y, items, minWidth }: { x: number; y: number; items: MenuEntry[]; minWidth?: number }) {
  const ref = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState({ left: x, top: y });
  const maxHeight = Math.max(180, window.innerHeight - y - 6);

  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    const r = el.getBoundingClientRect();
    setPos({
      left: Math.max(4, Math.min(x, window.innerWidth - r.width - 4)),
      top: Math.max(4, Math.min(y, window.innerHeight - r.height - 4)),
    });
  }, [x, y, items, maxHeight]);

  return (
    <div
      ref={ref}
      className="menu"
      data-menu-root="true"
      role="menu"
      style={{ left: pos.left, top: pos.top, minWidth, maxHeight }}
      onContextMenu={(e) => e.preventDefault()}
      onPointerDown={(e) => e.stopPropagation()}
    >
      <MenuItems items={items} />
    </div>
  );
}

function MenuItems({ items }: { items: MenuEntry[] }) {
  const [open, setOpen] = useState<number | null>(null);
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const itemRefs = useRef<Record<number, HTMLDivElement | null>>({});

  return (
    <>
      {items.map((it, i) => {
        if (it.separator) return <div key={i} className="menu-sep" role="separator" />;
        const hasSub = !!it.children && it.children.length > 0;
        return (
          <div
            key={i}
            ref={(el) => {
              itemRefs.current[i] = el;
            }}
            role="menuitem"
            aria-disabled={it.disabled || undefined}
            className={`menu-item ${it.disabled ? "is-disabled" : ""} ${open === i ? "is-open" : ""}`}
            onPointerEnter={() => {
              if (it.disabled) {
                setOpen(null);
                return;
              }
              if (hasSub) {
                setOpen(i);
                setAnchor(itemRefs.current[i]);
              } else {
                setOpen(null);
              }
            }}
            onClick={(e) => {
              e.stopPropagation();
              if (it.disabled) return;
              if (hasSub) {
                setOpen(i);
                setAnchor(itemRefs.current[i]);
                return;
              }
              closeMenu();
              it.action?.();
            }}
          >
            <span className="menu-icon">
              {it.checked ? <Icon name="check" size={16} /> : it.icon ? <Icon name={it.icon} size={16} /> : null}
            </span>
            <span className="menu-label">{it.label}</span>
            {it.shortcut ? <span className="menu-shortcut">{it.shortcut}</span> : null}
            {hasSub ? <Icon name="chevron-right" size={16} className="menu-chevron" /> : null}
          </div>
        );
      })}
      {open !== null && anchor && items[open]?.children ? (
        <SubMenu anchor={anchor} items={items[open].children!} onCloseAll={() => setOpen(null)} />
      ) : null}
    </>
  );
}

function SubMenu({ anchor, items }: { anchor: HTMLElement; items: MenuEntry[]; onCloseAll: () => void }) {
  const ref = useRef<HTMLDivElement>(null);
  const [pos, setPos] = useState<{ left: number; top: number } | null>(null);

  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return;
    const ar = anchor.getBoundingClientRect();
    const r = el.getBoundingClientRect();
    let left = ar.right - 2;
    if (left + r.width > window.innerWidth - 4) left = Math.max(4, ar.left - r.width + 2);
    let top = ar.top - 4;
    if (top + r.height > window.innerHeight - 4) top = Math.max(4, window.innerHeight - r.height - 4);
    setPos({ left, top });
  }, [anchor, items]);

  return createPortal(
    <div
      ref={ref}
      className="menu menu-sub"
      data-menu-root="true"
      role="menu"
      style={{ left: pos?.left ?? 0, top: pos?.top ?? 0, visibility: pos ? "visible" : "hidden", maxHeight: window.innerHeight - 8 }}
      onContextMenu={(e) => e.preventDefault()}
      onPointerDown={(e) => e.stopPropagation()}
    >
      <MenuItems items={items} />
    </div>,
    document.body,
  );
}
