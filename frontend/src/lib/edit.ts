import type { Key } from "./keys";

export type EditAction =
  { kind: "replace" } | { kind: "add" } | { kind: "close" } | { kind: "none" };

// The edit form has only the text, so Enter is always a new line.
export function editAction(k: Key): EditAction {
  if (k.key === "Enter" && k.metaKey && !k.ctrlKey && !k.altKey) {
    return { kind: k.shiftKey ? "add" : "replace" };
  }
  if (k.key === "Escape" && !k.metaKey && !k.ctrlKey && !k.altKey) {
    return { kind: "close" };
  }
  return { kind: "none" };
}
