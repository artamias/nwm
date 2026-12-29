<script lang="ts">
  import { onMount } from 'svelte';
  import { LoaderCircle } from '@lucide/svelte';
  import { authApi, dashboardApi } from '../services/api';
  import { session } from '../lib/session.svelte';
  import { toast } from '../lib/toast.svelte';
  import type { AppSettings } from '../types';
  import PageHeader from '../components/PageHeader.svelte';

  let settings = $state<AppSettings | null>(null);
  let loadError = $state('');
  let current = $state('');
  let next = $state('');
  let confirm = $state('');
  let busy = $state(false);
  let error = $state('');

  onMount(async () => {
    try {
      settings = await dashboardApi.settings();
    } catch (e) {
      loadError = e instanceof Error ? e.message : 'Could not load settings';
    }
  });

  async function changePassword(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    if (next !== confirm) {
      error = 'The new passwords do not match.';
      return;
    }
    busy = true;
    try {
      await authApi.changePassword(current, next);
      toast.success('Password changed. Other sessions were signed out.');
      current = next = confirm = '';
    } catch (err) {
      error = err instanceof Error ? err.message : 'Could not change the password';
    } finally {
      busy = false;
    }
  }
</script>

<PageHeader title="Settings" />

<div class="grid gap-5 lg:grid-cols-2">
  <section class="rounded-md border border-rule bg-panel p-5">
    <h2 class="font-semibold">Password</h2>
    <p class="mb-4 text-sm text-ink-2">Signed in as <span class="font-medium text-ink">{session.user?.username}</span>. Use at least 10 characters.</p>
    <form class="space-y-3" onsubmit={changePassword}>
      <label class="block"><span class="mb-1 block text-sm font-medium">Current password</span>
        <input class="input" type="password" bind:value={current} autocomplete="current-password" required /></label>
      <label class="block"><span class="mb-1 block text-sm font-medium">New password</span>
        <input class="input" type="password" bind:value={next} autocomplete="new-password" minlength="10" maxlength="72" required /></label>
      <label class="block"><span class="mb-1 block text-sm font-medium">Repeat new password</span>
        <input class="input" type="password" bind:value={confirm} autocomplete="new-password" required /></label>
      {#if error}<p class="rounded-md bg-deny-soft px-3 py-2 text-sm text-deny" role="alert">{error}</p>{/if}
      <button class="btn btn-primary" disabled={busy}>{#if busy}<LoaderCircle size={16} class="animate-spin" />{/if}Change password</button>
    </form>
  </section>

  <section class="rounded-md border border-rule bg-panel p-5">
    <h2 class="font-semibold">System</h2>
    <p class="mb-4 text-sm text-ink-2">Set in the service environment file and read-only here.</p>
    {#if settings}
      <dl class="space-y-3 text-sm">
        {#each [
          ['Include file directory', settings.whitelist_dir],
          ['Validation command', settings.test_command],
          ['Reload command', settings.reload_command],
          ['Session length', `${settings.session_ttl_hours} hours`],
        ] as [label, value]}
          <div><dt class="text-ink-2">{label}</dt><dd class="mt-0.5 font-mono text-[13px] break-all">{value}</dd></div>
        {/each}
      </dl>
    {:else if loadError}<p class="text-deny">{loadError}</p>
    {:else}<p class="text-ink-2">Loading…</p>{/if}
  </section>
</div>
