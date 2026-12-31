<script lang="ts">
  import { onMount } from "svelte";
  import type { Label } from "../../bindings/github.com/tallica/wklejam/internal/ui";
  import { pickerAction, toggled } from "./labels";
  import { errorText } from "./notice";

  let {
    labels,
    assigned,
    onassign,
    oncreate,
    onrename,
    ondelete,
    onclose,
  }: {
    labels: Label[];
    assigned: string[];
    onassign: (ids: string[]) => Promise<void>;
    oncreate: (name: string) => Promise<void>;
    onrename: (id: string, name: string) => Promise<void>;
    ondelete: (id: string) => Promise<void>;
    onclose: () => void;
  } = $props();

  let typed = $state("");
  let highlighted = $state(0);
  let renaming = $state("");
  let problem = $state("");
  let field: HTMLInputElement | undefined = $state();

  async function run(work: () => Promise<void>): Promise<void> {
    problem = "";
    try {
      await work();
      typed = "";
      renaming = "";
    } catch (err) {
      problem = errorText(err);
    }
  }

  $effect(() => {
    highlighted = Math.min(highlighted, Math.max(0, labels.length - 1));
  });

  function onKey(e: KeyboardEvent): void {
    const action = pickerAction(e, labels, { typed, highlighted, renaming });
    if (action.kind === "none") return;
    e.preventDefault();
    switch (action.kind) {
      case "toggle":
        run(() => onassign(toggled(assigned, action.id)));
        break;
      case "create":
        run(() => oncreate(action.name));
        break;
      case "rename":
        run(() => onrename(action.id, action.name));
        break;
      case "start-rename":
        renaming = action.id;
        typed = labels.find((l) => l.id === action.id)?.name ?? "";
        break;
      case "cancel-rename":
        renaming = "";
        typed = "";
        break;
      case "delete":
        run(() => ondelete(action.id));
        break;
      case "move":
        highlighted = action.index;
        break;
      case "close":
        onclose();
        break;
    }
  }

  onMount(() => field?.focus());
</script>

<svelte:window onkeydown={onKey} />

<section class="picker" aria-label="Labels">
  <input
    type="text"
    placeholder={renaming ? "New name, then Enter" : "Type a name and press Enter to add a label"}
    autocomplete="off"
    spellcheck="false"
    bind:this={field}
    bind:value={typed}
  />
  <ul>
    {#each labels as label, i (label.id)}
      <li class={{ highlighted: i === highlighted }}>
        <span class="check">{assigned.includes(label.id) ? "✓" : ""}</span>
        <span class="dot" style:background={label.color}></span>
        {label.name}
      </li>
    {/each}
  </ul>
  {#if problem}<p class="problem">{problem}</p>{/if}
  <p class="keys">↑↓ move · Enter toggle or add · ⌘R rename · ⌘⌫ delete · Esc close</p>
</section>

<style>
  .picker {
    box-sizing: border-box;
    width: 420px;
    max-height: 100%;
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px;
    border-radius: 10px;
    background: var(--panel-solid);
    border: 1px solid var(--card);
    box-shadow: 0 8px 28px rgba(0, 0, 0, 0.35);
  }
  input {
    box-sizing: border-box;
    width: 100%;
    padding: 7px 11px;
    border: none;
    border-radius: 8px;
    outline: none;
    background: var(--card);
    color: var(--text);
    font: 13px var(--sans);
    user-select: text;
    -webkit-user-select: text;
    transition: box-shadow 100ms ease-out;
  }
  input:focus {
    box-shadow: var(--focus-ring);
  }
  ul {
    margin: 0;
    padding: 0;
    list-style: none;
    overflow-y: auto;
  }
  li {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 4px 6px;
    border-radius: 6px;
    font-size: 13px;
  }
  li.highlighted {
    background: var(--card);
  }
  .check {
    width: 1em;
    color: var(--accent);
  }
  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
  }
  .problem,
  .keys {
    margin: 0;
    font-size: 11px;
    color: var(--muted);
  }
  .problem {
    color: var(--accent);
  }
</style>
