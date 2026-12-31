<script lang="ts">
  import { onMount } from "svelte";
  import { editAction } from "./edit";
  import { errorText } from "./notice";
  import { savedText } from "./snippets";

  let {
    text: initialText,
    onsave,
    onclose,
  }: {
    text: string;
    onsave: (text: string, add: boolean) => Promise<void>;
    onclose: () => void;
  } = $props();

  // The form edits a copy of the card's text; App mounts it afresh each time.
  // svelte-ignore state_referenced_locally
  let text = $state(initialText);
  let problem = $state("");
  let area: HTMLTextAreaElement | undefined = $state();

  async function save(add: boolean): Promise<void> {
    if (text.trim() === "") {
      problem = "A card needs text.";
      return;
    }
    problem = "";
    try {
      await onsave(savedText(initialText, text), add);
    } catch (err) {
      problem = errorText(err);
    }
  }

  function onKey(e: KeyboardEvent): void {
    const action = editAction(e);
    if (action.kind === "none") return;
    e.preventDefault();
    if (action.kind === "close") onclose();
    else void save(action.kind === "add");
  }

  onMount(() => area?.focus());
</script>

<svelte:window onkeydown={onKey} />

<section class="form" aria-label="Edit card">
  <textarea
    aria-label="Text"
    autocomplete="off"
    spellcheck="false"
    bind:this={area}
    bind:value={text}
  ></textarea>
  {#if problem}<p class="problem">{problem}</p>{/if}
  <p class="keys">Cmd+Enter replace · Cmd+Shift+Enter save as new card · Esc cancel</p>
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
  textarea {
    box-sizing: border-box;
    flex: 1;
    min-height: 0;
    width: 100%;
    padding: 7px 11px;
    border: none;
    border-radius: 8px;
    outline: none;
    resize: none;
    background: var(--card);
    color: var(--text);
    font: 12px/1.45 var(--mono);
    user-select: text;
    -webkit-user-select: text;
  }
  textarea:focus {
    box-shadow: var(--focus-ring);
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
