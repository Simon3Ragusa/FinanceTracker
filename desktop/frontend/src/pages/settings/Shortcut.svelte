<script lang="ts">
  import { onMount } from 'svelte'
  import { LoaderCircle, ShieldAlert, Smartphone, Unlink } from '@lucide/svelte'
  import { openLink, shortcut, configureShortcut, disconnectShortcut, type Shortcut } from '../../lib/api'
  import { notify } from '../../lib/state.svelte'
  import { t } from '../../lib/i18n.svelte'

  let { chat, onchat }: { chat: string; onchat: () => void } = $props()

  let sc = $state<Shortcut | null>(null)
  let token = $state('')
  let newChannel = $state(true)
  let busy = $state(false)
  // the current chat works only if it is a group or a channel (not Saved Messages nor a private chat)
  const usableChat = $derived(chat !== '' && chat !== 'Messaggi salvati' && chat !== 'Saved Messages')

  onMount(async () => { try { sc = await shortcut() } catch (e) { notify((e as Error).message, 'error') } })

  async function connect() {
    busy = true
    try {
      sc = await configureShortcut(token, newChannel || !usableChat)
      token = ''
      notify(t('sc.connected'))
      onchat()
    } catch (e) { notify((e as Error).message, 'error') }
    busy = false
  }
  async function disconnect() {
    busy = true
    try { await disconnectShortcut(); sc = await shortcut() } catch (e) { notify((e as Error).message, 'error') }
    busy = false
  }
</script>

<div class="mt-6 rounded-xl border border-line p-4">
  <div class="flex items-center gap-2 text-sm font-medium"><Smartphone size={16} /> {t('sc.title')}</div>
  <p class="mt-1 text-[13px] text-fg-2">{t('sc.subtitle')}</p>

  {#if !sc}
    <div class="mt-3 flex items-center gap-2 text-sm text-muted"><LoaderCircle size={15} class="spin" /> …</div>
  {:else if !sc.configured}
    <ol class="mt-3 list-decimal space-y-1 pl-5 text-[13px] text-fg-2">
      <li>{t('sc.step1_a')} <span class="font-medium">@BotFather</span>, {t('sc.step1_b')} <span class="font-mono">/newbot</span> {t('sc.step1_c')}</li>
      <li>{t('sc.step2_a')} <span class="font-mono">123456789:AAH…</span>{t('sc.step2_b')}</li>
    </ol>
    <input class="field mt-3 font-mono text-[13px]" bind:value={token} placeholder={t('sc.token')} autocomplete="off" spellcheck="false" />
    <div class="mt-3 space-y-1.5 text-[13px]">
      <label class="flex items-center gap-2"><input type="radio" bind:group={newChannel} value={true} />
        {t('sc.new_channel')} <span class="text-muted">{t('sc.recommended')}</span></label>
      <label class="flex items-center gap-2 {usableChat ? '' : 'opacity-50'}"><input type="radio" bind:group={newChannel} value={false} disabled={!usableChat} />
        {usableChat ? t('sc.use_chat', chat) : t('sc.use_chat_no')}</label>
    </div>
    <div class="mt-3 flex justify-end">
      <button class="btn btn-primary" disabled={token.trim().length < 20 || busy} onclick={connect}>
        {#if busy}<LoaderCircle size={15} class="spin" />{/if} {t('sc.connect')}
      </button>
    </div>
  {:else}
    <div class="mt-3">
      <div class="text-[13px] text-fg-2">
        <div>Bot: <span class="font-medium text-fg">@{sc.bot}</span></div>
        <p class="mt-2 flex items-start gap-1.5 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('sc.secret')}</p>
        <p class="mt-2">{t('sc.manual')} <button class="text-accent hover:underline" onclick={() => openLink(sc!.guide)}>{t('sc.guide')}</button>.</p>
        <button class="btn btn-small mt-3" disabled={busy} onclick={disconnect}><Unlink size={14} /> {t('sc.disconnect')}</button>
      </div>
    </div>
  {/if}
</div>
