<script setup lang="ts">
import { computed } from 'vue'
import { GitBranch, Orbit, Sparkles, Terminal } from 'lucide-vue-next'
import { usePreferencesStore } from '@/stores/preferences'

const prefs = usePreferencesStore()

const barInfo = computed(() => {
  if (prefs.skin === 'codex') {
    return {
      icon: Terminal,
      title: 'Codex',
      context: 'workspace / main',
      status: 'gpt-5-codex · idle',
    }
  }
  if (prefs.skin === 'claude') {
    return {
      icon: Sparkles,
      title: 'Claude',
      context: 'Desktop · Projects',
      status: 'Claude Sonnet · synced',
    }
  }
  return {
    icon: Orbit,
    title: 'Antigravity',
    context: 'Agent Manager · main',
    status: 'Agent Ready',
  }
})
</script>

<template>
  <div
    v-if="prefs.skin !== 'default'"
    class="hidden lg:flex h-8 w-full items-center justify-between border-b border-border/80 bg-background/90 px-4 text-[11px] text-muted-foreground select-none"
  >
    <div class="flex items-center gap-3 min-w-0">
      <div class="flex items-center gap-1.5" aria-hidden="true">
        <span class="h-2.5 w-2.5 rounded-full bg-border" />
        <span class="h-2.5 w-2.5 rounded-full bg-border" />
        <span class="h-2.5 w-2.5 rounded-full bg-border" />
      </div>
      <span class="inline-flex items-center gap-1.5 font-medium text-foreground/85 truncate">
        <component :is="barInfo.icon" class="h-3.5 w-3.5 text-primary shrink-0" />
        <span>{{ barInfo.title }}</span>
      </span>
      <span class="inline-flex items-center gap-1 font-mono text-[10.5px] text-muted-foreground truncate">
        <GitBranch class="h-3 w-3 shrink-0" />
        <span>{{ barInfo.context }}</span>
      </span>
    </div>

    <div class="flex items-center gap-2 shrink-0">
      <span class="inline-flex items-center gap-1.5 rounded-md bg-secondary/80 px-2 py-0.5 font-mono text-[10px] text-foreground/80">
        <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
        {{ barInfo.status }}
      </span>
    </div>
  </div>
</template>
