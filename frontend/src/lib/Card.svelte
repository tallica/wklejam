<script lang="ts">
  import type { Card } from "../../bindings/github.com/tallica/wklejam/internal/ui";
  import { ago, highlight, looksLikeCode } from "./card";
  import Code from "./Code.svelte";
  import { languageName, markTokens, tokenize, type Token } from "./syntax";

  let {
    card,
    n,
    selected,
    now,
    query = "",
    colors = [],
    onselect = () => {},
    onchoose = () => {},
  }: {
    card: Card;
    n: number;
    selected: boolean;
    now: number;
    query?: string;
    colors?: string[];
    onselect?: () => void;
    onchoose?: (paste: boolean) => void;
  } = $props();

  let lines: Token[][] | null = $state(null);

  // Plain text shows until the grammar has loaded, and stays if it fails.
  $effect(() => {
    const { text, language, kind } = card;
    lines = null;
    if (kind !== "text" || language === "") return;
    let current = true;
    tokenize(text, language)
      .then((found) => {
        if (current) lines = found;
      })
      .catch((err) => console.error(err));
    return () => (current = false);
  });
</script>

<!-- The panel's window-wide keys act on the selected card, so no key handler here. -->
<!-- svelte-ignore a11y_click_events_have_key_events -->
<div
  class="card"
  class:selected
  aria-selected={selected}
  role="option"
  tabindex="-1"
  onclick={onselect}
  ondblclick={(e) => onchoose(!e.shiftKey)}
>
  <header>
    <span class="app"
      >{#if card.title}{#each highlight(card.title, query) as part}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}{:else}{card.sourceApp || "Unknown app"}{/if}</span
    >
    {#each colors as color}<span class="dot" style:background={color}></span>{/each}
    {#if card.pinned}<span class="pin" title="Pinned">●</span>{/if}
    {#if n <= 9}<span class="n">⌘{n}</span>{/if}
  </header>
  {#if card.kind === "image"}
    <div class="image">
      <img src={card.image} alt="Copied image, {card.width} × {card.height}" />
    </div>
  {:else if lines}
    <Code lines={markTokens(lines, card.text, query)} />
  {:else}
    <pre class:code={looksLikeCode(card.text)}>{#each highlight(card.text, query) as part}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}</pre>
  {/if}
  <footer>
    {ago(card.usedAt, now)}
    {#if card.kind === "image"}· {card.width} × {card.height}{/if}
    {#if card.kind === "text" && languageName(card.language)}
      <span class="lang">{languageName(card.language)}</span>
    {/if}
  </footer>
</div>

<style>
  .card {
    flex: 0 0 220px;
    height: 100%;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px 12px;
    border-radius: 10px;
    background: var(--card);
    border: 2px solid transparent;
    overflow: hidden;
  }
  .card.selected {
    border-color: var(--accent);
  }
  header,
  footer {
    display: flex;
    gap: 6px;
    font-size: 11px;
    color: var(--muted);
    white-space: nowrap;
  }
  .app {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
    font-weight: 600;
  }
  .dot {
    align-self: center;
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }
  .lang {
    margin-left: auto;
  }
  .pin {
    color: var(--accent);
  }
  pre {
    flex: 1;
    margin: 0;
    overflow: hidden;
    white-space: pre-wrap;
    word-break: break-word;
    font: 13px/1.35 var(--sans);
  }
  pre.code {
    white-space: pre;
    font: 12px/1.35 var(--mono);
  }
  .image {
    flex: 1;
    min-height: 0;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  mark {
    background: var(--mark);
    color: inherit;
    border-radius: 2px;
  }
  img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    border-radius: 4px;
  }
</style>
