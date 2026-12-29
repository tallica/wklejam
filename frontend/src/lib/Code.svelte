<script lang="ts">
  import type { Token } from "./syntax";

  let { lines }: { lines: Token[][] } = $props();
</script>

<!-- Tokens are interpolated as text, so Svelte escapes whatever a card holds. -->
<pre class="code">{#each lines as line, i}{#each line as t}<span style={t.style} class={{ match: t.match }}>{t.text}</span>{/each}{i < lines.length - 1 ? "\n" : ""}{/each}</pre>

<style>
  .code {
    flex: 1;
    margin: 0;
    overflow: hidden;
    white-space: pre;
    font: 12px/1.35 var(--mono);
    mask-image: linear-gradient(#000 calc(100% - 28px), transparent);
  }
  span {
    color: var(--shiki-dark);
  }
  .match {
    background: var(--mark);
    border-radius: 2px;
  }
  @media (prefers-color-scheme: light) {
    span {
      color: var(--shiki-light);
    }
  }
</style>
