<script lang="ts">
  let { checked, label, disabled = false, onchange }: {
    checked: boolean;
    label: string;
    disabled?: boolean;
    onchange: (v: boolean) => void;
  } = $props();
</script>

<button
  type="button"
  role="switch"
  aria-checked={checked}
  aria-label={label}
  {disabled}
  onclick={() => onchange(!checked)}
  class="relative h-5 w-9 shrink-0 rounded-full transition-colors disabled:opacity-50 {checked ? 'bg-allow' : 'bg-rule'}"
>
  <span class="absolute top-0.5 left-0.5 size-4 rounded-full bg-white shadow transition-transform {checked ? 'translate-x-4' : ''}"></span>
</button>
