import { describe, expect, it } from "vitest";
import { ago, looksLikeCode } from "./card";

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
