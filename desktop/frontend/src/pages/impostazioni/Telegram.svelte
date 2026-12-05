<script lang="ts">
  import { onMount } from 'svelte'
  import { CircleCheck, LoaderCircle, LogOut, MessageCircle, Search } from '@lucide/svelte'
  import {
    inApp, salvaCredenzialiTelegram, salvaImpostazioni, telegramAccedi, telegramElencoChat, telegramEsci, telegramInviaCodice,
    telegramPassword, telegramScegliChat, telegramStato, type ChatTelegram, type StatoTelegram,
  } from '../../lib/api'
  import { impostazioniIn } from '../../lib/impostazioni'
  import { app, avvisa, esegui } from '../../lib/stato.svelte'
  import Interruttore from '../../lib/components/Interruttore.svelte'
  import ComandoRapido from './ComandoRapido.svelte'

  let stato = $state<StatoTelegram | null>(null)
  let occupato = $state(false)
  let cambiaCredenziali = $state(false)

  // accesso
  let apiId = $state('')
  let apiHash = $state('')
  let passo = $state<'telefono' | 'codice' | 'password'>('telefono')
  let telefono = $state('+39 ')
  let codice = $state('')
  let password = $state('')

  // chat
  let chats = $state<ChatTelegram[] | null>(null)
  let cerca = $state('')
  const filtrate = $derived((chats ?? []).filter((c) => c.nome.toLowerCase().includes(cerca.toLowerCase())))

  async function aggiorna() {
    try { stato = await telegramStato() } catch (e) { stato = { configurato: false, collegato: false, utente: '', chat: '', errore: (e as Error).message } }
  }
  onMount(aggiorna)

  async function passaggio(f: () => Promise<unknown>) {
    occupato = true
    try { await f() } catch (e) { avvisa((e as Error).message, 'errore') }
    occupato = false
  }

  const salvaCredenziali = () => passaggio(async () => {
    await salvaCredenzialiTelegram(apiId, apiHash)
    apiId = apiHash = ''; cambiaCredenziali = false
    await aggiorna()
  })
  const inviaCodice = () => passaggio(async () => { await telegramInviaCodice(telefono); passo = 'codice' })
  const accedi = () => passaggio(async () => {
    const serve2FA = await telegramAccedi(codice.replace(/\s/g, ''))
    if (serve2FA) passo = 'password'
    else { await aggiorna(); avvisa('Collegato a Telegram') }
  })
  const inviaPassword = () => passaggio(async () => { await telegramPassword(password); password = ''; await aggiorna(); avvisa('Collegato a Telegram') })
  const esci = () => passaggio(async () => { await telegramEsci(); passo = 'telefono'; codice = ''; chats = null; await aggiorna() })
  const caricaChat = () => passaggio(async () => { chats = await telegramElencoChat() })
  const scegli = (c: ChatTelegram) => passaggio(async () => {
    await telegramScegliChat(c.id); chats = null; await aggiorna(); avvisa(`Chat scelta: ${c.nome}`)
  })

  // interruttori: salvati subito
  const s = $derived(app.dati!.impostazioni)
  function imposta(chiave: 'segna_esportati' | 'log_in_chat' | 'comandi_chat' | 'report_mensile', v: boolean) {
    esegui(() => salvaImpostazioni(impostazioniIn(app.dati!.impostazioni, { [chiave]: v })))
  }
</script>

