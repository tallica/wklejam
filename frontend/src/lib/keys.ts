// The panel's keys, as README.md lists them, turned into what they do to the
// card strip.

export interface Key {
  key: string;
  metaKey: boolean;
  shiftKey: boolean;
  ctrlKey: boolean;
  altKey: boolean;
}

export type Action =
  | { kind: "select"; index: number }
  | { kind: "first" }
  | { kind: "choose"; index: number; paste: boolean }
  | { kind: "pin"; index: number }
  | { kind: "labels"; index: number }
  | { kind: "snippet"; index: number }
  | { kind: "open"; index: number }
  | { kind: "label-tab"; step: 1 | -1 }
  | { kind: "delete"; index: number }
  | { kind: "hide" }
  | { kind: "search" }
  | { kind: "clear-search" }
  | { kind: "leave-search" }
  | { kind: "none" };

const none: Action = { kind: "none" };

// clamp keeps a selection on a card after the list changes length.
export function clamp(selected: number, count: number): number {
  return Math.max(0, Math.min(selected, count - 1));
}

// reselect is the index of the card with id in the new list, or the old index
// kept on a card when that card is gone.
export function reselect(
  ids: string[],
  id: string | undefined,
  selected: number,
): number {
  const at = id === undefined ? -1 : ids.indexOf(id);
  return at >= 0 ? at : clamp(selected, ids.length);
}

// Search is where the typing goes: focused, and the text in it.
export interface Search {
  focused: boolean;
  query: string;
}

const idle: Search = { focused: false, query: "" };

export function keyAction(
  k: Key,
  selected: number,
  count: number,
  search: Search = idle,
): Action {
  if (k.key === "Escape") {
    if (search.focused || search.query !== "") return { kind: "clear-search" };
    return selected > 0 && count > 0 ? { kind: "first" } : { kind: "hide" };
  }
  if (
    k.key === "/" &&
    !search.focused &&
    !k.metaKey &&
    !k.ctrlKey &&
    !k.altKey
  ) {
    return { kind: "search" };
  }
  if (search.focused && (k.key === "ArrowDown" || k.key === "ArrowUp")) {
    return { kind: "leave-search" };
  }
  if (k.key === "Tab" && !k.metaKey && !k.ctrlKey && !k.altKey) {
    return { kind: "label-tab", step: k.shiftKey ? -1 : 1 };
  }
  if (
    (k.key === "]" || k.key === "[") &&
    !search.focused &&
    !k.metaKey &&
    !k.ctrlKey &&
    !k.altKey
  ) {
    return { kind: "label-tab", step: k.key === "]" ? 1 : -1 };
  }
  if (count === 0) return none;
  const i = clamp(selected, count);
  if (k.metaKey && !k.ctrlKey && !k.altKey && /^[1-9]$/.test(k.key)) {
    const n = Number(k.key) - 1;
    return n < count ? { kind: "choose", index: n, paste: true } : none;
  }
  // In the search field Cmd+C copies its text, as anywhere else.
  if (
    k.metaKey &&
    !k.shiftKey &&
    !k.ctrlKey &&
    !k.altKey &&
    k.key.toLowerCase() === "c" &&
    !search.focused
  ) {
    return { kind: "choose", index: i, paste: false };
  }
  if (k.metaKey || k.ctrlKey || k.altKey) return none;
  // In the search field the other keys are typing; Left and Right still move.
  switch (k.key) {
    case "ArrowLeft":
      return { kind: "select", index: Math.max(i - 1, 0) };
    case "ArrowRight":
      return { kind: "select", index: Math.min(i + 1, count - 1) };
    case "Enter":
      return { kind: "choose", index: i, paste: !k.shiftKey };
    case "p":
      return search.focused ? none : { kind: "pin", index: i };
    case "l":
      return search.focused ? none : { kind: "labels", index: i };
    case "s":
      return search.focused ? none : { kind: "snippet", index: i };
    case "o":
      return search.focused ? none : { kind: "open", index: i };
    case "Backspace":
    case "Delete":
      return search.focused ? none : { kind: "delete", index: i };
    default:
      return none;
  }
}
