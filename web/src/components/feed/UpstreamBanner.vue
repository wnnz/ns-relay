<script setup lang="ts">
import { Info, KeyRound } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import { useNsAccountStore } from '@/stores/nsAccount'

defineProps<{
  notice?: string
}>()

const ns = useNsAccountStore()
</script>

<template>
  <div
    v-if="notice"
    class="glass-panel flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 rounded-2xl px-3.5 py-2.5 text-xs"
  >
    <div class="flex items-start sm:items-center gap-2 text-muted-foreground min-w-0">
      <Info class="h-4 w-4 shrink-0 text-sky-500 mt-0.5 sm:mt-0" />
      <span class="leading-relaxed">{{ notice }}</span>
    </div>
    <Button
      v-if="!ns.account.bound || !ns.account.hasSession"
      size="sm"
      variant="secondary"
      class="self-start sm:self-auto shrink-0"
      @click="ns.cookieModalOpen = true"
    >
      <KeyRound class="h-3.5 w-3.5" />
      配置 Cookie
    </Button>
  </div>
</template>
