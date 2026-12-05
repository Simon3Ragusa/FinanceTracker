<script lang="ts">
  import { LoaderCircle } from '@lucide/svelte'
  import { aggiorna, apriLink, attendiRiavvio, modo, riavvia } from '../lib/api'
  import { app, avvisa, ui } from '../lib/stato.svelte'
  import Modale from '../lib/components/Modale.svelte'

  const ag = app.aggiornamento!
  let fase = $state<'pronto' | 'scarico' | 'riavvio'>('pronto')
  const chiudi = () => { if (fase === 'pronto') ui.dialogo = null }

  async function avvia() {
    fase = 'scarico'
    try {
      const versione = await aggiorna()
      fase = 'riavvio'
      await riavvia()
      // la finestra si chiude e si riapre da sola; nel browser la pagina si ricarica quando il server è ripartito
      if (modo() === 'web') await attendiRiavvio(versione)
    } catch (e) {
      fase = 'pronto'
      avvisa((e as Error).message, 'errore')
    }
  }
</script>

<Modale titolo="Aggiornamento disponibile" sottotitolo="Versione {ag.ultima} · ora hai la {ag.attuale}" onclose={chiudi}>
  {#if ag.note.trim()}
    <div class="text-[13px] font-medium">Novità</div>
    <p class="mt-1 max-h-64 overflow-y-auto whitespace-pre-wrap text-[13px] text-fg-2">{ag.note.trim()}</p>
  {/if}
  {#if !ag.supportato}
    <p class="mt-4 text-[13px] text-fg-2">Questa copia non si aggiorna da sola: rilancia il comando di installazione.</p>
  {:else}
    <p class="mt-4 text-[13px] text-muted">I tuoi dati non vengono toccati. L’app si chiude e si riapre da sola.</p>
  {/if}

  {#snippet piede()}
    {#if !ag.supportato}
      <button class="btn" onclick={() => apriLink(ag.pagina)}>Pagina della versione</button>
      <button class="btn btn-primario" onclick={chiudi}>Ok</button>
    {:else if fase === 'pronto'}
      <button class="btn btn-testo" onclick={chiudi}>Più tardi</button>
      <button class="btn btn-primario" onclick={avvia}>Aggiorna e riavvia</button>
    {:else}
      <span class="flex items-center gap-2 text-sm text-muted">
        <LoaderCircle size={16} class="gira" /> {fase === 'scarico' ? 'Scarico e controllo la versione nuova…' : 'Riavvio…'}
      </span>
    {/if}
  {/snippet}
</Modale>
