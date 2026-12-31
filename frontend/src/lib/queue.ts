import type { Action } from "./keys";

type Add = (kind: Action["kind"], act: () => Promise<void>) => Promise<void>;

// cardQueue runs what the keys do to cards one at a time, each on the cards the
// one before left. A choose hides the panel, so keys after it are dropped until
// it is done.
export function cardQueue(): Add {
  let last = Promise.resolve();
  let choosing = false;
  return (kind, act) => {
    if (choosing) return Promise.resolve();
    choosing = kind === "choose";
    const run = last.then(act).finally(() => {
      if (kind === "choose") choosing = false;
    });
    last = run.catch(() => {}); // the caller has the error; the next key still runs
    return run;
  };
}
