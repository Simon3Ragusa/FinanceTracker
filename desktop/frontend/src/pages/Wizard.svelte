<script lang="ts">
  import { ArrowLeft, ArrowRight, Check, LoaderCircle, Plus, Send, Trash2, X } from '@lucide/svelte'
  import type { Categoria, CostoFisso, Tipo } from '../lib/tipi'
  import { completaConfigurazione, inApp } from '../lib/api'
  import { impostazioniIn } from '../lib/impostazioni'
  import { app, avvisa, ricarica, ui } from '../lib/stato.svelte'
  import { adessoISO, euro, leggiImporto } from '../lib/formato'
  import icona from '../assets/icona.png'

  const PASSI = ['Benvenuto', 'Conto', 'Stipendio', 'Categorie', 'Costi fissi', 'Budget', 'Fatto']
  let passo = $state(0)
  let occupato = $state(false)

  const adesso = adessoISO()
  // conto
  let saldo = $state('')
  let saldoData = $state(adesso.slice(0, 10))
  // stipendio e obiettivo
  let giorno = $state(27)
  let auto = $state(false)
  let obiettivo = $state('100')
  // categorie
  let categorie = $state<Categoria[]>(structuredClone($state.snapshot(app.dati?.categorie ?? [])))
  let nuovaCat = $state('')
  let nuovoTipo = $state<Tipo>('Spesa')
  // costi fissi
  let fissi = $state<{ descrizione: string; categoria: string; importo: string; giorno: number }[]>([])
  // budget
  let budget = $state('')

  const spese = $derived(categorie.filter((c) => c.tipo === 'Spesa'))
  const entrate = $derived(categorie.filter((c) => c.tipo === 'Guadagno'))
  let catStipendio = $state(app.dati?.impostazioni.categoria_stipendio ?? 'Stipendio')

  const vSaldo = $derived(leggiImporto(saldo))
  const vObiettivo = $derived(obiettivo.trim() ? leggiImporto(obiettivo) : 0)
  const vBudget = $derived(budget.trim() ? leggiImporto(budget) : 0)
  const fissiValidi = $derived(fissi.every((f) => f.descrizione.trim() && f.categoria && leggiImporto(f.importo) > 0 && f.giorno >= 1 && f.giorno <= 31))

  const puoAvanzare = $derived([
    true,
    Number.isFinite(vSaldo) && /^\d{4}-\d{2}-\d{2}$/.test(saldoData),
    vObiettivo >= 0 && (auto || (giorno >= 1 && giorno <= 31)) && entrate.length > 0,
    spese.length > 0 && entrate.length > 0,
    fissiValidi,
    vBudget >= 0,
    true,
  ][passo])

  function aggiungiCat() {
    const n = nuovaCat.trim()
    if (!n || categorie.some((c) => c.nome.toLowerCase() === n.toLowerCase())) return
    categorie.push({ nome: n, tipo: nuovoTipo, alias: [], escludi_grafico: false })
    nuovaCat = ''
  }

  async function completa() {
    occupato = true
    if (!entrate.some((c) => c.nome === catStipendio)) catStipendio = entrate[0]?.nome ?? 'Stipendio'
    const oggiMese = adesso.slice(0, 7)
    const costi: CostoFisso[] = fissi.map((f) => ({ id: '', descrizione: f.descrizione.trim(), categoria: f.categoria,
      importo: leggiImporto(f.importo), giorno: Math.round(f.giorno), dal: oggiMese, al: '', attivo: true }))
    try {
      if (inApp()) {
        await completaConfigurazione({
          impostazioni: impostazioniIn(app.dati!.impostazioni, {
            saldo_iniziale: vSaldo, saldo_iniziale_data: saldoData === adesso.slice(0, 10) ? adesso : `${saldoData}T00:00`,
            giorno_stipendio: auto ? 0 : Math.round(giorno), categoria_stipendio: catStipendio, obiettivo_risparmio: vObiettivo,
          }),
          categorie: $state.snapshot(categorie), costi_fissi: costi,
          budget: { totale: vBudget, categorie: {}, riporta_avanzo: false, soglia_avviso: 80 },
        })
      }
      await ricarica()
      passo = PASSI.length - 1
    } catch (e) {
      avvisa((e as Error).message, 'errore')
    }
    occupato = false
  }

  function fine(telegram: boolean) {
    ui.primoAvvio = false
    if (telegram) { ui.pagina = 'impostazioni'; ui.sezioneImpostazioni = 'telegram' }
  }

  const avanti = () => (passo === PASSI.length - 2 ? completa() : passo++)
</script>

