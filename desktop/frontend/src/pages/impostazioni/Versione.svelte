<script lang="ts">
  import { onMount } from 'svelte'
  import { LoaderCircle } from '@lucide/svelte'
  import { controllaAggiornamento, inApp, info } from '../../lib/api'
  import { app, avvisa, ui } from '../../lib/stato.svelte'

  let versione = $state('')
  let occupato = $state(false)
  onMount(async () => { try { versione = (await info()).versione } catch { /* niente */ } })

  async function controlla() {
    occupato = true
    try {
      app.aggiornamento = await controllaAggiornamento()
      if (app.aggiornamento.disponibile) ui.dialogo = { tipo: 'aggiornamento' }
      else avvisa(app.aggiornamento.supportato ? 'Hai già l’ultima versione' : `Ultima versione pubblicata: ${app.aggiornamento.ultima}`)
    } catch (e) { avvisa((e as Error).message, 'errore') }
    occupato = false
  }
</script>

<div class="mt-6 flex items-center justify-between rounded-xl border border-line px-4 py-3">
  <div>
    <div class="text-sm">FinanceTracker {versione}</div>
    <div class="aiuto">All’avvio l’app controlla se c’è una versione nuova e te lo segnala.</div>
  </div>
  <button class="btn btn-piccolo" disabled={!inApp() || occupato} onclick={controlla}>
    {#if occupato}<LoaderCircle size={14} class="gira" />{/if} Controlla aggiornamenti
  </button>
</div>
