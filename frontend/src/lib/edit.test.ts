import { describe, expect, it } from "vitest";
import { editAction } from "./edit";
import type { Key } from "./keys";

function key(k: string, mods: Partial<Key> = {}): Key {
  return {
    key: k,
    metaKey: false,
    shiftKey: false,
    ctrlKey: false,
    altKey: false,
    ...mods,
  };
}

// Every way of holding the four modifiers.
const combos = Array.from({ length: 16 }, (_, i) => ({
  metaKey: (i & 1) !== 0,
  shiftKey: (i & 2) !== 0,
  ctrlKey: (i & 4) !== 0,
  altKey: (i & 8) !== 0,
}));

describe("editAction", () => {
  it("replaces on Cmd+Enter and adds a card on Cmd+Shift+Enter", () => {
    expect(editAction(key("Enter", { metaKey: true }))).toEqual({
      kind: "replace",
    });
    expect(editAction(key("Enter", { metaKey: true, shiftKey: true }))).toEqual(
      {
        kind: "add",
      },
    );
  });

  it("closes on Esc", () => {
    expect(editAction(key("Escape"))).toEqual({ kind: "close" });
  });

  it("leaves Enter, typing and other shortcuts to the text", () => {
    expect(editAction(key("Enter"))).toEqual({ kind: "none" });
    expect(editAction(key("Enter", { shiftKey: true }))).toEqual({
      kind: "none",
    });
    expect(editAction(key("Enter", { metaKey: true, altKey: true }))).toEqual({
      kind: "none",
    });
    expect(editAction(key("Enter", { metaKey: true, ctrlKey: true }))).toEqual({
      kind: "none",
    });
    expect(editAction(key("a", { metaKey: true }))).toEqual({ kind: "none" });
  });
});

describe("editAction with modifiers", () => {
  it("closes on Esc only without Cmd, Control or Option", () => {
    for (const mods of combos) {
      const held = mods.metaKey || mods.ctrlKey || mods.altKey;
      expect(editAction(key("Escape", mods)), JSON.stringify(mods)).toEqual({
        kind: held ? "none" : "close",
      });
    }
  });

  it("takes Enter only with Cmd and neither Control nor Option", () => {
    for (const mods of combos) {
      const command = mods.metaKey && !mods.ctrlKey && !mods.altKey;
      expect(editAction(key("Enter", mods)), JSON.stringify(mods)).toEqual({
        kind: command ? (mods.shiftKey ? "add" : "replace") : "none",
      });
    }
  });
});