{#snippet gruppo(tipo: Tipo, titolo: string, lista: Categoria[])}
  <div class="mt-5">
    <div class="etichetta">{titolo}</div>
    <div class="flex flex-wrap gap-1.5">
      {#each lista as c (c.nome)}
        <span class="flex items-center gap-1 rounded-full py-1 pr-1.5 pl-3 text-sm {tipo === 'Spesa' ? 'bg-surface-2' : 'bg-pos-soft'}">
          {c.nome}
          <button class="rounded-full p-0.5 text-muted hover:bg-surface hover:text-neg" aria-label="Togli {c.nome}"
            onclick={() => (categorie = categorie.filter((x) => x.nome !== c.nome))}><X size={13} /></button>
        </span>
      {/each}
    </div>
  </div>
{/snippet}

<div class="flex h-full items-center justify-center overflow-y-auto bg-bg p-8">
  <div class="w-full max-w-[600px]">
    {#if passo > 0 && passo < PASSI.length - 1}
      <div class="mb-5 flex items-center gap-1.5">
        {#each PASSI.slice(1, -1) as nome, i (nome)}
          <div class="h-1 flex-1 rounded-full transition {i < passo ? 'bg-accent' : 'bg-line-strong'}"></div>
        {/each}
      </div>
    {/if}

    <div class="rounded-2xl border border-line bg-surface p-8 shadow-card" style="animation: entra .2s ease-out">
      {#key passo}
        <div style="animation: sfuma .2s ease-out">
          {#if passo === 0}
            <img src={icona} alt="" class="size-14" />
            <h1 class="mt-5 text-[26px] font-semibold tracking-tight">Benvenuto in FinanceTracker</h1>
            <p class="mt-3 text-[15px] leading-relaxed text-fg-2">
              Tieni traccia di spese ed entrate, vedi quanto puoi spendere ogni giorno fino al prossimo stipendio
              e confronta i conti con la banca. Puoi scrivere le spese in una chat Telegram e importarle con un clic.
            </p>
            <p class="mt-3 text-[15px] leading-relaxed text-fg-2">Ti faccio qualche domanda per partire: un paio di minuti. Potrai cambiare tutto dopo.</p>
          {:else if passo === 1}
            <h2 class="text-xl font-semibold tracking-tight">Quanto hai sul conto?</h2>
            <p class="mt-1 text-sm text-muted">Il saldo di oggi, come lo vedi nell’app della banca. Da qui l’app parte a contare.</p>
            <div class="mt-6 grid grid-cols-2 gap-3">
              <label><span class="etichetta">Saldo</span>
                <div class="relative">
                  <!-- svelte-ignore a11y_autofocus -->
                  <input class="campo num pr-8 text-lg font-semibold" bind:value={saldo} placeholder="0,00" inputmode="decimal" autofocus />
                  <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span></div></label>
              <label><span class="etichetta">Al giorno</span><input type="date" class="campo py-[9px]" bind:value={saldoData} max={adesso.slice(0, 10)} /></label>
            </div>
            {#if saldo && !Number.isFinite(vSaldo)}<p class="aiuto text-neg!">Scrivi un numero, es. 1.250,00</p>{/if}
          {:else if passo === 2}
            <h2 class="text-xl font-semibold tracking-tight">Stipendio e risparmio</h2>
            <p class="mt-1 text-sm text-muted">Servono per dirti quanto puoi spendere al giorno fino al prossimo stipendio.</p>
            <div class="mt-6 flex flex-col gap-4">
              <div>
                <span class="etichetta">Quando arriva lo stipendio?</span>
                <div class="flex items-center gap-3">
                  <select class="campo w-48!" bind:value={giorno} disabled={auto}>
                    {#each Array.from({ length: 31 }, (_, i) => i + 1) as g (g)}<option value={g}>Il {g} del mese</option>{/each}
                  </select>
                  <label class="flex items-center gap-2 text-sm text-fg-2"><input type="checkbox" bind:checked={auto} class="accent-[var(--accent)]" /> Varia: lo capisce l’app</label>
                </div>
              </div>
              <label><span class="etichetta">Categoria con cui lo registri</span>
                <select class="campo w-48!" bind:value={catStipendio}>
                  {#each entrate as c (c.nome)}<option value={c.nome}>{c.nome}</option>{/each}
                </select></label>
              <label><span class="etichetta">Quanto vuoi mettere da parte ogni mese?</span>
                <div class="relative w-48"><input class="campo num pr-8" bind:value={obiettivo} inputmode="decimal" />
                  <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span></div></label>
            </div>
          {:else if passo === 3}
            <h2 class="text-xl font-semibold tracking-tight">Le tue categorie</h2>
            <p class="mt-1 text-sm text-muted">Togli quelle che non ti servono e aggiungi le tue.</p>
            {@render gruppo('Spesa', 'Spese', spese)}
            {@render gruppo('Guadagno', 'Entrate', entrate)}
            <form class="mt-5 flex gap-2" onsubmit={(e) => { e.preventDefault(); aggiungiCat() }}>
              <input class="campo flex-1" bind:value={nuovaCat} placeholder="Nuova categoria" />
              <select class="campo w-32!" bind:value={nuovoTipo}><option value="Spesa">Spesa</option><option value="Guadagno">Entrata</option></select>
              <button class="btn" disabled={!nuovaCat.trim()}><Plus size={15} /> Aggiungi</button>
            </form>
            {#if !spese.length || !entrate.length}<p class="aiuto text-neg!">Serve almeno una categoria di spesa e una di entrata.</p>{/if}
          {:else if passo === 4}
            <h2 class="text-xl font-semibold tracking-tight">Spese fisse</h2>
            <p class="mt-1 text-sm text-muted">Affitto, abbonamenti, rate: ogni mese vengono registrate da sole. Puoi saltare questo passo.</p>
            <div class="mt-5 flex flex-col gap-2">
              {#each fissi as f, i (i)}
                <div class="flex items-center gap-2">
                  <input class="campo flex-1 py-1.5" bind:value={f.descrizione} placeholder="es. Affitto" />
                  <select class="campo w-36! py-1.5 text-[13px]" bind:value={f.categoria}>
                    {#each spese as c (c.nome)}<option value={c.nome}>{c.nome}</option>{/each}
                  </select>
                  <div class="relative w-24"><input class="campo num py-1.5 pr-6 text-right" bind:value={f.importo} placeholder="0,00" inputmode="decimal" />
                    <span class="absolute top-1/2 right-2 -translate-y-1/2 text-sm text-muted">€</span></div>
                  <label class="flex items-center gap-1 text-xs text-muted">il <input type="number" min="1" max="31" class="campo num w-14! py-1.5 text-right" bind:value={f.giorno} /></label>
                  <button class="p-1 text-muted hover:text-neg" onclick={() => fissi.splice(i, 1)} aria-label="Togli"><Trash2 size={15} /></button>
                </div>
              {/each}
              <button class="btn self-start" onclick={() => fissi.push({ descrizione: '', categoria: spese[0]?.nome ?? '', importo: '', giorno: 1 })}>
                <Plus size={15} /> Aggiungi spesa fissa
              </button>
            </div>
          {:else if passo === 5}
            <h2 class="text-xl font-semibold tracking-tight">Un tetto per il mese?</h2>
            <p class="mt-1 text-sm text-muted">Facoltativo. Ti avviso quando ti avvicini. Potrai impostarlo anche per categoria nella pagina Budget.</p>
            <label class="mt-6 block"><span class="etichetta">Budget mensile di spesa</span>
              <div class="relative w-48"><input class="campo num pr-8 text-lg font-semibold" bind:value={budget} placeholder="nessuno" inputmode="decimal" />
                <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span></div></label>
            {#if fissi.length && fissiValidi}
              <p class="aiuto">Le spese fisse che hai indicato fanno già {euro(fissi.reduce((s, f) => s + leggiImporto(f.importo), 0))} al mese.</p>
            {/if}
          {:else}
            <div class="flex size-12 items-center justify-center rounded-full bg-pos-soft text-pos"><Check size={26} /></div>
            <h2 class="mt-5 text-xl font-semibold tracking-tight">Tutto pronto</h2>
            <p class="mt-2 text-[15px] leading-relaxed text-fg-2">
              Puoi già aggiungere spese a mano dalla Panoramica. Se vuoi scriverle in chat, collega Telegram: ti guido io.
            </p>
          {/if}
        </div>
      {/key}

      <div class="mt-8 flex items-center justify-between">
        {#if passo === PASSI.length - 1}
          <button class="btn btn-testo -ml-2" onclick={() => fine(false)}>Più tardi</button>
          <button class="btn btn-primario" onclick={() => fine(true)}><Send size={15} /> Collega Telegram</button>
        {:else}
          {#if passo > 0}
            <button class="btn btn-testo -ml-2" onclick={() => passo--}><ArrowLeft size={15} /> Indietro</button>
          {:else}<span></span>{/if}
          <button class="btn btn-primario" disabled={!puoAvanzare || occupato} onclick={avanti}>
            {#if occupato}<LoaderCircle size={15} class="gira" />{/if}
            {passo === 0 ? 'Iniziamo' : passo === 4 && !fissi.length ? 'Salta' : passo === PASSI.length - 2 ? 'Fine' : 'Avanti'}
            {#if passo < PASSI.length - 2}<ArrowRight size={15} />{/if}
          </button>
        {/if}
      </div>
    </div>
    {#if passo === 1 && saldo && Number.isFinite(vSaldo)}
      <p class="mt-3 text-center text-xs text-muted">Saldo di partenza: {euro(vSaldo)}</p>
    {/if}
  </div>
</div>