{#snippet interruttore(chiave: 'segna_esportati' | 'log_in_chat' | 'comandi_chat' | 'report_mensile', etichetta: string, descrizione: string)}
  <label class="flex cursor-pointer items-start justify-between gap-4 py-2.5">
    <span><span class="block text-sm">{etichetta}</span><span class="aiuto block">{descrizione}</span></span>
    <button type="button" role="switch" aria-checked={s[chiave]} aria-label={etichetta} class="interruttore mt-0.5"
      onclick={() => imposta(chiave, !s[chiave])}></button>
  </label>
{/snippet}

<h2 class="text-[15px] font-semibold">Telegram</h2>
<p class="mt-0.5 text-[13px] text-muted">Scrivi le spese in una chat («cibo 12,50 pizza») e l’app le importa.</p>

{#if !inApp()}
  <p class="mt-6 text-sm text-muted">Disponibile solo nell’app.</p>
{:else if !stato}
  <div class="mt-8 flex items-center gap-2 text-sm text-muted"><LoaderCircle size={16} class="gira" /> Controllo il collegamento…</div>
{:else}
  {#if stato.errore}
    <p class="mt-4 rounded-xl bg-neg-soft px-3.5 py-2.5 text-[13px] text-neg">{stato.errore}</p>
  {/if}

  {#if !stato.configurato || cambiaCredenziali}
    <!-- 1. credenziali dell'app Telegram -->
    <div class="mt-5 rounded-xl border border-line p-4">
      <div class="text-sm font-medium">1 · Chiavi di accesso</div>
      <ol class="mt-2 list-decimal space-y-0.5 pl-5 text-[13px] text-fg-2">
        <li>Apri <span class="font-medium">my.telegram.org</span> e accedi col tuo numero.</li>
        <li>Vai su «API development tools» e crea un’app (nome e descrizione a piacere).</li>
        <li>Copia qui «App api_id» e «App api_hash».</li>
      </ol>
      <div class="mt-3 grid grid-cols-[1fr_2fr] gap-3">
        <label><span class="etichetta">api_id</span><input class="campo num" bind:value={apiId} inputmode="numeric" /></label>
        <label><span class="etichetta">api_hash</span><input class="campo font-mono text-[13px]" bind:value={apiHash} /></label>
      </div>
      <p class="aiuto">Restano solo su questo computer, nel file delle impostazioni.</p>
      <div class="mt-3 flex justify-end gap-2">
        {#if cambiaCredenziali}<button class="btn btn-testo" onclick={() => (cambiaCredenziali = false)}>Annulla</button>{/if}
        <button class="btn btn-primario" disabled={!apiId.trim() || !apiHash.trim() || occupato} onclick={salvaCredenziali}>Salva</button>
      </div>
    </div>
  {:else if !stato.collegato}
    <!-- 2. accesso con il numero di telefono -->
    <div class="mt-5 rounded-xl border border-line p-4">
      <div class="text-sm font-medium">2 · Accedi al tuo account</div>
      {#if passo === 'telefono'}
        <p class="mt-1 text-[13px] text-fg-2">Telegram ti manderà un codice nell’app.</p>
        <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); inviaCodice() }}>
          <input class="campo num w-56!" bind:value={telefono} placeholder="+39 333 1234567" inputmode="tel" />
          <button class="btn btn-primario" disabled={telefono.replace(/\D/g, '').length < 8 || occupato}>
            {#if occupato}<LoaderCircle size={15} class="gira" />{/if} Invia codice
          </button>
        </form>
      {:else if passo === 'codice'}
        <p class="mt-1 text-[13px] text-fg-2">Scrivi il codice che hai ricevuto su Telegram.</p>
        <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); accedi() }}>
          <!-- svelte-ignore a11y_autofocus -->
          <input class="campo num w-40! tracking-[.3em]" bind:value={codice} placeholder="12345" inputmode="numeric" autofocus />
          <button class="btn btn-primario" disabled={codice.replace(/\D/g, '').length < 5 || occupato}>Accedi</button>
          <button type="button" class="btn btn-testo" onclick={() => (passo = 'telefono')}>Cambia numero</button>
        </form>
      {:else}
        <p class="mt-1 text-[13px] text-fg-2">Hai la verifica in due passaggi: scrivi la password di Telegram.</p>
        <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); inviaPassword() }}>
          <!-- svelte-ignore a11y_autofocus -->
          <input type="password" class="campo w-64!" bind:value={password} autofocus />
          <button class="btn btn-primario" disabled={!password || occupato}>Accedi</button>
        </form>
      {/if}
    </div>
    <button class="mt-2 text-xs text-muted hover:underline" onclick={() => (cambiaCredenziali = true)}>Cambia api_id / api_hash</button>
  {:else}
    <!-- 3. collegato: chat e automazioni -->
    <div class="mt-5 flex items-center gap-3 rounded-xl border border-line p-4">
      <CircleCheck size={20} class="text-pos" />
      <div class="flex-1">
        <div class="text-sm font-medium">Collegato come {stato.utente}</div>
        <div class="text-xs text-muted">{stato.chat ? `Chat delle spese: ${stato.chat}` : 'Scegli la chat in cui scrivi le spese'}</div>
      </div>
      <button class="btn btn-piccolo" disabled={occupato} onclick={caricaChat}><MessageCircle size={14} /> {stato.chat ? 'Cambia chat' : 'Scegli chat'}</button>
      <button class="btn btn-pericolo btn-piccolo" disabled={occupato} onclick={esci}><LogOut size={14} /> Esci</button>
    </div>

    {#if chats}
      <div class="mt-3 rounded-xl border border-line">
        <label class="flex items-center gap-2 border-b border-line px-3 py-2">
          <Search size={15} class="text-muted" />
          <input class="flex-1 bg-transparent text-sm outline-none" bind:value={cerca} placeholder="Cerca una chat" />
          <button class="text-xs text-muted hover:text-fg" onclick={() => (chats = null)}>Chiudi</button>
        </label>
        <div class="max-h-64 overflow-y-auto p-1">
          {#each filtrate as c (c.id)}
            <button class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-sm hover:bg-surface-2" onclick={() => scegli(c)}>
              <span class="truncate">{c.nome}</span><span class="text-xs text-muted">{c.tipo}</span>
            </button>
          {:else}<p class="py-4 text-center text-sm text-muted">Nessuna chat</p>{/each}
        </div>
      </div>
      <p class="aiuto">Consiglio: un gruppo o canale solo tuo, oppure «Messaggi salvati».</p>
    {/if}

    <div class="mt-5 divide-y divide-line">
      {@render interruttore('segna_esportati', 'Segna i messaggi esportati', 'Aggiunge ✅ ai messaggi salvati e ❌ a quelli scartati.')}
      {@render interruttore('log_in_chat', 'Riepilogo in chat dopo ogni export', 'Un messaggio 📒 con quanti movimenti sono stati salvati.')}
      {@render interruttore('comandi_chat', 'Rispondi ai comandi in chat', 'Scrivi /saldo, /budget, /previsione, /mese, /aiuto e l’app risponde (mentre è aperta).')}
      {@render interruttore('report_mensile', 'Report a inizio mese', 'Il riepilogo del mese appena chiuso, il primo giorno del mese.')}
    </div>
    <ComandoRapido chat={stato.chat} onchat={aggiorna} />
    <button class="mt-3 text-xs text-muted hover:underline" onclick={() => (cambiaCredenziali = true)}>Cambia api_id / api_hash</button>
  {/if}
{/if}
