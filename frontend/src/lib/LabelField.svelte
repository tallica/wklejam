<script lang="ts">
  import { onMount, tick } from "svelte";
  import { changedName, nameAction } from "./labels";
  import { errorText } from "./notice";

  let {
    name,
    color,
    onsave,
    onleave,
    onclose,
  }: {
    name: string;
    color: string;
    onsave: (name: string) => Promise<void>;
    onleave: (closing: Promise<void>) => void; // a press elsewhere; closing never rejects
    onclose: (saved: boolean) => void;
  } = $props();

  // A reload must not change what was typed, or the name it is compared with.
  // svelte-ignore state_referenced_locally
  const was = name;
  let typed = $state(was);
  let problem = $state("");
  let saving: Promise<void> | undefined = $state();
  let left = false;
  const gone = new AbortController(); // aborted when the field is removed
  let root: HTMLElement | undefined = $state();
  let input: HTMLInputElement | undefined = $state();

  function reveal(): void {
    root?.scrollIntoView({ block: "nearest", inline: "nearest" });
  }

  async function save(changed: string): Promise<void> {
    saving = onsave(changed);
    try {
      await saving;
      if (!left && !gone.signal.aborted) onclose(true);
    } catch (err) {
      problem = errorText(err);
      await tick();
      reveal();
    } finally {
      saving = undefined;
    }
  }

  function onKey(e: KeyboardEvent): void {
    const action = nameAction(e, typed, was);
    if (action.kind === "none") return;
    e.preventDefault();
    if (saving || left) return;
    if (action.kind === "save") save(action.name);
    if (action.kind === "close") onclose(false);
  }

  function onPress(e: MouseEvent): void {
    if (left) return;
    if (e.target instanceof Node && root?.contains(e.target)) {
      if (e.target !== input) e.preventDefault(); // the dot and the reason don't take the focus
      return;
    }
    left = true;
    onleave(leave());
  }

  async function leave(): Promise<void> {
    const changed = changedName(typed, was);
    const work = saving ?? (changed === null ? undefined : onsave(changed));
    const saved = Promise.resolve(work).then(
      () => work !== undefined,
      (err) => {
        console.error(err);
        return false;
      },
    );
    await landed();
    const renamed = await saved;
    if (!gone.signal.aborted) onclose(renamed);
  }

  // No mouseup ends a right-click, whose menu can take it, or a drag of an image.
  const ends = ["mouseup", "contextmenu", "dragend"];
  function landed(): Promise<void> {
    return new Promise((done) => {
      const after = (): void => {
        for (const end of ends) removeEventListener(end, after, true);
        setTimeout(done); // click follows mouseup in the same task
      };
      for (const end of ends) addEventListener(end, after, { capture: true, signal: gone.signal });
      gone.signal.addEventListener("abort", () => done());
    });
  }

  onMount(() => {
    input?.focus();
    input?.select();
    reveal();
    return () => gone.abort();
  });
</script>

<svelte:window onkeydown={onKey} onmousedowncapture={onPress} />

<span class="name" bind:this={root}>
  <span class="dot" style:background={color}></span>
  <span class="box">
    <span class="size" aria-hidden="true">{was}</span>
    <input
      type="text"
      aria-label="Label name"
      aria-invalid={problem !== ""}
      autocomplete="off"
      spellcheck="false"
      readonly={saving !== undefined}
      bind:this={input}
      bind:value={typed}
      oninput={() => (problem = "")}
    />
  </span>
  {#if problem}<span class="problem" role="alert">{problem}</span>{/if}
</span>

<style>
  /* As high as a tab, so that the cards below do not move. */
  .name {
    display: flex;
    flex: none;
    align-items: center;
    gap: 5px;
    font-size: 12px;
  }
  .dot {
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }
  .box {
    position: relative;
    min-width: 60px;
    padding: 2px 8px;
    border-radius: 6px;
    background: var(--card);
  }
  .box:focus-within {
    box-shadow: var(--focus-ring);
  }
  .size {
    visibility: hidden;
    white-space: pre;
  }
  input {
    position: absolute;
    inset: 0;
    box-sizing: border-box;
    width: 100%;
    padding: 2px 8px;
    border: none;
    outline: none;
    background: none;
    color: var(--text);
    font: 12px var(--sans);
    user-select: text;
    -webkit-user-select: text;
  }
  .problem {
    margin-left: 4px;
    font-size: 11px;
    white-space: nowrap;
    color: var(--accent);
  }
</style>
