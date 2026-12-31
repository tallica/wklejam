// The panel's keys, as README.md lists them, turned into what they do to the
// card strip.

export interface Key {
  key: string;
  code?: string; // the key's position, such as Digit3
  metaKey: boolean;
  shiftKey: boolean;
  ctrlKey: boolean;
  altKey: boolean;
}

export type Action =
  | { kind: "select"; index: number }
  | { kind: "first" }
  | { kind: "choose"; index: number; paste: boolean; plain: boolean }
  | { kind: "pin"; index: number }
  | { kind: "labels"; index: number }
  | { kind: "snippet"; index: number }
  | { kind: "edit"; index: number }
  | { kind: "new-snippet" }
  | { kind: "menu" }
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

// cmdDigit reads the digit from the key's position under Option, which can
// make it a symbol (Option+3 is £ on a US layout; to verify in the webview).
function cmdDigit(k: Key): string | undefined {
  if (/^[1-9]$/.test(k.key)) return k.key;
  return k.altKey ? /^Digit([1-9])$/.exec(k.code ?? "")?.[1] : undefined;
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
  if (
    k.key === "n" &&
    !search.focused &&
    !k.metaKey &&
    !k.ctrlKey &&
    !k.altKey
  ) {
    return { kind: "new-snippet" };
  }
  if (
    k.key === "m" &&
    !search.focused &&
    !k.metaKey &&
    !k.ctrlKey &&
    !k.altKey
  ) {
    return { kind: "menu" };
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
  // Option makes Cmd+1…9 and Enter paste formatted text as plain text.
  const digit = cmdDigit(k);
  if (k.metaKey && !k.ctrlKey && digit) {
    const n = Number(digit) - 1;
    return n < count
      ? { kind: "choose", index: n, paste: true, plain: k.altKey }
      : none;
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
    return { kind: "choose", index: i, paste: false, plain: false };
  }
  if (k.key === "Enter" && !k.metaKey && !k.ctrlKey) {
    return { kind: "choose", index: i, paste: !k.shiftKey, plain: k.altKey };
  }
  if (k.metaKey || k.ctrlKey || k.altKey) return none;
  // In the search field the other keys are typing; Left and Right still move.
  switch (k.key) {
    case "ArrowLeft":
      return { kind: "select", index: Math.max(i - 1, 0) };
    case "ArrowRight":
      return { kind: "select", index: Math.min(i + 1, count - 1) };
    case "p":
      return search.focused ? none : { kind: "pin", index: i };
    case "l":
      return search.focused ? none : { kind: "labels", index: i };
    case "s":
      return search.focused ? none : { kind: "snippet", index: i };
    case "e":
      return search.focused ? none : { kind: "edit", index: i };
    case "o":
      return search.focused ? none : { kind: "open", index: i };
    case "Backspace":
    case "Delete":
      return search.focused ? none : { kind: "delete", index: i };
    default:
      return none;
  }
}

// heldKind is what a key on a card does, when the cards on show still answer
// an older query than the one typed and the key has to wait; otherwise null.
export function heldKind(
  k: Key,
  search: Search,
  shown: string,
): Action["kind"] | null {
  if (search.query.trim() === shown) return null;
  // Nine cards, so that no key is ruled out before the results are in.
  const action = keyAction(k, 0, 9, search);
  return "index" in action ? action.kind : null;
}
