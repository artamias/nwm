<script lang="ts">
  import type { Snippet } from 'svelte';
  import Modal from './Modal.svelte';
  import { LoaderCircle } from '@lucide/svelte';

  let { title, confirmLabel, busy = false, onconfirm, oncancel, children }: {
    title: string;
    confirmLabel: string;
    busy?: boolean;
    onconfirm: () => void;
    oncancel: () => void;
    children: Snippet;
  } = $props();
</script>

<Modal {title} onclose={oncancel}>
  {@render children()}
  {#snippet footer()}
    <button class="btn" onclick={oncancel} disabled={busy}>Cancel</button>
    <button class="btn btn-danger" onclick={onconfirm} disabled={busy}>
      {#if busy}<LoaderCircle size={16} class="animate-spin" />{/if}
      {confirmLabel}
    </button>
  {/snippet}
</Modal>
