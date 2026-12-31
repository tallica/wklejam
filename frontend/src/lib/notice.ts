import { pinnedTab, snippetsTab } from "./snippets";
import { Outcome } from "../../bindings/github.com/tallica/wklejam/internal/ui/models";

// The panel's notices about the last card chosen. A paste hides the panel
// first, so the user may only see them when it next opens.

// outcomeNotice is empty when the choose did what was asked, or when the
// Accessibility hint already says why it only copied.
export function outcomeNotice(outcome: Outcome): string {
  switch (outcome) {
    case Outcome.NoApp:
      return "The app you were in has quit, so the last card was copied, not pasted.";
    case Outcome.PasteFailed:
      return "The last card was copied but could not be pasted; Cmd+V pastes it.";
    case Outcome.Pasted:
    case Outcome.Copied:
    case Outcome.NoGrant:
    case Outcome.$zero:
      return "";
    default:
      return outcome satisfies never;
  }
}

export function errorText(err: unknown): string {
  return err instanceof Error ? err.message : String(err);
}

// failureNotice is for a choose that failed before anything was copied.
export function failureNotice(err: unknown): string {
  const why = errorText(err);
  return `The last card could not be copied: ${why.trim() || "unknown error"}.`;
}

export function emptyMessage(query: string, filter: string): string {
  if (query !== "") return "No card matches.";
  if (filter === pinnedTab)
    return "No pinned cards. Press p on a card to pin it.";
  if (filter === snippetsTab)
    return "No snippets yet. Press n to write one, or s on a text card to save it.";
  if (filter !== "") return "No cards under this label.";
  return "Nothing copied yet. Copy something in any app and it shows up here.";
}
