<script lang="ts">
  import { onMount } from "svelte";
  import { errorText } from "./notice";
  import { formAction, savedText } from "./snippets";
  import { languages, resolveLanguage } from "./syntax";

  let {
    text: initialText,
    title: initialTitle,
    language: initialLanguage,
    onsave,
    onclose,
  }: {
    text: string;
    title: string;
    language: string;
    onsave: (text: string, title: string, language: string) => Promise<void>;
    onclose: () => void;
  } = $props();

  // The form edits a copy of the card's values; App mounts it afresh each time.
  // svelte-ignore state_referenced_locally
  let text = $state(initialText);
  // svelte-ignore state_referenced_locally
  let title = $state(initialTitle);
  // svelte-ignore state_referenced_locally
  let language = $state(resolveLanguage(initialLanguage));
  let problem = $state("");
  let field: HTMLInputElement | undefined = $state();
  let area: HTMLTextAreaElement | undefined = $state();

  async function save(): Promise<void> {
    if (title.trim() === "") {
      problem = "A snippet needs a title.";
      return;
    }
    if (text.trim() === "") {
      problem = "A snippet needs text.";
      return;
    }
    problem = "";
    try {
      await onsave(savedText(initialText, text), title, language);
    } catch (err) {
      problem = errorText(err);
    }
  }

  function onKey(e: KeyboardEvent): void {
    const action = formAction(e, e.target === area);
    if (action.kind === "none") return;
    e.preventDefault(); // also keeps Enter from opening the language list
    if (action.kind === "save") void save();
    else onclose();
  }

  onMount(() => field?.focus());
</script>

<svelte:window onkeydown={onKey} />

<section class="form" aria-label="Snippet">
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
  <textarea
    aria-label="Text"
    autocomplete="off"
    spellcheck="false"
    bind:this={area}
    bind:value={text}
  ></textarea>
  {#if problem}<p class="problem">{problem}</p>{/if}
  <p class="keys">Tab next field · Cmd+Enter save and pin · Esc cancel</p>
</section>

<style>
  .form {
    box-sizing: border-box;
    width: 420px;
    height: 100%;
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px;
    border-radius: 10px;
    background: var(--panel-solid);
    border: 1px solid var(--card);
    box-shadow: 0 8px 28px rgba(0, 0, 0, 0.35);
  }
  input,
  select,
  textarea {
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
  }
  input:focus,
  select:focus,
  textarea:focus {
    box-shadow: var(--focus-ring);
  }
  textarea {
    flex: 1;
    min-height: 0;
    resize: none;
    font: 12px/1.45 var(--mono);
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
