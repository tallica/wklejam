import { describe, expect, it } from "vitest";
import { heldKind, clamp, keyAction, reselect, type Key } from "./keys";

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

describe("keyAction", () => {
  it("stops the selection at both ends", () => {
    expect(keyAction(key("ArrowLeft"), 0, 3)).toEqual({
      kind: "select",
      index: 0,
    });
    expect(keyAction(key("ArrowRight"), 2, 3)).toEqual({
      kind: "select",
      index: 2,
    });
    expect(keyAction(key("ArrowRight"), 0, 3)).toEqual({
      kind: "select",
      index: 1,
    });
  });

  it("moves from a selection past the end as if it were on the last card", () => {
    expect(keyAction(key("ArrowLeft"), 7, 3)).toEqual({
      kind: "select",
      index: 1,
    });
  });

  it("picks the nth card with Cmd+n", () => {
    expect(keyAction(key("3", { metaKey: true }), 0, 5)).toEqual({
      kind: "choose",
      index: 2,
      paste: true,
      plain: false,
    });
    expect(keyAction(key("1", { metaKey: true }), 4, 5)).toEqual({
      kind: "choose",
      index: 0,
      paste: true,
      plain: false,
    });
    expect(keyAction(key("6", { metaKey: true }), 0, 5)).toEqual({
      kind: "none",
    });
    expect(keyAction(key("0", { metaKey: true }), 0, 5)).toEqual({
      kind: "none",
    });
  });

  it("chooses with Enter, copying only with Shift", () => {
    expect(keyAction(key("Enter"), 1, 3)).toEqual({
      kind: "choose",
      index: 1,
      paste: true,
      plain: false,
    });
    expect(keyAction(key("Enter", { shiftKey: true }), 1, 3)).toEqual({
      kind: "choose",
      index: 1,
      paste: false,
      plain: false,
    });
  });

  it("pastes as plain text with Option+Enter and Option+Cmd+n", () => {
    expect(keyAction(key("Enter", { altKey: true }), 1, 3)).toEqual({
      kind: "choose",
      index: 1,
      paste: true,
      plain: true,
    });
    expect(keyAction(key("3", { altKey: true, metaKey: true }), 0, 5)).toEqual({
      kind: "choose",
      index: 2,
      paste: true,
      plain: true,
    });
    expect(
      keyAction(
        key("£", { altKey: true, metaKey: true, code: "Digit3" }),
        0,
        5,
      ),
    ).toEqual({ kind: "choose", index: 2, paste: true, plain: true });
    expect(
      keyAction(key("Enter", { altKey: true, shiftKey: true }), 1, 3),
    ).toEqual({ kind: "choose", index: 1, paste: false, plain: true });
    expect(keyAction(key("p", { altKey: true }), 1, 3)).toEqual({
      kind: "none",
    });
  });

  it("copies the selected card with Cmd+C, except while typing a search", () => {
    expect(keyAction(key("c", { metaKey: true }), 1, 3)).toEqual({
      kind: "choose",
      index: 1,
      paste: false,
      plain: false,
    });
    expect(
      keyAction(key("c", { metaKey: true }), 1, 3, {
        focused: false,
        query: "abc",
      }),
    ).toEqual({
      kind: "choose",
      index: 1,
      paste: false,
      plain: false,
    });
    expect(
      keyAction(key("c", { metaKey: true }), 1, 3, {
        focused: true,
        query: "abc",
      }),
    ).toEqual({ kind: "none" });
    expect(keyAction(key("c", { metaKey: true }), 0, 0)).toEqual({
      kind: "none",
    });
    expect(
      keyAction(key("c", { metaKey: true, shiftKey: true }), 1, 3),
    ).toEqual({ kind: "none" });
  });

  it("pins and deletes the selected card", () => {
    expect(keyAction(key("p"), 1, 3)).toEqual({ kind: "pin", index: 1 });
    expect(keyAction(key("Backspace"), 2, 3)).toEqual({
      kind: "delete",
      index: 2,
    });
    expect(keyAction(key("Delete"), 0, 3)).toEqual({
      kind: "delete",
      index: 0,
    });
  });

  it("goes back to the first card on Escape, then hides", () => {
    expect(keyAction(key("Escape"), 2, 3)).toEqual({ kind: "first" });
    expect(keyAction(key("Escape"), 0, 3)).toEqual({ kind: "hide" });
    expect(keyAction(key("Escape"), 2, 0)).toEqual({ kind: "hide" });
  });

  it("hides on Escape, even with no cards", () => {
    expect(keyAction(key("Escape"), 0, 0)).toEqual({ kind: "hide" });
  });

  it("does nothing with no cards, or for other keys and chords", () => {
    for (const k of [
      key("ArrowRight"),
      key("Enter"),
      key("1", { metaKey: true }),
    ]) {
      expect(keyAction(k, 0, 0)).toEqual({ kind: "none" });
    }
    for (const k of [
      key("x"),
      key("p", { metaKey: true }),
      key("Enter", { ctrlKey: true }),
      key("1", { altKey: true }),
    ]) {
      expect(keyAction(k, 0, 3)).toEqual({ kind: "none" });
    }
  });
});

