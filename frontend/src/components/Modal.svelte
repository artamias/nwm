<script lang="ts">
  import type { Snippet } from 'svelte';
  import { X } from '@lucide/svelte';

  let { title, onclose, children, footer, wide = false }: {
    title: string;
    onclose: () => void;
    children: Snippet;
    footer?: Snippet;
    wide?: boolean;
  } = $props();

  let dialog: HTMLDivElement;

  $effect(() => {
    dialog.querySelector<HTMLElement>('input:not([type=checkbox]), select, textarea')?.focus();
  });
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onclose()} />

<!-- svelte-ignore a11y_click_events_have_key_events -->
<div
  class="fixed inset-0 z-40 flex items-start justify-center overflow-y-auto bg-ink/55 p-4 sm:items-center"
  role="presentation"
  onclick={(e) => e.target === e.currentTarget && onclose()}
>
  <div
    bind:this={dialog}
    role="dialog"
    aria-modal="true"
    aria-label={title}
    class="my-8 w-full rounded-lg bg-panel shadow-xl {wide ? 'max-w-2xl' : 'max-w-lg'}"
  >
    <div class="flex items-center justify-between border-b border-rule px-5 py-3.5">
      <h2 class="text-base font-semibold">{title}</h2>
      <button class="rounded p-1 text-ink-2 hover:bg-paper" onclick={onclose} aria-label="Close">
        <X size={18} />
      </button>
    </div>
    <div class="px-5 py-4">{@render children()}</div>
    {#if footer}
      <div class="flex justify-end gap-2 border-t border-rule bg-paper/60 px-5 py-3 rounded-b-lg">
        {@render footer()}
      </div>
    {/if}
  </div>
</div>
