<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from '@/lib/cn'

const props = withDefaults(
  defineProps<{
    variant?: 'empty' | 'loading' | 'error'
    title?: string
    description?: string
    class?: HTMLAttributes['class']
  }>(),
  {
    variant: 'empty',
  },
)
</script>

<template>
  <div :class="cn('glass-card rounded-2xl p-8 text-center space-y-3', props.class)">
    <p
      v-if="title"
      :class="
        variant === 'error'
          ? 'text-sm text-destructive'
          : variant === 'loading'
            ? 'text-xs text-muted-foreground'
            : 'text-sm font-medium text-foreground'
      "
    >
      {{ title }}
    </p>
    <p v-if="description" class="text-xs text-muted-foreground leading-relaxed">
      {{ description }}
    </p>
    <slot />
    <div v-if="$slots.actions" class="flex flex-wrap justify-center gap-2">
      <slot name="actions" />
    </div>
  </div>
</template>
