const codeLine =
  /^(\t| {2,})\S|[{};]\s*$|^\s*(\/\/|<\/?[a-z])|=>|^\s*(def|func|function|class|import|package|const|let|var|return)\b/;

// looksLikeCode is true when at least half the non-blank lines do, so that a
// card can show them in monospace.
export function looksLikeCode(text: string): boolean {
  const lines = text.split("\n").filter((l) => l.trim() !== "");
  if (lines.length === 0) return false;
  return lines.filter((l) => codeLine.test(l)).length * 2 >= lines.length;
}

// shownText drops leading blank lines, and for prose leading spaces; pastes keep them.
export function shownText(text: string, code: boolean): string {
  return code ? text.replace(/^(?:[ \t]*\r?\n)+/, "") : text.trimStart();
}

// textSize is a prose card's font size in px, larger the shorter its text.
export function textSize(text: string): number {
  const n = text.trimEnd().length;
  if (n <= 24 && !text.trimEnd().includes("\n")) return 22;
  if (n <= 80) return 16;
  return 13;
}

// webURL mirrors the Go check behind Items.Open.
export function webURL(text: string): string | null {
  const t = text.trim();
  if (t === "" || /\s/.test(t)) return null;
  try {
    const u = new URL(t);
    return (u.protocol === "http:" || u.protocol === "https:") && u.host !== ""
      ? u.href
      : null;
  } catch {
    return null;
  }
}

// linkParts splits a webURL into its shown host, without "www.", its hostname and decoded rest.
export function linkParts(href: string): {
  host: string;
  hostname: string;
  rest: string;
} {
  const u = new URL(href);
  let rest = u.pathname + u.search + u.hash;
  if (rest === "/") rest = "";
  try {
    rest = decodeURI(rest);
  } catch {
    // A malformed escape stays as it was copied.
  }
  return { host: u.host.replace(/^www\./, ""), hostname: u.hostname, rest };
}

const colorValue =
  /^(?:#(?:[\da-f]{3,4}|[\da-f]{6}|[\da-f]{8})|(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch)\([\w\s.,%/+-]+\))$/i;

// cssColor is text that is one hex or colour-function value alone, trimmed; else null.
// Names such as "red" are left out: they are as likely to be words.
export function cssColor(text: string): string | null {
  const t = text.trim();
  return colorValue.test(t) ? t : null;
}

// chars is a text card's length for its footer, in thousands past 999.
export function chars(n: number): string {
  if (n === 1) return "1 char";
  if (n < 1000) return `${n} chars`;
  return `${n < 10_000 ? (n / 1000).toFixed(1) : Math.round(n / 1000)}k chars`;
}

// fileSize is a size in Finder's units, which count 1,000 bytes to the kB.
export function fileSize(bytes: number): string {
  if (bytes < 1000) return bytes === 1 ? "1 byte" : `${bytes} bytes`;
  const units = ["kB", "MB", "GB", "TB"];
  let n = bytes / 1000;
  let u = 0;
  while (n >= 999.5 && u < units.length - 1) {
    n /= 1000;
    u++;
  }
  return `${n < 9.95 ? n.toFixed(1) : Math.round(n)} ${units[u]}`;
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

export interface Part {
  text: string;
  match: boolean;
}

// fold drops accents the way the store's tokenizer does, and
// maps each folded index back to the span of the original character.
function fold(text: string): { text: string; from: number[]; to: number[] } {
  let out = "";
  const from: number[] = [];
  const to: number[] = [];
  let at = 0;
  for (const ch of text) {
    const f = ch.normalize("NFD").replace(/\p{M}/gu, "");
    for (let i = 0; i < f.length; i++) {
      from.push(at);
      to.push(at + ch.length);
    }
    // A combining mark folds to nothing and stays with the letter before it.
    for (
      let j = to.length - 1;
      f === "" && j >= 0 && from[j] === from[to.length - 1];
      j--
    ) {
      to[j] = at + ch.length;
    }
    out += f;
    at += ch.length;
  }
  return { text: out, from, to };
}

// highlight splits text into the runs a search matched: a word that starts
// with a term of query, ignoring case and accents as the store's search does.
export function highlight(text: string, query: string): Part[] {
  const terms = fold(query)
    .text.split(/\s+/)
    .filter((t) => /[\p{L}\p{N}]/u.test(t))
    .map((t) => t.replace(/[.*+?^${}()|[\]\\]/g, "\\$&"));
  if (terms.length === 0) return [{ text, match: false }];
  const re = new RegExp(`(?<![\\p{L}\\p{N}])(?:${terms.join("|")})`, "giu");
  const folded = fold(text);
  const parts: Part[] = [];
  let end = 0;
  for (const m of folded.text.matchAll(re)) {
    const start = folded.from[m.index];
    const stop = folded.to[m.index + m[0].length - 1];
    if (start > end) parts.push({ text: text.slice(end, start), match: false });
    parts.push({ text: text.slice(start, stop), match: true });
    end = stop;
  }
  if (end < text.length) parts.push({ text: text.slice(end), match: false });
  return parts.length > 0 ? parts : [{ text, match: false }];
}
