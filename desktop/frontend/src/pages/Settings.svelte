<script lang="ts">
  import { FolderCog, Receipt, Send, SlidersHorizontal, Tags } from '@lucide/svelte'
  import General from './settings/General.svelte'
  import Categories from './settings/Categories.svelte'
  import FixedCosts from './settings/FixedCosts.svelte'
  import Telegram from './settings/Telegram.svelte'
  import Data from './settings/Data.svelte'
  import { ui } from '../lib/state.svelte'
  import { t } from '../lib/i18n.svelte'

  const sections = [
    { id: 'general', name: 'st.general', icon: SlidersHorizontal },
    { id: 'categories', name: 'st.categories', icon: Tags },
    { id: 'fixed', name: 'st.fixed', icon: Receipt },
    { id: 'telegram', name: 'st.telegram', icon: Send },
    { id: 'data', name: 'st.data', icon: FolderCog },
  ] as const
  const fromUrl = new URLSearchParams(location.search).get('section')
  if (fromUrl) ui.settingsSection = fromUrl
</script>

<div class="mx-auto flex max-w-[1080px] flex-col gap-5 px-8 py-6">
  <h1 class="text-[22px] font-semibold tracking-tight">{t('nav.settings')}</h1>
  <div class="flex items-start gap-6">
    <nav class="sticky top-6 flex w-52 shrink-0 flex-col gap-0.5">
      {#each sections as s (s.id)}
        {@const Icon = s.icon}
        <button class="flex items-center gap-2.5 rounded-lg px-3 py-2 text-left text-sm transition {ui.settingsSection === s.id ? 'bg-surface-2 font-medium' : 'text-fg-2 hover:bg-surface-2/60'}"
          onclick={() => (ui.settingsSection = s.id)}><Icon size={16} strokeWidth={1.8} /> {t(s.name)}</button>
      {/each}
    </nav>

    <div class="min-w-0 flex-1 rounded-2xl border border-line bg-surface p-6 shadow-card">
      {#key ui.settingsSection}
        {#if ui.settingsSection === 'general'}<General />
        {:else if ui.settingsSection === 'categories'}<Categories />
        {:else if ui.settingsSection === 'fixed'}<FixedCosts />
        {:else if ui.settingsSection === 'telegram'}<Telegram />
        {:else}<Data />{/if}
      {/key}
    </div>
  </div>
</div>
