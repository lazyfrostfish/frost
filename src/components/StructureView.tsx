import { useMemo } from "react";
import { openAtLine } from "../actions";
import { useApp } from "../store";
import { Icon } from "../ui/Icon";
import { langCode } from "../ui/util";

export interface Sym {
  name: string;
  kind: string;
  line: number;
  depth: number;
}

const KIND_ICONS: Record<string, string> = {
  func: "structure",
  method: "structure",
  struct: "structure",
  interface: "structure",
  class: "structure",
  type: "structure",
  var: "structure",
  impl: "structure",
  trait: "structure",
  module: "structure",
  const: "structure",
  enum: "structure",
  def: "structure",
  heading: "file-md",
};

const KIND_LABEL: Record<string, string> = {
  func: "函数",
  method: "方法",
  struct: "结构体",
  interface: "接口",
  class: "类",
  type: "类型",
  var: "变量",
  impl: "实现",
  trait: "Trait",
  mod: "模块",
  const: "常量",
  enum: "枚举",
  def: "定义",
  heading: "标题",
};

export function outline(text: string, lang: string): Sym[] {
  const out: Sym[] = [];
  const lines = text.split("\n");
  const c = langCode(lang);
  const push = (name: string, kind: string, line: number, indent: number) => {
    if (!name || out.some((x) => x.line === line && x.name === name)) return;
    out.push({ name, kind, line, depth: Math.min(3, Math.floor(indent / 2)) });
  };
  lines.forEach((raw, i) => {
    const line = raw.replace(/\t/g, "  ");
    const indent = line.length - line.trimStart().length;
    let m: RegExpMatchArray | null = null;
    if (c === "go") {
      if ((m = line.match(/^\s*func\s+(?:\([^)]*\)\s*)?(\w+)\s*(?:\[[^\]]*\])?\s*\(/))) push(m[1], "func", i + 1, indent);
      else if ((m = line.match(/^\s*type\s+(\w+)\s+(struct|interface)\b/))) push(m[1], m[2], i + 1, indent);
      else if ((m = line.match(/^\s*type\s+(\w+)\s+/))) push(m[1], "type", i + 1, indent);
      else if ((m = line.match(/^\s*(?:const|var)\s+\(?\s*(\w+)?/)) && m[1]) push(m[1], "var", i + 1, indent);
    } else if (c === "rs") {
      if ((m = line.match(/^\s*(?:pub(?:\([^)]*\))?\s+)?(?:async\s+)?(?:unsafe\s+)?fn\s+(\w+)/))) push(m[1], "func", i + 1, indent);
      else if ((m = line.match(/^\s*(?:pub(?:\([^)]*\))?\s+)?(struct|enum|trait|mod|const|static|type)\s+(\w+)/))) push(m[2], m[1], i + 1, indent);
      else if ((m = line.match(/^\s*impl(?:<[^>]*>)?\s+([\w:<>, ]+)/))) push(m[1].trim(), "impl", i + 1, indent);
      else if ((m = line.match(/^\s*(?:pub(?:\([^)]*\))?\s+)?(struct|enum|trait)\s+(\w+)/))) push(m[2], m[1], i + 1, indent);
    } else if (c === "py") {
      if ((m = line.match(/^\s*(?:async\s+)?(def|class)\s+(\w+)/))) push(m[2], m[1], i + 1, indent);
    } else if (c === "ts" || c === "tsx" || c === "js" || c === "jsx") {
      if ((m = line.match(/^\s*(?:export\s+)?(?:default\s+)?(?:abstract\s+)?(class|interface|type|enum)\s+(\w+)/))) push(m[2], m[1], i + 1, indent);
      else if ((m = line.match(/^\s*(?:export\s+)?(?:default\s+)?(?:async\s+)?function\s*\*?\s*(\w+)/))) push(m[1], "func", i + 1, indent);
      else if ((m = line.match(/^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)\s*(?::[^=]+)?=\s*(?:async\s*)?(?:\([^)]*\)|\w+)\s*=>/))) push(m[1], "func", i + 1, indent);
      else if ((m = line.match(/^\s*(?:public|private|protected|static|async|get|set|\s)*(\w+)\s*\([^)]*\)\s*(?::[^{]+)?\{\s*$/)) && !["if", "for", "while", "switch", "catch", "constructor"].includes(m[1])) push(m[1], "method", i + 1, indent);
    } else if (c === "java" || c === "kt") {
      if ((m = line.match(/^\s*(?:public|private|protected|abstract|final|static|sealed|data|open|\s)*(class|interface|enum|record|object)\s+(\w+)/))) push(m[2], m[1], i + 1, indent);
      else if ((m = line.match(/^\s*(?:public|private|protected|static|final|abstract|synchronized|override|suspend|\s)+[\w<>\[\],.?: ]+\s+(\w+)\s*\([^;]*\)\s*(?:throws [\w., ]+)?[{=]\s*$/)) && m[1] !== "if" && m[1] !== "for") push(m[1], "method", i + 1, indent);
    } else if (c === "c" || c === "h" || c === "cpp") {
      if ((m = line.match(/^\s*(?:static\s+|inline\s+|virtual\s+|extern\s+|const\s+)*(?:struct|class|enum|union|namespace)\s+(\w+)/))) push(m[1], "struct", i + 1, indent);
      else if ((m = line.match(/^\s*(?:static\s+|inline\s+|extern\s+|const\s+)*[\w:*&<> ]+\s+(\w+)\s*\([^;]*\)\s*(?:const\s*)?\{/)) && m[1] !== "if" && m[1] !== "for") push(m[1], "func", i + 1, indent);
    } else if (c === "md") {
      if ((m = line.match(/^(#{1,6})\s+(.*)$/))) push(m[2].trim(), "heading", i + 1, (m[1].length - 1) * 2);
    }
  });
  return out.slice(0, 500);
}

export function StructureView() {
  const s = useApp();
  const active = s.tabs[s.activeTab];
  const symbols = useMemo(() => (active ? outline(active.text, active.lang) : []), [active?.path, active?.text, active?.lang]);

  if (!active) {
    return (
      <div className="oi-empty">
        <div className="oi-empty-title">没有可显示的结构</div>
        <div className="oi-empty-sub">打开一个文件以查看其结构</div>
      </div>
    );
  }

  return (
    <div className="oi-structure" role="tree" aria-label="结构">
      {symbols.length === 0 ? (
        <div className="oi-empty">
          <div className="oi-empty-title">当前文件没有可显示的结构</div>
          <div className="oi-empty-sub">{active.name}</div>
        </div>
      ) : (
        symbols.map((sym, i) => (
          <button
            key={`${sym.line}-${sym.name}-${i}`}
            className="oi-structure-row"
            style={{ paddingLeft: 10 + sym.depth * 16 }}
            title={`${KIND_LABEL[sym.kind] ?? sym.kind} · 第 ${sym.line} 行`}
            onClick={() => void openAtLine(active.path, sym.line)}
          >
            <Icon name={KIND_ICONS[sym.kind] ?? "structure"} size={16} className="oi-structure-icon" />
            <span className="oi-structure-name">{sym.name}</span>
            <span className="oi-structure-line">{sym.line}</span>
          </button>
        ))
      )}
    </div>
  );
}
