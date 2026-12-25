import { langCode } from "./util";

export function escapeHtml(s: string): string {
  return s.replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;");
}

function span(cls: string, text: string): string {
  return `<span class="tok-${cls}">${escapeHtml(text)}</span>`;
}

const KEYWORDS: Record<string, Set<string>> = {
  go: new Set([
    "break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough", "for", "func", "go", "goto", "if",
    "import", "interface", "map", "package", "range", "return", "select", "struct", "switch", "type", "var",
  ]),
  ts: new Set([
    "abstract", "as", "async", "await", "break", "case", "catch", "class", "const", "continue", "debugger", "declare", "default",
    "delete", "do", "else", "enum", "export", "extends", "finally", "for", "from", "function", "get", "if", "implements", "import",
    "in", "instanceof", "interface", "is", "keyof", "let", "namespace", "new", "of", "private", "protected", "public", "readonly",
    "return", "satisfies", "set", "static", "super", "switch", "this", "throw", "try", "type", "typeof", "var", "void", "while",
    "with", "yield",
  ]),
  js: new Set([
    "async", "await", "break", "case", "catch", "class", "const", "continue", "debugger", "default", "delete", "do", "else",
    "export", "extends", "finally", "for", "from", "function", "if", "import", "in", "instanceof", "let", "new", "of", "return",
    "static", "super", "switch", "this", "throw", "try", "typeof", "var", "void", "while", "with", "yield",
  ]),
  py: new Set([
    "and", "as", "assert", "async", "await", "break", "class", "continue", "def", "del", "elif", "else", "except", "finally",
    "for", "from", "global", "if", "import", "in", "is", "lambda", "nonlocal", "not", "or", "pass", "raise", "return", "try",
    "while", "with", "yield", "True", "False", "None",
  ]),
  java: new Set([
    "abstract", "assert", "break", "case", "catch", "class", "const", "continue", "default", "do", "else", "enum", "extends",
    "final", "finally", "for", "goto", "if", "implements", "import", "instanceof", "interface", "native", "new", "package",
    "private", "protected", "public", "record", "return", "sealed", "static", "strictfp", "super", "switch", "synchronized",
    "this", "throw", "throws", "transient", "try", "var", "void", "volatile", "while", "yield", "true", "false", "null",
  ]),
  rs: new Set([
    "as", "async", "await", "break", "const", "continue", "crate", "dyn", "else", "enum", "extern", "false", "fn", "for", "if",
    "impl", "in", "let", "loop", "match", "mod", "move", "mut", "pub", "ref", "return", "self", "Self", "static", "struct",
    "super", "trait", "true", "type", "unsafe", "use", "where", "while",
  ]),
  c: new Set([
    "auto", "break", "case", "char", "const", "continue", "default", "do", "double", "else", "enum", "extern", "float", "for",
    "goto", "if", "inline", "int", "long", "register", "restrict", "return", "short", "signed", "sizeof", "static", "struct",
    "switch", "typedef", "union", "unsigned", "void", "volatile", "while", "class", "namespace", "template", "typename",
    "public", "private", "protected", "new", "delete", "using", "virtual", "override", "constexpr", "nullptr", "true", "false",
    "bool", "auto",
  ]),
  default: new Set([
    "if", "else", "for", "while", "do", "switch", "case", "default", "break", "continue", "return", "function", "class",
    "const", "let", "var", "new", "this", "true", "false", "null", "undefined", "import", "export", "from", "try", "catch",
    "finally", "throw", "async", "await", "type", "interface", "enum", "struct", "fn", "func", "package", "public", "private",
  ]),
};

const TYPE_KW = new Set([
  "string", "number", "boolean", "any", "unknown", "never", "object", "bigint", "symbol",
  "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "byte", "rune",
  "float32", "float64", "complex64", "complex128", "bool", "error", "string", "true", "false", "nil", "null", "void",
  "i32", "i64", "u32", "u64", "f32", "f64", "usize", "isize", "char", "double", "float", "long", "short", "signed",
  "unsigned", "String", "Object", "Array", "Promise", "Map", "Set", "Record", "Partial", "React",
]);

const HASH_LANGS = new Set(["py", "sh", "bash", "zsh", "yaml", "yml", "toml", "ps1", "rb", "dockerfile", "ini", "cfg", "conf", "env"]);
const SLASH_LANGS = new Set([
  "go", "ts", "tsx", "js", "jsx", "mjs", "cjs", "mts", "cts", "css", "scss", "less", "java", "kt", "kts", "rs", "c", "h", "cpp",
  "cc", "cxx", "hpp", "cs", "swift", "dart", "proto", "graphql", "php", "vue", "svelte", "scala", "json", "jsonc",
]);
const MARKUP_LANGS = new Set(["html", "htm", "xml", "svg", "tsx", "jsx", "md", "mdx", "vue", "svelte"]);
const STRING_LANGS = new Set(["go", "ts", "tsx", "js", "jsx", "java", "rs", "c", "h", "cpp", "cs", "json", "css", "sql", "kt"]);

function isIdent(ch: string): boolean {
  return /[A-Za-z0-9_$]/.test(ch);
}

