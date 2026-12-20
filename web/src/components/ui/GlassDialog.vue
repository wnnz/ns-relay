<script setup lang="ts">
import {
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogRoot,
  DialogTitle,
} from 'reka-ui'
import { X } from 'lucide-vue-next'
import { cn } from '@/lib/utils'
import type { HTMLAttributes } from 'vue'

const props = defineProps<{
  open: boolean
  title: string
  description?: string
  class?: HTMLAttributes['class']
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
}>()
</script>

<template>
  <DialogRoot :open="open" @update:open="emit('update:open', $event)">
    <DialogPortal>
      <DialogOverlay
        class="glass-scrim fixed inset-0 z-50 transition-opacity"
      />
      <DialogContent
        :class="
          cn(
            'glass-overlay fixed z-50 left-1/2 top-1/2 w-[calc(100%-1.5rem)] max-w-xl -translate-x-1/2 -translate-y-1/2 rounded-2xl p-5 max-h-[88dvh] overflow-y-auto focus:outline-none',
            props.class,
          )
        "
      >
        <div class="flex items-start justify-between gap-3 pb-3 border-b border-border/70">
          <div class="min-w-0">
            <DialogTitle class="text-base font-semibold text-foreground">
              {{ title }}
            </DialogTitle>
            <DialogDescription v-if="description" class="mt-1 text-xs text-muted-foreground">
              {{ description }}
            </DialogDescription>
          </div>
          <DialogClose
            class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-muted-foreground hover:bg-accent hover:text-foreground cursor-pointer"
            aria-label="关闭弹窗"
          >
            <X class="h-4 w-4" />
          </DialogClose>
        </div>
        <div class="pt-4">
          <slot />
        </div>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
