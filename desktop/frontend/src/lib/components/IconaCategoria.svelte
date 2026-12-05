<script lang="ts">
  import { iconaCategoria } from '../categorie'

  let { nome, colore, dim = 36 }: { nome: string; colore: string; dim?: number } = $props()
  const Icona = $derived(iconaCategoria(nome))
</script>

<span
  class="inline-flex shrink-0 items-center justify-center rounded-xl"
  style="width:{dim}px;height:{dim}px;background:color-mix(in srgb, {colore} 14%, transparent);color:{colore}"
>
  <Icona size={Math.round(dim * 0.48)} strokeWidth={2} />
</span>
