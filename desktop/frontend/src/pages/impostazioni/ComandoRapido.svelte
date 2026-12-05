<script lang="ts">
  import { onMount } from 'svelte'
  import { Eye, LoaderCircle, Smartphone, Unlink } from '@lucide/svelte'
  import { apriLink, comandoRapido, configuraComandoRapido, scollegaComandoRapido, type ComandoRapido } from '../../lib/api'
  import { avvisa } from '../../lib/stato.svelte'

  let { chat, onchat }: { chat: string; onchat: () => void } = $props()

  let cr = $state<ComandoRapido | null>(null)
  let token = $state('')
  let nuovoCanale = $state(true)
  let mostra = $state(false)
  let occupato = $state(false)
  // la chat attuale va bene solo se è un gruppo o canale (non i Messaggi salvati né una chat privata)
  const chatUsabile = $derived(chat !== '' && chat !== 'Messaggi salvati')

  onMount(async () => { try { cr = await comandoRapido() } catch (e) { avvisa((e as Error).message, 'errore') } })

  async function collega() {
    occupato = true
    try {
      cr = await configuraComandoRapido(token, nuovoCanale || !chatUsabile)
      token = ''; mostra = true
      avvisa('Bot collegato: ha scritto un messaggio di prova nella chat')
      onchat()
    } catch (e) { avvisa((e as Error).message, 'errore') }
    occupato = false
  }
  async function scollega() {
    occupato = true
    try { await scollegaComandoRapido(); cr = await comandoRapido(); mostra = false } catch (e) { avvisa((e as Error).message, 'errore') }
    occupato = false
  }
</script>

<div class="mt-6 rounded-xl border border-line p-4">
  <div class="flex items-center gap-2 text-sm font-medium"><Smartphone size={16} /> Comando rapido per iPhone</div>
  <p class="mt-1 text-[13px] text-fg-2">Aggiungi una spesa in tre tocchi: categoria, importo, note. La manda un tuo bot nella chat delle spese.</p>

  {#if !cr}
    <div class="mt-3 flex items-center gap-2 text-sm text-muted"><LoaderCircle size={15} class="gira" /> …</div>
  {:else if !cr.configurato}
    <ol class="mt-3 list-decimal space-y-1 pl-5 text-[13px] text-fg-2">
      <li>In Telegram apri <span class="font-medium">@BotFather</span>, scrivi <span class="font-mono">/newbot</span> e scegli nome e username (deve finire con «bot»).</li>
      <li>BotFather ti risponde con il <span class="font-medium">token</span> (tipo <span class="font-mono">123456789:AAH…</span>): copialo qui.</li>
    </ol>
    <input class="campo mt-3 font-mono text-[13px]" bind:value={token} placeholder="Token di BotFather" autocomplete="off" spellcheck="false" />
    <div class="mt-3 space-y-1.5 text-[13px]">
      <label class="flex items-center gap-2"><input type="radio" bind:group={nuovoCanale} value={true} />
        Crea un canale nuovo «Spese FinanceTracker» e usalo per le spese <span class="text-muted">(consigliato)</span></label>
      <label class="flex items-center gap-2 {chatUsabile ? '' : 'opacity-50'}"><input type="radio" bind:group={nuovoCanale} value={false} disabled={!chatUsabile} />
        Usa la chat attuale{chatUsabile ? `: ${chat}` : ' (serve un gruppo o un canale)'}</label>
    </div>
    <div class="mt-3 flex justify-end">
      <button class="btn btn-primario" disabled={token.trim().length < 20 || occupato} onclick={collega}>
        {#if occupato}<LoaderCircle size={15} class="gira" />{/if} Collega il bot
      </button>
    </div>
  {:else}
    <div class="mt-3 flex gap-5">
      <div class="relative size-44 shrink-0 overflow-hidden rounded-xl border border-line bg-white">
        <img src={cr.qr} alt="Codice QR per il comando rapido" class="size-full {mostra ? '' : 'blur-md'}" />
        {#if !mostra}
          <button class="absolute inset-0 flex items-center justify-center gap-1.5 text-sm font-medium text-black" onclick={() => (mostra = true)}>
            <Eye size={16} /> Mostra
          </button>
        {/if}
      </div>
      <div class="text-[13px] text-fg-2">
        <div>Bot: <span class="font-medium text-fg">@{cr.bot}</span></div>
        <ol class="mt-2 list-decimal space-y-1 pl-5">
          <li>Sull’iPhone aggiungi il comando rapido «FinanceTracker» dalla <button class="text-accent hover:underline" onclick={() => apriLink(cr!.guida)}>guida</button>.</li>
          <li>Aprilo: la prima volta inquadra questo codice.</li>
          <li>Se cambi le categorie, nel comando scegli «↻ Aggiorna configurazione» e inquadralo di nuovo.</li>
        </ol>
        <p class="mt-2 text-xs text-warn">Il codice contiene la chiave del tuo bot: non mandarlo e non mostrarlo ad altri.</p>
        <button class="btn btn-piccolo mt-3" disabled={occupato} onclick={scollega}><Unlink size={14} /> Scollega il bot</button>
      </div>
    </div>
  {/if}
</div>
