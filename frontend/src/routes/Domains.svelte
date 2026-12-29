<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Pencil, Trash2, Copy, LoaderCircle } from '@lucide/svelte';
  import { domainApi, dashboardApi } from '../services/api';
  import { changed } from '../lib/sync.svelte';
  import { toast } from '../lib/toast.svelte';
  import type { Domain } from '../types';
  import PageHeader from '../components/PageHeader.svelte';
  import LoadState from '../components/LoadState.svelte';
  import Modal from '../components/Modal.svelte';
  import ConfirmDialog from '../components/ConfirmDialog.svelte';
  import Switch from '../components/Switch.svelte';

  let items = $state<Domain[]>([]);
  let dir = $state('/etc/nginx/whitelist.d');
  let loading = $state(true);
  let error = $state('');
  let q = $state('');

  let formOpen = $state(false);
  let editing = $state<Domain | null>(null);
  let name = $state('');
  let includePath = $state('');
  let enabled = $state(true);
  let saving = $state(false);
  let formError = $state('');

  let deleting = $state<Domain | null>(null);
  let deleteBusy = $state(false);
  let togglingId = $state<number | null>(null);

  const filtered = $derived(
    items.filter((d) => {
      const s = q.trim().toLowerCase();
      return !s || d.name.includes(s) || d.include_path.toLowerCase().includes(s);
    }),
  );

  async function load() {
    error = '';
    try {
      [items, dir] = await Promise.all([domainApi.list(), dashboardApi.settings().then((s) => s.whitelist_dir)]);
    } catch (e) {
      error = e instanceof Error ? e.message : 'Could not load domains';
    } finally {
      loading = false;
    }
  }
  onMount(load);

  function openForm(d: Domain | null) {
    editing = d;
    name = d?.name ?? '';
    includePath = d?.include_path ?? '';
    enabled = d?.enabled ?? true;
    formError = '';
    formOpen = true;
  }

  async function save(e: SubmitEvent) {
    e.preventDefault();
    saving = true;
    formError = '';
    const body = { name, include_path: includePath, enabled };
    try {
      if (editing) await domainApi.update(editing.id, body);
      else await domainApi.create(body);
      toast.success(editing ? 'Domain updated.' : 'Domain added.');
      formOpen = false;
      await load();
      changed();
    } catch (err) {
      formError = err instanceof Error ? err.message : 'Could not save';
    } finally {
      saving = false;
    }
  }

  async function toggle(d: Domain, value: boolean) {
    togglingId = d.id;
    try {
      await domainApi.update(d.id, { name: d.name, include_path: d.include_path, enabled: value });
      await load();
      changed();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not update');
    } finally {
      togglingId = null;
    }
  }

  async function remove() {
    if (!deleting) return;
    deleteBusy = true;
    try {
      await domainApi.remove(deleting.id);
      toast.success(`${deleting.name} removed.`);
      deleting = null;
      await load();
      changed();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not delete');
    } finally {
      deleteBusy = false;
    }
  }

  async function copyInclude(d: Domain) {
    try {
      await navigator.clipboard.writeText(`include ${d.include_path};`);
      toast.success('Copied. Paste it inside the server block.');
    } catch {
      toast.error(`Copy failed. Add this line yourself: include ${d.include_path};`);
    }
  }
</script>

