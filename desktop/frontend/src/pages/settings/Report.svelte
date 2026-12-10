<script lang="ts">
  import { onMount } from 'svelte'
  import { Bug, LoaderCircle, Send } from '@lucide/svelte'
  import { info, reportPreview, reportProblem } from '../../lib/api'
  import { notify } from '../../lib/state.svelte'
  import { t } from '../../lib/i18n.svelte'

  const MIN = 10, MAX = 2000
  let enabled = $state(false)
  let open = $state(false)
  let description = $state('')
  let technical = $state(true)
  let preview = $state('')
  let busy = $state(false)
  const length = $derived(description.trim().length)

  onMount(async () => { try { enabled = (await info()).reports } catch { /* off */ } })

  // the exact text that will leave the computer, always in sight before sending
  $effect(() => {
    const r = { description, technical }
    if (length < MIN || length > MAX) { preview = ''; return }
    reportPreview(r).then((p) => (preview = p)).catch(() => (preview = ''))
  })

  async function send() {
    busy = true
    try {
      await reportProblem({ description, technical })
      notify(t('rep.sent'))
      description = ''; open = false
    } catch (e) { notify((e as Error).message, 'error') }
    busy = false
  }
</script>

{#if enabled}
  <div class="mt-6 rounded-xl border border-line px-4 py-3">
    <div class="flex items-center justify-between">
      <div>
        <div class="flex items-center gap-2 text-sm"><Bug size={15} /> {t('rep.title')}</div>
        <div class="hint">{t('rep.hint')}</div>
      </div>
      {#if !open}<button class="btn btn-small" onclick={() => (open = true)}>{t('rep.open')}</button>{/if}
    </div>
    {#if open}
      <textarea class="field mt-3 h-28 resize-none text-[13px]" bind:value={description} maxlength={MAX}
        placeholder={t('rep.placeholder')}></textarea>
      <div class="mt-1 flex justify-between text-xs text-muted">
        <label class="flex items-center gap-2"><input type="checkbox" bind:checked={technical} /> {t('rep.technical')}</label>
        <span class="num">{length}/{MAX}</span>
      </div>
      <p class="mt-2 text-xs text-warn">{t('rep.public')}</p>
      {#if preview}
        <div class="mt-2 text-xs text-muted">{t('rep.preview')}</div>
        <pre class="mt-1 max-h-40 overflow-auto rounded-lg bg-surface-2 p-2 text-xs whitespace-pre-wrap">{preview}</pre>
      {/if}
      <div class="mt-3 flex justify-end gap-2">
        <button class="btn btn-text" disabled={busy} onclick={() => (open = false)}>{t('common.cancel')}</button>
        <button class="btn btn-primary" disabled={busy || length < MIN || length > MAX} onclick={send}>
          {#if busy}<LoaderCircle size={15} class="spin" />{:else}<Send size={15} />{/if} {t('rep.send')}
        </button>
      </div>
    {/if}
  </div>
{/if}
