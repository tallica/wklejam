<script lang="ts">
  import { onMount } from "svelte";
  import { confirmAction } from "./labels";
  import { errorText } from "./notice";

  let {
    name,
    ondelete,
    onclose,
  }: {
    name: string;
    ondelete: () => Promise<void>;
    onclose: () => void;
  } = $props();

  let problem = $state("");
  let busy = $state(false);
  let sheet: HTMLElement | undefined = $state();

  async function run(): Promise<void> {
    busy = true;
    problem = "";
    try {
      await ondelete();
      onclose();
    } catch (err) {
      problem = errorText(err);
    } finally {
      busy = false;
    }
  }

  function onKey(e: KeyboardEvent): void {
    e.preventDefault();
    const action = confirmAction(e, busy);
    if (action === "delete") run();
    if (action === "close") onclose();
  }

  onMount(() => sheet?.focus());
</script>

<svelte:window onkeydown={onKey} />

<div
  class="confirm"
  role="alertdialog"
  aria-modal="true"
  aria-labelledby="delete-question"
  aria-describedby="delete-detail"
  tabindex="-1"
  bind:this={sheet}
>
  <p id="delete-question">Delete the label “{name}”?</p>
  <p id="delete-detail" class="detail">
    Its cards stay, but those left with no label and no pin can be removed once history is full.
  </p>
  {#if problem}<p class="problem" role="alert">{problem}</p>{/if}
  <div class="buttons">
    <!-- A press keeps the focus on the sheet. -->
    <button tabindex="-1" disabled={busy} onmousedown={(e) => e.preventDefault()} onclick={onclose}>Cancel</button>
    <button class="delete" tabindex="-1" disabled={busy} onmousedown={(e) => e.preventDefault()} onclick={run}>Delete</button>
  </div>
</div>

<style>
  .confirm {
    box-sizing: border-box;
    width: 420px;
    max-height: 100%;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 14px;
    border-radius: 10px;
    outline: none;
    background: var(--panel-solid);
    border: 1px solid var(--card);
    box-shadow: 0 8px 28px rgba(0, 0, 0, 0.35);
    font-size: 13px;
  }
  p {
    margin: 0;
    overflow-wrap: anywhere;
  }
  .detail,
  .problem {
    font-size: 11px;
    color: var(--muted);
  }
  .problem {
    color: var(--accent);
  }
  .buttons {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
    margin-top: 6px;
  }
  button {
    padding: 4px 14px;
    border: none;
    border-radius: 6px;
    background: var(--card);
    color: var(--text);
    font: 13px var(--sans);
    cursor: default;
  }
  button:active {
    filter: brightness(0.85);
  }
  /* Dark enough for white text in both appearances. */
  .delete {
    background: #d70015;
    color: #fff;
  }
</style>
