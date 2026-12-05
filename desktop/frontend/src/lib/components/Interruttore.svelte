<script lang="ts">
  let { attivo = $bindable(false), etichetta, descrizione = '', disabilitato = false }: {
    attivo?: boolean; etichetta: string; descrizione?: string; disabilitato?: boolean
  } = $props()
</script>

<label class="flex cursor-pointer items-start justify-between gap-4 py-2 {disabilitato ? 'opacity-50' : ''}">
  <span>
    <span class="block text-sm">{etichetta}</span>
    {#if descrizione}<span class="aiuto block">{descrizione}</span>{/if}
  </span>
  <button type="button" role="switch" aria-checked={attivo} aria-label={etichetta} class="interruttore mt-0.5"
    disabled={disabilitato} onclick={() => (attivo = !attivo)}></button>
</label>
