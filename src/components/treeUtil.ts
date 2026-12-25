export function labelForStatus(status: string): string {
  const s = (status || "").trim();
  if (s === "??" || s === "A" || s.startsWith("A")) return "A";
  if (s.startsWith("D") || s === " D") return "D";
  if (s.startsWith("R")) return "R";
  if (s.startsWith("M") || s === "M") return "M";
  return s || "M";
}

export function isInsideDir(path: string, dir: string): boolean {
  const norm = (p: string) => p.replace(/[\\/]+$/, "");
  const d = norm(dir);
  return path === d || path.startsWith(d + "/") || path.startsWith(d + "\\");
}
