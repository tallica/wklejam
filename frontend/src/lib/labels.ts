import type { Key } from "./keys";

export interface Named {
  id: string;
  name: string;
}

// cycle moves the label filter along the tabs: All (""), then each label,
// wrapping at the ends. A filter that is no longer a label counts as All.
export function cycle(ids: string[], current: string, step: 1 | -1): string {
  const tabs = ["", ...ids];
  const at = Math.max(0, tabs.indexOf(current));
  return tabs[(at + step + tabs.length) % tabs.length];
}

// dots are the colours of the labels a card has, in the order of the labels.
export function dots(
  labelIds: string[],
  labels: { id: string; color: string }[],
): string[] {
  return labels.filter((l) => labelIds.includes(l.id)).map((l) => l.color);
}

// toggled is ids with id removed when present, else added.
export function toggled(ids: string[], id: string): string[] {
  return ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id];
}

export type PickerAction =
  | { kind: "toggle"; id: string }
  | { kind: "create"; name: string }
  | { kind: "rename"; id: string; name: string }
  | { kind: "start-rename"; id: string }
  | { kind: "cancel-rename" }
  | { kind: "delete"; id: string }
  | { kind: "move"; index: number }
  | { kind: "stay" }
  | { kind: "close" }
  | { kind: "none" };

// PickerState: the name typed, the label under the cursor, the one renamed.
export interface PickerState {
  typed: string;
  highlighted: number;
  renaming: string;
}

const none: PickerAction = { kind: "none" };

// pickerAction is the label picker's keys. Enter on a typed name toggles the
// label of that name if there is one, else creates it.
export function pickerAction(
  k: Key,
  labels: Named[],
  s: PickerState,
): PickerAction {
  const under = labels[s.highlighted] as Named | undefined;
  const name = s.typed.trim();
  if (k.key === "Escape") {
    return s.renaming ? { kind: "cancel-rename" } : { kind: "close" };
  }
  if (k.metaKey && !k.ctrlKey && !k.altKey) {
    if (!under || s.renaming) return none;
    if (k.key === "r") return { kind: "start-rename", id: under.id };
    if (k.key === "Backspace") return { kind: "delete", id: under.id };
    return none;
  }
  if (k.ctrlKey || k.altKey) return none;
  switch (k.key) {
    case "Tab":
      return { kind: "stay" }; // focus stays in the input
    case "ArrowDown":
    case "ArrowUp": {
      if (labels.length === 0 || s.renaming) return none;
      const step = k.key === "ArrowDown" ? 1 : -1;
      return {
        kind: "move",
        index: (s.highlighted + step + labels.length) % labels.length,
      };
    }
    case "Enter": {
      if (s.renaming) {
        return name ? { kind: "rename", id: s.renaming, name } : none;
      }
      if (!name) return under ? { kind: "toggle", id: under.id } : none;
      const same = labels.find(
        (l) => l.name.toLowerCase() === name.toLowerCase(),
      );
      return same ? { kind: "toggle", id: same.id } : { kind: "create", name };
    }
    default:
      return none;
  }
}
