<script lang="ts">
  import { onMount, tick } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { Items, Panel, type Card } from "../bindings/github.com/tallica/wklejam/internal/ui";
  import CardView from "./lib/Card.svelte";
  import { clamp, keyAction } from "./lib/keys";
  import { failureNotice, outcomeNotice } from "./lib/notice";

  const searchDelay = 80;

  let cards: Card[] = $state([]);
  let selected = $state(0);
  let now = $state(Date.now());
  let strip: HTMLElement | undefined = $state();
  let pasteAllowed = $state(true);
  let notice = $state("");
  let query = $state("");
  let shownQuery = $state(""); // the query the cards on show answer
  let field: HTMLInputElement | undefined = $state();
  let focused = $state(false);
  let typing: ReturnType<typeof setTimeout> | undefined;
  let latest = 0;

  async function load(): Promise<void> {
    const asked = query.trim();
    const call = ++latest;
    const found = asked === "" ? await Items.List("", 0) : await Items.Search(asked, "");
    if (call !== latest) return; // a newer query is on its way
    cards = found;
    shownQuery = asked;
    selected = clamp(selected, cards.length);
    now = Date.now();
  }

  function onInput(): void {
    clearTimeout(typing);
    typing = setTimeout(() => {
      selected = 0;
      load().catch(report);
    }, searchDelay);
  }

  function resetSearch(): void {
    clearTimeout(typing);
    query = "";
    field?.blur();
  }

  async function checkPaste(): Promise<void> {
    pasteAllowed = await Panel.PasteAllowed();
  }

  function report(err: unknown): void {
    console.error(err);
  }

  async function onKey(e: KeyboardEvent): Promise<void> {
    const action = keyAction(e, selected, cards.length, { focused, query });
    if (action.kind === "none") return;
    e.preventDefault();
    switch (action.kind) {
      case "select":
        selected = action.index;
        break;
      case "choose":
        notice = "";
        try {
          notice = outcomeNotice(await Items.Choose(cards[action.index].id, action.paste));
        } catch (err) {
          notice = failureNotice(err);
          throw err;
        }
        break;
      case "pin":
        await Items.SetPinned(cards[action.index].id, !cards[action.index].pinned);
        await load();
        break;
      case "delete":
        await Items.Delete(cards[action.index].id);
        await load();
        break;
      case "search":
        field?.focus();
        break;
      case "clear-search":
        resetSearch();
        selected = 0;
        await load();
        break;
      case "hide":
        await Panel.Hide();
        break;
    }
  }

  $effect(() => {
    const el = strip?.children[selected];
    if (el) el.scrollIntoView({ block: "nearest", inline: "nearest" });
  });

  onMount(() => {
    load().catch(report);
    checkPaste().catch(report);
    const offShown = Events.On("panel:shown", () => {
      selected = 0;
      resetSearch();
      checkPaste().catch(report);
      load()
        .then(tick)
        .then(() => strip?.scrollTo({ left: 0 }))
        .catch(report);
    });
    const offChanged = Events.On("history:changed", () => {
      load().catch(report);
    });
    return () => {
      clearTimeout(typing);
      offShown();
      offChanged();
    };
  });
</script>

<svelte:window onkeydown={(e) => onKey(e).catch(report)} />

<main>
  {#if notice}
    <p class="hint">{notice}</p>
  {/if}
  {#if !pasteAllowed}
    <p class="hint">
      Enter copies only. To paste, choose Allow pasting… in the menu bar item and turn on wklejam.
    </p>
  {/if}
  <input
    class="search"
    type="text"
    placeholder="Press / to search"
    autocomplete="off"
    spellcheck="false"
    bind:this={field}
    bind:value={query}
    oninput={onInput}
    onfocus={() => (focused = true)}
    onblur={() => (focused = false)}
  />
  {#if cards.length === 0}
    <p class="empty">
      {shownQuery === ""
        ? "Nothing copied yet. Copy something in any app and it shows up here."
        : "No card matches."}
    </p>
  {:else}
    <div class="strip" role="listbox" aria-label="Clipboard history" bind:this={strip}>
      {#each cards as card, i (card.id)}
        <CardView {card} n={i + 1} selected={i === selected} {now} query={shownQuery} />
      {/each}
    </div>
  {/if}
</main>

<style>
  :global(:root) {
    --panel: rgba(30, 30, 32, 0.92);
    --card: rgba(255, 255, 255, 0.08);
    --text: #f2f2f2;
    --muted: rgba(242, 242, 242, 0.55);
    --accent: #4c9bff;
    --mark: rgba(76, 155, 255, 0.4);
    --sans: -apple-system, BlinkMacSystemFont, sans-serif;
    --mono: ui-monospace, "SF Mono", Menlo, monospace;
  }
  @media (prefers-color-scheme: light) {
    :global(:root) {
      --panel: rgba(246, 246, 248, 0.94);
      --card: rgba(0, 0, 0, 0.05);
      --text: #1d1d1f;
      --muted: rgba(29, 29, 31, 0.55);
      --accent: #0a64d8;
      --mark: rgba(10, 100, 216, 0.25);
    }
  }
  :global(html),
  :global(body) {
    margin: 0;
    height: 100%;
    background: transparent;
    color: var(--text);
    font-family: var(--sans);
    overflow: hidden;
    user-select: none;
    -webkit-user-select: none;
  }
  :global(#app) {
    height: 100%;
  }
  main {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: 8px;
    height: 100%;
    padding: 12px;
    background: var(--panel);
    border-radius: 14px 14px 0 0;
  }
  .strip {
    display: flex;
    flex: 1;
    min-height: 0;
    gap: 10px;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .search {
    box-sizing: border-box;
    width: 100%;
    padding: 6px 10px;
    border: 1px solid transparent;
    border-radius: 8px;
    outline: none;
    background: var(--card);
    color: var(--text);
    font: 13px var(--sans);
    user-select: text;
    -webkit-user-select: text;
  }
  .search:focus {
    border-color: var(--accent);
  }
  .hint {
    margin: 0;
    font-size: 12px;
    color: var(--muted);
  }
  .empty {
    margin: 0;
    flex: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    color: var(--muted);
  }
</style>
