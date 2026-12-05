<script lang="ts">
  import { LoaderCircle } from '@lucide/svelte'
  import { update, openLink, waitForRestart, mode, restart } from '../lib/api'
  import { app, notify, ui } from '../lib/state.svelte'
  import { t } from '../lib/i18n.svelte'
  import Modal from '../lib/components/Modal.svelte'

  const up = app.update!
  let phase = $state<'ready' | 'downloading' | 'restarting'>('ready')
  const close = () => { if (phase === 'ready') ui.dialog = null }

  async function start() {
    phase = 'downloading'
    try {
      const version = await update()
      phase = 'restarting'
      await restart()
      // the window closes and opens again by itself; in the browser the page reloads when the server is back
      if (mode() === 'web') await waitForRestart(version)
    } catch (e) {
      phase = 'ready'
      notify((e as Error).message, 'error')
    }
  }
</script>

<Modal title={t('up.title')} subtitle={t('up.subtitle', up.latest, up.current)} onclose={close}>
  {#if up.notes.trim()}
    <div class="text-[13px] font-medium">{t('up.news')}</div>
    <p class="mt-1 max-h-64 overflow-y-auto whitespace-pre-wrap text-[13px] text-fg-2">{up.notes.trim()}</p>
  {/if}
  {#if !up.supported}
    <p class="mt-4 text-[13px] text-fg-2">{t('up.not_supported')}</p>
  {:else}
    <p class="mt-4 text-[13px] text-muted">{t('up.safe')}</p>
  {/if}

  {#snippet footer()}
    {#if !up.supported}
      <button class="btn" onclick={() => openLink(up.page)}>{t('up.page')}</button>
      <button class="btn btn-primary" onclick={close}>Ok</button>
    {:else if phase === 'ready'}
      <button class="btn btn-text" onclick={close}>{t('wz.later')}</button>
      <button class="btn btn-primary" onclick={start}>{t('up.update')}</button>
    {:else}
      <span class="flex items-center gap-2 text-sm text-muted">
        <LoaderCircle size={16} class="spin" /> {phase === 'downloading' ? t('up.downloading') : t('up.restarting')}
      </span>
    {/if}
  {/snippet}
</Modal>