describe("keyAction with search", () => {
  const typing = { focused: true, query: "ab" };

  it("focuses the field on /, even with no cards, but not while typing in it", () => {
    expect(keyAction(key("/"), 0, 3)).toEqual({ kind: "search" });
    expect(keyAction(key("/"), 0, 0)).toEqual({ kind: "search" });
    expect(keyAction(key("/", { metaKey: true }), 0, 3)).toEqual({
      kind: "none",
    });
    expect(keyAction(key("/"), 0, 3, typing)).toEqual({ kind: "none" });
  });

  it("leaves the field on Escape, clearing it, then hides", () => {
    expect(keyAction(key("Escape"), 0, 3, typing)).toEqual({
      kind: "clear-search",
    });
    expect(keyAction(key("Escape"), 0, 0, typing)).toEqual({
      kind: "clear-search",
    });
    expect(
      keyAction(key("Escape"), 0, 3, { focused: true, query: "" }),
    ).toEqual({
      kind: "clear-search",
    });
    expect(
      keyAction(key("Escape"), 0, 3, { focused: false, query: "ab" }),
    ).toEqual({
      kind: "clear-search",
    });
    expect(keyAction(key("Escape"), 0, 3)).toEqual({ kind: "hide" });
  });

  it("leaves typing keys to the field, but still moves and chooses", () => {
    for (const k of ["p", "Backspace", "Delete", "x"]) {
      expect(keyAction(key(k), 1, 3, typing)).toEqual({ kind: "none" });
    }
    expect(keyAction(key("ArrowRight"), 0, 3, typing)).toEqual({
      kind: "select",
      index: 1,
    });
    expect(keyAction(key("Enter"), 1, 3, typing)).toEqual({
      kind: "choose",
      index: 1,
      paste: true,
      plain: false,
    });
  });
});

describe("keyAction with labels", () => {
  it("switches the label filter on Tab, even with no cards", () => {
    expect(keyAction(key("Tab"), 0, 3)).toEqual({ kind: "label-tab", step: 1 });
    expect(keyAction(key("Tab", { shiftKey: true }), 0, 0)).toEqual({
      kind: "label-tab",
      step: -1,
    });
    expect(keyAction(key("Tab"), 0, 3, { focused: true, query: "a" })).toEqual({
      kind: "label-tab",
      step: 1,
    });
    expect(keyAction(key("Tab", { metaKey: true }), 0, 3)).toEqual({
      kind: "none",
    });
  });

  it("switches the label filter on ] and [, but not while typing", () => {
    expect(keyAction(key("]"), 0, 0)).toEqual({ kind: "label-tab", step: 1 });
    expect(keyAction(key("["), 0, 3)).toEqual({ kind: "label-tab", step: -1 });
    expect(keyAction(key("]"), 0, 3, { focused: true, query: "" })).toEqual({
      kind: "none",
    });
    expect(keyAction(key("[", { metaKey: true }), 0, 3)).toEqual({
      kind: "none",
    });
  });

  it("opens the picker on l for the selected card, but not while typing", () => {
    expect(keyAction(key("l"), 2, 3)).toEqual({ kind: "labels", index: 2 });
    expect(keyAction(key("l"), 0, 0)).toEqual({ kind: "none" });
    expect(keyAction(key("l"), 0, 3, { focused: true, query: "" })).toEqual({
      kind: "none",
    });
  });
});

