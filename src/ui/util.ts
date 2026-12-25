import type { CSSProperties } from "react";

export function projectColorIndex(seed: string): number {
  let h = 0;
  for (let i = 0; i < seed.length; i++) h = (Math.imul(h, 31) + seed.charCodeAt(i)) >>> 0;
  return (h % 7) + 1;
}

export function projectColorStyle(seed: string): CSSProperties {
  const n = projectColorIndex(seed);
  return {
    "--project-color": `var(--project-color-${n})`,
    "--project-color-end": `var(--project-color-${n}-end)`,
  } as CSSProperties;
}

export function initials(name: string): string {
  const parts = name
    .replace(/[^a-zA-Z0-9]+/g, " ")
    .trim()
    .split(/\s+/)
    .filter(Boolean);
  if (parts.length === 0) return "?";
  if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
  return (parts[0][0] + parts[1][0]).toUpperCase();
}

/** Single-letter project badge shown on tiles and in the title bar (OpenIDEA style). */
export function projectLetter(name: string): string {
  const cleaned = name.replace(/[^a-zA-Z0-9\u4e00-\u9fff]+/g, "");
  if (!cleaned) return "?";
  return cleaned[0].toUpperCase();
}

/** Icon used in front of a run configuration label, following OpenIDEA's config kinds. */
export function runConfigIcon(kind: string): string {
  switch (kind) {
    case "go":
      return "file-go";
    case "npm":
      return "file-npm";
    case "maven":
      return "file-maven";
    case "gradle":
      return "file-gradle";
    case "cargo":
      return "file-cargo";
    default:
      return "toolwindow-run";
  }
}

export function formatWhen(iso: string): string {
  if (!iso) return "";
  const t = Date.parse(iso);
  if (Number.isNaN(t)) return iso;
  const diff = Date.now() - t;
  const min = Math.round(diff / 60000);
  if (min < 1) return "just now";
  if (min < 60) return `${min} min ago`;
  const hrs = Math.round(min / 60);
  if (hrs < 24) return `${hrs} h ago`;
  const days = Math.round(hrs / 24);
  if (days < 30) return `${days} d ago`;
  return new Date(t).toLocaleDateString();
}

const LANG_CODES: Record<string, string> = {
  "go module": "go",
  typescript: "ts",
  javascript: "js",
  markdown: "md",
  python: "py",
  rust: "rs",
  html: "html",
  css: "css",
  scss: "scss",
  json: "json",
  yaml: "yaml",
  xml: "xml",
  java: "java",
  kotlin: "kt",
  c: "c",
  "c++": "cpp",
  "shell script": "sh",
  powershell: "ps1",
  sql: "sql",
  "vim script": "vim",
  toml: "toml",
  properties: "ini",
  "plain text": "text",
};

/** Normalizes the language names reported by the Go backend to short codes. */
export function langCode(lang: string): string {
  const l = (lang || "").toLowerCase().trim();
  return LANG_CODES[l] ?? l;
}

export function languageLabel(lang: string): string {
  switch (langCode(lang)) {
    case "go":
      return "Go";
    case "ts":
    case "tsx":
      return "TypeScript";
    case "js":
    case "jsx":
      return "JavaScript";
    case "json":
    case "jsonc":
      return "JSON";
    case "md":
      return "Markdown";
    case "css":
      return "CSS";
    case "scss":
      return "SCSS";
    case "html":
    case "htm":
      return "HTML";
    case "yaml":
      return "YAML";
    case "xml":
      return "XML";
    case "py":
      return "Python";
    case "java":
      return "Java";
    case "kt":
      return "Kotlin";
    case "rs":
      return "Rust";
    case "c":
      return "C";
    case "cpp":
      return "C++";
    case "sh":
      return "Shell Script";
    case "ps1":
      return "PowerShell";
    case "sql":
      return "SQL";
    case "vim":
      return "Vim Script";
    case "toml":
      return "TOML";
    case "ini":
      return "Properties";
    default:
      return "Plain Text";
  }
}

export function indentLabel(lang: string): string {
  const c = langCode(lang);
  if (c === "go") return "制表符";
  if (c === "json" || c === "yaml" || c === "md" || c === "html" || c === "css" || c === "scss") return "2 个空格";
  return "4 个空格";
}
