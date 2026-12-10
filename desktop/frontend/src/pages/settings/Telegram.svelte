<script lang="ts">
  import { onMount } from 'svelte'
  import { CircleCheck, LoaderCircle, LogOut, MessageCircle, Search, ShieldAlert } from '@lucide/svelte'
  import {
    inApp, saveTelegramCredentials, saveSettings, telegramSignIn, telegramChats, telegramLogOut, telegramSendCode,
    telegramPassword, telegramChooseChat, telegramStatus, type TelegramChat, type TelegramStatus,
  } from '../../lib/api'
  import { settingsIn } from '../../lib/settings'
  import { app, notify, run } from '../../lib/state.svelte'
  import { i18n, t, type Key } from '../../lib/i18n.svelte'
  import Shortcut from './Shortcut.svelte'

  let status = $state<TelegramStatus | null>(null)
  let busy = $state(false)
  let changeCredentials = $state(false)

  // sign in
  let apiId = $state('')
  let apiHash = $state('')
  let step = $state<'phone' | 'code' | 'password'>('phone')
  let phone = $state(i18n.lang === 'it' ? '+39 ' : '+')
  let code = $state('')
  let password = $state('')

  // chats
  let chats = $state<TelegramChat[] | null>(null)
  let search = $state('')
  const filtered = $derived((chats ?? []).filter((c) => c.name.toLowerCase().includes(search.toLowerCase())))

  async function refresh() {
    try { status = await telegramStatus() } catch (e) { status = { configured: false, connected: false, user: '', chat: '', error: (e as Error).message } }
  }
  onMount(refresh)

  async function action(f: () => Promise<unknown>) {
    busy = true
    try { await f() } catch (e) { notify((e as Error).message, 'error') }
    busy = false
  }

  const saveCredentials = () => action(async () => {
    await saveTelegramCredentials(apiId, apiHash)
    apiId = apiHash = ''; changeCredentials = false
    await refresh()
  })
  const sendCode = () => action(async () => { await telegramSendCode(phone); step = 'code' })
  const signIn = () => action(async () => {
    const needs2FA = await telegramSignIn(code.replace(/\s/g, ''))
    if (needs2FA) step = 'password'
    else { await refresh(); notify(t('tg.connected')) }
  })
  const sendPassword = () => action(async () => { await telegramPassword(password); password = ''; await refresh(); notify(t('tg.connected')) })
  const logOut = () => action(async () => { await telegramLogOut(); step = 'phone'; code = ''; chats = null; await refresh() })
  const loadChats = () => action(async () => { chats = await telegramChats() })
  const choose = (c: TelegramChat) => action(async () => {
    await telegramChooseChat(c.id); chats = null; await refresh(); notify(t('tg.chat_chosen', c.name))
  })

  // switches: saved at once
  type Flag = 'mark_exported' | 'log_in_chat' | 'chat_commands' | 'monthly_report'
  const s = $derived(app.data!.settings)
  function set(key: Flag, v: boolean) {
    run(() => saveSettings(settingsIn(app.data!.settings, { [key]: v })))
  }
  const chatTypes: Record<TelegramChat['type'], Key> = { user: 'tg.type_user', saved: 'tg.type_saved', group: 'tg.type_group', channel: 'tg.type_channel' }
</script>