function hlMarkupTag(code: string, i: number, lang: string, out: { html: string }): number {
  // code[i] === "<"
  const rest = code.slice(i);
  const m = /^<(\/?)([A-Za-z][\w.:-]*)/.exec(rest);
  if (!m) return -1;
  const closing = m[1] === "/";
  out.html += span("punctuation", closing ? "</" : "<") + span("typeName", m[2]);
  let j = i + m[0].length;
  while (j < code.length) {
    const ch = code[j];
    if (ch === ">") {
      out.html += span("punctuation", ">");
      j++;
      break;
    }
    if (ch === "/" && code[j + 1] === ">") {
      out.html += span("punctuation", "/>");
      j += 2;
      break;
    }
    if (ch === '"' || ch === "'" || ch === "`") {
      let k = j + 1;
      while (k < code.length && code[k] !== ch) {
        if (code[k] === "\\") k++;
        k++;
      }
      k = Math.min(code.length, k + 1);
      out.html += span("string", code.slice(j, k));
      j = k;
      continue;
    }
    if (ch === "{") {
      const end = matchBrace(code, j);
      out.html += span("punctuation", "{");
      const inner = code.slice(j + 1, end);
      out.html += lang === "tsx" || lang === "jsx" || lang === "vue" || lang === "svelte" ? hlGeneric(inner, "ts") : escapeHtml(inner);
      if (end < code.length) out.html += span("punctuation", "}");
      j = end + 1;
      continue;
    }
    if (/\s/.test(ch)) {
      out.html += ch;
      j++;
      continue;
    }
    if (isIdent(ch)) {
      let k = j;
      while (k < code.length && /[\w:.-]/.test(code[k])) k++;
      out.html += span("propertyName", code.slice(j, k));
      j = k;
      continue;
    }
    out.html += escapeHtml(ch);
    j++;
  }
  return j;
}

function matchBrace(code: string, start: number): number {
  let depth = 0;
  for (let i = start; i < code.length; i++) {
    const ch = code[i];
    if (ch === '"' || ch === "'" || ch === "`") {
      const q = ch;
      i++;
      while (i < code.length && code[i] !== q) {
        if (code[i] === "\\") i++;
        i++;
      }
      continue;
    }
    if (ch === "{") depth++;
    else if (ch === "}") {
      depth--;
      if (depth === 0) return i;
    }
  }
  return code.length;
}

function hlJson(code: string): string {
  const re = /("(?:\\.|[^"\\])*")(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?|\/\/[^\n]*/g;
  let out = "";
  let last = 0;
  let m: RegExpExecArray | null;
  while ((m = re.exec(code))) {
    out += escapeHtml(code.slice(last, m.index));
    if (m[1] !== undefined) {
      if (m[2]) out += span("propertyName", m[1]) + span("punctuation", m[2]);
      else out += span("string", m[1]);
    } else if (m[3]) out += span("keyword", m[3]);
    else if (m[0].startsWith("//")) out += span("comment", m[0]);
    else out += span("number", m[0]);
    last = re.lastIndex;
  }
  out += escapeHtml(code.slice(last));
  return out;
}

function hlGeneric(code: string, langIn: string): string {
  const lang = langIn.toLowerCase();
  const kw = KEYWORDS[lang] ?? KEYWORDS.default;
  const hashComment = HASH_LANGS.has(lang);
  const slashComment = SLASH_LANGS.has(lang);
  const markup = MARKUP_LANGS.has(lang);
  const singleQuoteStrings = STRING_LANGS.has(lang) || hashComment || lang === "ts" || lang === "js";
  const out = { html: "" };
  let i = 0;
  while (i < code.length) {
    const ch = code[i];

    if (code.startsWith("/*", i) && slashComment) {
      const end = code.indexOf("*/", i + 2);
      const j = end < 0 ? code.length : end + 2;
      out.html += span("comment", code.slice(i, j));
      i = j;
      continue;
    }
    if (code.startsWith("//", i) && slashComment) {
      let j = code.indexOf("\n", i);
      if (j < 0) j = code.length;
      out.html += span("comment", code.slice(i, j));
      i = j;
      continue;
    }
    if (ch === "#" && hashComment) {
      let j = code.indexOf("\n", i);
      if (j < 0) j = code.length;
      out.html += span("comment", code.slice(i, j));
      i = j;
      continue;
    }
    if (ch === "<" && markup) {
      if (code.startsWith("<!--", i)) {
        const end = code.indexOf("-->", i + 4);
        const j = end < 0 ? code.length : end + 3;
        out.html += span("comment", code.slice(i, j));
        i = j;
        continue;
      }
      const next = hlMarkupTag(code, i, lang, out);
      if (next > i) {
        i = next;
        continue;
      }
    }
    if (ch === '"' || ch === "`" || (ch === "'" && singleQuoteStrings)) {
      let j = i + 1;
      while (j < code.length) {
        if (code[j] === "\\") {
          j += 2;
          continue;
        }
        if (code[j] === ch) {
          j++;
          break;
        }
        if (ch !== "`" && code[j] === "\n") break;
        j++;
      }
      out.html += span("string", code.slice(i, j));
      i = j;
      continue;
    }
    if (/[0-9]/.test(ch) && !/[A-Za-z_$]/.test(code[i - 1] ?? "")) {
      let j = i;
      while (j < code.length && /[0-9a-fA-FxXoObB._]/.test(code[j])) j++;
      out.html += span("number", code.slice(i, j));
      i = j;
      continue;
    }
    if (/[A-Za-z_$]/.test(ch)) {
      let j = i;
      while (j < code.length && isIdent(code[j])) j++;
      const w = code.slice(i, j);
      if (kw.has(w)) out.html += span("keyword", w);
      else if (TYPE_KW.has(w)) out.html += span("typeName", w);
      else if (/^[A-Z][A-Za-z0-9]*$/.test(w)) out.html += span("typeName", w);
      else if (code[j] === "(") out.html += span("propertyName", w);
      else out.html += escapeHtml(w);
      i = j;
      continue;
    }
    out.html += escapeHtml(ch);
    i++;
  }
  return out.html;
}

export function highlight(code: string, lang: string): string {
  const l = langCode(lang);
  if (l === "json" || l === "jsonc") return hlJson(code);
  if (!l || l === "text" || l === "md" || l === "markdown") return escapeHtml(code);
  return hlGeneric(code, l);
}
