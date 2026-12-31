import { describe, expect, it } from "vitest";
import { Outcome } from "../../bindings/github.com/tallica/wklejam/internal/ui/models";
import {
  emptyMessage,
  errorText,
  failureNotice,
  outcomeNotice,
} from "./notice";

describe("outcomeNotice", () => {
  it("says nothing when the choose did what was asked", () => {
    expect(outcomeNotice(Outcome.Pasted)).toBe("");
    expect(outcomeNotice(Outcome.Copied)).toBe("");
  });

  it("leaves a missing grant to the hint", () => {
    expect(outcomeNotice(Outcome.NoGrant)).toBe("");
  });

  it("explains a copy that was meant to paste", () => {
    expect(outcomeNotice(Outcome.NoApp)).toContain("has quit");
    expect(outcomeNotice(Outcome.PasteFailed)).toContain("Cmd+V pastes it");
  });
});

describe("errorText", () => {
  it("takes an Error's message and anything else as it is", () => {
    expect(errorText(new Error("pasteboard busy"))).toBe("pasteboard busy");
    expect(errorText("item not found")).toBe("item not found");
    expect(errorText(new Error(""))).toBe("");
  });
});

describe("failureNotice", () => {
  it("names the error and offers no Cmd+V", () => {
    const n = failureNotice(new Error("pasteboard busy"));
    expect(n).toContain("pasteboard busy");
    expect(n).not.toContain("Cmd+V");
    expect(failureNotice("item not found")).toContain("item not found");
  });

  it("still says something for a blank error", () => {
    expect(failureNotice(new Error(" "))).toContain("unknown error");
  });
});

describe("emptyMessage", () => {
  it("tells a search, the Pinned and Snippets tabs, a label and an empty history apart", () => {
    expect(emptyMessage("abc", "snippets")).toBe("No card matches.");
    expect(emptyMessage("", "pinned")).toContain("No pinned cards");
    expect(emptyMessage("", "snippets")).toContain("No snippets yet");
    expect(emptyMessage("", "snippets")).toContain("Press n");
    expect(emptyMessage("", "some-label")).toBe("No cards under this label.");
    expect(emptyMessage("", "")).toContain("Nothing copied yet");
  });
});
