<script lang="ts">
  import { LoaderCircle } from '@lucide/svelte';
  import { signIn } from '../lib/session.svelte';

  let username = $state('');
  let password = $state('');
  let busy = $state(false);
  let error = $state('');

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await signIn(username, password);
    } catch (err) {
      error = err instanceof Error ? err.message : 'Sign-in failed';
      password = '';
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid min-h-full lg:grid-cols-[1.1fr_1fr]">
  <section class="hidden flex-col justify-between bg-side p-12 text-[#c5cfda] lg:flex">
    <div class="text-lg font-semibold text-white">Nginx Whitelist Manager</div>
    <div>
      <pre class="font-mono text-[15px] leading-8"><span class="text-[#7b8896]"># app.example.com</span>
<span class="text-[#5eead4]">allow</span> 10.255.0.0/16;
<span class="text-[#5eead4]">allow</span> 103.10.10.10;
<span class="text-[#5eead4]">allow</span> 192.168.100.0/24;

<span class="text-[#fca5a5]">deny</span> all;</pre>
      <p class="mt-6 max-w-sm text-[#9aa7b4]">Edit the list here, check it with <span class="font-mono text-[#c5cfda]">nginx -t</span>, and reload only when it passes.</p>
    </div>
    <div class="text-sm text-[#7b8896]">Single-server administration</div>
  </section>

  <section class="flex items-center justify-center p-6">
    <form class="w-full max-w-sm" onsubmit={submit}>
      <h1 class="mb-1 text-2xl font-semibold tracking-tight">Sign in</h1>
      <p class="mb-6 text-ink-2">Use your administrator account.</p>
      <label class="mb-4 block">
        <span class="mb-1 block text-sm font-medium">Username</span>
        <input class="input" bind:value={username} autocomplete="username" required />
      </label>
      <label class="mb-4 block">
        <span class="mb-1 block text-sm font-medium">Password</span>
        <input class="input" type="password" bind:value={password} autocomplete="current-password" required />
      </label>
      {#if error}<p class="mb-4 rounded-md bg-deny-soft px-3 py-2 text-sm text-deny" role="alert">{error}</p>{/if}
      <button class="btn btn-primary w-full" disabled={busy}>
        {#if busy}<LoaderCircle size={16} class="animate-spin" />{/if}Sign in
      </button>
    </form>
  </section>
</div>
