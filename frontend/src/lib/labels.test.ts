import { describe, expect, it } from "vitest";
import type { Key } from "./keys";
import { cycle, dots, pickerAction, toggled, type PickerState } from "./labels";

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

describe("cycle", () => {
  it("goes from All through each label and wraps", () => {
    expect(cycle(["a", "b"], "", 1)).toBe("a");
    expect(cycle(["a", "b"], "b", 1)).toBe("");
    expect(cycle(["a", "b"], "", -1)).toBe("b");
    expect(cycle(["a", "b"], "a", -1)).toBe("");
  });

  it("stays on All with no labels, and treats an unknown filter as All", () => {
    expect(cycle([], "", 1)).toBe("");
    expect(cycle(["a"], "gone", 1)).toBe("a");
  });
});

describe("dots and toggled", () => {
  it("colours a card by its labels, in label order", () => {
    const labels = [
      { id: "a", color: "red" },
      { id: "b", color: "blue" },
      { id: "c", color: "green" },
    ];
    expect(dots(["c", "a", "gone"], labels)).toEqual(["red", "green"]);
    expect(dots([], labels)).toEqual([]);
  });

  it("adds a missing id and removes a present one", () => {
    expect(toggled(["a"], "b")).toEqual(["a", "b"]);
    expect(toggled(["a", "b"], "a")).toEqual(["b"]);
  });
});

describe("pickerAction", () => {
  const labels = [
    { id: "a", name: "Work" },
    { id: "b", name: "Home" },
  ];
  const state = (s: Partial<PickerState> = {}): PickerState => ({
    typed: "",
    highlighted: 0,
    renaming: "",
    ...s,
  });

  it("creates a label from the typed name on Enter", () => {
    expect(
      pickerAction(key("Enter"), labels, state({ typed: " Ideas " })),
    ).toEqual({ kind: "create", name: "Ideas" });
    expect(pickerAction(key("Enter"), [], state({ typed: "First" }))).toEqual({
      kind: "create",
      name: "First",
    });
  });

  it("toggles instead when the typed name is a label's, ignoring case", () => {
    expect(
      pickerAction(key("Enter"), labels, state({ typed: "home" })),
    ).toEqual({
      kind: "toggle",
      id: "b",
    });
  });

  it("toggles the highlighted label on Enter with nothing typed", () => {
    expect(
      pickerAction(key("Enter"), labels, state({ highlighted: 1 })),
    ).toEqual({
      kind: "toggle",
      id: "b",
    });
    expect(pickerAction(key("Enter"), [], state())).toEqual({ kind: "none" });
    expect(pickerAction(key("Enter"), labels, state({ typed: "  " }))).toEqual({
      kind: "toggle",
      id: "a",
    });
  });

  it("moves the highlight with the arrows, wrapping", () => {
    expect(
      pickerAction(key("ArrowDown"), labels, state({ highlighted: 1 })),
    ).toEqual({
      kind: "move",
      index: 0,
    });
    expect(pickerAction(key("ArrowUp"), labels, state())).toEqual({
      kind: "move",
      index: 1,
    });
    expect(pickerAction(key("ArrowDown"), [], state())).toEqual({
      kind: "none",
    });
  });

  it("renames the highlighted label to the typed name", () => {
    expect(
      pickerAction(
        key("r", { metaKey: true }),
        labels,
        state({ highlighted: 1 }),
      ),
    ).toEqual({
      kind: "start-rename",
      id: "b",
    });
    const renaming = state({ renaming: "b", typed: " Family " });
    expect(pickerAction(key("Enter"), labels, renaming)).toEqual({
      kind: "rename",
      id: "b",
      name: "Family",
    });
    expect(
      pickerAction(key("Enter"), labels, state({ renaming: "b" })),
    ).toEqual({
      kind: "none",
    });
  });

  it("deletes the highlighted label on Cmd+Backspace, not mid-rename", () => {
    expect(
      pickerAction(key("Backspace", { metaKey: true }), labels, state()),
    ).toEqual({
      kind: "delete",
      id: "a",
    });
    expect(
      pickerAction(
        key("Backspace", { metaKey: true }),
        labels,
        state({ renaming: "a" }),
      ),
    ).toEqual({ kind: "none" });
    expect(
      pickerAction(key("Backspace", { metaKey: true }), [], state()),
    ).toEqual({
      kind: "none",
    });
  });

  it("keeps the highlight on the renamed label while renaming", () => {
    expect(
      pickerAction(key("ArrowDown"), labels, state({ renaming: "a" })),
    ).toEqual({ kind: "none" });
  });

  it("swallows Tab so focus stays in the input", () => {
    expect(pickerAction(key("Tab"), labels, state())).toEqual({ kind: "stay" });
  });

  it("leaves a rename on Escape before it closes the picker", () => {
    expect(
      pickerAction(key("Escape"), labels, state({ renaming: "a" })),
    ).toEqual({
      kind: "cancel-rename",
    });
    expect(pickerAction(key("Escape"), labels, state())).toEqual({
      kind: "close",
    });
  });

  it("leaves other keys to the input", () => {
    for (const k of [
      key("l"),
      key("x"),
      key("Backspace"),
      key("Enter", { ctrlKey: true }),
    ]) {
      expect(pickerAction(k, labels, state())).toEqual({ kind: "none" });
    }
  });
});
