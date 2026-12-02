import type { Key } from "./keys";

export type FormAction =
  { kind: "save" } | { kind: "close" } | { kind: "none" };

// inText is true while the text area has the focus, where Enter is a new line.
export function formAction(k: Key, inText: boolean): FormAction {
  if (
    k.key === "Enter" &&
    k.metaKey &&
    !k.shiftKey &&
    !k.ctrlKey &&
    !k.altKey
  ) {
    return { kind: "save" };
  }
  if (k.metaKey || k.ctrlKey || k.altKey) return { kind: "none" };
  if (k.key === "Escape") return { kind: "close" };
  if (k.key === "Enter" && !inText) return { kind: "save" };
  return { kind: "none" };
}

// A text area turns CR and CRLF into LF, so a text it only shows comes back
// changed; savedText keeps the original unless the shown text was edited.
export function savedText(original: string, edited: string): string {
  return edited === original.replace(/\r\n?/g, "\n") ? original : edited;
}

export const pinnedTab = "pinned";
export const snippetsTab = "snippets";

export function isSnippet(c: { pinned: boolean; title: string }): boolean {
  return c.pinned && c.title !== "";
}
