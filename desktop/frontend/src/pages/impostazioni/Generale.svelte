<script lang="ts">
  import { salvaImpostazioni } from '../../lib/api'
  import { impostazioniIn } from '../../lib/impostazioni'
  import { app, esegui } from '../../lib/stato.svelte'
  import { importoCampo, leggiImporto } from '../../lib/formato'
  import Versione from './Versione.svelte'

  const d = $derived(app.dati!)
  const s = app.dati!.impostazioni

  let saldo = $state(importoCampo(s.saldo_iniziale))
  let saldoData = $state(s.saldo_iniziale_data.slice(0, 10))
  let saldoOra = $state(s.saldo_iniziale_data.slice(11, 16) || '00:00')
  let giorno = $state(s.giorno_stipendio)
  let catStipendio = $state(s.categoria_stipendio)
  let obiettivo = $state(importoCampo(s.obiettivo_risparmio))
  let soglia = $state(importoCampo(s.soglia_straordinaria, true))
  let promemoria = $state(s.promemoria_revisione_giorni)
  let occupato = $state(false)

  const entrate = $derived(d.categorie.filter((c) => c.tipo === 'Guadagno'))
  const vSaldo = $derived(leggiImporto(saldo))
  const vObiettivo = $derived(obiettivo.trim() ? leggiImporto(obiettivo) : 0)
  const vSoglia = $derived(soglia.trim() ? leggiImporto(soglia) : 0)
  const valido = $derived(Number.isFinite(vSaldo) && vObiettivo >= 0 && vSoglia >= 0 && giorno >= 0 && giorno <= 31 && /^\d{4}-\d{2}-\d{2}$/.test(saldoData))

  async function salva() {
    occupato = true
    await esegui(() => salvaImpostazioni(impostazioniIn(app.dati!.impostazioni, {
      saldo_iniziale: vSaldo, saldo_iniziale_data: `${saldoData}T${saldoOra || '00:00'}`, giorno_stipendio: Math.round(giorno),
      categoria_stipendio: catStipendio, obiettivo_risparmio: vObiettivo, soglia_straordinaria: vSoglia,
      promemoria_revisione_giorni: Math.max(0, Math.round(promemoria)),
    })), () => 'Impostazioni salvate')
    occupato = false
  }
</script>

<h2 class="text-[15px] font-semibold">Generale</h2>
<p class="mt-0.5 text-[13px] text-muted">Da qui l’app calcola saldo e previsione.</p>

<div class="mt-5 flex flex-col gap-6">
  <fieldset>
    <legend class="mb-2 text-sm font-medium">Saldo di partenza</legend>
    <div class="grid grid-cols-3 gap-3">
      <label><span class="etichetta">Saldo del conto</span>
        <div class="relative"><input class="campo num pr-7" bind:value={saldo} inputmode="decimal" />
          <span class="absolute top-1/2 right-3 -translate-y-1/2 text-sm text-muted">€</span></div></label>
      <label><span class="etichetta">al giorno</span><input type="date" class="campo" bind:value={saldoData} /></label>
      <label><span class="etichetta">alle ore</span><input type="time" class="campo" bind:value={saldoOra} /></label>
    </div>
    <p class="aiuto">Il saldo che avevi in quel momento: da lì in poi l’app somma i movimenti registrati. Le revisioni lo correggono nel tempo.</p>
  </fieldset>

  <fieldset>
    <legend class="mb-2 text-sm font-medium">Stipendio e obiettivo</legend>
    <div class="grid grid-cols-2 gap-3">
      <label><span class="etichetta">Giorno dello stipendio</span>
        <select class="campo" bind:value={giorno}>
          <option value={0}>Automatico (dall’ultimo stipendio)</option>
          {#each Array.from({ length: 31 }, (_, i) => i + 1) as g (g)}<option value={g}>Il {g} del mese</option>{/each}
        </select></label>
      <label><span class="etichetta">Categoria dello stipendio</span>
        <select class="campo" bind:value={catStipendio}>
          {#each entrate as c (c.nome)}<option value={c.nome}>{c.nome}</option>{/each}
          {#if !entrate.some((c) => c.nome === catStipendio)}<option value={catStipendio}>{catStipendio}</option>{/if}
        </select></label>
      <label><span class="etichetta">Da mettere da parte ogni mese</span>
        <div class="relative"><input class="campo num pr-7" bind:value={obiettivo} inputmode="decimal" />
          <span class="absolute top-1/2 right-3 -translate-y-1/2 text-sm text-muted">€</span></div></label>
      <label><span class="etichetta">Spese straordinarie da</span>
        <div class="relative"><input class="campo num pr-7" bind:value={soglia} placeholder="nessuna" inputmode="decimal" />
          <span class="absolute top-1/2 right-3 -translate-y-1/2 text-sm text-muted">€</span></div></label>
    </div>
    <p class="aiuto">Le spese sopra la soglia sono «straordinarie»: la previsione non le usa per stimare quanto spendi di solito.</p>
  </fieldset>

  <fieldset>
    <legend class="mb-2 text-sm font-medium">Promemoria</legend>
    <label class="flex items-center gap-3 text-sm">Ricordami la revisione ogni
      <input type="number" min="0" max="365" class="campo num w-20! text-right" bind:value={promemoria} /> giorni
    </label>
    <p class="aiuto">In chat Telegram. 0 = mai.</p>
  </fieldset>

  <div class="flex justify-end border-t border-line pt-4">
    <button class="btn btn-primario" disabled={!valido || occupato} onclick={salva}>Salva</button>
  </div>
  <Versione />
</div>
