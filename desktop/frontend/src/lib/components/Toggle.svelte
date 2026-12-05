<script lang="ts">
  let { on = $bindable(false), label, description = '', disabled = false }: {
    on?: boolean; label: string; description?: string; disabled?: boolean
  } = $props()
</script>

<label class="flex cursor-pointer items-start justify-between gap-4 py-2 {disabled ? 'opacity-50' : ''}">
  <span>
    <span class="block text-sm">{label}</span>
    {#if description}<span class="hint block">{description}</span>{/if}
  </span>
  <button type="button" role="switch" aria-checked={on} aria-label={label} class="switch mt-0.5"
    {disabled} onclick={() => (on = !on)}></button>
</label>
