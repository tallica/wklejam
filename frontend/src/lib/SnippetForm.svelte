<script lang="ts">
  import { onMount } from "svelte";
  import { formAction } from "./snippets";
  import { languages, resolveLanguage } from "./syntax";

  let {
    title: initialTitle,
    language: initialLanguage,
    onsave,
    onclose,
  }: {
    title: string;
    language: string;
    onsave: (title: string, language: string) => Promise<void>;
    onclose: () => void;
  } = $props();

  // The form edits a copy of the card's values; App mounts it afresh each time.
  // svelte-ignore state_referenced_locally
  let title = $state(initialTitle);
  // svelte-ignore state_referenced_locally
  let language = $state(resolveLanguage(initialLanguage));
  let problem = $state("");
  let field: HTMLInputElement | undefined = $state();

  async function save(): Promise<void> {
    if (title.trim() === "") {
      problem = "A snippet needs a title.";
      return;
    }
    problem = "";
    try {
      await onsave(title, language);
    } catch (err) {
      problem = err instanceof Error ? err.message : String(err);
    }
  }

  function onKey(e: KeyboardEvent): void {
    const action = formAction(e);
    if (action.kind === "none") return;
    e.preventDefault(); // also keeps Enter from opening the language list
    if (action.kind === "save") void save();
    else onclose();
  }

  onMount(() => field?.focus());
</script>

<svelte:window onkeydown={onKey} />

<section class="form" aria-label="Save as snippet">
  <input
    type="text"
    placeholder="Title"
    autocomplete="off"
    spellcheck="false"
    bind:this={field}
    bind:value={title}
  />
  <div class="select">
    <select bind:value={language} aria-label="Language">
      <option value="">Plain text</option>
      {#each languages as l (l.id)}
        <option value={l.id}>{l.name}</option>
      {/each}
    </select>
    <svg viewBox="0 0 8 12" aria-hidden="true"><path d="M1 4.5 4 1.5 7 4.5M1 7.5 4 10.5 7 7.5" /></svg>
  </div>
  {#if problem}<p class="problem">{problem}</p>{/if}
  <p class="keys">Tab language · Enter save and pin · Esc cancel</p>
</section>

<style>
  .form {
    position: absolute;
    right: 12px;
    bottom: 12px;
    z-index: 1;
    box-sizing: border-box;
    width: 300px;
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px;
    border-radius: 10px;
    background: var(--panel-solid);
    border: 1px solid var(--card);
    box-shadow: 0 4px 16px rgba(0, 0, 0, 0.35);
  }
  input,
  select {
    box-sizing: border-box;
    width: 100%;
    padding: 6px 10px;
    border: 1px solid var(--card);
    border-radius: 8px;
    outline: none;
    background: var(--card);
    color: var(--text);
    font: 13px var(--sans);
    user-select: text;
    -webkit-user-select: text;
  }
  input:focus,
  select:focus {
    border-color: var(--accent);
  }
  /* WebKit draws a native select as a glossy button; this draws it as a field. */
  .select {
    position: relative;
  }
  select {
    appearance: none;
    padding-right: 28px;
  }
  .select svg {
    position: absolute;
    top: 50%;
    right: 10px;
    width: 8px;
    height: 12px;
    transform: translateY(-50%);
    pointer-events: none;
    fill: none;
    stroke: var(--muted);
    stroke-width: 1.5;
    stroke-linecap: round;
    stroke-linejoin: round;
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
