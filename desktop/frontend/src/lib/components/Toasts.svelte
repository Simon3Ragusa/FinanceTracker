<script lang="ts">
  import { CircleAlert, CircleCheck, Info, X } from '@lucide/svelte'
  import { closeToast, toasts } from '../state.svelte'
  import { t } from '../i18n.svelte'
</script>

<div class="pointer-events-none fixed right-5 bottom-5 z-50 flex w-[380px] flex-col gap-2">
  {#each toasts as n (n.id)}
    <div class="pointer-events-auto flex items-start gap-3 rounded-xl border border-line bg-surface px-4 py-3 text-sm shadow-xl"
      style="animation: enter .18s ease-out" role="status">
      {#if n.kind === 'error'}<CircleAlert size={18} class="mt-px shrink-0 text-neg" />
      {:else if n.kind === 'info'}<Info size={18} class="mt-px shrink-0 text-accent" />
      {:else}<CircleCheck size={18} class="mt-px shrink-0 text-pos" />{/if}
      <p class="flex-1 leading-snug whitespace-pre-line">{n.text}</p>
      <button class="shrink-0 text-muted hover:text-fg" onclick={() => closeToast(n.id)} aria-label={t('common.close')}><X size={15} /></button>
    </div>
  {/each}
</div>
