<script setup lang="ts">
import { computed, ref } from 'vue'
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui'
import { Check, Monitor, Moon, Orbit, Palette, Sun, Terminal } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import { useTheme } from '@/composables/useTheme'
import { SKINS, type SkinId } from '@/lib/skins'
import type { ThemeMode } from '@/stores/preferences'

const { prefs, skinMeta } = useTheme()
const open = ref(false)

const modes: Array<{ value: ThemeMode; label: string; icon: typeof Sun }> = [
  { value: 'system', label: '系统', icon: Monitor },
  { value: 'light', label: '浅色', icon: Sun },
  { value: 'dark', label: '深色', icon: Moon },
]

const titleText = computed(() => {
  const modeLabel = prefs.theme === 'light' ? '浅色' : prefs.theme === 'dark' ? '深色' : '跟随系统'
  return prefs.canUseDisguiseSkin
    ? `外观与皮肤：${skinMeta.value.name} · ${modeLabel}`
    : `外观模式：${modeLabel}`
})

function skinIcon(id: SkinId) {
  if (id === 'codex') return Terminal
  if (id === 'antigravity') return Orbit
  return Palette
}

function chooseSkin(id: SkinId) {
  prefs.setSkin(id)
  open.value = false
}
</script>

<template>
  <PopoverRoot v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        variant="ghost"
        size="icon"
        :title="titleText"
        :aria-label="titleText"
      >
        <Sun v-if="prefs.theme === 'light'" class="h-4 w-4 text-amber-500" />
        <Moon v-else-if="prefs.theme === 'dark'" class="h-4 w-4 text-sky-400" />
        <Monitor v-else class="h-4 w-4 text-muted-foreground" />
      </Button>
    </PopoverTrigger>

    <PopoverPortal>
      <PopoverContent
        align="end"
        :side-offset="8"
        :collision-padding="10"
        class="glass-overlay glass-select-content z-[70] w-60 rounded-xl p-2 space-y-2 focus:outline-none"
      >
        <div class="space-y-1">
          <p class="px-1.5 text-[11px] font-medium text-muted-foreground">外观模式</p>
          <div class="grid grid-cols-3 gap-1">
            <button
              v-for="m in modes"
              :key="m.value"
              type="button"
              class="inline-flex h-7 items-center justify-center gap-1 rounded-lg text-xs font-medium transition-colors cursor-pointer"
              :class="
                prefs.theme === m.value
                  ? 'bg-primary text-primary-foreground shadow-xs'
                  : 'text-muted-foreground hover:bg-accent/70 hover:text-foreground'
              "
              @click="prefs.theme = m.value"
            >
              <component :is="m.icon" class="h-3 w-3 shrink-0" />
              <span>{{ m.label }}</span>
            </button>
          </div>
        </div>

        <div v-if="prefs.canUseDisguiseSkin" class="border-t border-border/60 pt-2 space-y-1">
          <p class="px-1.5 text-[11px] font-medium text-muted-foreground">界面皮肤 / 伪装模式</p>
          <button
            v-for="s in SKINS"
            :key="s.id"
            type="button"
            class="flex w-full items-center gap-2.5 rounded-lg px-2 py-1.5 text-left transition-colors cursor-pointer"
            :class="
              prefs.skin === s.id
                ? 'bg-primary/14 text-primary'
                : 'text-foreground hover:bg-accent/70'
            "
            @click="chooseSkin(s.id)"
          >
            <span
              class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-white shadow-xs"
              :style="{ backgroundColor: s.swatchLight }"
            >
              <component :is="skinIcon(s.id)" class="h-3.5 w-3.5" />
            </span>
            <div class="min-w-0 flex-1">
              <p class="text-xs font-semibold leading-tight truncate">{{ s.name }}</p>
              <p class="text-[10.5px] text-muted-foreground leading-tight truncate">{{ s.description }}</p>
            </div>
            <Check v-if="prefs.skin === s.id" class="h-3.5 w-3.5 shrink-0 text-primary" />
          </button>
        </div>
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
</template>
