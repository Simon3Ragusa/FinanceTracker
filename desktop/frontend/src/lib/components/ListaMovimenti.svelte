<script lang="ts">
  import type { Movimento } from '../tipi'
  import { coloreCategoria } from '../categorie'
  import { euro, giornoCompleto, maiuscola, ora } from '../formato'
  import IconaCategoria from './IconaCategoria.svelte'

  let { movimenti, colori, vuoto = 'Nessun movimento', onscegli }: {
    movimenti: Movimento[]; colori: Map<string, string>; vuoto?: string; onscegli?: (m: Movimento) => void
  } = $props()

  // raggruppati per giorno, dal più recente
  const giorni = $derived.by(() => {
    const g = new Map<string, Movimento[]>()
    for (const m of [...movimenti].sort((a, b) => b.data.localeCompare(a.data))) {
      const k = m.data.slice(0, 10)
      g.set(k, [...(g.get(k) ?? []), m])
    }
    return [...g.entries()].map(([giorno, movs]) => ({
      giorno, movs, netto: movs.reduce((s, m) => s + (m.tipo === 'Spesa' ? -m.importo : m.importo), 0),
    }))
  })
</script>

{#if giorni.length === 0}
  <p class="py-10 text-center text-sm text-muted">{vuoto}</p>
{:else}
  <div class="flex flex-col">
    {#each giorni as g (g.giorno)}
      <div class="sticky top-0 z-[1] flex items-baseline justify-between bg-surface/95 px-1 pt-4 pb-2 backdrop-blur">
        <span class="text-xs font-medium text-muted">{maiuscola(giornoCompleto(g.giorno))}</span>
        <span class="num text-xs text-muted">{euro(g.netto, true)}</span>
      </div>
      {#each g.movs as m (m.rif)}
        <svelte:element this={onscegli ? 'button' : 'div'} role={onscegli ? undefined : 'listitem'}
          class="group flex w-full items-center gap-3 rounded-xl px-1 py-2 text-left transition hover:bg-surface-2"
          onclick={() => onscegli?.(m)}>
          <IconaCategoria nome={m.categoria}
            colore={m.tipo === 'Guadagno' ? 'var(--pos)' : coloreCategoria(colori, m.categoria)} />
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="truncate text-sm font-medium">{maiuscola(m.note || m.categoria)}</span>
              {#if m.fonte !== 'Telegram'}
                <span class="rounded-md bg-surface-2 px-1.5 py-px text-[11px] text-muted group-hover:bg-surface">{m.fonte}</span>
              {/if}
            </div>
            <div class="text-xs text-muted">{m.categoria}{ora(m.data) !== '00:00' ? ` · ${ora(m.data)}` : ''}</div>
          </div>
          <span class="num text-sm font-medium {m.tipo === 'Guadagno' ? 'text-pos' : ''}">
            {euro(m.tipo === 'Spesa' ? -m.importo : m.importo, true)}
          </span>
        </svelte:element>
      {/each}
    {/each}
  </div>
{/if}
