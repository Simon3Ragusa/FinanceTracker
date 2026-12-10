<script lang="ts">
  import { onMount } from 'svelte'
  import { ShieldCheck } from '@lucide/svelte'
  import { info, openLink } from '../../lib/api'
  import { t } from '../../lib/i18n.svelte'

  let url = $state('')
  onMount(async () => { try { url = (await info()).safety } catch { /* no link */ } })
</script>

{#if url}
  <div class="mt-6 flex items-center justify-between rounded-xl border border-line px-4 py-3">
    <div>
      <div class="flex items-center gap-2 text-sm"><ShieldCheck size={15} /> {t('safe.title')}</div>
      <div class="hint">{t('safe.hint')}</div>
    </div>
    <button class="btn btn-small" onclick={() => openLink(url)}>{t('safe.read')}</button>
  </div>
{/if}
