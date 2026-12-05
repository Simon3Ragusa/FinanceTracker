<script lang="ts">
  import { CircleCheck, CircleAlert, Plus, Trash2 } from '@lucide/svelte'
  import { app, esegui, ui } from '../lib/stato.svelte'
  import { eliminaCheckpoint } from '../lib/api'
  import { coloriCategorie } from '../lib/categorie'
  import { dataBreve, euro, giornoMese, ora } from '../lib/formato'
  import ListaMovimenti from '../lib/components/ListaMovimenti.svelte'

  const d = $derived(app.dati!)
  const r = $derived(d.revisione)
  const colori = $derived(coloriCategorie(d.categorie))
  const storico = $derived([...r.checkpoint].reverse())
  const ultimo = $derived(storico[0])
  const giorniDa = $derived(ultimo ? Math.floor((Date.parse(d.oggi) - Date.parse(ultimo.data.slice(0, 10))) / 864e5) : null)
  const spese = $derived(r.pendenti.filter((m) => m.tipo === 'Spesa').reduce((s, m) => s + m.importo, 0))
  const entrate = $derived(r.pendenti.filter((m) => m.tipo === 'Guadagno').reduce((s, m) => s + m.importo, 0))
  const rettifiche = $derived(r.checkpoint.reduce((s, c) => s + c.rettifica, 0))

  let daEliminare = $state<string | null>(null)
  let anticheRettifica = $state(true)
  async function elimina(id: string, conRettifica: boolean) {
    const res = await esegui(() => eliminaCheckpoint(id, conRettifica), () => 'Revisione eliminata')
    if (res.ok) daEliminare = null
  }
</script>

<div class="mx-auto flex max-w-[1240px] flex-col gap-5 px-8 py-6">
  <header class="flex items-end justify-between">
    <div>
      <h1 class="text-[22px] font-semibold tracking-tight">Revisione</h1>
      <p class="text-sm text-muted">Confronta il saldo dell’app con quello reale della banca e conferma che torna</p>
    </div>
    <button class="flex items-center gap-2 rounded-xl bg-fg px-3.5 py-2 text-sm font-medium text-bg shadow-card transition hover:opacity-90"
      onclick={() => (ui.dialogo = { tipo: 'revisione' })}>
      <Plus size={16} /> Nuova revisione
    </button>
  </header>

  <section class="grid grid-cols-4 gap-4">
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="text-sm text-fg-2">Ultima revisione</div>
      <div class="mt-1 text-2xl font-semibold">{ultimo ? giornoMese(ultimo.data) : 'nessuna'}</div>
      <div class="mt-1 text-xs text-muted">{ultimo ? `${giorniDa} giorni fa · reale ${euro(ultimo.saldo_reale)}` : `dal saldo iniziale del ${dataBreve(r.inizio)}`}</div>
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="text-sm text-fg-2">Saldo stimato oggi</div>
      <div class="num mt-1 text-2xl font-semibold">{euro(d.saldo_stimato_oggi)}</div>
      <div class="mt-1 text-xs text-muted">dai movimenti registrati</div>
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="text-sm text-fg-2">Da revisionare</div>
      <div class="mt-1 text-2xl font-semibold {r.pendenti.length ? 'text-warn' : 'text-pos'}">
        {r.pendenti.length} {r.pendenti.length === 1 ? 'movimento' : 'movimenti'}
      </div>
      <div class="num mt-1 text-xs text-muted">{euro(-spese)} · {euro(entrate, true)}</div>
    </div>
    <div class="rounded-2xl border border-line bg-surface p-5 shadow-card">
      <div class="text-sm text-fg-2">Differenze contabilizzate</div>
      <div class="num mt-1 text-2xl font-semibold {rettifiche < 0 ? 'text-neg' : rettifiche > 0 ? 'text-pos' : ''}">{euro(rettifiche, true)}</div>
      <div class="mt-1 text-xs text-muted">in {r.checkpoint.filter((c) => c.rettifica).length} revisioni</div>
    </div>
  </section>

  <section class="grid grid-cols-12 gap-4">
    <div class="col-span-7 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="text-[15px] font-semibold">Movimenti da revisionare</h2>
      <p class="text-xs text-muted">registrati dopo il {dataBreve(r.inizio)} alle {ora(r.inizio)}</p>
      <div class="max-h-[520px] overflow-y-auto pr-1">
        <ListaMovimenti movimenti={r.pendenti} {colori} vuoto="Tutto revisionato"
          onscegli={(m) => (ui.dialogo = { tipo: 'movimento', mov: m })} />
      </div>
    </div>

    <div class="col-span-5 rounded-2xl border border-line bg-surface p-5 shadow-card">
      <h2 class="mb-3 text-[15px] font-semibold">Storico</h2>
      <ol class="relative flex flex-col gap-1 border-l border-line pl-5">
        {#each storico as c (c.id)}
          {@const diff = +(c.saldo_reale - c.saldo_stimato).toFixed(2)}
          <li class="group relative rounded-xl p-3 transition hover:bg-surface-2">
            <span class="absolute top-4 -left-[27px] grid size-3.5 place-items-center rounded-full bg-surface">
              {#if c.scostamento}<CircleAlert size={14} class="text-warn" />{:else}<CircleCheck size={14} class="text-pos" />{/if}
            </span>
            <div class="flex items-baseline justify-between">
              <span class="text-sm font-medium">{giornoMese(c.data)} <span class="font-normal text-muted">· {ora(c.data)}</span></span>
              <span class="flex items-center gap-2">
                <button class="text-muted opacity-0 transition group-hover:opacity-100 hover:text-neg" aria-label="Elimina revisione"
                  onclick={() => { daEliminare = c.id; anticheRettifica = true }}><Trash2 size={14} /></button>
                <span class="num text-sm font-medium">{euro(c.saldo_reale)}</span>
              </span>
            </div>
            <div class="mt-0.5 flex justify-between text-xs text-muted">
              <span class="num">{c.n_movimenti} movimenti · {euro(-c.spese)} · {euro(c.guadagni, true)}</span>
              {#if diff}
                <span class="num {diff < 0 ? 'text-neg' : 'text-pos'}">{euro(diff, true)}{c.rettifica ? ' registrati' : ''}</span>
              {:else}<span>coerente</span>{/if}
            </div>
            {#if c.note}<div class="mt-1 text-xs text-fg-2">“{c.note}”</div>{/if}
            {#if c.scostamento}
              <div class="mt-1 text-xs text-warn">Cambiato di {euro(c.scostamento, true)} dopo la revisione</div>
            {/if}
            {#if daEliminare === c.id}
              <div class="mt-2 flex flex-col gap-2 rounded-lg border border-line bg-surface p-3 text-[13px]">
                <span>Eliminare questa revisione? I movimenti tornano «da revisionare».</span>
                {#if c.rettifica_rif}
                  <label class="flex items-center gap-2 text-fg-2">
                    <input type="checkbox" bind:checked={anticheRettifica} class="accent-[var(--accent)]" />
                    Elimina anche la rettifica di {euro(c.rettifica, true)}
                  </label>
                {/if}
                <div class="flex justify-end gap-2">
                  <button class="btn btn-testo btn-piccolo" onclick={() => (daEliminare = null)}>Annulla</button>
                  <button class="btn btn-pericolo-pieno btn-piccolo" onclick={() => elimina(c.id, !!c.rettifica_rif && anticheRettifica)}>Elimina</button>
                </div>
              </div>
            {/if}
          </li>
        {:else}
          <li class="py-6 text-sm text-muted">Nessuna revisione ancora</li>
        {/each}
      </ol>
    </div>
  </section>
</div>
