import { describe, expect, it } from "vitest";
import { nearCards } from "./strip";

describe("nearCards", () => {
  it("starts with the cards in view and a view's worth after them", () => {
    expect(nearCards(0, 500, 100)).toEqual([0, 10]);
  });

  it("covers a view's worth on both sides once scrolled", () => {
    expect(nearCards(10_000, 500, 100)).toEqual([95, 110]);
  });

  it("reaches fewer cards when they are wider", () => {
    expect(nearCards(10_000, 500, 200)).toEqual([47, 55]);
  });

  it("has the only card when there is no second one to measure to", () => {
    expect(nearCards(0, 500, 0)).toEqual([0, 0]);
  });
});
