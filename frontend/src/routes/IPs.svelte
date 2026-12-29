<script lang="ts">
  import { onMount } from 'svelte';
  import { Plus, Pencil, Trash2, Search, LoaderCircle } from '@lucide/svelte';
  import { ipApi, domainApi } from '../services/api';
  import { changed } from '../lib/sync.svelte';
  import { toast } from '../lib/toast.svelte';
  import { fmtDate } from '../lib/format';
  import type { Domain, IPRecord } from '../types';
  import PageHeader from '../components/PageHeader.svelte';
  import LoadState from '../components/LoadState.svelte';
  import Modal from '../components/Modal.svelte';
  import ConfirmDialog from '../components/ConfirmDialog.svelte';
  import Switch from '../components/Switch.svelte';
  import StatusBadge from '../components/StatusBadge.svelte';

  let items = $state<IPRecord[]>([]);
  let domains = $state<Domain[]>([]);
  let loading = $state(true);
  let error = $state('');

  let q = $state('');
  let domainFilter = $state('all');
  let statusFilter = $state<'all' | 'enabled' | 'disabled'>('all');

  let formOpen = $state(false);
  let editing = $state<IPRecord | null>(null);
  let address = $state('');
  let description = $state('');
  let enabled = $state(true);
  let domainIds = $state<number[]>([]);
  let saving = $state(false);
  let formError = $state('');

  let deleting = $state<IPRecord | null>(null);
  let deleteBusy = $state(false);
  let togglingId = $state<number | null>(null);

  const filtered = $derived(
    items.filter((ip) => {
      if (statusFilter === 'enabled' && !ip.enabled) return false;
      if (statusFilter === 'disabled' && ip.enabled) return false;
      if (domainFilter !== 'all' && !ip.domains.some((d) => String(d.id) === domainFilter)) return false;
      const s = q.trim().toLowerCase();
      return !s || ip.address.toLowerCase().includes(s) || ip.description.toLowerCase().includes(s) || ip.domains.some((d) => d.name.includes(s));
    }),
  );

  async function load() {
    error = '';
    try {
      [items, domains] = await Promise.all([ipApi.list(), domainApi.list()]);
    } catch (e) {
      error = e instanceof Error ? e.message : 'Could not load IP addresses';
    } finally {
      loading = false;
    }
  }
  onMount(load);

  function openForm(ip: IPRecord | null) {
    editing = ip;
    address = ip?.address ?? '';
    description = ip?.description ?? '';
    enabled = ip?.enabled ?? true;
    domainIds = ip?.domains.map((d) => d.id) ?? [];
    formError = '';
    formOpen = true;
  }

  async function save(e: SubmitEvent) {
    e.preventDefault();
    saving = true;
    formError = '';
    const body = { address, description, enabled, domain_ids: domainIds };
    try {
      if (editing) await ipApi.update(editing.id, body);
      else await ipApi.create(body);
      toast.success(editing ? 'IP address updated.' : 'IP address added.');
      formOpen = false;
      await load();
      changed();
    } catch (err) {
      formError = err instanceof Error ? err.message : 'Could not save';
    } finally {
      saving = false;
    }
  }

  async function toggle(ip: IPRecord, value: boolean) {
    togglingId = ip.id;
    try {
      await ipApi.update(ip.id, { address: ip.address, description: ip.description, enabled: value, domain_ids: ip.domains.map((d) => d.id) });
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
      await ipApi.remove(deleting.id);
      toast.success(`${deleting.address} removed.`);
      deleting = null;
      await load();
      changed();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Could not delete');
    } finally {
      deleteBusy = false;
    }
  }
</script>

