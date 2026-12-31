import { describe, expect, it } from "vitest";
import { CardItem } from "../../bindings/github.com/tallica/wklejam/internal/ui";
// Written by internal/ui/cardmenu_test.go from the menu it builds.
import golden from "../../../internal/ui/testdata/cardmenu.golden?raw";
import { cardAction, cardItems } from "./cardmenu";
import { keyAction, type Key } from "./keys";

const plain = {
  kind: "text",
  text: "hello there",
  formatted: false,
  pinned: false,
  title: "",
};

const usual: CardItem[] = [
  CardItem.CardPaste,
  CardItem.CardCopy,
  CardItem.CardEdit,
  CardItem.CardSaveSnippet,
  CardItem.CardPin,
  CardItem.CardLabels,
  CardItem.CardDelete,
];

const notText: CardItem[] = [
  CardItem.CardPaste,
  CardItem.CardCopy,
  CardItem.CardPin,
  CardItem.CardLabels,
  CardItem.CardDelete,
];

describe("cardItems", () => {
  it.each([
    ["plain text", plain, usual],
    [
      "formatted text",
      { ...plain, formatted: true },
      [
        CardItem.CardPaste,
        CardItem.CardPastePlain,
        CardItem.CardCopy,
        CardItem.CardCopyPlain,
        ...usual.slice(2),
      ],
    ],
    [
      "a link",
      { ...plain, text: "https://example.com/page" },
      [...usual.slice(0, 2), CardItem.CardOpen, ...usual.slice(2)],
    ],
    [
      "a snippet",
      { ...plain, pinned: true, title: "Greeting" },
      [
        CardItem.CardPaste,
        CardItem.CardCopy,
        CardItem.CardEditSnippet,
        CardItem.CardUnpin,
        CardItem.CardLabels,
        CardItem.CardDelete,
      ],
    ],
    [
      "a pinned card with no title",
      { ...plain, pinned: true },
      [
        CardItem.CardPaste,
        CardItem.CardCopy,
        CardItem.CardEdit,
        CardItem.CardSaveSnippet,
        CardItem.CardUnpin,
        CardItem.CardLabels,
        CardItem.CardDelete,
      ],
    ],
    ["an unpinned card with a title", { ...plain, title: "Greeting" }, usual],
    ["an image", { ...plain, kind: "image", text: "" }, notText],
    ["files", { ...plain, kind: "files", text: "" }, notText],
  ])("gives %s its items", (_, card, want) => {
    expect(cardItems(card)).toEqual(want);
  });
});

// The key a menu item shows, read from its accelerator such as Option+RETURN.
function shownKey(accelerator: string): Key {
  const parts = accelerator.split("+");
  const name = parts.pop()!;
  const named: Record<string, string> = {
    RETURN: "Enter",
    BACKSPACE: "Backspace",
  };
  return {
    key: named[name] ?? name.toLowerCase(),
    metaKey: parts.includes("Cmd"),
    shiftKey: parts.includes("Shift"),
    ctrlKey: parts.includes("Ctrl"),
    altKey: parts.includes("Option"),
  };
}

describe("cardAction", () => {
  const shown = golden
    .trim()
    .split("\n")
    .filter((line) => line !== "---")
    .map((line) => line.split(" ") as [CardItem, string]);

  it("is checked for every item", () => {
    expect(shown.map(([item]) => item).sort()).toEqual(
      Object.values(CardItem)
        .filter((item) => item !== CardItem.$zero)
        .sort(),
    );
  });

  it.each(shown)("does for %s what %s does", (item, accelerator) => {
    expect(cardAction(item, 1)).toEqual(keyAction(shownKey(accelerator), 1, 3));
  });
});
