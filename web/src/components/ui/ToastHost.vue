<script setup lang="ts">
import { useToastStore } from '@/stores/toast'
import { CheckCircle2, AlertCircle, Info, X } from 'lucide-vue-next'

const toast = useToastStore()
</script>

<template>
  <div
    class="pointer-events-none fixed right-3 top-3 z-[80] flex w-[min(360px,calc(100vw-1.5rem))] flex-col gap-2"
    aria-live="polite"
  >
    <div
      v-for="item in toast.items"
      :key="item.id"
      class="glass-overlay pointer-events-auto flex items-start gap-2.5 rounded-2xl px-3.5 py-3 text-sm"
    >
      <CheckCircle2
        v-if="item.variant === 'success'"
        class="mt-0.5 h-4 w-4 shrink-0 text-emerald-500"
      />
      <AlertCircle
        v-else-if="item.variant === 'error'"
        class="mt-0.5 h-4 w-4 shrink-0 text-rose-500"
      />
      <Info v-else class="mt-0.5 h-4 w-4 shrink-0 text-sky-500" />
      <div class="min-w-0 flex-1">
        <p class="font-medium text-foreground">{{ item.title }}</p>
        <p v-if="item.description" class="mt-0.5 text-xs text-muted-foreground break-words">
          {{ item.description }}
        </p>
      </div>
      <button
        type="button"
        class="text-muted-foreground hover:text-foreground cursor-pointer"
        aria-label="关闭通知"
        @click="toast.dismiss(item.id)"
      >
        <X class="h-3.5 w-3.5" />
      </button>
    </div>
  </div>
</template>
