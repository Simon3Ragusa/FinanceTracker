<script lang="ts">
  import type { Snippet } from 'svelte'
  import { X } from '@lucide/svelte'

  let { titolo, sottotitolo = '', larghezza = 520, onclose, children, piede }: {
    titolo: string; sottotitolo?: string; larghezza?: number; onclose: () => void
    children: Snippet; piede?: Snippet
  } = $props()

  function tasto(e: KeyboardEvent) {
    if (e.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={tasto} />

<div class="fixed inset-0 z-40 flex items-center justify-center bg-black/35 p-6 backdrop-blur-[2px]"
  style="animation: sfuma .15s ease-out" role="presentation"
  onmousedown={(e) => e.target === e.currentTarget && onclose()}>
  <div class="flex max-h-full w-full flex-col overflow-hidden rounded-2xl border border-line bg-surface shadow-2xl"
    style="max-width:{larghezza}px; animation: entra .18s ease-out" role="dialog" aria-modal="true" aria-label={titolo}>
    <header class="flex items-start justify-between gap-4 border-b border-line px-6 pt-5 pb-4">
      <div>
        <h2 class="text-[17px] font-semibold tracking-tight">{titolo}</h2>
        {#if sottotitolo}<p class="mt-0.5 text-[13px] text-muted">{sottotitolo}</p>{/if}
      </div>
      <button class="-mr-2 rounded-lg p-1.5 text-muted transition hover:bg-surface-2 hover:text-fg" onclick={onclose} aria-label="Chiudi">
        <X size={18} />
      </button>
    </header>
    <div class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
      {@render children()}
    </div>
    {#if piede}
      <footer class="flex items-center justify-end gap-2 border-t border-line bg-bg/40 px-6 py-3.5">
        {@render piede()}
      </footer>
    {/if}
  </div>
</div>