<PageHeader title="IP whitelist" subtitle="Addresses and ranges allowed to reach each domain. Changes go live when you apply them.">
  {#snippet actions()}
    <button class="btn btn-primary" onclick={() => openForm(null)}><Plus size={16} />Add IP address</button>
  {/snippet}
</PageHeader>

<LoadState {loading} {error} onretry={load} />

{#if !loading && !error}
  <div class="mb-3 flex flex-wrap gap-2">
    <label class="relative min-w-52 flex-1">
      <Search size={16} class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-ink-3" />
      <input class="input pl-9" placeholder="Search address, note or domain" bind:value={q} aria-label="Search" />
    </label>
    <select class="input w-auto" bind:value={domainFilter} aria-label="Filter by domain">
      <option value="all">All domains</option>
      {#each domains as d}<option value={String(d.id)}>{d.name}</option>{/each}
    </select>
    <select class="input w-auto" bind:value={statusFilter} aria-label="Filter by status">
      <option value="all">Any status</option>
      <option value="enabled">Enabled</option>
      <option value="disabled">Disabled</option>
    </select>
  </div>

  {#if items.length === 0}
    <div class="rounded-md border border-dashed border-rule p-10 text-center">
      <p class="font-medium">No IP addresses yet</p>
      <p class="mt-1 text-ink-2">Add the first address or CIDR range that should be allowed through.</p>
      <button class="btn btn-primary mt-4" onclick={() => openForm(null)}><Plus size={16} />Add IP address</button>
    </div>
  {:else}
    <div class="overflow-x-auto rounded-md border border-rule bg-panel">
      <table class="w-full min-w-[44rem]">
        <thead class="border-b border-rule bg-paper/60">
          <tr><th class="th">Address</th><th class="th">Domains</th><th class="th">Updated</th><th class="th">Status</th><th class="th"><span class="sr-only">Actions</span></th></tr>
        </thead>
        <tbody class="divide-y divide-rule-2">
          {#each filtered as ip (ip.id)}
            <tr class="hover:bg-paper/40">
              <td class="td">
                <div class="font-mono text-[13px] font-medium {ip.enabled ? '' : 'text-ink-3 line-through'}">{ip.address}</div>
                {#if ip.description}<div class="text-sm text-ink-2">{ip.description}</div>{/if}
              </td>
              <td class="td">
                {#if ip.domains.length}
                  <div class="flex flex-wrap gap-1">{#each ip.domains as d}<span class="rounded bg-rule-2 px-1.5 py-0.5 text-xs">{d.name}</span>{/each}</div>
                {:else}<span class="text-sm text-pending">Not assigned</span>{/if}
              </td>
              <td class="td text-sm text-ink-2">{fmtDate(ip.updated_at)}</td>
              <td class="td">
                <div class="flex items-center gap-2">
                  <Switch checked={ip.enabled} label={`${ip.enabled ? 'Disable' : 'Enable'} ${ip.address}`} disabled={togglingId === ip.id} onchange={(v) => toggle(ip, v)} />
                  <span class="text-sm text-ink-2">{ip.enabled ? 'Enabled' : 'Disabled'}</span>
                </div>
              </td>
              <td class="td">
                <div class="flex justify-end gap-1">
                  <button class="rounded p-2 text-ink-2 hover:bg-paper" aria-label={`Edit ${ip.address}`} onclick={() => openForm(ip)}><Pencil size={16} /></button>
                  <button class="rounded p-2 text-deny hover:bg-deny-soft" aria-label={`Delete ${ip.address}`} onclick={() => (deleting = ip)}><Trash2 size={16} /></button>
                </div>
              </td>
            </tr>
          {:else}
            <tr><td colspan="5" class="px-4 py-10 text-center text-ink-2">No addresses match these filters.</td></tr>
          {/each}
        </tbody>
      </table>
    </div>
    <p class="mt-2 text-sm text-ink-3">Showing {filtered.length} of {items.length}</p>
  {/if}
{/if}

{#if formOpen}
  <Modal title={editing ? 'Edit IP address' : 'Add IP address'} onclose={() => (formOpen = false)}>
    <form id="ip-form" onsubmit={save} class="space-y-4">
      <label class="block">
        <span class="mb-1 block text-sm font-medium">IP address or CIDR range</span>
        <input class="input font-mono" bind:value={address} placeholder="203.0.113.7 or 10.0.0.0/8 or 2001:db8::/32" required />
      </label>
      <label class="block">
        <span class="mb-1 block text-sm font-medium">Note</span>
        <textarea class="input" rows="2" bind:value={description} placeholder="Who or what this address belongs to" maxlength="500"></textarea>
      </label>
      <fieldset>
        <legend class="mb-1 text-sm font-medium">Allowed to reach</legend>
        {#if domains.length === 0}
          <p class="text-sm text-ink-2">No domains registered yet. <a class="text-allow underline" href="#/domains" onclick={() => (formOpen = false)}>Add a domain</a> first, then assign this address to it.</p>
        {:else}
          <div class="max-h-44 space-y-1 overflow-y-auto rounded-md border border-rule p-2">
            {#each domains as d}
              <label class="flex items-center gap-2 rounded px-2 py-1 hover:bg-paper">
                <input type="checkbox" value={d.id} bind:group={domainIds} class="accent-[#0f766e]" />
                <span>{d.name}</span>
                {#if !d.enabled}<span class="text-xs text-ink-3">(disabled)</span>{/if}
              </label>
            {/each}
          </div>
          {#if domainIds.length === 0}<p class="mt-1 text-sm text-pending">Without a domain this address is not written to any include file.</p>{/if}
        {/if}
      </fieldset>
      <label class="flex items-center gap-2"><input type="checkbox" bind:checked={enabled} class="accent-[#0f766e]" /> Enabled</label>
      {#if formError}<p class="rounded-md bg-deny-soft px-3 py-2 text-sm text-deny" role="alert">{formError}</p>{/if}
    </form>
    {#snippet footer()}
      <button class="btn" type="button" onclick={() => (formOpen = false)}>Cancel</button>
      <button class="btn btn-primary" type="submit" form="ip-form" disabled={saving}>
        {#if saving}<LoaderCircle size={16} class="animate-spin" />{/if}{editing ? 'Save changes' : 'Add address'}
      </button>
    {/snippet}
  </Modal>
{/if}

{#if deleting}
  <ConfirmDialog title="Delete IP address" confirmLabel="Delete" busy={deleteBusy} onconfirm={remove} oncancel={() => (deleting = null)}>
    <p>Remove <span class="font-mono font-medium">{deleting.address}</span> from the whitelist? It stays in the include files until you apply changes.</p>
  </ConfirmDialog>
{/if}
