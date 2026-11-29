import { highlight } from "./card";
import { createHighlighterCore } from "shiki/core";
import { createJavaScriptRegexEngine } from "shiki/engine/javascript";
import { bundledLanguagesInfo } from "shiki/langs";
import { bundledThemes } from "shiki/themes";

export interface Token {
  text: string;
  style: string; // the --shiki-light and --shiki-dark colours of the token
  match?: boolean; // part of a search match
}

export interface Language {
  id: string;
  name: string;
}

export const languages: Language[] = bundledLanguagesInfo
  .map(({ id, name }) => ({ id, name }))
  .sort((a, b) => a.name.localeCompare(b.name));

const known = new Map(bundledLanguagesInfo.map((l) => [l.id, l]));

export function resolveLanguage(id: string): string {
  return known.has(id) ? id : "";
}

export function languageName(id: string): string {
  return known.get(id)?.name ?? "";
}

// forgiving skips a pattern the engine cannot convert, not the whole card.
const highlighter = createHighlighterCore({
  themes: [bundledThemes["github-light"], bundledThemes["github-dark"]],
  langs: [],
  engine: createJavaScriptRegexEngine({ forgiving: true }),
});

// Tokens carry text, not markup, so the caller decides how it is rendered (no injection).
export async function tokenize(
  text: string,
  language: string,
): Promise<Token[][] | null> {
  const lang = known.get(resolveLanguage(language));
  if (!lang) return null;
  const h = await highlighter;
  text = lineFeeds(text);
  await h.loadLanguage(lang.import);
  const { tokens } = h.codeToTokens(text, {
    lang: lang.id,
    themes: { light: "github-light", dark: "github-dark" },
    defaultColor: false,
  });
  return tokens.map((line) =>
    line.map((t) => ({
      text: t.content,
      style: Object.entries(t.htmlStyle ?? {})
        .map(([k, v]) => `${k}:${v}`)
        .join(";"),
    })),
  );
}

// CRLF and CR become LF, which Shiki joins its lines with, so match offsets line up.
function lineFeeds(text: string): string {
  return text.replace(/\r\n?/g, "\n");
}

export function markTokens(
  lines: Token[][],
  text: string,
  query: string,
): Token[][] {
  const parts = highlight(lineFeeds(text), query);
  const hit: boolean[] = [];
  for (const p of parts)
    for (let i = 0; i < p.text.length; i++) hit.push(p.match);
  let at = 0;
  return lines.map((line) => {
    const out: Token[] = [];
    for (const t of line) {
      let from = 0;
      while (from < t.text.length) {
        let to = from + 1;
        while (to < t.text.length && !!hit[at + to] === !!hit[at + from]) to++;
        out.push({
          text: t.text.slice(from, to),
          style: t.style,
          match: !!hit[at + from],
        });
        from = to;
      }
      at += t.text.length;
    }
    at++; // the newline between lines
    return out;
  });
}
