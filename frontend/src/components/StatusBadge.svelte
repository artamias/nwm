<script lang="ts">
  let { tone, label }: { tone: 'ok' | 'bad' | 'warn' | 'idle'; label: string } = $props();
  const styles = {
    ok: 'bg-allow-soft text-allow',
    bad: 'bg-deny-soft text-deny',
    warn: 'bg-pending-soft text-pending',
    idle: 'bg-rule-2 text-ink-2',
  };
</script>

<span class="inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium {styles[tone]}">
  <span class="size-1.5 rounded-full bg-current"></span>{label}
</span>
