<script lang="ts">
  import { untrack } from 'svelte';
  import { RefreshCw, ChevronLeft, ChevronRight } from '@lucide/svelte';
  import { auditApi } from '../services/api';
  import { fmtDate } from '../lib/format';
  import type { AuditLog } from '../types';
  import PageHeader from '../components/PageHeader.svelte';
  import LoadState from '../components/LoadState.svelte';
  import StatusBadge from '../components/StatusBadge.svelte';

  const PAGE = 50;
  let items = $state<AuditLog[]>([]);
  let total = $state(0);
  let offset = $state(0);
  let q = $state('');
  let loading = $state(true);
  let error = $state('');

  async function load() {
    error = '';
    try {
      const r = await auditApi.list(PAGE, offset, q.trim());
      items = r.items;
      total = r.total;
    } catch (e) {
      error = e instanceof Error ? e.message : 'Could not load audit logs';
    } finally {
      loading = false;
    }
  }

  // Reload when the search text or page changes (search is debounced).
  $effect(() => {
    void q;
    void offset;
    const t = setTimeout(() => untrack(load), 250);
    return () => clearTimeout(t);
  });

  function search(v: string) {
    q = v;
    offset = 0;
  }
</script>

<PageHeader title="Audit logs" subtitle="Every sign-in, change and deployment, newest first.">
  {#snippet actions()}
    <button class="btn" onclick={load}><RefreshCw size={16} />Refresh</button>
  {/snippet}
</PageHeader>

<input class="input mb-3 max-w-sm" placeholder="Search user, action, address, domain or error" value={q} oninput={(e) => search(e.currentTarget.value)} aria-label="Search audit logs" />

<LoadState {loading} {error} onretry={load} />

{#if !loading && !error}
  <div class="overflow-x-auto rounded-md border border-rule bg-panel">
    <table class="w-full min-w-[52rem]">
      <thead class="border-b border-rule bg-paper/60">
        <tr><th class="th">Time</th><th class="th">User</th><th class="th">Action</th><th class="th">Address</th><th class="th">Domain</th><th class="th">Result</th></tr>
      </thead>
      <tbody class="divide-y divide-rule-2">
        {#each items as l (l.id)}
          <tr class="align-top">
            <td class="td text-sm whitespace-nowrap text-ink-2">{fmtDate(l.created_at)}</td>
            <td class="td">{l.username || '-'}</td>
            <td class="td font-mono text-[13px]">{l.action}</td>
            <td class="td font-mono text-[13px]">{l.ip_address || '-'}</td>
            <td class="td text-sm">{l.domain || '-'}</td>
            <td class="td">
              <StatusBadge tone={l.status === 'success' ? 'ok' : 'bad'} label={l.status === 'success' ? 'Success' : 'Failed'} />
              {#if l.details}<div class="mt-1 max-w-xs text-xs break-words {l.status === 'success' ? 'text-ink-3' : 'text-deny'}">{l.details}</div>{/if}
            </td>
          </tr>
        {:else}
          <tr><td colspan="6" class="px-4 py-10 text-center text-ink-2">{q ? 'No entries match your search.' : 'Nothing has been logged yet.'}</td></tr>
        {/each}
      </tbody>
    </table>
  </div>
  <div class="mt-3 flex items-center justify-between text-sm text-ink-2">
    <span>{total === 0 ? '0 entries' : `${offset + 1}–${Math.min(offset + PAGE, total)} of ${total}`}</span>
    <div class="flex gap-2">
      <button class="btn" disabled={offset === 0} onclick={() => (offset = Math.max(0, offset - PAGE))}><ChevronLeft size={16} />Newer</button>
      <button class="btn" disabled={offset + PAGE >= total} onclick={() => (offset += PAGE)}>Older<ChevronRight size={16} /></button>
    </div>
  </div>
{/if}
