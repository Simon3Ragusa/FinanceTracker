<script lang="ts">
  import { Plus, Trash2 } from '@lucide/svelte'
  import { salvaCostiFissi } from '../../lib/api'
  import { app, esegui } from '../../lib/stato.svelte'
  import { euro, importoCampo, leggiImporto } from '../../lib/formato'
  import Interruttore from '../../lib/components/Interruttore.svelte'

  interface Riga { id: string; descrizione: string; categoria: string; importo: string; giorno: number; dal: string; al: string; attivo: boolean }
  const daDati = (): Riga[] => app.dati!.costi_fissi.map((c) => ({ ...c, importo: importoCampo(c.importo) }))

  let righe = $state<Riga[]>(daDati())
  let occupato = $state(false)
  const spese = $derived(app.dati!.categorie.filter((c) => c.tipo === 'Spesa'))
  const modificato = $derived(JSON.stringify(righe) !== JSON.stringify(daDati()))
  const errore = (r: Riga) => !r.descrizione.trim() || !r.categoria || !(leggiImporto(r.importo) > 0) || r.giorno < 1 || r.giorno > 31 || (!!r.dal && !!r.al && r.al < r.dal)
  const valido = $derived(righe.every((r) => !errore(r)))
  const totale = $derived(righe.filter((r) => r.attivo).reduce((s, r) => s + (leggiImporto(r.importo) || 0), 0))

  const aggiungi = () => righe.push({ id: '', descrizione: '', categoria: spese[0]?.nome ?? '', importo: '', giorno: 1, dal: app.dati!.oggi.slice(0, 7), al: '', attivo: true })

  async function salva() {
    occupato = true
    const r = await esegui(() => salvaCostiFissi(righe.map((r) => ({ ...r, descrizione: r.descrizione.trim(), importo: leggiImporto(r.importo) }))),
      () => 'Costi fissi salvati')
    if (r.ok) righe = daDati()
    occupato = false
  }
</script>

<div class="flex items-start justify-between">
  <div>
    <h2 class="text-[15px] font-semibold">Costi fissi</h2>
    <p class="mt-0.5 text-[13px] text-muted">Spese che si ripetono ogni mese: vengono registrate da sole il giorno indicato. Attivi: <span class="num font-medium text-fg-2">{euro(totale)}</span> al mese.</p>
  </div>
  <button class="btn btn-piccolo" onclick={aggiungi}><Plus size={14} /> Nuovo</button>
</div>

<div class="mt-4 flex flex-col gap-2">
  {#each righe as r, i (i)}
    <div class="rounded-xl border p-3 {errore(r) && (r.descrizione || r.importo) ? 'border-neg/60' : 'border-line'} {r.attivo ? '' : 'opacity-60'}">
      <div class="flex items-center gap-2">
        <input class="campo flex-1 py-1.5" bind:value={r.descrizione} placeholder="Descrizione (es. Affitto)" />
        <select class="campo w-40! py-1.5 text-[13px]" bind:value={r.categoria}>
          {#each spese as c (c.nome)}<option value={c.nome}>{c.nome}</option>{/each}
        </select>
        <div class="relative w-28"><input class="campo num py-1.5 pr-6 text-right" bind:value={r.importo} placeholder="0,00" inputmode="decimal" />
          <span class="absolute top-1/2 right-2.5 -translate-y-1/2 text-sm text-muted">€</span></div>
        <button class="rounded p-1.5 text-muted hover:text-neg" onclick={() => righe.splice(i, 1)} aria-label="Elimina"><Trash2 size={15} /></button>
      </div>
      <div class="mt-2 flex items-center gap-4 text-[13px] text-fg-2">
        <label class="flex items-center gap-1.5">il giorno <input type="number" min="1" max="31" class="campo num w-16! py-1 text-right" bind:value={r.giorno} /></label>
        <label class="flex items-center gap-1.5">dal <input type="month" class="campo w-40! py-1" bind:value={r.dal} /></label>
        <label class="flex items-center gap-1.5">al <input type="month" class="campo w-40! py-1" bind:value={r.al} /></label>
        <div class="ml-auto"><Interruttore bind:attivo={r.attivo} etichetta="Attivo" /></div>
      </div>
    </div>
  {:else}
    <p class="rounded-xl border border-dashed border-line-strong py-8 text-center text-sm text-muted">Nessun costo fisso. Aggiungi affitto, abbonamenti, rate…</p>
  {/each}
</div>
<p class="aiuto mt-2">Lascia vuoto «al» se non ha una scadenza. Se il giorno non esiste nel mese (es. 31), si usa l’ultimo giorno.</p>

<div class="mt-4 flex justify-end gap-2 border-t border-line pt-4">
  {#if modificato}<button class="btn btn-testo" onclick={() => (righe = daDati())}>Annulla modifiche</button>{/if}
  <button class="btn btn-primario" disabled={!valido || !modificato || occupato} onclick={salva}>Salva costi fissi</button>
</div>
