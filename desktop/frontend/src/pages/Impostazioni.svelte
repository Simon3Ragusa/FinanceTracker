<script lang="ts">
  import { FolderCog, Receipt, Send, SlidersHorizontal, Tags } from '@lucide/svelte'
  import Generale from './impostazioni/Generale.svelte'
  import Categorie from './impostazioni/Categorie.svelte'
  import CostiFissi from './impostazioni/CostiFissi.svelte'
  import Telegram from './impostazioni/Telegram.svelte'
  import Dati from './impostazioni/Dati.svelte'
  import { ui } from '../lib/stato.svelte'

  const sezioni = [
    { id: 'generale', nome: 'Generale', icona: SlidersHorizontal },
    { id: 'categorie', nome: 'Categorie', icona: Tags },
    { id: 'fissi', nome: 'Costi fissi', icona: Receipt },
    { id: 'telegram', nome: 'Telegram', icona: Send },
    { id: 'dati', nome: 'Dati e cartelle', icona: FolderCog },
  ]
  const dallUrl = new URLSearchParams(location.search).get('sezione')
  if (dallUrl) ui.sezioneImpostazioni = dallUrl
</script>

<div class="mx-auto flex max-w-[1080px] flex-col gap-5 px-8 py-6">
  <h1 class="text-[22px] font-semibold tracking-tight">Impostazioni</h1>
  <div class="flex items-start gap-6">
    <nav class="sticky top-6 flex w-52 shrink-0 flex-col gap-0.5">
      {#each sezioni as s (s.id)}
        {@const Icona = s.icona}
        <button class="flex items-center gap-2.5 rounded-lg px-3 py-2 text-left text-sm transition {ui.sezioneImpostazioni === s.id ? 'bg-surface-2 font-medium' : 'text-fg-2 hover:bg-surface-2/60'}"
          onclick={() => (ui.sezioneImpostazioni = s.id)}><Icona size={16} strokeWidth={1.8} /> {s.nome}</button>
      {/each}
    </nav>

    <div class="min-w-0 flex-1 rounded-2xl border border-line bg-surface p-6 shadow-card">
      {#key ui.sezioneImpostazioni}
        {#if ui.sezioneImpostazioni === 'generale'}<Generale />
        {:else if ui.sezioneImpostazioni === 'categorie'}<Categorie />
        {:else if ui.sezioneImpostazioni === 'fissi'}<CostiFissi />
        {:else if ui.sezioneImpostazioni === 'telegram'}<Telegram />
        {:else}<Dati />{/if}
      {/key}
    </div>
  </div>
</div>
