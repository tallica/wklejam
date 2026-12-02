import { describe, expect, it } from "vitest";
import {
  ago,
  chars,
  cssColor,
  fileSize,
  highlight,
  linkParts,
  looksLikeCode,
  shownText,
  textSize,
  webURL,
} from "./card";

describe("looksLikeCode", () => {
  it("spots code", () => {
    expect(looksLikeCode("func main() {\n\tfmt.Println(1)\n}")).toBe(true);
    expect(looksLikeCode("const x = (a) => a + 1;")).toBe(true);
  });

  it("leaves prose and blank text alone", () => {
    expect(
      looksLikeCode("Meet at noon by the station.\nBring the tickets."),
    ).toBe(false);
    expect(looksLikeCode("   \n")).toBe(false);
  });
});

describe("ago", () => {
  const now = 1_800_000_000_000;
  it("counts in the largest whole unit", () => {
    expect(ago(now - 5_000, now)).toBe("now");
    expect(ago(now - 5 * 60_000, now)).toBe("5m");
    expect(ago(now - 3 * 3_600_000, now)).toBe("3h");
    expect(ago(now - 2 * 86_400_000, now)).toBe("2d");
  });

  it("treats a time ahead of now as now", () => {
    expect(ago(now + 60_000, now)).toBe("now");
  });
});

describe("highlight", () => {
  it("marks words that start with a term, ignoring case", () => {
    expect(highlight("Hello world, wow", "wo")).toEqual([
      { text: "Hello ", match: false },
      { text: "wo", match: true },
      { text: "rld, ", match: false },
      { text: "wo", match: true },
      { text: "w", match: false },
    ]);
  });

  it("ignores accents on either side, marking the original text", () => {
    expect(highlight("un café", "cafe")).toEqual([
      { text: "un ", match: false },
      { text: "café", match: true },
    ]);
    expect(highlight("cafe au lait", "CAFÉ")).toEqual([
      { text: "cafe", match: true },
      { text: " au lait", match: false },
    ]);
  });

  it("keeps a combining mark in the run of its letter", () => {
    expect(highlight("un cafe\u0301 au", "cafe")).toEqual([
      { text: "un ", match: false },
      { text: "cafe\u0301", match: true },
      { text: " au", match: false },
    ]);
    expect(highlight("cafe", "cafe\u0301")).toEqual([
      { text: "cafe", match: true },
    ]);
  });

  it("does not mark inside a word", () => {
    expect(highlight("sword", "word")).toEqual([
      { text: "sword", match: false },
    ]);
  });

  it("takes each term, and treats syntax characters as plain text", () => {
    expect(highlight("a.c (x) ab", "a.c (x)")).toEqual([
      { text: "a.c", match: true },
      { text: " ", match: false },
      { text: "(x)", match: true },
      { text: " ab", match: false },
    ]);
  });

  it("leaves text alone when the query has nothing to match", () => {
    expect(highlight("a b", "")).toEqual([{ text: "a b", match: false }]);
    expect(highlight("a - b", " - ")).toEqual([
      { text: "a - b", match: false },
    ]);
  });
});

describe("webURL", () => {
  it("takes one http or https address", () => {
    expect(webURL(" https://example.com/a?b=c\n")).toBe(
      "https://example.com/a?b=c",
    );
    expect(webURL("http://example.com")).toBe("http://example.com/");
  });
  it("refuses other schemes and text around the address", () => {
    expect(webURL("file:///etc/passwd")).toBeNull();
    expect(webURL("javascript:alert(1)")).toBeNull();
    expect(webURL("see https://example.com")).toBeNull();
    expect(webURL("https://a.example\nhttps://b.example")).toBeNull();
    expect(webURL("example.com")).toBeNull();
    expect(webURL("")).toBeNull();
  });
});

describe("linkParts", () => {
  it("splits the host from the rest", () => {
    expect(linkParts("https://www.example.com/a/b?c=d#e")).toEqual({
      host: "example.com",
      hostname: "www.example.com",
      rest: "/a/b?c=d#e",
    });
  });

  it("drops a bare slash and decodes the path", () => {
    expect(linkParts("https://example.com/")).toEqual({
      host: "example.com",
      hostname: "example.com",
      rest: "",
    });
    expect(linkParts("https://example.com/caf%C3%A9").rest).toBe("/café");
  });

  it("keeps a malformed escape", () => {
    expect(linkParts("https://example.com/%E0%A4%A").rest).toBe("/%E0%A4%A");
  });
});

describe("cssColor", () => {
  it("takes hex and colour functions alone", () => {
    expect(cssColor(" #FF8800\n")).toBe("#FF8800");
    for (const c of [
      "#fff",
      "#ffff",
      "#ff880080",
      "rgb(255, 136, 0)",
      "rgba(255,136,0,.5)",
      "hsl(32deg 100% 50% / 50%)",
      "oklch(0.7 0.18 55)",
      "lab(62% 40 70)",
    ]) {
      expect(cssColor(c)).toBe(c);
    }
  });
  it("refuses names, bare hex and text around a value", () => {
    for (const t of [
      "red",
      "ff8800",
      "#ff888",
      "#ff8800 is orange",
      "color: #ff8800;",
      "rgb(255, 0, 0); rgb(0, 0, 255)",
      "rgb()",
      "url(x)",
      "#abc\n#def",
      "",
    ]) {
      expect(cssColor(t)).toBeNull();
    }
  });
});

describe("shownText", () => {
  it("drops leading blank lines and, for prose, spaces", () => {
    expect(shownText("\n\n  GROHE 26358000\nmore", false)).toBe(
      "GROHE 26358000\nmore",
    );
  });

  it("keeps the first line's indentation in code", () => {
    expect(shownText("\n  \n\tif x {\n\t}", true)).toBe("\tif x {\n\t}");
  });
});

describe("textSize", () => {
  it("steps down as the text grows", () => {
    expect(textSize("purist")).toBe(22);
    expect(textSize("two\nlines")).toBe(16);
    expect(textSize("czy maść clotrimazolum można stosować")).toBe(16);
    expect(textSize("x".repeat(81))).toBe(13);
  });
});

describe("chars", () => {
  it("counts, then rounds to thousands", () => {
    expect(chars(1)).toBe("1 char");
    expect(chars(42)).toBe("42 chars");
    expect(chars(1234)).toBe("1.2k chars");
    expect(chars(23_456)).toBe("23k chars");
  });
});

describe("fileSize", () => {
  it("uses Finder's decimal units", () => {
    expect(fileSize(1)).toBe("1 byte");
    expect(fileSize(830)).toBe("830 bytes");
    expect(fileSize(1400)).toBe("1.4 kB");
    expect(fileSize(830_000)).toBe("830 kB");
    expect(fileSize(999_900)).toBe("1.0 MB");
    expect(fileSize(12_300_000)).toBe("12 MB");
    expect(fileSize(2_500_000_000)).toBe("2.5 GB");
  });
});
