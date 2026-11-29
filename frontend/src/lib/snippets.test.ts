import { describe, expect, it } from "vitest";
import type { Key } from "./keys";
import { formAction, isSnippet } from "./snippets";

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

describe("formAction", () => {
  it("saves on Enter and closes on Esc", () => {
    expect(formAction(key("Enter"))).toEqual({ kind: "save" });
    expect(formAction(key("Escape"))).toEqual({ kind: "close" });
  });

  it("leaves Tab, typing and shortcuts to the fields", () => {
    expect(formAction(key("Tab"))).toEqual({ kind: "none" });
    expect(formAction(key("a"))).toEqual({ kind: "none" });
    expect(formAction(key("Enter", { metaKey: true }))).toEqual({
      kind: "none",
    });
  });
});

describe("isSnippet", () => {
  it("needs a pin and a title", () => {
    expect(isSnippet({ pinned: true, title: "deploy" })).toBe(true);
    expect(isSnippet({ pinned: true, title: "" })).toBe(false);
    expect(isSnippet({ pinned: false, title: "deploy" })).toBe(false);
  });
});
