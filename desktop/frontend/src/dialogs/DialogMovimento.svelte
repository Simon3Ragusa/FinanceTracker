<script lang="ts">
  import { TriangleAlert, Trash2 } from '@lucide/svelte'
  import type { Movimento, Tipo } from '../lib/tipi'
  import { aggiungiMovimento, eliminaMovimento, modificaMovimento } from '../lib/api'
  import { app, esegui, ui } from '../lib/stato.svelte'
  import { adessoISO, dataBreve, euro, importoCampo, leggiImporto } from '../lib/formato'
  import Modale from '../lib/components/Modale.svelte'

  import { untrack } from 'svelte'

  // la finestra si ricrea a ogni apertura: i valori iniziali bastano
  const props: { mov?: Movimento; mese?: string } = $props()
  const { mov, mese } = untrack(() => ({ ...props }))
  const d = app.dati!
  const chiudi = () => (ui.dialogo = null)

  // data proposta per un movimento nuovo: adesso, oppure l'ultimo giorno del mese che si sta guardando
  function dataIniziale(): string {
    if (mov) return mov.data
    const adesso = adessoISO()
    const m = mese ?? ui.mese
    if (!m || adesso.startsWith(m)) return adesso
    const [a, mm] = m.split('-').map(Number)
    return `${m}-${String(new Date(a, mm, 0).getDate()).padStart(2, '0')}T12:00`
  }

  const iniziale = dataIniziale()
  let tipo = $state<Tipo>(mov?.tipo ?? 'Spesa')
  let categoria = $state(mov?.categoria ?? '')
  let importo = $state(importoCampo(mov?.importo))
  let giorno = $state(iniziale.slice(0, 10))
  let ora = $state(iniziale.slice(11, 16) || '12:00')
  let note = $state(mov?.note ?? '')
  let occupato = $state(false)
  let conferma = $state(false)

  const categorie = $derived(d.categorie.filter((c) => c.tipo === tipo))
  $effect(() => {
    if (!categorie.some((c) => c.nome === categoria)) categoria = categorie[0]?.nome ?? ''
  })

  const valore = $derived(leggiImporto(importo))
  const valido = $derived(valore > 0 && !!categoria && /^\d{4}-\d{2}-\d{2}$/.test(giorno))
  const meseOrig = mov?.data.slice(0, 7)
  const fisso = mov?.fonte === 'Costo fisso'
  const cambiaMese = $derived(!!mov && giorno.slice(0, 7) !== meseOrig)

  // un movimento con data entro l'ultima revisione è già "validato": toccarlo cambia i conti passati
  const ultima = d.revisione.checkpoint.at(-1)
  const validato = $derived(!!ultima && (mov ? mov.data <= ultima.data : false))
  const prima = $derived(!!ultima && `${giorno}T${ora}` <= ultima.data)

  async function salva() {
    if (!valido || occupato) return
    occupato = true
    const dati = { data: `${giorno}T${ora || '12:00'}`, categoria, importo: valore, note }
    const r = mov
      ? await esegui(() => modificaMovimento(meseOrig!, mov.rif, dati), () => 'Movimento aggiornato', () => giorno.slice(0, 7))
      : await esegui(() => aggiungiMovimento(dati), () => `${tipo === 'Spesa' ? 'Spesa' : 'Entrata'} di ${euro(valore)} registrata`, () => giorno.slice(0, 7))
    occupato = false
    if (r.ok) chiudi()
  }

  async function elimina() {
    if (!mov) return
    occupato = true
    const r = await esegui(() => eliminaMovimento(meseOrig!, mov.rif),
      () => fisso ? 'Costo fisso annullato per questo mese' : 'Movimento eliminato')
    occupato = false
    if (r.ok) chiudi()
  }
</script>

<Modale titolo={mov ? 'Modifica movimento' : 'Nuovo movimento'}
  sottotitolo={mov ? `${mov.fonte} · registrato il ${dataBreve(mov.data)}` : 'Registra una spesa o un’entrata a mano'} onclose={chiudi}>
  <form class="flex flex-col gap-4" onsubmit={(e) => { e.preventDefault(); salva() }}>
    <div class="flex rounded-xl bg-surface-2 p-1 text-sm font-medium">
      {#each [['Spesa', 'Spesa'], ['Guadagno', 'Entrata']] as [v, nome] (v)}
        <button type="button" class="flex-1 rounded-lg py-1.5 transition {tipo === v ? 'bg-surface shadow-card' : 'text-muted hover:text-fg'}"
          onclick={() => (tipo = v as Tipo)}>{nome}</button>
      {/each}
    </div>

    <div class="grid grid-cols-2 gap-3">
      <label>
        <span class="etichetta">Importo</span>
        <div class="relative">
          <!-- svelte-ignore a11y_autofocus -->
          <input class="campo num pr-8 text-lg font-semibold" bind:value={importo} placeholder="0,00" inputmode="decimal" autofocus />
          <span class="absolute top-1/2 right-3 -translate-y-1/2 text-muted">€</span>
        </div>
        {#if importo && !(valore > 0)}<p class="aiuto text-neg!">Scrivi un numero maggiore di zero, es. 12,50</p>{/if}
      </label>
      <label>
        <span class="etichetta">Categoria</span>
        <select class="campo mt-px py-[9px]" bind:value={categoria}>
          {#each categorie as c (c.nome)}<option value={c.nome}>{c.nome}</option>{/each}
        </select>
      </label>
      <label>
        <span class="etichetta">Giorno</span>
        <input type="date" class="campo" bind:value={giorno} disabled={fisso} />
      </label>
      <label>
        <span class="etichetta">Ora</span>
        <input type="time" class="campo" bind:value={ora} />
      </label>
    </div>

    <label>
      <span class="etichetta">Note</span>
      <input class="campo" bind:value={note} placeholder="es. pizza con gli amici" />
    </label>

    {#if fisso}
      <p class="aiuto">È un costo fisso: puoi cambiare importo e note, non il mese. Eliminandolo resta nell’estratto come «annullato», così non viene registrato di nuovo.</p>
    {/if}
    {#if cambiaMese}
      <p class="aiuto">Il movimento passerà nell’estratto di un altro mese.</p>
    {/if}
    {#if validato || prima}
      <div class="flex gap-2.5 rounded-xl bg-warn-soft px-3.5 py-2.5 text-[13px] text-fg-2">
        <TriangleAlert size={17} class="mt-px shrink-0 text-warn" />
        <span>Questa data è dentro una revisione già fatta (l’ultima è del {dataBreve(ultima!.data)}): {mov ? 'modificarlo' : 'aggiungerlo'} cambia il saldo che avevi verificato.</span>
      </div>
    {/if}
    <button type="submit" class="hidden" aria-hidden="true"></button>
  </form>

  {#snippet piede()}
    {#if mov}
      {#if conferma}
        <span class="mr-auto text-sm text-fg-2">Eliminare davvero?</span>
        <button class="btn btn-testo" onclick={() => (conferma = false)}>No</button>
        <button class="btn btn-pericolo-pieno" disabled={occupato} onclick={elimina}>Elimina</button>
      {:else}
        <button class="btn btn-pericolo mr-auto -ml-2" onclick={() => (conferma = true)}><Trash2 size={15} /> Elimina</button>
      {/if}
    {/if}
    {#if !conferma}
      <button class="btn btn-testo" onclick={chiudi}>Annulla</button>
      <button class="btn btn-primario" disabled={!valido || occupato} onclick={salva}>{mov ? 'Salva' : 'Registra'}</button>
    {/if}
  {/snippet}
</Modale>
