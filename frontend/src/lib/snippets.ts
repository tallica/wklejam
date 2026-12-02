import type { Key } from "./keys";

export type FormAction =
  { kind: "save" } | { kind: "close" } | { kind: "none" };

export function formAction(k: Key): FormAction {
  if (k.metaKey || k.ctrlKey || k.altKey) return { kind: "none" };
  if (k.key === "Escape") return { kind: "close" };
  if (k.key === "Enter") return { kind: "save" };
  return { kind: "none" };
}

export const pinnedTab = "pinned";
export const snippetsTab = "snippets";

export function isSnippet(c: { pinned: boolean; title: string }): boolean {
  return c.pinned && c.title !== "";
}
