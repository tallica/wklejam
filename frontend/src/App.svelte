<script lang="ts">
  import { onMount, tick } from "svelte";
  import { Events } from "@wailsio/runtime";
  import {
    CardItem,
    Items,
    LabelItem,
    Labels,
    Panel,
    type Card,
    type Label,
  } from "../bindings/github.com/tallica/wklejam/internal/ui";
  import CardView from "./lib/Card.svelte";
  import DeleteLabel from "./lib/DeleteLabel.svelte";
  import LabelField from "./lib/LabelField.svelte";
  import Picker from "./lib/Picker.svelte";
  import SnippetForm from "./lib/SnippetForm.svelte";
  import EditForm from "./lib/EditForm.svelte";
  import { webURL } from "./lib/card";
  import { cardAction, cardItems } from "./lib/cardmenu";
  import { bookmarkIcon, menuIcon, pinIcon, plusIcon, searchIcon, stackIcon } from "./lib/icons";
  import { heldKind, keyAction, reselect, type Action } from "./lib/keys";
  import { cycle, dots } from "./lib/labels";
  import { emptyMessage, failureNotice, outcomeNotice } from "./lib/notice";
  import { cardQueue } from "./lib/queue";
  import { isSnippet, pinnedTab, snippetsTab } from "./lib/snippets";
  import { nearCards } from "./lib/strip";

  const searchDelay = 80;

  let cards: Card[] = $state([]);
  let selected = $state(0);
  let manual = false; // the user moved the selection off the first card, so a reopen keeps it
  let open = false;
  let now = $state(Date.now());
  let strip: HTMLElement | undefined = $state();
  let menuButton: HTMLElement | undefined = $state();
  let pasteAllowed = $state(true);
  let notice = $state("");
  let startup = $state(""); // apart from notice, which lasts until the next choose
  let query = $state("");
  let shownQuery = $state(""); // the query the cards on show answer
  let field: HTMLInputElement | undefined = $state();
  let focused = $state(false);
  // WebKit fires mousemove as cards scroll under a still pointer; only a real move shows the tint.
  let pointer = $state(false);
  let lastX = 0;
  let lastY = 0;
  let cmd = $state(false); // Cmd is held, so a link card shows the hand cursor
  let typing: ReturnType<typeof setTimeout> | undefined;
  let latest = 0;
  const onCard = cardQueue();
  let iconTry = $state(0); // raised to ask again for the site icons that failed
  let nearFirst = $state(0); // the cards in or near view, which load their pictures
  let nearLast = $state(0);
  let labels: Label[] = $state([]);
  let filter = $state(""); // the tab on show: empty is All, else pinnedTab, snippetsTab or a label
  let picking = $state(""); // the card whose labels the picker edits
  const pickedCard = $derived(cards.find((c) => c.id === picking));
  // What the snippet form edits: the card's id, empty for a new snippet, and its whole text,
  // which the card cuts short.
  let form: { id: string; text: string; title: string; language: string } | null = $state(null);
  let editing: { id: string; text: string } | null = $state(null); // the edit form's card
  let naming = $state(""); // the label whose tab is a name field
  let adding = $state(false); // a name field for a new label is in the tab row
  let added = ""; // the last label that field made
  let deleting = $state(""); // the label the sheet asks about
  const doomed = $derived(labels.find((l) => l.id === deleting));
  let leaving: Promise<void> = Promise.resolve(); // settles once a click away has closed the name field
  let tabs: HTMLElement | undefined = $state();
  const covered = $derived(
    picking !== "" || form !== null || editing !== null || naming !== "" || adding || deleting !== "",
  );

  // load refreshes the cards; the selection stays on its card unless reset.
  async function load(reset = false): Promise<void> {
    const asked = query.trim();
    const call = ++latest;
    const builtIn = filter === pinnedTab || filter === snippetsTab;
    const label = builtIn ? "" : filter;
    const [found, known] = await Promise.all([
      asked === "" ? Items.List(label, 0) : Items.Search(asked, label),
      Labels.List(),
    ]);
    if (call !== latest) return; // a newer query is on its way
    const was = cards[selected]?.id;
    cards =
      filter === pinnedTab ? found.filter((c) => c.pinned && !isSnippet(c))
      : filter === snippetsTab ? found.filter(isSnippet)
      : found;
    labels = known;
    shownQuery = asked;
    selected = reset ? 0 : reselect(cards.map((c) => c.id), was, selected);
    if (reset) manual = false;
    now = Date.now();
  }

  function select(index: number): void {
    selected = index;
    manual = index > 0;
  }

  function onInput(): void {
    clearTimeout(typing);
    typing = setTimeout(() => {
      load(true).catch(report);
    }, searchDelay);
  }

  // settle brings the cards up to the typed query; false when it changed meanwhile.
  async function settle(): Promise<boolean> {
    const asked = query;
    clearTimeout(typing);
    // Again when another load overtook this one.
    while (query === asked && asked.trim() !== shownQuery) await load(asked.trim() !== "");
    return query === asked;
  }

  function resetSearch(): void {
    clearTimeout(typing);
    query = "";
    field?.blur();
  }

  async function checkPaste(): Promise<void> {
    pasteAllowed = await Panel.PasteAllowed();
  }

  async function takeNotice(): Promise<void> {
    startup = await Panel.Notice();
  }

  function report(err: unknown): void {
    console.error(err);
  }

  // The panel grows while the form is open, to give the text room.
  const tall = $derived(form !== null || editing !== null);
  $effect(() => {
    Panel.SetTall(tall).catch(report);
  });

  $effect(() => {
    if (picking && !pickedCard) picking = ""; // the card left the list
    if (form?.id && !cards.some((c) => c.id === form?.id)) form = null;
    if (editing && !cards.some((c) => c.id === editing?.id)) editing = null;
    if (naming && !labels.some((l) => l.id === naming)) naming = "";
    if (deleting && !doomed) deleting = "";
  });

  async function createLabel(name: string): Promise<void> {
    const made = await Labels.Create(name);
    await Labels.Assign(picking, [...(pickedCard?.labelIds ?? []), made.id]);
    await load();
  }

  async function deleteLabel(id: string): Promise<void> {
    await Labels.Delete(id);
    if (filter === id) filter = "";
    await load().catch(report);
  }

  async function renameLabel(id: string, name: string): Promise<void> {
    await Labels.Rename(id, name);
    await load();
  }

  async function addLabel(name: string): Promise<void> {
    added = (await Labels.Create(name)).id;
    await load().catch(report); // the label is made: a retry would be refused as taken
  }

  // Labels sort by name, so the saved one's tab can be out of view.
  async function closeName(id: string, saved: boolean): Promise<void> {
    naming = "";
    adding = false;
    if (!saved) return;
    await tick();
    tabs?.querySelector(`[data-tab="${id}"]`)?.scrollIntoView({ block: "nearest", inline: "nearest" });
  }

  async function choose(index: number, paste: boolean, plain: boolean): Promise<void> {
    notice = "";
    manual = false;
    try {
      notice = outcomeNotice(await Items.Choose(cards[index].id, paste, plain));
    } catch (err) {
      notice = failureNotice(err);
      throw err;
    }
  }

  function newSnippet(): void {
    form = { id: "", text: "", title: "", language: "" };
  }

  async function openMenu(): Promise<void> {
    if (!menuButton) return;
    const { left, bottom } = menuButton.getBoundingClientRect();
    await Panel.OpenMenu(Math.round(left), Math.round(bottom) + 4);
  }

  async function openCardMenu(index: number, x: number, y: number): Promise<void> {
    field?.blur(); // as a click does, so the keys act on the card
    select(index);
    const card = cards[index];
    await leaving; // a choice made while the field is open is dropped
    await Panel.OpenCardMenu(x, y, card.id, cardItems(card));
  }

  async function openLabelMenu(e: MouseEvent): Promise<void> {
    const at = e.target instanceof Element ? e.target : null;
    if (at?.closest("[data-field]")) return; // the name field keeps the system menu
    e.preventDefault();
    const tab = at?.closest<HTMLElement>("[data-tab]")?.dataset.tab;
    const label = labels.find((l) => l.id === tab);
    field?.blur();
    await leaving;
    await Panel.OpenLabelMenu(
      Math.round(e.clientX),
      Math.round(e.clientY),
      label?.id ?? "",
      label?.color ?? "",
      label
        ? [LabelItem.LabelRename, LabelItem.LabelColour, LabelItem.LabelNew, LabelItem.LabelDelete]
        : [LabelItem.LabelNew],
    );
  }

  async function labelChosen(id: string, item: LabelItem, color = ""): Promise<void> {
    if (!open || covered || (id !== "" && !labels.some((l) => l.id === id))) return;
    if (item === LabelItem.LabelNew) adding = true;
    if (item === LabelItem.LabelRename) naming = id;
    if (item === LabelItem.LabelDelete) deleting = id;
    if (item === LabelItem.LabelColour) {
      await Labels.SetColor(id, color);
      await load();
    }
  }

  // The card is looked up in its turn, as the keys before this one may change the list.
  async function chosen(id: string, item: CardItem): Promise<void> {
    await onCard(cardAction(item, 0).kind, async () => {
      const index = cards.findIndex((c) => c.id === id);
      if (index < 0 || !open || covered) return;
      // p toggles, so a card already as asked is left alone.
      if (item === CardItem.CardPin && cards[index].pinned) return;
      if (item === CardItem.CardUnpin && !cards[index].pinned) return;
      await act(cardAction(item, index));
    });
  }

  // A new snippet is shown where it lives, so the search that could hide it is cleared.
  async function saveSnippet(text: string, title: string, language: string): Promise<void> {
    if (!form) return;
    if (form.id) {
      await Items.SaveSnippet(form.id, text, title, language);
      form = null;
      await load();
      return;
    }
    const made = await Items.CreateSnippet(text, title, language);
    form = null;
    resetSearch();
    filter = snippetsTab;
    await load(true);
    selected = reselect(cards.map((c) => c.id), made.id, 0);
  }

  async function openSnippet(card: Card): Promise<void> {
    if (card.kind !== "text") return;
    const text = await Items.Text(card.id);
    form = { id: card.id, text, title: card.title, language: card.language };
  }

  // A new card is shown on All with the search cleared, where nothing hides it.
  async function saveEdit(text: string, add: boolean): Promise<void> {
    if (!editing) return;
    if (!add) {
      await Items.SetText(editing.id, text);
      editing = null;
      await load();
      return;
    }
    const made = await Items.AddText(editing.id, text);
    editing = null;
    resetSearch();
    filter = "";
    await load(true);
    selected = reselect(cards.map((c) => c.id), made.id, 0);
  }

  async function showTab(id: string): Promise<void> {
    await leaving; // its reload would overtake this one's reset
    filter = id;
    await load(true);
  }

  // A mouse wheel only scrolls vertically; the strip only scrolls sideways.
  function onWheel(e: WheelEvent): void {
    if (strip && Math.abs(e.deltaY) > Math.abs(e.deltaX)) strip.scrollLeft += e.deltaY;
  }

  async function onKey(e: KeyboardEvent): Promise<void> {
    if (covered) return;
    const search = { focused, query };
    const held = heldKind(e, search, shownQuery);
    const action = keyAction(e, selected, cards.length, search);
    if (!held && action.kind === "none") return;
    e.preventDefault();
    if (!held && !("index" in action)) {
      await act(action);
      return;
    }
    await onCard(held ?? action.kind, async () => {
      if (search.query !== query || !(await settle())) return;
      if (covered) return; // a key before this one opened it
      await act(keyAction(e, selected, cards.length, search));
    });
  }

  async function act(action: Action): Promise<void> {
    switch (action.kind) {
      case "select":
        select(action.index);
        break;
      case "first":
        select(0);
        break;
      case "choose":
        await choose(action.index, action.paste, action.plain);
        break;
      case "open":
        if (webURL(cards[action.index].text)) await Items.Open(cards[action.index].id);
        break;
      case "pin":
        await Items.SetPinned(cards[action.index].id, !cards[action.index].pinned);
        await load();
        break;
      case "delete":
        await Items.Delete(cards[action.index].id);
        await load();
        break;
      case "labels":
        picking = cards[action.index].id;
        break;
      case "snippet":
        await openSnippet(cards[action.index]);
        break;
      case "edit": {
        const card = cards[action.index];
        if (isSnippet(card)) await openSnippet(card);
        else if (card.kind === "text") editing = { id: card.id, text: await Items.Text(card.id) };
        break;
      }
      case "new-snippet":
        newSnippet();
        break;
      case "menu":
        await openMenu();
        break;
      case "label-tab":
        filter = cycle(
          [pinnedTab, snippetsTab, ...labels.map((l) => l.id)],
          filter,
          action.step,
        );
        await load(true);
        break;
      case "search":
        field?.focus();
        break;
      case "leave-search":
        field?.blur();
        break;
      case "clear-search":
        resetSearch();
        await load();
        break;
      case "hide":
        await Panel.Hide();
        break;
    }
  }

  // Measured, not left to loading="lazy", so that cards are ready while the panel is hidden.
  function measure(): void {
    if (!strip) return;
    const [a, b] = [strip.children[0], strip.children[1]] as (HTMLElement | undefined)[];
    const pitch = a && b ? b.offsetLeft - a.offsetLeft : 0;
    [nearFirst, nearLast] = nearCards(strip.scrollLeft, strip.clientWidth, pitch);
  }

  // A new list can move the strip without a scroll event.
  $effect(() => {
    void cards;
    measure();
  });

  let scrolledTo = 0;
  const reduceMotion = matchMedia("(prefers-reduced-motion: reduce)");
  // A step to the next card glides; a jump lands at once.
  $effect(() => {
    const el = strip?.children[selected];
    const step = Math.abs(selected - scrolledTo) === 1 && !reduceMotion.matches;
    scrolledTo = selected;
    if (el) el.scrollIntoView({ block: "nearest", inline: "nearest", behavior: step ? "smooth" : "instant" });
  });

  // fresh puts the view in the state an open starts from.
  async function fresh(): Promise<void> {
    cmd = false; // the Cmd+click that opened a link hid the panel before keyup
    pointer = false;
    picking = "";
    form = null;
    editing = null;
    naming = "";
    adding = false;
    deleting = "";
    resetSearch();
    startup = "";
    await load(!manual);
    await tick();
    strip?.children[selected]?.scrollIntoView({ inline: "nearest" });
    measure();
    await tick();
  }

  // painted resolves once the view, with the images in sight, is on screen.
  async function painted(): Promise<void> {
    const inSight = [...(strip?.querySelectorAll("img") ?? [])].filter((img) => {
      const { left, right } = img.getBoundingClientRect();
      return right > 0 && left < innerWidth;
    });
    await Promise.allSettled(inSight.map((img) => img.decode()));
    // The second frame starts only after the first has been painted.
    await new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done)));
  }

  onMount(() => {
    load().catch(report);
    checkPaste().catch(report);
    takeNotice().catch(report);
    const offShown = Events.On("panel:shown", (e) => {
      open = true;
      // fresh is already done on hide; here it catches a copy that raced the open.
      Promise.all([fresh(), checkPaste(), takeNotice()])
        .catch(report)
        .then(painted)
        .then(() => Panel.Painted(e.data))
        .then(() => iconTry++) // last, so a slow site does not hold the panel back
        .catch(report);
    });
    const offHidden = Events.On("panel:hidden", () => {
      open = false;
      fresh().catch(report);
    });
    // While hidden the view tracks what the next open shows, so it opens without a jump.
    const offChanged = Events.On("history:changed", () => {
      load(!open && !manual).catch(report);
    });
    const offSiteIcons = Events.On("siteIcons:changed", () => iconTry++);
    const offChosen = Events.On("card:chosen", (e) => {
      chosen(e.data.id, e.data.item).catch(report);
    });
    const offLabelChosen = Events.On("label:chosen", (e) => {
      labelChosen(e.data.id, e.data.item, e.data.color).catch(report);
    });
    return () => {
      clearTimeout(typing);
      offShown();
      offHidden();
      offChanged();
      offSiteIcons();
      offChosen();
      offLabelChosen();
    };
  });
