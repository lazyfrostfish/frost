import { iconExists } from "./Icon";

const BY_EXT: Record<string, string> = {
  go: "file-go",
  mod: "file-gomod",
  sum: "file-gomod",
  work: "file-gowork",
  ts: "file-ts",
  mts: "file-ts",
  cts: "file-ts",
  tsx: "file-tsx",
  js: "file-js",
  mjs: "file-js",
  cjs: "file-js",
  jsx: "file-jsx",
  json: "file-json",
  jsonc: "file-json",
  md: "file-md",
  mdx: "file-md",
  css: "file-css",
  scss: "file-scss",
  less: "file-less",
  html: "file-html",
  htm: "file-html",
  yaml: "file-yaml",
  yml: "file-yaml",
  toml: "file-toml",
  xml: "file-xml",
  svg: "file-image",
  png: "file-image",
  jpg: "file-image",
  jpeg: "file-image",
  gif: "file-image",
  webp: "file-image",
  ico: "file-image",
  bmp: "file-image",
  sh: "file-shell",
  bash: "file-shell",
  zsh: "file-shell",
  ps1: "file-powershell",
  bat: "file-windows",
  cmd: "file-windows",
  py: "file-python",
  java: "file-java",
  kt: "file-kotlin",
  kts: "file-kotlin-script",
  rs: "file-rust",
  c: "file-c",
  h: "file-h",
  cpp: "file-cpp",
  cc: "file-cpp",
  cxx: "file-cpp",
  hpp: "file-cpp",
  cs: "file-csharp",
  rb: "file-ruby",
  php: "file-php",
  sql: "file-sql",
  proto: "file-proto",
  graphql: "file-graphql",
  csv: "file-csv",
  ttf: "file-font",
  otf: "file-font",
  woff: "file-font",
  woff2: "file-font",
  dll: "file-binary",
  exe: "file-binary",
  so: "file-binary",
  dylib: "file-binary",
  zip: "file-archive",
  gz: "file-archive",
  tar: "file-archive",
  jar: "file-archive",
  lock: "file-lock",
  txt: "file-text",
  log: "file-text",
  ini: "file-config",
  cfg: "file-config",
  conf: "file-config",
  env: "file-config",
  lua: "file-lua",
  dart: "file-dart",
  swift: "file-swift",
  vue: "file-vue",
  svelte: "file-svelte",
  patch: "file-patch",
  diff: "file-patch",
};

export function fileIconName(name: string): string {
  const lower = name.toLowerCase();
  if (lower === "go.mod" || lower === "go.sum" || lower === "go.work") return "file-gomod";
  if (lower === ".gitignore" || lower === ".gitattributes" || lower === ".gitmodules") return "file-git";
  if (lower === "dockerfile" || lower === "containerfile") return "file-config";
  if (lower === "makefile" || lower === "justfile") return "file-config";
  if (lower === "package.json" || lower === "tsconfig.json" || lower === "pom.xml") return "file-config";
  if (lower === "readme" || lower === "license" || lower === "changelog") return "file-text";
  const dot = lower.lastIndexOf(".");
  if (dot > 0) {
    const ext = lower.slice(dot + 1);
    const icon = BY_EXT[ext];
    if (icon && iconExists(icon)) return icon;
  }
  return "file";
}

export function folderIconName(name: string, expanded: boolean): string {
  const lower = name.toLowerCase();
  if (lower === "test" || lower === "tests" || lower === "__tests__" || lower === "testdata") return "folder-test";
  if (lower === "node_modules" || lower === ".git" || lower === "dist" || lower === "build" || lower === "target") return "folder-excluded";
  if (lower === "src" && iconExists("folder-source")) return "folder-source";
  return expanded ? "folder-open" : "folder";
}
