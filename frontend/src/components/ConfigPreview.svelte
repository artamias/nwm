<script lang="ts">
  // Renders a generated include file with allow/deny keywords coloured.
  let { content }: { content: string } = $props();
  const lines = $derived(content.replace(/\n$/, '').split('\n'));
</script>

<pre class="overflow-x-auto rounded-md bg-side px-4 py-3 font-mono text-[13px] leading-6 text-[#c5cfda]">{#each lines as l}<span
      >{#if l.startsWith('#')}<span class="text-ink-3">{l}</span>{:else if l.startsWith('allow ')}<span class="text-[#5eead4]">allow</span>{l.slice(5)}{:else if l.startsWith('deny ')}<span class="text-[#fca5a5]">deny</span>{l.slice(4)}{:else}{l}{/if}</span
    >
{/each}</pre>
