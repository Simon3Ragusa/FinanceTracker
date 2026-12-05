<script lang="ts">
  import { ArrowLeft, FileSpreadsheet, Landmark, LoaderCircle } from '@lucide/svelte'
  import { aggiungiDaBanca, caricaFileBanca, confrontaBanca, type Confronto, type FileBanca, type Mappatura } from '../lib/api'
  import { app, avvisa, esegui, ui } from '../lib/stato.svelte'
  import { dataBreve, euro, giornoMeseBreve, maiuscola } from '../lib/formato'
  import Modale from '../lib/components/Modale.svelte'

  const chiudi = () => (ui.dialogo = null)
  const d = app.dati!

  let passo = $state<'file' | 'colonne' | 'esito'>('file')
  let file = $state<FileBanca | null>(null)
  let mapp = $state<Mappatura>({ data: null, importo: null, entrate: null, uscite: null, descrizione: [] })
  let dueColonne = $state(false)
  let conf = $state<Confronto | null>(null)
  let scheda = $state<'banca' | 'registrati' | 'abbinati' | 'ignorati'>('banca')
  let scelti = $state<Record<string, { si: boolean; categoria: string; note: string }>>({})
  let occupato = $state(false)

  let input = $state<HTMLInputElement>()
  async function apri(e: Event) {
    const scelto = (e.currentTarget as HTMLInputElement).files?.[0]
    ;(e.currentTarget as HTMLInputElement).value = ''
    if (!scelto) return
    occupato = true
    try {
      const f = await caricaFileBanca(scelto)
      {
        file = f
        mapp = { ...f.mappatura, descrizione: [...(f.mappatura.descrizione ?? [])] }
        dueColonne = mapp.importo === null && mapp.entrate !== null
        passo = 'colonne'
      }
    } catch (e) { avvisa((e as Error).message, 'errore') }
    occupato = false
  }

  const completa = $derived(mapp.data !== null && (dueColonne ? mapp.entrate !== null && mapp.uscite !== null : mapp.importo !== null))

  async function confronta() {
    occupato = true
    try {
      const m: Mappatura = dueColonne ? { ...mapp, importo: null } : { ...mapp, entrate: null, uscite: null }
      conf = await confrontaBanca(m)
      scelti = Object.fromEntries(conf.solo_banca.map((x) => [x.rif, { si: true, categoria: x.categoria, note: notaDa(x.descrizione) }]))
      scheda = conf.solo_banca.length ? 'banca' : 'abbinati'
      passo = 'esito'
    } catch (e) { avvisa((e as Error).message, 'errore') }
    occupato = false
  }

  const notaDa = (s: string) => maiuscola(s.replace(/\s+/g, ' ').trim().toLowerCase()).slice(0, 60)
  const categorieDi = (importo: number) => d.categorie.filter((c) => c.tipo === (importo < 0 ? 'Spesa' : 'Guadagno'))
  const daAggiungere = $derived(Object.entries(scelti).filter(([, v]) => v.si))
  const senzaCategoria = $derived(daAggiungere.some(([, v]) => !v.categoria))

  async function aggiungi() {
    occupato = true
    const r = await esegui(() => aggiungiDaBanca(daAggiungere.map(([rif, v]) => ({ rif, categoria: v.categoria, note: v.note }))),
      (n) => `${n} movimenti aggiunti dalla banca`)
    occupato = false
    if (r.ok) chiudi()
  }

  const selezione = (col: number) => mapp.descrizione.includes(col)
  const toggleDescr = (col: number) =>
    (mapp.descrizione = selezione(col) ? mapp.descrizione.filter((c) => c !== col) : [...mapp.descrizione, col].sort((a, b) => a - b))
</script>

