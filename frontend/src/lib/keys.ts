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
  | { kind: "choose"; index: number; paste: boolean }
  | { kind: "pin"; index: number }
  | { kind: "delete"; index: number }
  | { kind: "hide" }
  | { kind: "none" };

const none: Action = { kind: "none" };

// clamp keeps a selection on a card after the list changes length.
export function clamp(selected: number, count: number): number {
  return Math.max(0, Math.min(selected, count - 1));
}

export function keyAction(k: Key, selected: number, count: number): Action {
  if (k.key === "Escape") return { kind: "hide" };
  if (count === 0) return none;
  const i = clamp(selected, count);
  if (k.metaKey && !k.ctrlKey && !k.altKey && /^[1-9]$/.test(k.key)) {
    const n = Number(k.key) - 1;
    return n < count ? { kind: "choose", index: n, paste: true } : none;
  }
  if (k.metaKey || k.ctrlKey || k.altKey) return none;
  switch (k.key) {
    case "ArrowLeft":
      return { kind: "select", index: (i - 1 + count) % count };
    case "ArrowRight":
      return { kind: "select", index: (i + 1) % count };
    case "Enter":
      return { kind: "choose", index: i, paste: !k.shiftKey };
    case "p":
      return { kind: "pin", index: i };
    case "Backspace":
    case "Delete":
      return { kind: "delete", index: i };
    default:
      return none;
  }
}
