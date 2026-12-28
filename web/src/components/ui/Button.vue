<script setup lang="ts">
import { computed, type HTMLAttributes } from 'vue'
import { cva, type VariantProps } from 'class-variance-authority'
import { cn } from '@/lib/cn'

const buttonVariants = cva(
  'inline-flex items-center justify-center gap-1.5 whitespace-nowrap rounded-xl text-sm font-medium transition-[color,background-color,border-color,opacity,transform,filter,box-shadow] duration-150 cursor-pointer select-none focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-50',
  {
    variants: {
      variant: {
        default:
          'bg-primary text-primary-foreground shadow-sm hover:brightness-105 active:scale-[0.98]',
        secondary:
          'glass-pill text-foreground hover:bg-accent hover:text-accent-foreground',
        ghost:
          'text-foreground/80 hover:bg-accent/70 hover:text-foreground',
        outline:
          'border border-border bg-transparent hover:bg-accent/60 hover:text-accent-foreground',
        destructive:
          'bg-destructive text-destructive-foreground shadow-sm hover:brightness-105',
      },
      size: {
        xs: 'h-7 rounded-lg px-2.5 text-xs',
        sm: 'h-8 rounded-lg px-3 text-xs',
        md: 'h-9 rounded-xl px-3.5 text-[13px]',
        default: 'h-10 rounded-xl px-4 py-2 text-sm',
        lg: 'h-11 rounded-xl px-5 text-sm',
        icon: 'relative touch-target h-8 w-8 rounded-lg',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  },
)

type ButtonVariants = VariantProps<typeof buttonVariants>

const props = withDefaults(
  defineProps<{
    variant?: ButtonVariants['variant']
    size?: ButtonVariants['size']
    type?: 'button' | 'submit' | 'reset'
    disabled?: boolean
    class?: HTMLAttributes['class']
  }>(),
  {
    type: 'button',
    disabled: false,
  },
)

const classes = computed(() => cn(buttonVariants({ variant: props.variant, size: props.size }), props.class))
</script>

<template>
  <button :type="type" :disabled="disabled" :class="classes">
    <slot />
  </button>
</template>
