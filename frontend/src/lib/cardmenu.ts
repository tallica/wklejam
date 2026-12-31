// The menu a right-click on a card opens: which items a card gets, and what
// each does. The labels and keys are in internal/ui/cardmenu.go.
import {
  CardItem,
  type Card,
} from "../../bindings/github.com/tallica/wklejam/internal/ui";
import { webURL } from "./card";
import type { Action } from "./keys";
import { isSnippet } from "./snippets";

export function cardItems(
  card: Pick<Card, "kind" | "text" | "formatted" | "pinned" | "title">,
): CardItem[] {
  const text = card.kind === "text";
  const snippet = isSnippet(card);
  const shown: [CardItem, boolean][] = [
    [CardItem.CardPaste, true],
    [CardItem.CardPastePlain, card.formatted],
    [CardItem.CardCopy, true],
    [CardItem.CardCopyPlain, card.formatted],
    [CardItem.CardOpen, text && webURL(card.text) !== null],
    [CardItem.CardEdit, text && !snippet],
    [CardItem.CardSaveSnippet, text && !snippet],
    [CardItem.CardEditSnippet, text && snippet],
    [CardItem.CardPin, !card.pinned],
    [CardItem.CardUnpin, card.pinned],
    [CardItem.CardLabels, true],
    [CardItem.CardDelete, true],
  ];
  return shown.filter(([, show]) => show).map(([item]) => item);
}

// cardAction is what item does to the card at index: what its key does there.
export function cardAction(item: CardItem, index: number): Action {
  switch (item) {
    case CardItem.CardPaste:
      return { kind: "choose", index, paste: true, plain: false };
    case CardItem.CardPastePlain:
      return { kind: "choose", index, paste: true, plain: true };
    case CardItem.CardCopy:
      return { kind: "choose", index, paste: false, plain: false };
    case CardItem.CardCopyPlain:
      return { kind: "choose", index, paste: false, plain: true };
    case CardItem.CardOpen:
      return { kind: "open", index };
    case CardItem.CardEdit:
      return { kind: "edit", index };
    case CardItem.CardSaveSnippet:
    case CardItem.CardEditSnippet:
      return { kind: "snippet", index };
    case CardItem.CardPin:
    case CardItem.CardUnpin:
      return { kind: "pin", index };
    case CardItem.CardLabels:
      return { kind: "labels", index };
    case CardItem.CardDelete:
      return { kind: "delete", index };
    case CardItem.$zero:
      return { kind: "none" };
  }
}
