<script lang="ts">
  import { toasts, dismiss } from '../lib/toast.svelte';
  import { CircleCheck, CircleX, Info, X } from '@lucide/svelte';
</script>

<div class="pointer-events-none fixed right-4 bottom-4 z-50 flex w-[min(24rem,calc(100vw-2rem))] flex-col gap-2" role="status" aria-live="polite">
  {#each toasts as t (t.id)}
    <div
      class="pointer-events-auto flex items-start gap-2.5 rounded-md border bg-panel p-3 shadow-lg
        {t.kind === 'success' ? 'border-allow/40' : t.kind === 'error' ? 'border-deny/50' : 'border-rule'}"
    >
      {#if t.kind === 'success'}<CircleCheck size={18} class="mt-0.5 shrink-0 text-allow" />
      {:else if t.kind === 'error'}<CircleX size={18} class="mt-0.5 shrink-0 text-deny" />
      {:else}<Info size={18} class="mt-0.5 shrink-0 text-ink-2" />{/if}
      <p class="flex-1 text-sm break-words">{t.message}</p>
      <button class="text-ink-3 hover:text-ink" onclick={() => dismiss(t.id)} aria-label="Dismiss"><X size={16} /></button>
    </div>
  {/each}
</div>
