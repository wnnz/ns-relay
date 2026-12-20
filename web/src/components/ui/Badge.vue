<script setup lang="ts">
import { computed, type HTMLAttributes } from 'vue'
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from '@/lib/utils'

const badgeVariants = cva(
  'inline-flex h-5 items-center gap-1 rounded-md px-1.5 text-[11px] font-medium leading-none whitespace-nowrap transition-colors',
  {
    variants: {
      variant: {
        default: 'bg-primary/14 text-primary border border-primary/20',
        secondary: 'bg-secondary text-secondary-foreground border border-border',
        outline: 'border border-border text-muted-foreground',
        success: 'bg-emerald-500/14 text-emerald-700 dark:text-emerald-300 border border-emerald-500/25',
        warning: 'bg-amber-500/14 text-amber-700 dark:text-amber-300 border border-amber-500/25',
        destructive: 'bg-destructive/15 text-destructive border border-destructive/25',
      },
    },
    defaultVariants: {
      variant: 'secondary',
    },
  },
)

type BadgeVariants = VariantProps<typeof badgeVariants>

const props = defineProps<{
  variant?: BadgeVariants['variant']
  class?: HTMLAttributes['class']
}>()

const classes = computed(() => cn(badgeVariants({ variant: props.variant }), props.class))
</script>

<template>
  <span :class="classes">
    <slot />
  </span>
</template>
