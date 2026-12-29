<script lang="ts">
  import { onMount, type Component } from 'svelte';
  import { LoaderCircle } from '@lucide/svelte';
  import { session, restoreSession } from './lib/session.svelte';
  import { route } from './lib/router.svelte';
  import Toasts from './components/Toasts.svelte';
  import Layout from './components/Layout.svelte';
  import Login from './routes/Login.svelte';
  import Dashboard from './routes/Dashboard.svelte';
  import IPs from './routes/IPs.svelte';
  import Domains from './routes/Domains.svelte';
  import AuditLogs from './routes/AuditLogs.svelte';
  import Settings from './routes/Settings.svelte';

  const pages: Record<string, Component> = {
    '/': Dashboard,
    '/ips': IPs,
    '/domains': Domains,
    '/audit': AuditLogs,
    '/settings': Settings,
  };
  const Page = $derived(pages[route.path] ?? Dashboard);

  onMount(restoreSession);
</script>

{#if session.loading}
  <div class="flex h-full items-center justify-center text-ink-2"><LoaderCircle class="animate-spin" /></div>
{:else if !session.user}
  <Login />
{:else}
  <Layout><Page /></Layout>
{/if}
<Toasts />
