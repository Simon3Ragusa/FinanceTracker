<script lang="ts">
  import { categoryIcon } from '../categories'

  let { name, color, size = 36 }: { name: string; color: string; size?: number } = $props()
  const Icon = $derived(categoryIcon(name))
</script>

<span
  class="inline-flex shrink-0 items-center justify-center rounded-xl"
  style="width:{size}px;height:{size}px;background:color-mix(in srgb, {color} 14%, transparent);color:{color}"
>
  <Icon size={Math.round(size * 0.48)} strokeWidth={2} />
</span>
