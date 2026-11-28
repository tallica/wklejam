<script lang="ts">
  import type { Card } from "../../bindings/github.com/tallica/wklejam/internal/ui";
  import { ago, highlight, looksLikeCode } from "./card";

  let {
    card,
    n,
    selected,
    now,
    query = "",
    colors = [],
  }: {
    card: Card;
    n: number;
    selected: boolean;
    now: number;
    query?: string;
    colors?: string[];
  } = $props();
</script>

<div class="card" class:selected aria-selected={selected} role="option">
  <header>
    <span class="app">{card.sourceApp || "Unknown app"}</span>
    {#each colors as color}<span class="dot" style:background={color}></span>{/each}
    {#if card.pinned}<span class="pin" title="Pinned">●</span>{/if}
    {#if n <= 9}<span class="n">⌘{n}</span>{/if}
  </header>
  {#if card.kind === "image"}
    <div class="image">
      <img src={card.image} alt="Copied image, {card.width} × {card.height}" />
    </div>
  {:else}
    <pre class:code={looksLikeCode(card.text)}>{#each highlight(card.text, query) as part}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}</pre>
  {/if}
  <footer>
    {ago(card.usedAt, now)}
    {#if card.kind === "image"}· {card.width} × {card.height}{/if}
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