<PageHeader title="Domains" subtitle="Nginx virtual hosts whose access is controlled here. Each one gets its own generated include file.">
  {#snippet actions()}
    <button class="btn btn-primary" onclick={() => openForm(null)}><Plus size={16} />Add domain</button>
  {/snippet}
</PageHeader>

<LoadState {loading} {error} onretry={load} />

{#if !loading && !error}
  {#if items.length === 0}
    <div class="rounded-md border border-dashed border-rule p-10 text-center">
      <p class="font-medium">No domains yet</p>
      <p class="mt-1 text-ink-2">Register a virtual host, then add <span class="font-mono">include &lt;file&gt;;</span> to its server block.</p>
      <button class="btn btn-primary mt-4" onclick={() => openForm(null)}><Plus size={16} />Add domain</button>
    </div>
  {:else}
    <input class="input mb-3 max-w-sm" placeholder="Search domains" bind:value={q} aria-label="Search domains" />
    <div class="overflow-x-auto rounded-md border border-rule bg-panel">
      <table class="w-full min-w-[44rem]">
        <thead class="border-b border-rule bg-paper/60">
          <tr><th class="th">Domain</th><th class="th">Include file</th><th class="th">IPs</th><th class="th">Status</th><th class="th"><span class="sr-only">Actions</span></th></tr>
        </thead>
        <tbody class="divide-y divide-rule-2">
          {#each filtered as d (d.id)}
            <tr class="hover:bg-paper/40">
              <td class="td font-medium">{d.name}</td>
              <td class="td"><span class="font-mono text-[13px] text-ink-2">{d.include_path}</span></td>
              <td class="td font-mono tabular-nums">{d.ip_count}</td>
              <td class="td">
                <div class="flex items-center gap-2">
                  <Switch checked={d.enabled} label={`${d.enabled ? 'Disable' : 'Enable'} ${d.name}`} disabled={togglingId === d.id} onchange={(v) => toggle(d, v)} />
                  <span class="text-sm text-ink-2">{d.enabled ? 'Managed' : 'Not managed'}</span>
                </div>
              </td>
              <td class="td">
                <div class="flex justify-end gap-1">
                  <button class="rounded p-2 text-ink-2 hover:bg-paper" aria-label={`Copy include line for ${d.name}`} title="Copy include line" onclick={() => copyInclude(d)}><Copy size={16} /></button>
                  <button class="rounded p-2 text-ink-2 hover:bg-paper" aria-label={`Edit ${d.name}`} onclick={() => openForm(d)}><Pencil size={16} /></button>
                  <button class="rounded p-2 text-deny hover:bg-deny-soft" aria-label={`Delete ${d.name}`} onclick={() => (deleting = d)}><Trash2 size={16} /></button>
                </div>
              </td>
            </tr>
          {:else}
            <tr><td colspan="5" class="px-4 py-10 text-center text-ink-2">No domains match “{q}”.</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
    <p class="mt-3 max-w-prose text-sm text-ink-3">A disabled domain is not managed: its include file is left exactly as it is on disk.</p>
  {/if}
{/if}

{#if formOpen}
  <Modal title={editing ? 'Edit domain' : 'Add domain'} onclose={() => (formOpen = false)}>
    <form id="domain-form" onsubmit={save} class="space-y-4">
      <label class="block">
        <span class="mb-1 block text-sm font-medium">Domain name</span>
        <input class="input" bind:value={name} placeholder="app.example.com" required />
        <span class="mt-1 block text-sm text-ink-3">Matches the server_name in Nginx. A wildcard like *.example.com is allowed.</span>
      </label>
      <label class="block">
        <span class="mb-1 block text-sm font-medium">Include file</span>
        <input class="input font-mono" bind:value={includePath} placeholder="Leave empty to use the domain name" />
        <span class="mt-1 block text-sm text-ink-3">A file name ending in .conf, kept inside <span class="font-mono">{dir}</span>.</span>
      </label>
      <label class="flex items-center gap-2"><input type="checkbox" bind:checked={enabled} class="accent-[#0f766e]" /> Managed (write this domain's include file when applying)</label>
      {#if formError}<p class="rounded-md bg-deny-soft px-3 py-2 text-sm text-deny" role="alert">{formError}</p>{/if}
    </form>
    {#snippet footer()}
      <button class="btn" type="button" onclick={() => (formOpen = false)}>Cancel</button>
      <button class="btn btn-primary" type="submit" form="domain-form" disabled={saving}>
        {#if saving}<LoaderCircle size={16} class="animate-spin" />{/if}{editing ? 'Save changes' : 'Add domain'}
      </button>
    {/snippet}
  </Modal>
{/if}

{#if deleting}
  <ConfirmDialog title="Delete domain" confirmLabel="Delete" busy={deleteBusy} onconfirm={remove} oncancel={() => (deleting = null)}>
    <p>Remove <span class="font-medium">{deleting.name}</span> and its {deleting.ip_count} IP assignment{deleting.ip_count === 1 ? '' : 's'}? The IP addresses themselves are kept.</p>
    <p class="mt-2 text-sm text-ink-2">The file <span class="font-mono">{deleting.include_path}</span> stays on disk, and so does the include line in your server block.</p>
  </ConfirmDialog>
{/if}
