import { describe, expect, it } from "vitest";
import { cardQueue } from "./queue";

// slow acts after a few turns of the event loop, as a call to the app does.
function slow(done: string[], name: string): () => Promise<void> {
  return async () => {
    done.push(`${name} starts`);
    await new Promise((r) => setTimeout(r, 5));
    done.push(`${name} ends`);
  };
}

describe("cardQueue", () => {
  it("finishes one key before the next starts", async () => {
    const add = cardQueue();
    const done: string[] = [];
    await Promise.all([
      add("delete", slow(done, "first")),
      add("delete", slow(done, "second")),
    ]);
    expect(done).toEqual([
      "first starts",
      "first ends",
      "second starts",
      "second ends",
    ]);
  });

  it("drops keys from when a choose is queued until it is done", async () => {
    const add = cardQueue();
    const done: string[] = [];
    const move = add("select", slow(done, "move"));
    const choose = add("choose", slow(done, "choose"));
    await add("choose", slow(done, "again"));
    await move;
    await add("delete", slow(done, "delete"));
    await choose;
    expect(done).toEqual([
      "move starts",
      "move ends",
      "choose starts",
      "choose ends",
    ]);
    await add("choose", slow(done, "later"));
    expect(done).toContain("later ends");
  });

  it("goes on after a key that failed, which its caller hears of", async () => {
    const add = cardQueue();
    const done: string[] = [];
    const failed = add("choose", () => Promise.reject(new Error("no")));
    await expect(failed).rejects.toThrow("no");
    await add("choose", slow(done, "next"));
    expect(done).toContain("next ends");
  });
});
