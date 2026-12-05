<script lang="ts">
  import { onMount } from 'svelte'
  import { CircleAlert, RotateCcw } from '@lucide/svelte'
  import { ascolta, controllaAggiornamento, inApp, info, prepara } from './lib/api'
  import { app, applicaTema, ricarica, ui } from './lib/stato.svelte'
  import Sidebar from './lib/components/Sidebar.svelte'
  import Notifiche from './lib/components/Notifiche.svelte'
  import Panoramica from './pages/Panoramica.svelte'
  import Analisi from './pages/Analisi.svelte'
  import Previsione from './pages/Previsione.svelte'
  import Budget from './pages/Budget.svelte'
  import Revisione from './pages/Revisione.svelte'
  import Impostazioni from './pages/Impostazioni.svelte'
  import Wizard from './pages/Wizard.svelte'
  import DialogMovimento from './dialogs/DialogMovimento.svelte'
  import DialogExport from './dialogs/DialogExport.svelte'
  import DialogRevisione from './dialogs/DialogRevisione.svelte'
  import DialogBudget from './dialogs/DialogBudget.svelte'
  import DialogBanca from './dialogs/DialogBanca.svelte'
  import DialogAggiornamento from './dialogs/DialogAggiornamento.svelte'

  let pronto = $state(false)

  onMount(async () => {
    applicaTema()
    await prepara()
    // la prima chiamata al backend può perdersi mentre il collegamento si apre: attesa breve e nuovo tentativo
    const entro = <T,>(p: Promise<T>, ms: number) =>
      Promise.race([p, new Promise<never>((_, no) => setTimeout(() => no(new Error('timeout')), ms))])
    let primo = false
    for (let i = 0; i < 4; i++) {
      try { primo = (await entro(info(), 2500)).primo_avvio; break } catch { /* riprovo; nel dubbio si parte normalmente */ }
    }
    const p = new URLSearchParams(location.search)   // ?pagina=..&mese=..&tema=scuro (per le anteprime)
    await ricarica(p.get('mese') ?? undefined)
    ui.primoAvvio = primo   // dopo i dati: la configurazione iniziale parte dalle categorie predefinite
    if (p.get('pagina')) ui.pagina = p.get('pagina') as typeof ui.pagina
    if (p.get('tema')) { ui.scuro = p.get('tema') === 'scuro'; applicaTema() }
    pronto = true

    ascolta('automazioni', (e) => (app.automazioni = e))
    // c'è una versione nuova? (in silenzio: senza internet non succede niente)
    if (inApp()) controllaAggiornamento().then((a) => (app.aggiornamento = a)).catch(() => {})
    // gli estratti possono cambiare fuori dall'app (Excel): quando la finestra torna in primo piano si rilegge
    let ultima = Date.now()
    addEventListener('focus', () => {
      if (Date.now() - ultima > 3000 && !ui.dialogo) { ultima = Date.now(); ricarica() }
    })
  })
</script>

{#if ui.primoAvvio}
  <Wizard />
{:else}
  <div class="flex h-full">
    <Sidebar />
    <main class="min-w-0 flex-1 overflow-y-auto">
      {#if app.dati && ui.mese && app.dati.mesi[ui.mese]}
        {#if ui.pagina === 'panoramica'}<Panoramica />
        {:else if ui.pagina === 'analisi'}<Analisi />
        {:else if ui.pagina === 'previsione'}<Previsione />
        {:else if ui.pagina === 'budget'}<Budget />
        {:else if ui.pagina === 'revisione'}<Revisione />
        {:else}<Impostazioni />{/if}
      {:else if pronto && app.errore}
        <div class="flex h-full flex-col items-center justify-center gap-3 p-10 text-center">
          <CircleAlert size={30} class="text-neg" />
          <p class="font-medium">{app.errore.includes('già aperto') ? 'FinanceTracker è già aperto' : 'Non riesco a leggere i dati'}</p>
          <p class="max-w-md text-sm text-muted">{app.errore}</p>
          <button class="btn mt-2" onclick={() => ricarica()}><RotateCcw size={15} /> Riprova</button>
        </div>
      {/if}
    </main>
  </div>
{/if}

{#if ui.dialogo}
  {#key ui.dialogo}
    {#if ui.dialogo.tipo === 'movimento'}<DialogMovimento mov={ui.dialogo.mov} mese={ui.dialogo.mese} />
    {:else if ui.dialogo.tipo === 'export'}<DialogExport daCapo={ui.dialogo.daCapo} />
    {:else if ui.dialogo.tipo === 'revisione'}<DialogRevisione />
    {:else if ui.dialogo.tipo === 'budget'}<DialogBudget />
    {:else if ui.dialogo.tipo === 'banca'}<DialogBanca />
    {:else if ui.dialogo.tipo === 'aggiornamento'}<DialogAggiornamento />{/if}
  {/key}
{/if}

<Notifiche />
