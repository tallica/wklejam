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
