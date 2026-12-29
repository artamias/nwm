<script lang="ts">
  import { untrack } from 'svelte';
  import { CircleCheck, CircleX, RefreshCw } from '@lucide/svelte';
  import { dashboardApi, nginxApi } from '../services/api';
  import { sync } from '../lib/sync.svelte';
  import { fmtDate, timeAgo } from '../lib/format';
  import type { DashboardData, Deployment, FilePreview, NginxStatus } from '../types';
  import PageHeader from '../components/PageHeader.svelte';
  import LoadState from '../components/LoadState.svelte';
  import StatusBadge from '../components/StatusBadge.svelte';
  import ConfigPreview from '../components/ConfigPreview.svelte';

  let loading = $state(true);
  let error = $state('');
  let dash = $state<DashboardData | null>(null);
  let status = $state<NginxStatus | null>(null);
  let files = $state<FilePreview[]>([]);
  let history = $state<Deployment[]>([]);

  async function load() {
    error = '';
    try {
      [dash, status, files, history] = await Promise.all([
        dashboardApi.get(), nginxApi.status(), nginxApi.preview(), nginxApi.history(6),
      ]);
    } catch (e) {
      error = e instanceof Error ? e.message : 'Could not load the dashboard';
    } finally {
      loading = false;
    }
  }

  $effect(() => {
    void sync.version;
    untrack(load);
  });
</script>

<PageHeader title="Dashboard" subtitle="What is registered, and whether Nginx is serving it.">
  {#snippet actions()}
    <button class="btn" onclick={load}><RefreshCw size={16} />Refresh</button>
  {/snippet}
</PageHeader>

<LoadState loading={loading && !dash} {error} onretry={load} />

{#if dash && status && !error}
  <section class="grid divide-y divide-rule rounded-md border border-rule bg-panel sm:grid-cols-3 sm:divide-x sm:divide-y-0">
    {#each [
      { n: dash.total_ips, label: 'IP addresses registered' },
      { n: dash.active_ips, label: 'Active, included when applied' },
      { n: dash.total_domains, label: `Domains, ${dash.enabled_domains} enabled` },
    ] as f}
      <div class="px-5 py-4">
        <div class="font-mono text-4xl font-semibold tabular-nums">{f.n}</div>
        <div class="mt-1 text-sm text-ink-2">{f.label}</div>
      </div>
    {/each}
  </section>

  <div class="mt-5 grid gap-5 lg:grid-cols-2">
    <section class="rounded-md border border-rule bg-panel p-5">
      <div class="mb-3 flex items-center justify-between">
        <h2 class="font-semibold">Nginx configuration</h2>
        <StatusBadge tone={status.config_ok ? 'ok' : 'bad'} label={status.config_ok ? 'Valid' : 'Invalid'} />
      </div>
      <pre class="max-h-40 overflow-auto rounded-md bg-paper p-3 font-mono text-xs whitespace-pre-wrap text-ink-2">{status.output}</pre>
      <dl class="mt-4 space-y-2 text-sm">
        <div class="flex justify-between gap-4">
          <dt class="text-ink-2">Last successful deployment</dt>
          <dd class="text-right">
            {#if dash.last_success}{timeAgo(dash.last_success.created_at)} by {dash.last_success.username}{:else}Never{/if}
          </dd>
        </div>
        <div class="flex justify-between gap-4">
          <dt class="text-ink-2">Unapplied changes</dt>
          <dd><StatusBadge tone={dash.pending_domains ? 'warn' : 'ok'} label={dash.pending_domains ? `${dash.pending_domains} domains` : 'None'} /></dd>
        </div>
      </dl>
    </section>

    <section class="rounded-md border border-rule bg-panel p-5">
      <h2 class="mb-3 font-semibold">Recent deployments</h2>
      {#if history.length === 0}
        <p class="text-ink-2">Nothing has been applied yet. Add a domain and an IP address, then choose Apply changes.</p>
      {:else}
        <ul class="divide-y divide-rule-2">
          {#each history as d (d.id)}
            <li class="py-2.5">
              <div class="flex items-center gap-2 text-sm">
                {#if d.status === 'success'}<CircleCheck size={16} class="text-allow" />{:else}<CircleX size={16} class="text-deny" />{/if}
                <span class="font-medium">{d.status === 'success' ? `${d.changed_count} of ${d.domains_count} files changed` : 'Failed, previous config kept'}</span>
                <span class="ml-auto text-ink-3" title={fmtDate(d.created_at)}>{timeAgo(d.created_at)}</span>
              </div>
              {#if d.error}<p class="mt-1 line-clamp-2 pl-6 font-mono text-xs text-deny">{d.error}</p>{/if}
            </li>
          {/each}
        </ul>
      {/if}
    </section>
  </div>

  <section class="mt-5">
    <h2 class="mb-2 font-semibold">Generated include files</h2>
    {#if files.length === 0}
      <p class="rounded-md border border-dashed border-rule p-6 text-center text-ink-2">No enabled domains yet. Register one on the Domains page.</p>
    {:else}
      <div class="space-y-2">
        {#each files as f (f.domain)}
          <details class="group rounded-md border border-rule bg-panel">
            <summary class="flex cursor-pointer list-none flex-wrap items-center gap-x-3 gap-y-1 px-4 py-3">
              <span class="font-medium">{f.domain}</span>
              <span class="font-mono text-xs text-ink-3">{f.path}</span>
              <span class="ml-auto"><StatusBadge tone={f.in_sync ? 'ok' : 'warn'} label={f.in_sync ? 'In sync' : f.exists ? 'Will change' : 'Not created yet'} /></span>
            </summary>
            <div class="border-t border-rule p-3"><ConfigPreview content={f.content} /></div>
          </details>
        {/each}
      </div>
    {/if}
  </section>
{/if}
