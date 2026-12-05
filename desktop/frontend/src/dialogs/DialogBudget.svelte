<script lang="ts">
  import { onMount } from 'svelte'
  import { coloreCategoria, coloriCategorie } from '../lib/categorie'
  import { medieBudget, salvaBudget } from '../lib/api'
  import { app, esegui, ui } from '../lib/stato.svelte'
  import { euro, importoCampo, leggiImporto } from '../lib/formato'
  import Modale from '../lib/components/Modale.svelte'
  import Interruttore from '../lib/components/Interruttore.svelte'
  import IconaCategoria from '../lib/components/IconaCategoria.svelte'

  const chiudi = () => (ui.dialogo = null)
  const d = app.dati!
  const b = d.budget
  const colori = coloriCategorie(d.categorie)
  const spese = d.categorie.filter((c) => c.tipo === 'Spesa')

  let totale = $state(importoCampo(b.totale, true))
  let voci = $state<Record<string, string>>(Object.fromEntries(spese.map((c) => [c.nome, importoCampo(b.categorie[c.nome], true)])))
  let riporta = $state(b.riporta_avanzo)
  let soglia = $state(b.soglia_avviso || 80)
  let medie = $state<Record<string, number>>({})
  let nMesi = $state(0)
  let occupato = $state(false)

  onMount(async () => {
    try { const r = await medieBudget(); medie = r.medie; nMesi = r.mesi } catch { /* solo un suggerimento */ }
  })

  const num = (s: string) => (s.trim() ? leggiImporto(s) : 0)
  const errati = $derived([totale, ...Object.values(voci)].some((s) => s.trim() && !(leggiImporto(s) >= 0)))
  const sommaVoci = $derived(Object.values(voci).reduce((s, v) => s + (num(v) || 0), 0))

  async function salva() {
    if (errati || occupato) return
    occupato = true
    const categorie: Record<string, number> = {}
    for (const c of spese) if (num(voci[c.nome]) > 0) categorie[c.nome] = num(voci[c.nome])
    const r = await esegui(() => salvaBudget({ totale: num(totale), categorie, riporta_avanzo: riporta, soglia_avviso: Math.min(100, Math.max(1, Math.round(soglia))) }),
      () => 'Budget salvato')
    occupato = false
    if (r.ok) chiudi()
  }

  const usaMedie = () => {
    for (const c of spese) if (medie[c.nome]) voci[c.nome] = importoCampo(Math.ceil(medie[c.nome] / 5) * 5)
    if (medie['Totale spese']) totale = importoCampo(Math.ceil(medie['Totale spese'] / 10) * 10)
  }
</script>

<Modale titolo="Budget mensile" sottotitolo="Lascia vuoto dove non vuoi un limite. Vale per tutti i mesi." larghezza={580} onclose={chiudi}>
  <div class="flex flex-col gap-5">
    <label>
      <span class="etichetta">Tetto di spesa totale del mese</span>
      <div class="relative w-56">
        <input class="campo num pr-8 text-lg font-semibold" bind:value={totale} placeholder="nessuno" inputmode="decimal" />
        <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span>
      </div>
      {#if medie['Totale spese']}<p class="aiuto">In media spendi {euro(medie['Totale spese'])} al mese (ultimi {nMesi} mesi).</p>{/if}
    </label>

    <div>
      <div class="mb-2 flex items-baseline justify-between">
        <span class="etichetta mb-0">Per categoria</span>
        {#if nMesi}<button class="text-xs font-medium text-accent hover:underline" onclick={usaMedie}>Usa le medie degli ultimi {nMesi} mesi</button>{/if}
      </div>
      <div class="flex flex-col divide-y divide-line rounded-xl border border-line">
        {#each spese as c (c.nome)}
          <div class="flex items-center gap-3 px-3 py-2">
            <IconaCategoria nome={c.nome} colore={coloreCategoria(colori, c.nome)} dim={28} />
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm">{c.nome}</div>
              {#if medie[c.nome]}<div class="num text-[11px] text-muted">media {euro(medie[c.nome])}</div>{/if}
            </div>
            <div class="relative w-32">
              <input class="campo num py-1.5 pr-7 text-right" bind:value={voci[c.nome]} placeholder="—" inputmode="decimal" />
              <span class="absolute top-1/2 right-2.5 -translate-y-1/2 text-sm text-muted">€</span>
            </div>
          </div>
        {/each}
      </div>
      {#if num(totale) > 0 && sommaVoci > num(totale)}
        <p class="aiuto text-warn!">La somma delle categorie ({euro(sommaVoci)}) supera il tetto totale.</p>
      {/if}
      {#if errati}<p class="aiuto text-neg!">Alcuni importi non sono numeri validi.</p>{/if}
    </div>

    <div class="border-t border-line pt-3">
      <Interruttore bind:attivo={riporta} etichetta="Riporta l’avanzo al mese dopo"
        descrizione="Quello che non spendi (o che sfori) in una categoria si somma al budget del mese seguente." />
      <label class="flex items-center justify-between gap-4 py-2">
        <span>
          <span class="block text-sm">Avvisami quando arrivo al</span>
          <span class="aiuto block">Avviso in chat Telegram quando una categoria supera questa soglia.</span>
        </span>
        <div class="relative w-24">
          <input type="number" min="1" max="100" class="campo num pr-7 text-right" bind:value={soglia} />
          <span class="absolute top-1/2 right-2.5 -translate-y-1/2 text-sm text-muted">%</span>
        </div>
      </label>
    </div>
  </div>

  {#snippet piede()}
    <button class="btn btn-testo" onclick={chiudi}>Annulla</button>
    <button class="btn btn-primario" disabled={errati || occupato} onclick={salva}>Salva budget</button>
  {/snippet}
</Modale>
