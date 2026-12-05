<script lang="ts">
  import { CircleCheck, TriangleAlert } from '@lucide/svelte'
  import { creaCheckpoint, saldoAl } from '../lib/api'
  import { app, esegui, ui } from '../lib/stato.svelte'
  import { adessoISO, dataBreve, euro, leggiImporto } from '../lib/formato'
  import Modale from '../lib/components/Modale.svelte'
  import Interruttore from '../lib/components/Interruttore.svelte'

  const chiudi = () => (ui.dialogo = null)
  const d = app.dati!
  const adesso = adessoISO()
  const inizio = d.revisione.inizio

  let giorno = $state(adesso.slice(0, 10))
  let ora = $state(adesso.slice(11, 16))
  let reale = $state('')
  let note = $state('')
  let contabilizza = $state(true)
  let stimato = $state<number | null>(d.saldo_stimato_oggi)
  let occupato = $state(false)

  const quando = $derived(`${giorno}T${ora || '00:00'}`)
  const nelFuturo = $derived(quando > adessoISO())
  const troppoPresto = $derived(quando <= inizio)

  // il saldo stimato dipende dall'istante scelto: lo chiedo al backend a ogni cambio (con un attimo di pausa)
  $effect(() => {
    const q = quando
    const t = setTimeout(async () => {
      try { stimato = await saldoAl(q) ?? (q.startsWith(adesso.slice(0, 10)) ? d.saldo_stimato_oggi : null) } catch { stimato = null }
    }, 200)
    return () => clearTimeout(t)
  })

  const valore = $derived(leggiImporto(reale))
  const diff = $derived(Number.isFinite(valore) && stimato !== null ? Math.round((valore - stimato) * 100) / 100 : null)
  const valido = $derived(Number.isFinite(valore) && !nelFuturo && !troppoPresto && /^\d{4}-\d{2}-\d{2}$/.test(giorno))

  async function salva() {
    if (!valido || occupato) return
    occupato = true
    const r = await esegui(() => creaCheckpoint(quando, valore, contabilizza && !!diff, note),
      () => diff ? (contabilizza ? `Revisione salvata, registrata una rettifica di ${euro(diff, true)}` : 'Revisione salvata') : 'Revisione salvata: i conti tornano')
    occupato = false
    if (r.ok) chiudi()
  }
</script>

<Modale titolo="Nuova revisione" sottotitolo="Confronta il saldo vero del conto con quello stimato dall’app" onclose={chiudi}>
  <form class="flex flex-col gap-4" onsubmit={(e) => { e.preventDefault(); salva() }}>
    <div class="grid grid-cols-2 gap-3">
      <label>
        <span class="etichetta">Giorno</span>
        <input type="date" class="campo" bind:value={giorno} max={adesso.slice(0, 10)} />
      </label>
      <label>
        <span class="etichetta">Ora</span>
        <input type="time" class="campo" bind:value={ora} />
      </label>
    </div>
    {#if nelFuturo}<p class="aiuto -mt-2 text-neg!">La revisione non può essere nel futuro.</p>
    {:else if troppoPresto}<p class="aiuto -mt-2 text-neg!">Dev’essere dopo l’ultima revisione ({dataBreve(inizio)}).</p>{/if}

    <label>
      <span class="etichetta">Saldo reale del conto</span>
      <div class="relative">
        <!-- svelte-ignore a11y_autofocus -->
        <input class="campo num pr-8 text-lg font-semibold" bind:value={reale} placeholder="come lo vedi nell’app della banca" inputmode="decimal" autofocus />
        <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span>
      </div>
    </label>

    <div class="grid grid-cols-2 gap-3 rounded-xl bg-surface-2 p-4">
      <div>
        <div class="text-xs text-muted">Saldo stimato dall’app</div>
        <div class="num mt-0.5 text-lg font-semibold">{stimato === null ? '—' : euro(stimato)}</div>
      </div>
      <div>
        <div class="text-xs text-muted">Differenza</div>
        <div class="num mt-0.5 text-lg font-semibold {diff ? (diff < 0 ? 'text-neg' : 'text-pos') : ''}">{diff === null ? '—' : euro(diff, true)}</div>
      </div>
    </div>

    {#if diff === 0}
      <div class="flex items-center gap-2 text-sm text-pos"><CircleCheck size={17} /> I conti tornano al centesimo.</div>
    {:else if diff !== null}
      <div class="flex gap-2.5 rounded-xl bg-warn-soft px-3.5 py-2.5 text-[13px] text-fg-2">
        <TriangleAlert size={17} class="mt-px shrink-0 text-warn" />
        <span>{diff < 0 ? `Mancano ${euro(-diff)}: probabilmente qualche spesa non è stata registrata.` : `Ci sono ${euro(diff)} in più: forse un’entrata non registrata.`}</span>
      </div>
      <Interruttore bind:attivo={contabilizza} etichetta="Registra la differenza come rettifica"
        descrizione="Aggiunge un movimento «Rettifica» così il saldo stimato torna uguale a quello reale." />
    {/if}

    <label>
      <span class="etichetta">Note</span>
      <input class="campo" bind:value={note} placeholder="facoltative" />
    </label>
    <button type="submit" class="hidden" aria-hidden="true"></button>
  </form>

  {#snippet piede()}
    <button class="btn btn-testo" onclick={chiudi}>Annulla</button>
    <button class="btn btn-primario" disabled={!valido || occupato} onclick={salva}>Salva revisione</button>
  {/snippet}
</Modale>