</script>

<svelte:window
  onkeydown={(e) => {
    cmd = e.metaKey;
    if (!["Meta", "Shift", "Alt", "Control"].includes(e.key)) pointer = false;
    onKey(e).catch(report);
  }}
  onkeyup={(e) => (cmd = e.metaKey)}
  onmousemove={(e) => {
    cmd = e.metaKey;
    if (e.screenX !== lastX || e.screenY !== lastY) pointer = true;
    lastX = e.screenX;
    lastY = e.screenY;
  }}
  onblur={() => (cmd = false)}
  onresize={measure}
/>

<main>
  {#if startup}
    <p class="hint">{startup}</p>
  {/if}
  {#if notice}
    <p class="hint">{notice}</p>
  {/if}
  {#if !pasteAllowed}
    <p class="hint">
      Enter copies only. To paste, choose Allow pasting… in the menu (m) and turn on wklejam.
    </p>
  {/if}
  <header class="bar">
    <label class={["search", { focused }]}>
      <svg viewBox="0 0 16 16" aria-hidden="true"><path d={searchIcon} /></svg>
      <!-- Out of the tab order, so WebKit doesn't focus it when the window becomes key. -->
      <input
        tabindex="-1"
        type="text"
        aria-label="Search"
        placeholder={focused ? "Search" : "Press / to search"}
        autocomplete="off"
        spellcheck="false"
        bind:this={field}
        bind:value={query}
        oninput={onInput}
        onfocus={() => (focused = true)}
        onblur={() => (focused = false)}
      />
    </label>
    <nav
      class="tabs"
      aria-label="Labels"
      bind:this={tabs}
      oncontextmenu={(e) => openLabelMenu(e).catch(report)}
    >
      {#snippet tab(id: string, name: string, color = "", icon = "")}
        <!-- Clicks never focus a tab, so Enter and Space stay the panel's keys. -->
        <button
          class={["tab", { on: filter === id }]}
          tabindex="-1"
          data-tab={id}
          onmousedown={(e) => e.preventDefault()}
          onclick={() => showTab(id).catch(report)}
        >
          {#if icon}<svg class="tab-icon" viewBox="0 0 16 16" aria-hidden="true"><path d={icon} /></svg>{/if}
          {#if color}<span class="dot" style:background={color}></span>{/if}{name}
        </button>
      {/snippet}
      {@render tab("", "All", "", stackIcon)}
      {@render tab(pinnedTab, "Pinned", "", pinIcon)}
      {@render tab(snippetsTab, "Snippets", "", bookmarkIcon)}
      {#if labels.length > 0 || adding}<span class="sep" aria-hidden="true"></span>{/if}
      {#each labels as label (label.id)}
        {#if naming === label.id}
          <LabelField
            name={label.name}
            color={label.color}
            onsave={(name) => renameLabel(label.id, name)}
            onleave={(closing) => (leaving = closing)}
            onclose={(saved) => closeName(label.id, saved).catch(report)}
          />
        {:else}
          {@render tab(label.id, label.name, label.color)}
        {/if}
      {/each}
      {#if adding}
        <LabelField
          onsave={addLabel}
          onleave={(closing) => (leaving = closing)}
          onclose={(saved) => closeName(added, saved).catch(report)}
        />
      {/if}
      <button
        class="tab"
        tabindex="-1"
        aria-label="New snippet"
        onmousedown={(e) => e.preventDefault()}
        onclick={newSnippet}
      >
        <svg class="tab-icon" viewBox="0 0 16 16" aria-hidden="true"><path d={plusIcon} /></svg>
      </button>
    </nav>
    <button
      class="tab menu"
      tabindex="-1"
      aria-label="Menu"
      aria-haspopup="menu"
      bind:this={menuButton}
      onmousedown={(e) => e.preventDefault()}
      onclick={() => openMenu().catch(report)}
    >
      <svg class="tab-icon" viewBox="0 0 16 16" aria-hidden="true"><path d={menuIcon} /></svg>
    </button>
  </header>
  {#if cards.length === 0}
    <p class="empty">
      {emptyMessage(shownQuery, filter)}
    </p>
  {:else}
    <div class={["strip", { pointer }]} role="listbox" aria-label="Clipboard history" bind:this={strip} onwheel={onWheel} onscroll={measure}>
      {#each cards as card, i (card.id)}
        <CardView
          {card}
          n={i + 1}
          selected={i === selected}
          quiet={focused}
          {cmd}
          {now}
          query={shownQuery}
          colors={dots(card.labelIds, labels)}
          {iconTry}
          near={i >= nearFirst && i <= nearLast}
          onselect={() => select(i)}
          onchoose={(paste, plain) => choose(i, paste, plain).catch(report)}
          onopen={() => Items.Open(card.id).catch(report)}
          onunpin={() => Items.SetPinned(card.id, false).then(() => load()).catch(report)}
          onmenu={(x, y) => openCardMenu(i, x, y).catch(report)}
        />
      {/each}
    </div>
  {/if}
  {#if (picking && pickedCard) || form || editing || doomed}
    <div class="sheet">
      {#if picking && pickedCard}
        <Picker
          {labels}
          assigned={pickedCard.labelIds}
          onassign={async (ids) => {
            await Labels.Assign(picking, ids);
            await load();
          }}
          oncreate={createLabel}
          onrename={renameLabel}
          ondelete={deleteLabel}
          onclose={() => (picking = "")}
        />
      {/if}
      {#if form}
        <SnippetForm
          text={form.text}
          title={form.title}
          language={form.language}
          onsave={saveSnippet}
          onclose={() => (form = null)}
        />
      {/if}
      {#if editing}
        <EditForm text={editing.text} onsave={saveEdit} onclose={() => (editing = null)} />
      {/if}
      {#if doomed}
        <DeleteLabel
          name={doomed.name}
          ondelete={() => deleteLabel(deleting)}
          onclose={() => (deleting = "")}
        />
      {/if}
    </div>
  {/if}
</main>

<style>
  :global(:root) {
    --panel: rgba(30, 30, 32, 0.55); /* over the window's native blur */
    --panel-solid: rgb(44, 44, 46);
    --card: rgba(255, 255, 255, 0.08);
    --tile: var(--card); /* a history card's face */
    --tile-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.06);
    --keycap: rgba(255, 255, 255, 0.18); /* over a card's header band */
    --text: #f2f2f2;
    --muted: rgba(242, 242, 242, 0.55);
    --accent: #4c9bff;
    --mark: rgba(76, 155, 255, 0.4);
    /* The ring macOS draws around a focused field, in place of a border. */
    --focus-ring:
      0 0 0 1px var(--accent),
      0 0 0 4px color-mix(in srgb, var(--accent) 25%, transparent);
    --band-l: 0.56; /* card headers' lightness, even across hues */
    --band-neutral: rgb(72, 72, 76);
    --scrim: rgba(0, 0, 0, 0.4);
    --sans: -apple-system, BlinkMacSystemFont, sans-serif;
    --mono: ui-monospace, "SF Mono", Menlo, monospace;
  }
  @media (prefers-color-scheme: light) {
    :global(:root) {
      --panel: rgba(246, 246, 248, 0.55);
      --panel-solid: rgb(255, 255, 255);
      --card: rgba(0, 0, 0, 0.05);
      --tile: rgba(255, 255, 255, 0.8);
      --tile-shadow: 0 0 0 0.5px rgba(0, 0, 0, 0.08), 0 1px 3px rgba(0, 0, 0, 0.08);
      --keycap: rgba(255, 255, 255, 0.55);
      --text: #1d1d1f;
      --muted: rgba(29, 29, 31, 0.55);
      --accent: #0a64d8;
      --mark: rgba(10, 100, 216, 0.25);
      --band-l: 0.8;
      --band-neutral: rgb(222, 222, 226);
      --scrim: rgba(0, 0, 0, 0.15);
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
    position: relative;
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    gap: 8px;
    height: 100%;
    padding: 12px;
    background: var(--panel);
    border-radius: 14px 14px 0 0; /* panelRadius in internal/ui/panel.go */
  }
  /* Padded, and pulled back by as much, so the selected card's ring is not clipped. */
  .strip {
    display: flex;
    flex: 1;
    min-height: 0;
    gap: 10px;
    margin: -8px -10px;
    padding: 8px 10px;
    scroll-padding-inline: 10px;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .strip.pointer :global(.card:hover) {
    background: color-mix(in srgb, var(--text) 4%, var(--tile));
  }
  .bar {
    margin-bottom: 6px; /* clears the field's focus ring from the selected card's ring */
    display: flex;
    align-items: center;
    gap: 12px;
  }
  .search {
    box-sizing: border-box;
    flex: none;
    display: flex;
    align-items: center;
    gap: 6px;
    width: 220px;
    padding: 4px 10px;
    border-radius: 8px;
    background: var(--card);
    color: var(--muted);
    transition: box-shadow 100ms ease-out;
  }
  .search.focused {
    box-shadow: var(--focus-ring);
  }
  .search svg {
    flex: none;
    width: 13px;
    height: 13px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.5;
    stroke-linecap: round;
  }
  .search input {
    flex: 1;
    min-width: 0;
    padding: 0;
    border: none;
    outline: none;
    background: none;
    color: var(--text);
    font: 12px var(--sans);
    user-select: text;
    -webkit-user-select: text;
  }
  /* Padded, and pulled back by as much, so the name field's ring is not clipped. */
  .tabs {
    align-self: stretch; /* so a right-click anywhere in the row's height opens its menu */
    align-items: center;
    margin: -4px;
    padding: 4px;
    scroll-padding-inline: 4px;
    display: flex;
    flex: 1;
    min-width: 0;
    gap: 6px;
    overflow-x: auto;
    scrollbar-width: none;
  }
  .tab {
    display: flex;
    border: none;
    background: none;
    font-family: inherit;
    cursor: default;
    align-items: center;
    gap: 5px;
    flex: none;
    padding: 2px 10px;
    border-radius: 999px;
    font-size: 12px;
    color: var(--muted);
    transition:
      background-color 100ms ease-out,
      color 100ms ease-out;
  }
  .tab:hover {
    background: color-mix(in srgb, var(--card) 60%, transparent);
    color: var(--text);
  }
  .tab.on {
    background: var(--card);
    color: var(--text);
  }
  .tab-icon {
    width: 13px;
    height: 13px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.3;
    stroke-linejoin: round;
    stroke-linecap: round;
  }
  .menu .tab-icon {
    stroke-width: 2.4;
  }
  /* Parts the built-in tabs from the user's labels. */
  .sep {
    flex: none;
    width: 1px;
    height: 14px;
    margin: 0 4px;
    background: var(--muted);
    opacity: 0.5;
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }
  .hint {
    margin: 0;
    font-size: 12px;
    color: var(--muted);
  }
  /* Dims the panel behind the label picker, a form or a question, centred over it like a sheet. */
  .sheet {
    position: absolute;
    inset: 0;
    z-index: 1;
    display: grid;
    grid-template: minmax(0, 1fr) / minmax(0, 1fr);
    place-items: center;
    padding: 12px;
    border-radius: inherit;
    background: var(--scrim);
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
