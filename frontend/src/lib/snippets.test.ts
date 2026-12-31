import { describe, expect, it } from "vitest";
import type { Key } from "./keys";
import { formAction, isSnippet, savedText } from "./snippets";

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

describe("formAction", () => {
  it("saves on Enter outside the text and closes on Esc", () => {
    expect(formAction(key("Enter"), false)).toEqual({ kind: "save" });
    expect(formAction(key("Escape"), false)).toEqual({ kind: "close" });
    expect(formAction(key("Escape"), true)).toEqual({ kind: "close" });
  });

  it("leaves Enter in the text to make a new line", () => {
    expect(formAction(key("Enter"), true)).toEqual({ kind: "none" });
  });

  it("saves on Cmd+Enter from any field", () => {
    expect(formAction(key("Enter", { metaKey: true }), false)).toEqual({
      kind: "save",
    });
    expect(formAction(key("Enter", { metaKey: true }), true)).toEqual({
      kind: "save",
    });
  });

  it("leaves Tab, typing and other shortcuts to the fields", () => {
    expect(formAction(key("Tab"), false)).toEqual({ kind: "none" });
    expect(formAction(key("a"), true)).toEqual({ kind: "none" });
    expect(
      formAction(key("Enter", { metaKey: true, shiftKey: true }), true),
    ).toEqual({ kind: "none" });
    expect(formAction(key("Enter", { altKey: true }), false)).toEqual({
      kind: "none",
    });
    expect(formAction(key("Enter", { ctrlKey: true }), false)).toEqual({
      kind: "none",
    });
  });
});

describe("savedText", () => {
  it("keeps the original line endings when the text was not edited", () => {
    expect(savedText("a\r\nb\rc", "a\nb\nc")).toBe("a\r\nb\rc");
  });

  it("takes the edited text as typed", () => {
    expect(savedText("a\r\nb", "a\nb2")).toBe("a\nb2");
    expect(savedText("a\nb", " a\nb")).toBe(" a\nb");
  });
});

describe("isSnippet", () => {
  it("needs a pin and a title", () => {
    expect(isSnippet({ pinned: true, title: "deploy" })).toBe(true);
    expect(isSnippet({ pinned: true, title: "" })).toBe(false);
    expect(isSnippet({ pinned: false, title: "deploy" })).toBe(false);
  });
});

describe("formAction with modifiers", () => {
  it("closes on Esc only without Cmd, Control or Option", () => {
    for (const mods of combos) {
      const held = mods.metaKey || mods.ctrlKey || mods.altKey;
      for (const inText of [false, true]) {
        expect(
          formAction(key("Escape", mods), inText),
          JSON.stringify(mods),
        ).toEqual({ kind: held ? "none" : "close" });
      }
    }
  });

  it("saves on Cmd+Enter, or on Enter outside the text", () => {
    for (const mods of combos) {
      const held = mods.metaKey || mods.ctrlKey || mods.altKey;
      const command =
        mods.metaKey && !mods.shiftKey && !mods.ctrlKey && !mods.altKey;
      for (const inText of [false, true]) {
        expect(
          formAction(key("Enter", mods), inText),
          JSON.stringify([inText, mods]),
        ).toEqual({
          kind: command || (!held && !inText) ? "save" : "none",
        });
      }
    }
  });
});
