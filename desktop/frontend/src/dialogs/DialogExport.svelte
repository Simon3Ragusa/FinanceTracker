<script lang="ts">
  import { onMount } from 'svelte'
  import { CircleAlert, LoaderCircle, RotateCcw, Send } from '@lucide/svelte'
  import { confermaExport, preparaExport, type Anteprima, type MessaggioTG } from '../lib/api'
  import { app, avvisa, esegui, ui } from '../lib/stato.svelte'
  import { euro, giornoMeseBreve, ora } from '../lib/formato'
  import Modale from '../lib/components/Modale.svelte'

  let { daCapo = false }: { daCapo?: boolean } = $props()
  const chiudi = () => (ui.dialogo = null)
  const d = app.dati!

  let ant = $state<Anteprima | null>(null)
  let errore = $state('')
  let occupato = $state(true)
  let mappa = $state<Record<string, string>>({})
  let schede = $state<'validi' | 'da_mappare' | 'invalidi' | 'fissi'>('validi')

  async function carica(capo: boolean) {
    occupato = true; errore = ''; ant = null
    try {
      ant = await preparaExport(capo)
      mappa = Object.fromEntries(ant.da_mappare.map((m) => [String(m.id), '']))
      schede = ant.da_mappare.length ? 'da_mappare' : ant.validi.length ? 'validi' : ant.costi_fissi.length ? 'fissi' : 'invalidi'
    } catch (e) {
      errore = (e as Error).message
    }
    occupato = false
  }
  onMount(() => carica(daCapo))

  const tipoDi = (nome: string) => d.categorie.find((c) => c.nome === nome)?.tipo ?? 'Spesa'
  const mappati = $derived(Object.values(mappa).filter(Boolean).length)
  const daSalvare = $derived(ant ? ant.validi.length + mappati + ant.costi_fissi.length : 0)
  const scartati = $derived(ant ? ant.invalidi.length + ant.da_mappare.length - mappati : 0)
  const vuoto = $derived(!!ant && !ant.validi.length && !ant.da_mappare.length && !ant.costi_fissi.length && !ant.invalidi.length)

  async function conferma() {
    occupato = true
    const r = await esegui(() => confermaExport(mappa), (es) =>
      es.aggiunti ? `${es.aggiunti} movimenti salvati${es.mesi.length > 1 ? ` in ${es.mesi.length} mesi` : ''}` : 'Nessun movimento nuovo da salvare',
      (es) => es.mesi.at(-1))
    occupato = false
    if (r.ok) {
      if (r.r.avviso) avvisa(r.r.avviso, 'errore')
      chiudi()
    }
  }

  const vaiImpostazioni = () => { ui.pagina = 'impostazioni'; ui.sezioneImpostazioni = 'telegram'; chiudi() }
</script>

