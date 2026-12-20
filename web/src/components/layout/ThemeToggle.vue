<script setup lang="ts">
import { computed } from 'vue'
import { Monitor, Moon, Sun } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import { useTheme } from '@/composables/useTheme'

const { prefs, cycleTheme } = useTheme()

const label = computed(() => {
  if (prefs.theme === 'light') return '浅色磨砂'
  if (prefs.theme === 'dark') return '暗夜玻璃'
  return '跟随系统'
})
</script>

<template>
  <Button
    variant="ghost"
    size="icon"
    :title="`当前外观：${label}（点击切换）`"
    :aria-label="`切换外观模式，当前：${label}`"
    @click="cycleTheme"
  >
    <Sun v-if="prefs.theme === 'light'" class="h-4 w-4 text-amber-500" />
    <Moon v-else-if="prefs.theme === 'dark'" class="h-4 w-4 text-sky-400" />
    <Monitor v-else class="h-4 w-4 text-muted-foreground" />
  </Button>
</template>
