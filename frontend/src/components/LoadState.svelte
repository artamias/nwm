<script lang="ts">
  import { LoaderCircle, TriangleAlert } from '@lucide/svelte';
  let { loading, error, onretry }: { loading: boolean; error: string; onretry: () => void } = $props();
</script>

{#if loading}
  <div class="flex items-center justify-center gap-2 py-16 text-ink-2"><LoaderCircle size={18} class="animate-spin" /> Loading…</div>
{:else if error}
  <div class="flex flex-col items-center gap-3 py-16 text-center">
    <TriangleAlert class="text-deny" />
    <p class="max-w-md text-ink-2">{error}</p>
    <button class="btn" onclick={onretry}>Try again</button>
  </div>
{/if}
