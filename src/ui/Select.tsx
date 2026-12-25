import { useEffect, useRef, useState } from "react";
import { Icon } from "./Icon";

export interface SelectOption {
  value: string;
  label: string;
  icon?: string;
}

/** A themed dropdown: the native <select> popup cannot be styled. */
export function Select({
  value,
  options,
  onChange,
  disabled,
  width,
  ariaLabel,
}: {
  value: string;
  options: SelectOption[];
  onChange: (v: string) => void;
  disabled?: boolean;
  width?: number;
  ariaLabel?: string;
}) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLSpanElement | null>(null);

  useEffect(() => {
    if (!open) return;
    const onDown = (e: PointerEvent) => {
      if (!ref.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        setOpen(false);
      }
    };
    document.addEventListener("pointerdown", onDown, true);
    document.addEventListener("keydown", onKey, true);
    return () => {
      document.removeEventListener("pointerdown", onDown, true);
      document.removeEventListener("keydown", onKey, true);
    };
  }, [open]);

  const current = options.find((o) => o.value === value) ?? options[0];

  return (
    <span className={`oi-sel ${disabled ? "is-disabled" : ""}`} style={width ? { width } : undefined} ref={ref}>
      <button
        type="button"
        className={`oi-sel-btn ${open ? "is-open" : ""}`}
        disabled={disabled}
        aria-haspopup="listbox"
        aria-expanded={open}
        aria-label={ariaLabel}
        onClick={() => setOpen((v) => !v)}
      >
        {current?.icon ? <Icon name={current.icon} size={14} className="oi-sel-icon" /> : null}
        <span className="oi-sel-value">{current?.label ?? ""}</span>
        <Icon name="chevron-down" size={14} className="oi-sel-chevron" />
      </button>
      {open ? (
        <span className="oi-sel-pop" role="listbox">
          {options.map((o) => (
            <button
              type="button"
              key={o.value}
              role="option"
              aria-selected={o.value === value}
              className={`oi-sel-item ${o.value === value ? "is-selected" : ""}`}
              onClick={() => {
                setOpen(false);
                if (o.value !== value) onChange(o.value);
              }}
            >
              {o.icon ? <Icon name={o.icon} size={14} className="oi-sel-icon" /> : null}
              <span className="oi-sel-item-label">{o.label}</span>
              {o.value === value ? <Icon name="check" size={13} className="oi-sel-check" /> : null}
            </button>
          ))}
        </span>
      ) : null}
    </span>
  );
}
