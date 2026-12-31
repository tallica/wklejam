<script lang="ts">
  import { Items, type Card } from "../../bindings/github.com/tallica/wklejam/internal/ui";
  import { ago, chars, cssColor, fileSize, highlight, linkParts, looksLikeCode, shownText, textSize, webURL } from "./card";
  import Code from "./Code.svelte";
  import { bookmarkIcon, pinIcon } from "./icons";
  import { isSnippet } from "./snippets";
  import { languageName, markTokens, tokenize, type Token } from "./syntax";

  let {
    card,
    n,
    selected,
    quiet = false,
    cmd = false,
    now,
    query = "",
    colors = [],
    iconTry = 0,
    near = true,
    onselect = () => {},
    onchoose = () => {},
    onopen = () => {},
    onunpin = () => {},
  }: {
    card: Card;
    n: number;
    selected: boolean;
    quiet?: boolean;
    cmd?: boolean;
    now: number;
    query?: string;
    colors?: string[];
    iconTry?: number; // a new number asks again for a site icon that failed
    near?: boolean; // in or near view; until it first is, nothing is fetched for the card
    onselect?: () => void;
    onchoose?: (paste: boolean, plain: boolean) => void;
    onopen?: () => void;
    onunpin?: () => void;
  } = $props();

  const link = $derived(card.kind === "text" ? webURL(card.text) : null);
  const parts = $derived(link ? linkParts(link) : null);
  const swatch = $derived.by(() => {
    const c = card.kind === "text" && card.language === "" ? cssColor(card.text) : null;
    return c && CSS.supports("color", c) ? c : null;
  });
  const code = $derived(looksLikeCode(card.text));
  const text = $derived(shownText(card.text, code));

  let lines: Token[][] | null = $state(null);
  // Files whose Finder icon did not load, such as one deleted since the copy.
  let noIcon: boolean[] = $state([]);
  let noAppIcon = $state(false);
  const siteIcon = $derived(`${parts?.hostname} ${iconTry}`);
  let failedSiteIcon = $state(""); // the siteIcon that did not load
  let size = $state(-1); // a files card's total bytes; -1 until known, or for a folder

  let wanted = $state(false); // stays true, so that scrolling back fetches nothing again
  $effect.pre(() => {
    if (near) wanted = true;
  });

  // Reads card, so a reload reads the size again; the old one shows meanwhile.
  $effect(() => {
    const { id, kind } = card;
    if (kind !== "files" || !wanted) return;
    let current = true;
    Items.FilesSize(id)
      .then((n) => {
        if (current) size = n;
      })
      .catch((err) => {
        if (current) size = -1;
        console.error(err);
      });
    return () => (current = false);
  });

  // Deriveds, so a reload that leaves these the same keeps the colours.
  const kind = $derived(card.kind);
  const language = $derived(card.language);
  const source = $derived(card.text);

  // Plain text shows until the grammar has loaded, and stays if it fails.
  $effect(() => {
    lines = null;
    if (kind !== "text" || language === "") return;
    let current = true;
    tokenize(source, language)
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
  class={["card", { selected, quiet, openable: cmd && link }]}
  aria-selected={selected}
  role="option"
  tabindex="-1"
  onclick={(e) => (link && e.metaKey ? onopen() : onselect())}
  ondblclick={(e) => onchoose(!e.shiftKey, e.altKey)}
>
  <header class={{ tinted: card.appColor }} style:--app={card.appColor || undefined}>
    {#if card.appIcon && !noAppIcon}<img class="app-icon" src={card.appIcon} alt="" onerror={() => (noAppIcon = true)} />{/if}
    <span class="app"
      >{#if card.title}{#each highlight(card.title, query) as part}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}{:else if card.kind === "files"}{card.files > 1 ? `${card.files} files` : "File"}{:else}{card.sourceApp || "Unknown app"}{/if}</span
    >
    {#each colors as color}<span class="dot" style:background={color}></span>{/each}
    {#if card.pinned}<button
        class="pin"
        tabindex="-1"
        title={isSnippet(card) ? "Snippet: click to unpin" : "Pinned: click to unpin"}
        aria-label={isSnippet(card) ? "Unpin snippet" : "Unpin"}
        onmousedown={(e) => e.preventDefault()}
        onclick={(e) => {
          e.stopPropagation();
          onunpin();
        }}
        ondblclick={(e) => e.stopPropagation()}
        ><svg viewBox="0 0 16 16" aria-hidden="true"><path d={isSnippet(card) ? bookmarkIcon : pinIcon} /></svg></button
      >{/if}
    {#if n <= 9}<span class="n">⌘{n}</span>{/if}
  </header>
  {#if card.kind === "image"}
    <div class="image">
      {#if wanted}<img src={card.image} alt="Copied image, {card.width} × {card.height}" />{/if}
    </div>
  {:else if card.kind === "files"}
    <ul class="files">
      {#each card.fileList as file, k}
        <li title={file.dir === "/" ? `/${file.name}` : `${file.dir}/${file.name}`}>
          {#if noIcon[k] || !wanted}
            <svg class="file-icon" viewBox="0 0 16 16" aria-hidden="true">
              <path d="M3.5 1.5h6l3 3v10h-9z" />
              <path d="M9.5 1.5v3h3" />
            </svg>
          {:else}
            <img class="file-icon" src={file.icon} alt="" onerror={() => (noIcon[k] = true)} />
          {/if}
          <span class="name"
            >{#each highlight(file.name, query) as part}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}</span
          >
          <span class="dir">{file.dir}</span>
        </li>
      {/each}
      {#if card.files > card.fileList.length}
        <li class="more">+{card.files - card.fileList.length} more</li>
      {/if}
    </ul>
  {:else if lines}
    <Code lines={markTokens(lines, card.text, query)} />
  {:else if parts}
    <div class="link" title="⌘-click or o to open">
      <span class="site">
        {#if wanted && failedSiteIcon !== siteIcon}<img class="site-icon" src="/favicons/{parts.hostname}" alt="" onerror={() => (failedSiteIcon = siteIcon)} />{/if}
        <span class="host"
          >{#each highlight(parts.host, query) as part}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}</span
        >
      </span>
      {#if parts.rest}<span class="path"
          >{#each highlight(parts.rest, query) as part}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}</span
        >{/if}
    </div>
  {:else if swatch}
    <div class="swatch">
      <span class="chip" style:--swatch={swatch}></span>
      <span class="value"
        >{#each highlight(swatch, query) as part}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}</span
      >
    </div>
  {:else}
    <pre class={{ code }} style:font-size={code ? undefined : `${textSize(text)}px`}>{#each highlight(text, query) as part}{#if part.match}<mark>{part.text}</mark>{:else}{part.text}{/if}{/each}</pre>
  {/if}
  <footer>
    <span class="meta"
      >{ago(card.usedAt, now)}
      {#if card.kind === "image"}· {card.width} × {card.height}{/if}
      {#if card.kind === "text" && !link && !swatch}· {chars(card.chars)}{/if}
      {#if size >= 0}· {fileSize(size)}{/if}</span
    >
    {#if card.formatted}<span class="lang">Formatted</span>{/if}
    {#if link}<span class="lang">Link</span>{/if}
    {#if swatch}<span class="lang">Colour</span>{/if}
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
    border-radius: 12px;
    background: var(--tile);
    box-shadow: var(--tile-shadow);
    overflow: hidden;
    outline: 3px solid transparent; /* a clicked card keeps focus; the selection ring marks it */
    outline-offset: 2px;
    transition: background-color 100ms ease-out; /* not the ring: a fading ring flickers as the strip scrolls */
  }
  .card.openable {
    cursor: pointer;
  }
  .card.selected {
    outline-color: var(--accent);
  }
  /* Grey while typing in the search field, as macOS shows a selection the keyboard is not on. */
  .card.selected.quiet {
    outline-color: color-mix(in srgb, var(--muted) 45%, transparent);
  }
  header,
  footer {
    display: flex;
    gap: 6px;
    font-size: 11px;
    color: var(--muted);
    white-space: nowrap;
  }
  /* A solid band across the card in the copying app's hue; see-through tints grey over the blur. */
  header {
    margin: -10px -12px 4px; /* with the card's gap, its 10px padding */
    align-items: center;
    gap: 8px;
    padding: 7px 12px;
    font-size: 13px;
    background: var(--band-neutral);
    color: var(--text);
  }
  header.tinted {
    background: oklch(from var(--app) var(--band-l) clamp(0.12, c, 0.2) h);
  }
  .app-icon {
    flex: none;
    width: 22px;
    height: 22px;
    border-radius: 0;
  }
  .app {
    flex: 1;
    overflow: hidden;
    text-overflow: ellipsis;
    font-weight: 600;
  }
  .files {
    flex: 1;
    min-height: 0;
    margin: 0;
    padding: 0;
    list-style: none;
    display: flex;
    flex-direction: column;
    gap: 6px;
    overflow: hidden;
  }
  .files li {
    display: grid;
    grid-template-columns: 28px 1fr;
    column-gap: 8px;
    align-items: center;
  }
  .file-icon {
    grid-row: span 2;
    width: 28px;
    height: 28px;
    border-radius: 0;
    fill: none;
    stroke: var(--muted);
    stroke-width: 1;
    stroke-linejoin: round;
  }
  .files .name,
  .files .dir {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .files .name {
    font-size: 13px;
    font-weight: 600;
  }
  .files .dir {
    font-size: 11px;
    color: var(--muted);
  }
  .files .more {
    display: block;
    padding-left: 36px;
    font-size: 11px;
    color: var(--muted);
  }
  .dot {
    align-self: center;
    flex: none;
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }
  .meta {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis; /* gives way to the tags, which stay whole */
  }
  .lang {
    flex: none;
    padding: 1px 7px;
    border-radius: 999px;
    background: color-mix(in srgb, currentColor 14%, transparent);
  }
  .n {
    padding: 1px 6px;
    border-radius: 5px;
    background: var(--keycap);
    font-size: 11px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  /* An icon, not a dot, so a dot in the header always means a label. */
  .pin {
    flex: none;
    display: grid;
    margin: -3px;
    padding: 3px;
    border: 0;
    border-radius: 5px;
    background: none;
    color: inherit;
    cursor: default;
  }
  .pin:hover {
    background: var(--keycap);
  }
  .pin svg {
    width: 14px;
    height: 14px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.4;
    stroke-linejoin: round;
    stroke-linecap: round;
  }
  pre {
    flex: 1;
    margin: 0;
    overflow: hidden;
    mask-image: linear-gradient(#000 calc(100% - 28px), transparent); /* fades text cut off at the bottom */
    white-space: pre-wrap;
    word-break: break-word;
    font: 13px/1.35 var(--sans);
  }
  .link {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
    overflow: hidden;
    word-break: break-all;
    mask-image: linear-gradient(#000 calc(100% - 28px), transparent);
  }
  .site {
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .site-icon {
    flex: none;
    width: 16px;
    height: 16px;
    border-radius: 3px;
  }
  .host {
    font-size: 15px;
    font-weight: 600;
  }
  .path {
    font-size: 12px;
    line-height: 1.35;
    color: var(--muted);
  }
  pre.code {
    white-space: pre;
    font: 12px/1.35 var(--mono);
  }
  .swatch {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .chip {
    flex: 1;
    border-radius: 8px;
    /* the checks show through a colour with alpha */
    background:
      linear-gradient(var(--swatch), var(--swatch)),
      repeating-conic-gradient(#ccc 0 25%, #fff 0 50%) 0 0 / 12px 12px;
    box-shadow: inset 0 0 0 1px color-mix(in srgb, currentColor 15%, transparent);
  }
  .value {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font: 13px/1.35 var(--mono);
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
