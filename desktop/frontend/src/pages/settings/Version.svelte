<script lang="ts">
  import { onMount } from 'svelte'
  import { LoaderCircle } from '@lucide/svelte'
  import { checkUpdate, inApp, info } from '../../lib/api'
  import { app, notify, ui } from '../../lib/state.svelte'
  import { t } from '../../lib/i18n.svelte'

  let version = $state('')
  let busy = $state(false)
  onMount(async () => { try { version = (await info()).version } catch { /* nothing */ } })

  async function check() {
    busy = true
    try {
      app.update = await checkUpdate()
      if (app.update.available) ui.dialog = { kind: 'update' }
      else notify(app.update.supported ? t('ver.latest') : t('ver.published', app.update.latest))
    } catch (e) { notify((e as Error).message, 'error') }
    busy = false
  }
</script>

<div class="mt-6 flex items-center justify-between rounded-xl border border-line px-4 py-3">
  <div>
    <div class="text-sm">FinanceTracker {version}</div>
    <div class="hint">{t('ver.hint')}</div>
  </div>
  <button class="btn btn-small" disabled={!inApp() || busy} onclick={check}>
    {#if busy}<LoaderCircle size={14} class="spin" />{/if} {t('ver.check')}
  </button>
</div>
