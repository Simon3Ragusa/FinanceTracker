<script lang="ts">
  import type { Snippet } from 'svelte'
  import { X } from '@lucide/svelte'
  import { t } from '../i18n.svelte'

  let { title, subtitle = '', width = 520, onclose, children, footer }: {
    title: string; subtitle?: string; width?: number; onclose: () => void
    children: Snippet; footer?: Snippet
  } = $props()

  function key(e: KeyboardEvent) {
    if (e.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={key} />

<div class="fixed inset-0 z-40 flex items-center justify-center bg-black/35 p-6 backdrop-blur-[2px]"
  style="animation: fade .15s ease-out" role="presentation"
  onmousedown={(e) => e.target === e.currentTarget && onclose()}>
  <div class="flex max-h-full w-full flex-col overflow-hidden rounded-2xl border border-line bg-surface shadow-2xl"
    style="max-width:{width}px; animation: enter .18s ease-out" role="dialog" aria-modal="true" aria-label={title}>
    <header class="flex items-start justify-between gap-4 border-b border-line px-6 pt-5 pb-4">
      <div>
        <h2 class="text-[17px] font-semibold tracking-tight">{title}</h2>
        {#if subtitle}<p class="mt-0.5 text-[13px] text-muted">{subtitle}</p>{/if}
      </div>
      <button class="-mr-2 rounded-lg p-1.5 text-muted transition hover:bg-surface-2 hover:text-fg" onclick={onclose} aria-label={t('common.close')}>
        <X size={18} />
      </button>
    </header>
    <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
      {@render children()}
    </div>
    {#if footer}
      <footer class="flex items-center justify-end gap-2 border-t border-line bg-bg/40 px-6 py-3.5">
        {@render footer()}
      </footer>
    {/if}
  </div>
</div>
