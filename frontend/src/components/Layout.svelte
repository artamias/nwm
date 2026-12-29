<script lang="ts">
  import type { Snippet } from 'svelte';
  import { onMount } from 'svelte';
  import {
    LayoutDashboard, ShieldCheck, Globe, ScrollText, Settings, LogOut, Menu, Rocket, LoaderCircle, CircleCheck, TriangleAlert,
  } from '@lucide/svelte';
  import { route } from '../lib/router.svelte';
  import { session, signOut } from '../lib/session.svelte';
  import { sync, applyChanges, refreshPending } from '../lib/sync.svelte';
  import Modal from './Modal.svelte';

  let { children }: { children: Snippet } = $props();
  let menuOpen = $state(false);

  const nav = [
    { path: '/', label: 'Dashboard', icon: LayoutDashboard },
    { path: '/ips', label: 'IP whitelist', icon: ShieldCheck },
    { path: '/domains', label: 'Domains', icon: Globe },
    { path: '/audit', label: 'Audit logs', icon: ScrollText },
    { path: '/settings', label: 'Settings', icon: Settings },
  ];

  onMount(refreshPending);
  $effect(() => {
    void route.path;
    menuOpen = false;
  });
</script>

<div class="min-h-full lg:pl-60">
  <aside
    class="fixed inset-y-0 left-0 z-30 flex w-60 flex-col bg-side text-[#c5cfda] transition-transform lg:translate-x-0 {menuOpen ? '' : '-translate-x-full'}"
  >
    <div class="flex items-center gap-2.5 px-5 py-5">
      <span class="grid size-8 place-items-center rounded-md bg-[#0f766e]"><ShieldCheck size={18} class="text-white" /></span>
      <div class="leading-tight">
        <div class="font-semibold text-white">Whitelist Manager</div>
        <div class="text-xs text-[#7b8896]">for Nginx</div>
      </div>
    </div>
    <nav class="flex-1 space-y-0.5 px-3" aria-label="Main">
      {#each nav as item}
        <a
          href={'#' + item.path}
          aria-current={route.path === item.path ? 'page' : undefined}
          class="flex items-center gap-3 rounded-md border-l-2 px-3 py-2 font-medium transition-colors
            {route.path === item.path ? 'border-[#2dd4bf] bg-side-2 text-white' : 'border-transparent hover:bg-side-2/60 hover:text-white'}"
        >
          <item.icon size={18} />{item.label}
        </a>
      {/each}
    </nav>
    <div class="border-t border-side-2 p-4">
      <div class="mb-2 truncate text-sm text-white">{session.user?.username}</div>
      <button class="flex items-center gap-2 text-sm text-[#9aa7b4] hover:text-white" onclick={signOut}>
        <LogOut size={16} /> Sign out
      </button>
    </div>
  </aside>
  {#if menuOpen}
    <button class="fixed inset-0 z-20 bg-ink/50 lg:hidden" aria-label="Close menu" onclick={() => (menuOpen = false)}></button>
  {/if}

  <header class="sticky top-0 z-10 flex items-center gap-3 border-b border-rule bg-panel/95 px-4 py-2.5 backdrop-blur">
    <button class="rounded p-1.5 hover:bg-paper lg:hidden" aria-label="Open menu" onclick={() => (menuOpen = true)}><Menu size={20} /></button>
    <p class="flex min-w-0 items-center gap-2 text-sm {sync.pending ? 'text-pending' : 'text-ink-2'}">
      {#if sync.pending}
        <TriangleAlert size={16} class="shrink-0" />
        <span class="truncate">{sync.pending} {sync.pending === 1 ? 'domain has' : 'domains have'} changes Nginx is not serving yet</span>
      {:else}
        <CircleCheck size={16} class="shrink-0 text-allow" />
        <span class="truncate">Nginx is serving the current whitelist</span>
      {/if}
    </p>
    <button
      class="btn ml-auto shrink-0 {sync.pending ? 'btn-primary' : ''}"
      onclick={applyChanges}
      disabled={sync.applying}
    >
      {#if sync.applying}<LoaderCircle size={16} class="animate-spin" />Applying…{:else}<Rocket size={16} />Apply changes{/if}
    </button>
  </header>

  <main class="mx-auto max-w-6xl p-4 sm:p-6">{@render children()}</main>
</div>

{#if sync.failure}
  <Modal title="Nginx was not updated" onclose={() => (sync.failure = null)} wide>
    <p class="mb-2 text-ink-2">The previous configuration is still active. Nginx reported:</p>
    <pre class="max-h-72 overflow-auto rounded-md bg-deny-soft p-3 font-mono text-[13px] whitespace-pre-wrap text-deny">{sync.failure.message}</pre>
    {#snippet footer()}
      <button class="btn" onclick={() => (sync.failure = null)}>Close</button>
    {/snippet}
  </Modal>
{/if}