{#snippet toggle(key: Flag, label: string, description: string)}
  <label class="flex cursor-pointer items-start justify-between gap-4 py-2.5">
    <span><span class="block text-sm">{label}</span><span class="hint block">{description}</span></span>
    <button type="button" role="switch" aria-checked={s[key]} aria-label={label} class="switch mt-0.5"
      onclick={() => set(key, !s[key])}></button>
  </label>
{/snippet}

<h2 class="text-[15px] font-semibold">Telegram</h2>
<p class="mt-0.5 text-[13px] text-muted">{t('tg.subtitle')}</p>

{#if !inApp()}
  <p class="mt-6 text-sm text-muted">{t('tg.app_only')}</p>
{:else if !status}
  <div class="mt-8 flex items-center gap-2 text-sm text-muted"><LoaderCircle size={16} class="spin" /> {t('tg.checking')}</div>
{:else}
  {#if status.error}
    <p class="mt-4 rounded-xl bg-neg-soft px-3.5 py-2.5 text-[13px] text-neg">{status.error}</p>
  {/if}

  {#if !status.configured || changeCredentials}
    <!-- 1. credentials of the Telegram app -->
    <div class="mt-5 rounded-xl border border-line p-4">
      <div class="text-sm font-medium">{t('tg.step1')}</div>
      <ol class="mt-2 list-decimal space-y-0.5 pl-5 text-[13px] text-fg-2">
        <li>{t('tg.step1_a')}</li>
        <li>{t('tg.step1_b')}</li>
        <li>{t('tg.step1_c')}</li>
      </ol>
      <div class="mt-3 grid grid-cols-[1fr_2fr] gap-3">
        <label><span class="label">api_id</span><input class="field num" bind:value={apiId} inputmode="numeric" /></label>
        <label><span class="label">api_hash</span><input class="field font-mono text-[13px]" bind:value={apiHash} /></label>
      </div>
      <p class="hint">{t('tg.local_only')}</p>
      <div class="mt-3 flex justify-end gap-2">
        {#if changeCredentials}<button class="btn btn-text" onclick={() => (changeCredentials = false)}>{t('common.cancel')}</button>{/if}
        <button class="btn btn-primary" disabled={!apiId.trim() || !apiHash.trim() || busy} onclick={saveCredentials}>{t('common.save')}</button>
      </div>
    </div>
  {:else if !status.connected}
    <!-- 2. sign in with the phone number -->
    <div class="mt-5 rounded-xl border border-line p-4">
      <div class="text-sm font-medium">{t('tg.step2')}</div>
      {#if step === 'phone'}
        <p class="mt-1 text-[13px] text-fg-2">{t('tg.code_will_arrive')}</p>
        <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); sendCode() }}>
          <input class="field num w-56!" bind:value={phone} placeholder={t('tg.phone_example')} inputmode="tel" />
          <button class="btn btn-primary" disabled={phone.replace(/\D/g, '').length < 8 || busy}>
            {#if busy}<LoaderCircle size={15} class="spin" />{/if} {t('tg.send_code')}
          </button>
        </form>
      {:else if step === 'code'}
        <p class="mt-1 text-[13px] text-fg-2">{t('tg.write_code')}</p>
        <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); signIn() }}>
          <!-- svelte-ignore a11y_autofocus -->
          <input class="field num w-40! tracking-[.3em]" bind:value={code} placeholder="12345" inputmode="numeric" autofocus />
          <button class="btn btn-primary" disabled={code.replace(/\D/g, '').length < 5 || busy}>{t('tg.sign_in')}</button>
          <button type="button" class="btn btn-text" onclick={() => (step = 'phone')}>{t('tg.change_number')}</button>
        </form>
        <p class="mt-2 flex items-start gap-1.5 text-xs text-warn"><ShieldAlert size={14} class="mt-px shrink-0" /> {t('tg.code_secret')}</p>
      {:else}
        <p class="mt-1 text-[13px] text-fg-2">{t('tg.two_step')}</p>
        <form class="mt-3 flex gap-2" onsubmit={(e) => { e.preventDefault(); sendPassword() }}>
          <!-- svelte-ignore a11y_autofocus -->
          <input type="password" class="field w-64!" bind:value={password} autofocus />
          <button class="btn btn-primary" disabled={!password || busy}>{t('tg.sign_in')}</button>
        </form>
      {/if}
    </div>
    <button class="mt-2 text-xs text-muted hover:underline" onclick={() => (changeCredentials = true)}>{t('tg.change_credentials')}</button>
  {:else}
    <!-- 3. connected: chat and automations -->
    <div class="mt-5 flex items-center gap-3 rounded-xl border border-line p-4">
      <CircleCheck size={20} class="text-pos" />
      <div class="flex-1">
        <div class="text-sm font-medium">{t('tg.connected_as', status.user)}</div>
        <div class="text-xs text-muted">{status.chat ? t('tg.expenses_chat', status.chat) : t('tg.choose_chat_hint')}</div>
      </div>
      <button class="btn btn-small" disabled={busy} onclick={loadChats}><MessageCircle size={14} /> {status.chat ? t('tg.change_chat') : t('tg.choose_chat')}</button>
      <button class="btn btn-danger btn-small" disabled={busy} onclick={logOut}><LogOut size={14} /> {t('tg.log_out')}</button>
    </div>

    {#if chats}
      <div class="mt-3 rounded-xl border border-line">
        <label class="flex items-center gap-2 border-b border-line px-3 py-2">
          <Search size={15} class="text-muted" />
          <input class="flex-1 bg-transparent text-sm outline-none" bind:value={search} placeholder={t('tg.search_chat')} />
          <button class="text-xs text-muted hover:text-fg" onclick={() => (chats = null)}>{t('common.close')}</button>
        </label>
        <div class="max-h-64 overflow-y-auto p-1">
          {#each filtered as c (c.id)}
            <button class="flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-sm hover:bg-surface-2" onclick={() => choose(c)}>
              <span class="truncate">{c.name}</span><span class="text-xs text-muted">{t(chatTypes[c.type])}</span>
            </button>
          {:else}<p class="py-4 text-center text-sm text-muted">{t('tg.no_chats')}</p>{/each}
        </div>
      </div>
      <p class="hint">{t('tg.chat_advice')}</p>
    {/if}

    <div class="mt-5 divide-y divide-line">
      {@render toggle('mark_exported', t('tg.mark'), t('tg.mark_hint'))}
      {@render toggle('log_in_chat', t('tg.log'), t('tg.log_hint'))}
      {@render toggle('chat_commands', t('tg.commands'), t('tg.commands_hint'))}
      {@render toggle('monthly_report', t('tg.report'), t('tg.report_hint'))}
    </div>
    <Shortcut chat={status.chat} onchat={refresh} />
    <button class="mt-3 text-xs text-muted hover:underline" onclick={() => (changeCredentials = true)}>{t('tg.change_credentials')}</button>
  {/if}
{/if}