describe("keyAction with snippets", () => {
  it("opens the snippet form on s for the selected card, but not while typing", () => {
    expect(keyAction(key("s"), 2, 3)).toEqual({ kind: "snippet", index: 2 });
    expect(keyAction(key("s"), 0, 0)).toEqual({ kind: "none" });
    expect(keyAction(key("s"), 0, 3, { focused: true, query: "" })).toEqual({
      kind: "none",
    });
    expect(keyAction(key("s", { metaKey: true }), 0, 3)).toEqual({
      kind: "none",
    });
  });

  it("edits the selected card on e, but not while typing", () => {
    expect(keyAction(key("e"), 1, 3)).toEqual({ kind: "edit", index: 1 });
    expect(keyAction(key("e"), 0, 3, { focused: true, query: "" })).toEqual({
      kind: "none",
    });
    expect(keyAction(key("e", { ctrlKey: true }), 0, 3)).toEqual({
      kind: "none",
    });
  });

  it("opens the menu on m, even with no cards, but not while typing", () => {
    expect(keyAction(key("m"), 2, 3)).toEqual({ kind: "menu" });
    expect(keyAction(key("m"), 0, 0)).toEqual({ kind: "menu" });
    expect(keyAction(key("m"), 0, 3, { focused: true, query: "" })).toEqual({
      kind: "none",
    });
    for (const mod of ["metaKey", "ctrlKey", "altKey"] as const) {
      expect(keyAction(key("m", { [mod]: true }), 0, 3)).toEqual({
        kind: "none",
      });
    }
  });

  it("opens an empty snippet form on n, even with no cards, but not while typing", () => {
    expect(keyAction(key("n"), 2, 3)).toEqual({ kind: "new-snippet" });
    expect(keyAction(key("n"), 0, 0)).toEqual({ kind: "new-snippet" });
    expect(keyAction(key("n"), 0, 3, { focused: false, query: "ab" })).toEqual({
      kind: "new-snippet",
    });
    expect(keyAction(key("n"), 0, 0, { focused: true, query: "" })).toEqual({
      kind: "none",
    });
    expect(keyAction(key("n"), 0, 3, { focused: true, query: "" })).toEqual({
      kind: "none",
    });
    for (const mod of ["metaKey", "ctrlKey", "altKey"] as const) {
      expect(keyAction(key("n", { [mod]: true }), 0, 3)).toEqual({
        kind: "none",
      });
    }
  });
});

describe("keyAction opening a URL", () => {
  it("opens the selected card on o, but not while typing", () => {
    expect(keyAction(key("o"), 1, 3)).toEqual({ kind: "open", index: 1 });
    expect(keyAction(key("o"), 0, 3, { focused: true, query: "" })).toEqual({
      kind: "none",
    });
    expect(keyAction(key("o", { metaKey: true }), 0, 3)).toEqual({
      kind: "none",
    });
  });
});

describe("leaving the search field", () => {
  it("blurs on Down or Up, so the action keys apply to the result", () => {
    const typing = { focused: true, query: "ab" };
    expect(keyAction(key("ArrowDown"), 0, 3, typing)).toEqual({
      kind: "leave-search",
    });
    expect(keyAction(key("ArrowUp"), 0, 0, typing)).toEqual({
      kind: "leave-search",
    });
    expect(keyAction(key("ArrowDown"), 0, 3)).toEqual({ kind: "none" });
    expect(keyAction(key("p"), 1, 3, { focused: false, query: "ab" })).toEqual({
      kind: "pin",
      index: 1,
    });
  });
});