{#snippet sceltaColonna(etichetta: string, chiave: 'data' | 'importo' | 'entrate' | 'uscite')}
  <label>
    <span class="etichetta">{etichetta}</span>
    <select class="campo py-1.5 text-[13px]" value={mapp[chiave] ?? ''} onchange={(e) => (mapp[chiave] = e.currentTarget.value === '' ? null : Number(e.currentTarget.value))}>
      <option value="">—</option>
      {#each file!.header as h, i (i)}<option value={i}>{h || `Colonna ${i + 1}`}</option>{/each}
    </select>
  </label>
{/snippet}

<Modale titolo="Confronta con la banca" larghezza={passo === 'file' ? 520 : 820} onclose={chiudi}
  sottotitolo={passo === 'file' ? 'Trova i movimenti che ti sei dimenticato di registrare'
    : passo === 'colonne' ? `${file?.nome} · ${file?.righe} righe` : `Dal ${dataBreve(conf!.inizio)} al ${dataBreve(conf!.fine)}`}>
  {#if passo === 'file'}
    <div class="flex flex-col items-center gap-4 py-6 text-center">
      <div class="flex size-14 items-center justify-center rounded-2xl bg-accent-soft text-accent"><Landmark size={26} /></div>
      <p class="max-w-sm text-sm text-fg-2">
        Scarica la lista movimenti dal sito della tua banca (CSV o Excel) e aprila qui.
        Ti mostro cosa c’è in banca ma non nell’app, e viceversa. Niente viene salvato senza conferma.
      </p>
      <input bind:this={input} type="file" accept=".csv,.xlsx,.txt" class="hidden" onchange={apri} />
      <button class="btn btn-primario" disabled={occupato} onclick={() => input?.click()}>
        {#if occupato}<LoaderCircle size={15} class="gira" />{:else}<FileSpreadsheet size={16} />{/if} Scegli il file…
      </button>
    </div>
  {:else if passo === 'colonne' && file}
    <p class="mb-4 text-[13px] text-fg-2">Indica cosa contiene ogni colonna. Me lo ricordo per la prossima volta.</p>
    <div class="grid grid-cols-4 items-end gap-3">
      {@render sceltaColonna('Data', 'data')}
      {#if dueColonne}
        {@render sceltaColonna('Entrate', 'entrate')}
        {@render sceltaColonna('Uscite', 'uscite')}
      {:else}
        {@render sceltaColonna('Importo (con segno)', 'importo')}
      {/if}
      <label class="flex items-center gap-2 pb-2 text-[13px] text-fg-2 {dueColonne ? '' : 'col-span-2'}">
        <input type="checkbox" bind:checked={dueColonne} class="accent-[var(--accent)]" /> Entrate e uscite in due colonne
      </label>
    </div>
    <div class="mt-4">
      <span class="etichetta">Descrizione <span class="font-normal text-muted">(clic sulle intestazioni per sceglierne una o più)</span></span>
      <div class="overflow-x-auto rounded-xl border border-line">
        <table class="w-full text-left text-xs">
          <thead>
            <tr>
              {#each file.header as h, i (i)}
                {@const ruolo = mapp.data === i ? 'data' : (!dueColonne && mapp.importo === i) ? 'importo' : (dueColonne && mapp.entrate === i) ? 'entrate' : (dueColonne && mapp.uscite === i) ? 'uscite' : selezione(i) ? 'descrizione' : ''}
                <th class="border-b border-line p-0 font-medium whitespace-nowrap">
                  <button class="w-full px-3 py-2 text-left transition hover:bg-surface-2 {ruolo ? 'bg-accent-soft text-accent' : ''}" onclick={() => toggleDescr(i)}>
                    {h || `Colonna ${i + 1}`}
                    {#if ruolo}<span class="ml-1 rounded bg-accent px-1 py-px text-[10px] text-white">{ruolo}</span>{/if}
                  </button>
                </th>
              {/each}
            </tr>
          </thead>
          <tbody>
            {#each file.anteprima as r, k (k)}
              <tr class="border-b border-line last:border-0">
                {#each file.header as _, i (i)}<td class="max-w-[220px] truncate px-3 py-1.5 text-fg-2">{r[i] ?? ''}</td>{/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </div>
  {:else if passo === 'esito' && conf}
    <div class="mb-4 grid grid-cols-4 gap-2">
      {#each [
        ['banca', 'In banca, non nell’app', conf.solo_banca.length, conf.solo_banca.length ? 'text-warn' : ''],
        ['registrati', 'Nell’app, non in banca', conf.solo_registrati.length, ''],
        ['abbinati', 'Abbinati', conf.abbinati.length, 'text-pos'],
        ['ignorati', 'Prelievi e giroconti', conf.ignorati.length, ''],
      ] as [id, nome, n, cls] (id)}
        <button class="rounded-xl border px-3 py-2 text-left transition {scheda === id ? 'border-accent bg-accent-soft/50' : 'border-line hover:bg-surface-2'}"
          onclick={() => (scheda = id as typeof scheda)}>
          <div class="text-xs text-muted">{nome}</div>
          <div class="num text-lg font-semibold {cls}">{n}</div>
        </button>
      {/each}
    </div>

    {#if scheda === 'banca'}
      {#if !conf.solo_banca.length}
        <p class="py-8 text-center text-sm text-muted">Tutti i movimenti della banca sono già registrati. 🎉</p>
      {:else}
        <p class="mb-2 text-[13px] text-fg-2">Spunta quelli da aggiungere e scegli la categoria.</p>
        <div class="divide-y divide-line">
          {#each conf.solo_banca as x (x.rif)}
            {@const s = scelti[x.rif]}
            <div class="flex items-center gap-3 py-2 {s.si ? '' : 'opacity-50'}">
              <input type="checkbox" bind:checked={s.si} class="size-4 accent-[var(--accent)]" />
              <span class="num w-12 shrink-0 text-xs text-muted">{giornoMeseBreve(x.data)}</span>
              <div class="min-w-0 flex-1">
                <input class="campo py-1 text-[13px]" bind:value={s.note} disabled={!s.si} />
                <div class="mt-0.5 truncate text-[11px] text-muted" title={x.descrizione}>{x.descrizione}</div>
              </div>
              <select class="campo w-40! py-1 text-[13px]" bind:value={s.categoria} disabled={!s.si}>
                <option value="">Categoria…</option>
                {#each categorieDi(x.importo) as c (c.nome)}<option value={c.nome}>{c.nome}</option>{/each}
              </select>
              <span class="num w-24 text-right text-sm font-medium {x.importo > 0 ? 'text-pos' : ''}">{euro(x.importo, true)}</span>
            </div>
          {/each}
        </div>
      {/if}
    {:else if scheda === 'registrati'}
      <p class="mb-2 text-[13px] text-fg-2">Registrati nell’app ma non trovati in banca (± {conf.tolleranza} giorni): controlla che non siano doppioni o errori.</p>
      <div class="divide-y divide-line">
        {#each conf.solo_registrati as m (m.rif)}
          <div class="flex items-center gap-3 py-2">
            <span class="num w-12 shrink-0 text-xs text-muted">{giornoMeseBreve(m.data)}</span>
            <div class="min-w-0 flex-1 truncate text-sm">{m.note || m.categoria} <span class="text-xs text-muted">· {m.categoria} · {m.fonte}</span></div>
            <span class="num text-sm font-medium">{euro(m.tipo === 'Spesa' ? -m.importo : m.importo, true)}</span>
          </div>
        {:else}<p class="py-8 text-center text-sm text-muted">Nessuno.</p>{/each}
      </div>
    {:else if scheda === 'abbinati'}
      <div class="divide-y divide-line">
        {#each conf.abbinati as a (a.banca.rif)}
          <div class="flex items-center gap-3 py-2">
            <span class="num w-12 shrink-0 text-xs text-muted">{giornoMeseBreve(a.banca.data)}</span>
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm">{a.registrato.note || a.registrato.categoria} <span class="text-xs text-muted">· {a.registrato.categoria}</span></div>
              <div class="truncate text-[11px] text-muted">{a.banca.descrizione}</div>
            </div>
            <span class="num text-sm font-medium">{euro(a.banca.importo, true)}</span>
          </div>
        {:else}<p class="py-8 text-center text-sm text-muted">Nessuno.</p>{/each}
      </div>
    {:else}
      <p class="mb-2 text-[13px] text-fg-2">Prelievi al bancomat e giroconti: non sono spese da registrare.</p>
      <div class="divide-y divide-line">
        {#each conf.ignorati as x (x.rif)}
          <div class="flex items-center gap-3 py-2">
            <span class="num w-12 shrink-0 text-xs text-muted">{giornoMeseBreve(x.data)}</span>
            <div class="min-w-0 flex-1 truncate text-sm">{x.descrizione}</div>
            <span class="num text-sm font-medium">{euro(x.importo, true)}</span>
          </div>
        {:else}<p class="py-8 text-center text-sm text-muted">Nessuno.</p>{/each}
      </div>
    {/if}
    {#if conf.scartate}<p class="aiuto mt-3">{conf.scartate} righe del file non sono state lette (data o importo mancanti).</p>{/if}
  {/if}

  {#snippet piede()}
    {#if passo !== 'file'}
      <button class="btn btn-testo mr-auto -ml-2" onclick={() => (passo = passo === 'esito' ? 'colonne' : 'file')}><ArrowLeft size={15} /> Indietro</button>
    {/if}
    <button class="btn btn-testo" onclick={chiudi}>{passo === 'esito' && !conf?.solo_banca.length ? 'Chiudi' : 'Annulla'}</button>
    {#if passo === 'colonne'}
      <button class="btn btn-primario" disabled={!completa || occupato} onclick={confronta}>
        {#if occupato}<LoaderCircle size={15} class="gira" />{/if} Confronta
      </button>
    {:else if passo === 'esito' && conf?.solo_banca.length}
      <button class="btn btn-primario" disabled={!daAggiungere.length || senzaCategoria || occupato} onclick={aggiungi}>
        Aggiungi {daAggiungere.length} {daAggiungere.length === 1 ? 'movimento' : 'movimenti'}
      </button>
    {/if}
  {/snippet}
</Modale>
