<script lang="ts">
  import { onMount } from 'svelte'
  import { FolderOpen } from '@lucide/svelte'
  import { apriCartellaDati, apriCartellaEstratti, info, modo, salvaImpostazioni, scegliCartellaEstratti, type Info } from '../../lib/api'
  import { impostazioniIn } from '../../lib/impostazioni'
  import { app, avvisa, esegui } from '../../lib/stato.svelte'

  let inf = $state<Info | null>(null)
  onMount(async () => { inf = await info() })

  async function apri(f: () => Promise<void>) {
    try { await f() } catch (e) { avvisa((e as Error).message, 'errore') }
  }

  // nel browser non c'è la finestra per scegliere una cartella: si scrive il percorso
  let scrivi = $state(false)
  let percorso = $state('')

  async function cambia() {
    if (modo() === 'web') { percorso = inf?.estratti ?? ''; scrivi = true; return }
    let nuova = ''
    try { nuova = await scegliCartellaEstratti() } catch (e) { avvisa((e as Error).message, 'errore'); return }
    await imposta(nuova)
  }

  async function imposta(nuova: string) {
    nuova = nuova.trim()
    if (!nuova) return
    const r = await esegui(() => salvaImpostazioni(impostazioniIn(app.dati!.impostazioni, { output_dir: nuova })),
      () => 'Cartella degli estratti cambiata')
    if (r.ok) { inf = await info(); scrivi = false }
  }
</script>

<h2 class="text-[15px] font-semibold">Dati e cartelle</h2>
<p class="mt-0.5 text-[13px] text-muted">Tutto resta su questo computer.</p>

<div class="mt-5 flex flex-col gap-3">
  <div class="rounded-xl border border-line p-4">
    <div class="flex items-center justify-between gap-4">
      <div class="min-w-0">
        <div class="text-sm font-medium">Estratti conto (Excel)</div>
        <div class="truncate font-mono text-xs text-muted" title={inf?.estratti}>{inf?.estratti ?? '…'}</div>
      </div>
      <div class="flex shrink-0 gap-2">
        <button class="btn btn-piccolo" onclick={() => apri(apriCartellaEstratti)}><FolderOpen size={14} /> Apri</button>
        <button class="btn btn-piccolo" onclick={cambia}>Cambia…</button>
      </div>
    </div>
    {#if scrivi}
      <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); imposta(percorso) }}>
        <input class="campo flex-1 font-mono text-[13px]" bind:value={percorso} placeholder="/Users/nome/Documents/Estratti" />
        <button type="button" class="btn btn-testo" onclick={() => (scrivi = false)}>Annulla</button>
        <button class="btn btn-primario" disabled={!percorso.trim()}>Salva</button>
      </form>
    {/if}
    <p class="aiuto">Un file per mese, con riepilogo, settimane e grafico. Se cambi cartella, sposta tu i file già esistenti nella nuova.</p>
  </div>

  <div class="rounded-xl border border-line p-4">
    <div class="flex items-center justify-between gap-4">
      <div class="min-w-0">
        <div class="text-sm font-medium">Impostazioni, revisioni e backup</div>
        <div class="truncate font-mono text-xs text-muted" title={inf?.cartella}>{inf?.cartella ?? '…'}</div>
      </div>
      <button class="btn btn-piccolo shrink-0" onclick={() => apri(apriCartellaDati)}><FolderOpen size={14} /> Apri</button>
    </div>
    <p class="aiuto">Ogni giorno, all’apertura, l’app salva un backup (impostazioni + estratti) nella sottocartella «backup» e tiene gli ultimi 14.</p>
  </div>

  {#if inf}<p class="text-xs text-muted">FinanceTracker {inf.versione}</p>{/if}
</div>
