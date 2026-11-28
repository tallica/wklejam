const codeLine =
  /^(\t| {2,})\S|[{};]\s*$|^\s*(\/\/|<\/?[a-z])|=>|^\s*(def|func|function|class|import|package|const|let|var|return)\b/;

// looksLikeCode is true when at least half the non-blank lines do, so that a
// card can show them in monospace.
export function looksLikeCode(text: string): boolean {
  const lines = text.split("\n").filter((l) => l.trim() !== "");
  if (lines.length === 0) return false;
  return lines.filter((l) => codeLine.test(l)).length * 2 >= lines.length;
}

const minute = 60_000;
const hour = 60 * minute;
const day = 24 * hour;

// ago is how long before now a card was last used, in its largest unit.
export function ago(usedAt: number, now: number): string {
  const d = Math.max(0, now - usedAt);
  if (d < minute) return "now";
  if (d < hour) return `${Math.floor(d / minute)}m`;
  if (d < day) return `${Math.floor(d / hour)}h`;
  if (d < 7 * day) return `${Math.floor(d / day)}d`;
  return new Date(usedAt).toLocaleDateString();
}
