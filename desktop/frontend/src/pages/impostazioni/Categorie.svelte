<script lang="ts">
  import { ArrowDown, ArrowUp, Plus, Trash2, TriangleAlert } from '@lucide/svelte'
  import type { Tipo } from '../../lib/tipi'
  import { salvaCategorie } from '../../lib/api'
  import { app, esegui } from '../../lib/stato.svelte'
  import { coloreCategoria, coloriCategorie } from '../../lib/categorie'
  import IconaCategoria from '../../lib/components/IconaCategoria.svelte'

  interface Riga { orig: string; nome: string; tipo: Tipo; alias: string; escludi: boolean }
  const daDati = (): Riga[] => app.dati!.categorie.map((c) => ({ orig: c.nome, nome: c.nome, tipo: c.tipo, alias: c.alias.join(', '), escludi: c.escludi_grafico }))

  let righe = $state<Riga[]>(daDati())
  let occupato = $state(false)
  const colori = $derived(coloriCategorie(app.dati!.categorie))

  const nomi = $derived(righe.map((r) => r.nome.trim().toLowerCase()))
  const doppi = $derived(new Set(nomi.filter((n, i) => n && nomi.indexOf(n) !== i)))
  const valido = $derived(righe.every((r) => r.nome.trim()) && doppi.size === 0)
  const rinominate = $derived(righe.filter((r) => r.orig && r.orig !== r.nome.trim()))
  const tipoCambiato = $derived(righe.filter((r) => r.orig && app.dati!.categorie.find((c) => c.nome === r.orig)?.tipo !== r.tipo))
  const tolte = $derived(app.dati!.categorie.filter((c) => !righe.some((r) => r.orig === c.nome)))
  const modificato = $derived(JSON.stringify(righe) !== JSON.stringify(daDati()))

  const sposta = (i: number, d: number) => { const [r] = righe.splice(i, 1); righe.splice(i + d, 0, r) }
  const aggiungi = () => righe.push({ orig: '', nome: '', tipo: 'Spesa', alias: '', escludi: false })

  async function salva() {
    occupato = true
    const rinomina = Object.fromEntries(rinominate.map((r) => [r.orig, r.nome.trim()]))
    const r = await esegui(() => salvaCategorie(righe.map((r) => ({
      nome: r.nome.trim(), tipo: r.tipo, escludi_grafico: r.escludi,
      alias: r.alias.split(',').map((a) => a.trim()).filter(Boolean),
    })), rinomina), () => rinominate.length || tipoCambiato.length ? 'Categorie salvate, estratti aggiornati' : 'Categorie salvate')
    if (r.ok) righe = daDati()
    occupato = false
  }
</script>

<div class="flex items-start justify-between">
  <div>
    <h2 class="text-[15px] font-semibold">Categorie</h2>
    <p class="mt-0.5 text-[13px] text-muted">Gli alias sono altri modi di scriverle in chat (es. «sup» per Spesa).</p>
  </div>
  <button class="btn btn-piccolo" onclick={aggiungi}><Plus size={14} /> Nuova</button>
</div>

<div class="mt-4 flex flex-col gap-2">
  {#each righe as r, i (i)}
    <div class="flex items-center gap-2 rounded-xl border border-line p-2 {doppi.has(r.nome.trim().toLowerCase()) ? 'border-neg!' : ''}">
      <IconaCategoria nome={r.nome || '?'} colore={r.tipo === 'Guadagno' ? 'var(--pos)' : coloreCategoria(colori, r.orig)} dim={30} />
      <input class="campo w-40! py-1.5" bind:value={r.nome} placeholder="Nome" />
      <select class="campo w-28! py-1.5 text-[13px]" bind:value={r.tipo}>
        <option value="Spesa">Spesa</option><option value="Guadagno">Entrata</option>
      </select>
      <input class="campo flex-1 py-1.5 text-[13px]" bind:value={r.alias} placeholder="alias, separati da virgole" />
      <label class="flex items-center gap-1.5 text-xs whitespace-nowrap text-fg-2" title="Non mostrarla nei grafici (es. giroconti)">
        <input type="checkbox" bind:checked={r.escludi} class="accent-[var(--accent)]" /> No grafici
      </label>
      <div class="flex">
        <button class="rounded p-1 text-muted hover:text-fg disabled:opacity-30" disabled={i === 0} onclick={() => sposta(i, -1)} aria-label="Su"><ArrowUp size={14} /></button>
        <button class="rounded p-1 text-muted hover:text-fg disabled:opacity-30" disabled={i === righe.length - 1} onclick={() => sposta(i, 1)} aria-label="Giù"><ArrowDown size={14} /></button>
        <button class="rounded p-1 text-muted hover:text-neg" onclick={() => righe.splice(i, 1)} aria-label="Elimina"><Trash2 size={14} /></button>
      </div>
    </div>
  {/each}
</div>

{#if rinominate.length || tipoCambiato.length || tolte.length}
  <div class="mt-4 flex gap-2.5 rounded-xl bg-warn-soft px-3.5 py-2.5 text-[13px] text-fg-2">
    <TriangleAlert size={17} class="mt-px shrink-0 text-warn" />
    <div>
      {#if rinominate.length}<p>Rinomini {rinominate.map((r) => `«${r.orig}» → «${r.nome.trim()}»`).join(', ')}: i movimenti già registrati vengono aggiornati in tutti gli estratti.</p>{/if}
      {#if tipoCambiato.length}<p>Cambi tipo a {tipoCambiato.map((r) => `«${r.nome}»`).join(', ')}: gli estratti vengono riscritti.</p>{/if}
      {#if tolte.length}<p>Togli {tolte.map((c) => `«${c.nome}»`).join(', ')}: i movimenti già registrati la mantengono, ma non potrai sceglierla per quelli nuovi.</p>{/if}
    </div>
  </div>
{/if}

<div class="mt-4 flex justify-end gap-2 border-t border-line pt-4">
  {#if modificato}<button class="btn btn-testo" onclick={() => (righe = daDati())}>Annulla modifiche</button>{/if}
  <button class="btn btn-primario" disabled={!valido || !modificato || occupato} onclick={salva}>Salva categorie</button>
</div>
