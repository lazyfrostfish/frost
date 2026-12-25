import { useId, useMemo, type CSSProperties } from "react";
import { ICON_MAP } from "../icons/iconMap";
import styles from "./icons.module.css";

const RAW = import.meta.glob<string>(["../icons/expui/**/*.svg", "../icons/openidea/**/*.svg"], {
  query: "?raw",
  import: "default",
  eager: true,
});

function file(path: string, suffix = ""): string | undefined {
  if (path.startsWith("openidea/")) return RAW[`../icons/${path}${suffix}.svg`];
  return RAW[`../icons/expui/${path}${suffix}.svg`];
}

const MONO_LIGHT = "#6c707e";
const MONO_DARK = "#ced0d6";
const COLOR_RE = /#[0-9a-f]{3,8}\b/gi;

interface Prepared {
  viewBox: string;
  html: string;
  mono: boolean;
}

function parse(svg: string) {
  const open = svg.indexOf("<svg");
  const start = svg.indexOf(">", open) + 1;
  const end = svg.lastIndexOf("</svg>");
  const tag = svg.slice(open, start);
  const w = /\bwidth="([\d.]+)"/.exec(tag)?.[1] ?? "16";
  const h = /\bheight="([\d.]+)"/.exec(tag)?.[1] ?? w;
  const viewBox = /\bviewBox="([^"]+)"/.exec(tag)?.[1] ?? `0 0 ${w} ${h}`;
  const body = svg
    .slice(start, end)
    .replace(/<!--[\s\S]*?-->/g, "")
    .replace(/<(title|metadata)\b[\s\S]*?<\/\1>/g, "")
    .replace(/>\s+</g, "><")
    .replace(/\bid="([^"]+)"/g, 'id="__ID__$1"')
    .replace(/url\(#([^)]+)\)/g, "url(#__ID__$1)")
    .replace(/href="#([^"]+)"/g, 'href="#__ID__$1"')
    .trim();
  return { viewBox, body };
}

const colours = (s: string) => new Set((s.match(COLOR_RE) ?? []).map((c) => c.toLowerCase()));
const only = (set: Set<string>, c: string) => set.size > 0 && [...set].every((x) => x === c);

const cache = new Map<string, Prepared | null>();

function prepare(path: string, large: boolean): Prepared | null {
  const key = `${path}|${large ? 20 : 16}`;
  const cached = cache.get(key);
  if (cached !== undefined) return cached;
  const base = large && file(`${path}@20x20`) ? `${path}@20x20` : path;
  const light = file(base);
  const dark = file(base, "_dark");
  let out: Prepared | null = null;
  if (light || dark) {
    const l = light ? parse(light) : undefined;
    const d = dark ? parse(dark) : undefined;
    const chosen = d ?? l!;
    const mono =
      only(colours(l?.body ?? chosen.body), MONO_LIGHT) &&
      (!d || only(colours(d.body), MONO_DARK));
    out = {
      viewBox: chosen.viewBox,
      html: mono ? chosen.body.replace(COLOR_RE, "currentColor") : chosen.body,
      mono,
    };
  }
  cache.set(key, out);
  return out;
}

export function iconExists(name: string): boolean {
  return name in ICON_MAP;
}

export interface IconProps {
  name: string;
  size?: number;
  className?: string;
  style?: CSSProperties;
  title?: string;
}

export function Icon({ name, size = 16, className, style, title }: IconProps) {
  const uid = useId();
  const path = ICON_MAP[name];
  const p = useMemo(() => (path ? prepare(path, size >= 18) : null), [path, size]);
  if (!p) {
    // Unknown icon: a quiet placeholder so the layout does not shift.
    return <span className={className} style={{ width: size, height: size, display: "inline-block", ...style }} />;
  }
  const html = p.html.replace(/__ID__/g, `i${uid.replace(/[^a-zA-Z0-9_-]/g, "")}-`);
  return (
    <svg
      className={`${styles.icon} ${p.mono ? styles.mono : ""} ${className ?? ""}`}
      width={size}
      height={size}
      viewBox={p.viewBox}
      fill="none"
      aria-hidden={title ? undefined : true}
      role={title ? "img" : undefined}
      aria-label={title}
      style={style}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}