{#snippet riga(m: MessaggioTG, cat: string)}
  <div class="flex items-center gap-3 py-2">
    <span class="num w-[70px] shrink-0 text-xs text-muted">{giornoMeseBreve(m.data)} · {ora(m.data)}</span>
    <div class="min-w-0 flex-1">
      <div class="truncate text-sm">{m.note || cat}</div>
      <div class="truncate text-xs text-muted">{cat}</div>
    </div>
    <span class="num text-sm font-medium {tipoDi(cat) === 'Guadagno' ? 'text-pos' : ''}">{euro(tipoDi(cat) === 'Spesa' ? -m.importo : m.importo, true)}</span>
  </div>
{/snippet}

<Modale titolo={ant?.da_capo || daCapo ? 'Rileggi tutta la chat' : 'Esporta da Telegram'}
  sottotitolo="Controlla cosa verrà salvato negli estratti conto" larghezza={640} onclose={chiudi}>
  {#if occupato && !ant}
    <div class="flex flex-col items-center gap-3 py-12 text-sm text-muted">
      <LoaderCircle size={24} class="gira" /> Leggo i messaggi dalla chat…
    </div>
  {:else if errore}
    <div class="flex flex-col items-center gap-3 py-8 text-center">
      <CircleAlert size={28} class="text-neg" />
      <p class="max-w-sm text-sm text-fg-2">{errore}</p>
      <div class="mt-2 flex gap-2">
        <button class="btn" onclick={vaiImpostazioni}>Apri le impostazioni di Telegram</button>
        <button class="btn" onclick={() => carica(daCapo)}><RotateCcw size={15} /> Riprova</button>
      </div>
    </div>
  {:else if ant && vuoto}
    <div class="flex flex-col items-center gap-2 py-10 text-center">
      <Send size={26} class="text-muted" />
      <p class="text-sm font-medium">Nessun messaggio nuovo</p>
      <p class="max-w-sm text-[13px] text-muted">
        {ant.gia_presenti ? `${ant.gia_presenti} messaggi erano già negli estratti.` : 'Hai già esportato tutto.'}
      </p>
    </div>
  {:else if ant}
    <div class="mb-4 grid grid-cols-4 gap-2">
      {#each [
        ['validi', 'Pronti', ant.validi.length, ''],
        ['da_mappare', 'Da sistemare', ant.da_mappare.length, ant.da_mappare.length - mappati ? 'text-warn' : ''],
        ['fissi', 'Costi fissi', ant.costi_fissi.length, ''],
        ['invalidi', 'Scartati', ant.invalidi.length, ''],
      ] as [id, nome, n, cls] (id)}
        <button class="rounded-xl border px-3 py-2 text-left transition {schede === id ? 'border-accent bg-accent-soft/50' : 'border-line hover:bg-surface-2'}"
          onclick={() => (schede = id as typeof schede)} disabled={!n}>
          <div class="text-xs text-muted">{nome}</div>
          <div class="num text-lg font-semibold {cls}">{n}</div>
        </button>
      {/each}
    </div>

    <div class="divide-y divide-line">
      {#if schede === 'validi'}
        {#each ant.validi as m (m.id)}{@render riga(m, m.categoria)}{/each}
      {:else if schede === 'da_mappare'}
        <p class="pb-2 text-[13px] text-fg-2">La categoria scritta non esiste: scegli dove metterli, oppure lasciali su «Scarta».</p>
        {#each ant.da_mappare as m (m.id)}
          <div class="flex items-center gap-3 py-2">
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm"><span class="rounded bg-warn-soft px-1.5 py-px font-medium text-warn">{m.categoria_scritta}</span> {m.note}</div>
              <div class="num text-xs text-muted">{giornoMeseBreve(m.data)} · {ora(m.data)} · {euro(m.importo)}</div>
            </div>
            <select class="campo w-44! py-1.5 text-[13px]" bind:value={mappa[String(m.id)]}>
              <option value="">Scarta</option>
              {#each d.categorie as c (c.nome)}<option value={c.nome}>{c.nome}{c.tipo === 'Guadagno' ? ' (entrata)' : ''}</option>{/each}
            </select>
          </div>
        {/each}
      {:else if schede === 'fissi'}
        <p class="pb-2 text-[13px] text-fg-2">Costi fissi del mese non ancora registrati: verranno aggiunti insieme.</p>
        {#each ant.costi_fissi as m (m.rif)}
          <div class="flex items-center gap-3 py-2">
            <span class="num w-[70px] shrink-0 text-xs text-muted">{giornoMeseBreve(m.data)}</span>
            <div class="min-w-0 flex-1 truncate text-sm">{m.note || m.categoria} <span class="text-xs text-muted">· {m.categoria}</span></div>
            <span class="num text-sm font-medium">{euro(-m.importo, true)}</span>
          </div>
        {/each}
      {:else}
        <p class="pb-2 text-[13px] text-fg-2">Messaggi che non sembrano movimenti: non verranno salvati{d.impostazioni.segna_esportati ? ' e saranno segnati con ❌ in chat' : ''}.</p>
        {#each ant.invalidi as m (m.id)}
          <div class="py-2">
            <div class="truncate text-sm">{m.testo}</div>
            <div class="text-xs text-muted">{giornoMeseBreve(m.data)} · {m.errore}</div>
          </div>
        {/each}
      {/if}
    </div>
    {#if ant.gia_presenti}
      <p class="aiuto mt-3">{ant.gia_presenti} messaggi erano già negli estratti e vengono saltati.</p>
    {/if}
  {/if}

  {#snippet piede()}
    {#if !errore && !daCapo && ant && !ant.da_capo}
      <button class="btn btn-testo mr-auto -ml-2 text-[13px]" disabled={occupato} onclick={() => carica(true)}
        title="Rilegge tutti i messaggi della chat: quelli già salvati vengono riconosciuti e saltati">
        <RotateCcw size={14} /> Rileggi tutta la chat
      </button>
    {/if}
    <button class="btn btn-testo" onclick={chiudi}>{vuoto || errore ? 'Chiudi' : 'Annulla'}</button>
    {#if ant && !vuoto}
      <button class="btn btn-primario" disabled={occupato} onclick={conferma}>
        {#if occupato}<LoaderCircle size={15} class="gira" />{/if}
        Salva {daSalvare} {daSalvare === 1 ? 'movimento' : 'movimenti'}{scartati ? ` · scarta ${scartati}` : ''}
      </button>
    {/if}
  {/snippet}
</Modale>
