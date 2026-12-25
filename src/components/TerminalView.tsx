import { useEffect, useRef } from "react";
import { FitAddon } from "@xterm/addon-fit";
import { Terminal } from "@xterm/xterm";
import { Channel } from "mygo-runtime";
import { Service } from "../mygo";

function decodeBase64(b64: string): Uint8Array {
  const bin = atob(b64);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i += 1) bytes[i] = bin.charCodeAt(i);
  return bytes;
}

const THEME = {
  background: "#191a1c",
  foreground: "#dfe1e5",
  cursor: "#dfe1e5",
  cursorAccent: "#191a1c",
  selectionBackground: "#2e4d89",
  black: "#191a1c",
  red: "#f57e84",
  green: "#5fbf6b",
  yellow: "#e0a33a",
  blue: "#71a1fe",
  magenta: "#c792ea",
  cyan: "#3ec8b0",
  white: "#dfe1e5",
  brightBlack: "#6b6f76",
  brightRed: "#ff8f95",
  brightGreen: "#7bd488",
  brightYellow: "#f0b855",
  brightBlue: "#8fb6ff",
  brightMagenta: "#d7a8f2",
  brightCyan: "#5ad8c2",
  brightWhite: "#ffffff",
};

/** A real shell session driven by ConPTY on the Go side, one per terminal tab. */
export function TerminalView({ id, shell, visible, root }: { id: number; shell: string; visible: boolean; root: string }) {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const termRef = useRef<Terminal | null>(null);
  const fitRef = useRef<FitAddon | null>(null);
  const sessionRef = useRef(0);

  useEffect(() => {
    const host = hostRef.current;
    if (!host) return;
    const term = new Terminal({
      fontFamily: '"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, monospace',
      fontSize: 13,
      lineHeight: 1.2,
      letterSpacing: 0,
      cursorBlink: true,
      cursorStyle: "bar",
      scrollback: 10000,
      drawBoldTextInBrightColors: false,
      allowProposedApi: true,
      theme: THEME,
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(host);
    fitRef.current = fit;
    termRef.current = term;
    try {
      fit.fit();
    } catch {
      /* layout not ready yet */
    }

    const session = (sessionRef.current += 1);
    const out = new Channel<string>((data) => {
      if (session === sessionRef.current) term.write(decodeBase64(data));
    });
    Service.terminalStart(String(id), root, shell, term.cols, term.rows, out).catch((err: unknown) => {
      if (session !== sessionRef.current) return;
      const message = err instanceof Error ? err.message : String(err);
      term.write(`\r\n\x1b[31m终端启动失败: ${message}\x1b[0m\r\n`);
    });
    const input = term.onData((data) => {
      void Service.terminalWrite(String(id), data).catch(() => undefined);
    });
    const resize = () => {
      try {
        fit.fit();
      } catch {
        return;
      }
      void Service.terminalResize(String(id), term.cols, term.rows).catch(() => undefined);
    };
    term.onResize(resize);
    const observer = new ResizeObserver(resize);
    observer.observe(host);

    return () => {
      observer.disconnect();
      input.dispose();
      sessionRef.current += 1;
      void Service.terminalClose(String(id)).catch(() => undefined);
      try {
        out.close();
      } catch {
        /* already closed */
      }
      term.dispose();
      termRef.current = null;
      fitRef.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [id, shell, root]);

  useEffect(() => {
    if (!visible) return;
    const timer = window.setTimeout(() => {
      try {
        fitRef.current?.fit();
      } catch {
        /* ignore */
      }
      const term = termRef.current;
      if (term) void Service.terminalResize(String(id), term.cols, term.rows).catch(() => undefined);
      term?.focus();
    }, 30);
    return () => window.clearTimeout(timer);
  }, [visible, id]);

  return <div className="oi-term" ref={hostRef} style={visible ? undefined : { display: "none" }} />;
}