describe("heldKind", () => {
  const typing = { focused: true, query: "foo" };

  it("holds the keys that choose a card until the results are in", () => {
    expect(heldKind(key("Enter"), typing, "")).toBe("choose");
    expect(heldKind(key("Enter", { shiftKey: true }), typing, "fo")).toBe(
      "choose",
    );
    expect(heldKind(key("9", { metaKey: true }), typing, "")).toBe("choose");
  });

  it("holds a move, so that it starts from the first result", () => {
    expect(heldKind(key("ArrowRight"), typing, "")).toBe("select");
    expect(heldKind(key("ArrowLeft"), typing, "")).toBe("select");
  });

  it("holds the keys that change a card once the field is left", () => {
    const left = { focused: false, query: "foo" };
    expect(heldKind(key("Backspace"), left, "")).toBe("delete");
    expect(heldKind(key("p"), left, "")).toBe("pin");
    expect(heldKind(key("Backspace"), typing, "")).toBeNull();
  });

  it("lets every key through when the cards answer the query", () => {
    expect(heldKind(key("Enter"), typing, "foo")).toBeNull();
    expect(
      heldKind(key("Enter"), { focused: true, query: " foo " }, "foo"),
    ).toBeNull();
  });

  it("never holds typing, leaving the field or Esc", () => {
    for (const k of ["a", "ArrowDown", "Tab", "Escape"]) {
      expect(heldKind(key(k), typing, "")).toBeNull();
    }
  });
});

describe("reselect", () => {
  it("follows the card across a list that gained one in front", () => {
    expect(reselect(["new", "a", "b"], "a", 0)).toBe(1);
  });

  it("falls back to the clamped index when the card is gone", () => {
    expect(reselect(["a", "b"], "gone", 5)).toBe(1);
    expect(reselect([], undefined, 2)).toBe(0);
    expect(reselect(["a", "b"], undefined, 1)).toBe(1);
  });
});

describe("clamp", () => {
  it("keeps the selection on a card", () => {
    expect(clamp(5, 3)).toBe(2);
    expect(clamp(-1, 3)).toBe(0);
    expect(clamp(2, 0)).toBe(0);
  });
});

describe("keyAction with modifiers", () => {
  it("takes a plain key only without Cmd, Control or Option", () => {
    const plain = [
      ["/", { kind: "search" }],
      ["n", { kind: "new-snippet" }],
      ["m", { kind: "menu" }],
      ["[", { kind: "label-tab", step: -1 }],
      ["]", { kind: "label-tab", step: 1 }],
      ["ArrowLeft", { kind: "select", index: 0 }],
      ["ArrowRight", { kind: "select", index: 2 }],
      ["p", { kind: "pin", index: 1 }],
      ["l", { kind: "labels", index: 1 }],
      ["s", { kind: "snippet", index: 1 }],
      ["e", { kind: "edit", index: 1 }],
      ["o", { kind: "open", index: 1 }],
      ["Backspace", { kind: "delete", index: 1 }],
      ["Delete", { kind: "delete", index: 1 }],
    ] as const;
    for (const mods of combos) {
      const held = mods.metaKey || mods.ctrlKey || mods.altKey;
      for (const [k, action] of plain) {
        expect(
          keyAction(key(k, mods), 1, 3),
          JSON.stringify([k, mods]),
        ).toEqual(held ? { kind: "none" } : action);
      }
      expect(keyAction(key("Tab", mods), 1, 3), JSON.stringify(mods)).toEqual(
        held
          ? { kind: "none" }
          : { kind: "label-tab", step: mods.shiftKey ? -1 : 1 },
      );
    }
  });

  it("takes Esc whatever is held", () => {
    for (const mods of combos) {
      expect(keyAction(key("Escape", mods), 0, 3)).toEqual({ kind: "hide" });
    }
  });
});
