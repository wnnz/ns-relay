<script setup lang="ts" generic="T extends string | number = string">
import { computed, type HTMLAttributes } from 'vue'
import {
  SelectContent,
  SelectItem,
  SelectItemIndicator,
  SelectItemText,
  SelectPortal,
  SelectRoot,
  SelectTrigger,
  SelectValue,
  SelectViewport,
} from 'reka-ui'
import { Check, ChevronDown } from 'lucide-vue-next'
import { cn } from '@/lib/utils'

export interface GlassSelectOption<V extends string | number = string | number> {
  value: V
  label: string
  disabled?: boolean
}

const props = withDefaults(
  defineProps<{
    modelValue: T
    options: GlassSelectOption<T>[]
    placeholder?: string
    prefix?: string
    ariaLabel?: string
    size?: 'xs' | 'sm' | 'md'
    disabled?: boolean
    class?: HTMLAttributes['class']
    contentClass?: HTMLAttributes['class']
  }>(),
  {
    size: 'md',
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: T]
}>()

const internalValue = computed({
  get: () => {
    if (props.modelValue === '' || props.modelValue === undefined || props.modelValue === null) {
      return undefined
    }
    return String(props.modelValue)
  },
  set: (val: string | undefined) => {
    if (val === undefined) return
    const matched = props.options.find((o) => String(o.value) === val)
    if (matched) {
      emit('update:modelValue', matched.value)
    }
  },
})

const selectedLabel = computed(() => {
  const key = internalValue.value
  if (key === undefined) return ''
  return props.options.find((o) => String(o.value) === key)?.label ?? ''
})

const triggerSizeClass = computed(() => {
  if (props.size === 'xs') return 'h-7 rounded-lg px-2 text-xs gap-1'
  if (props.size === 'sm') return 'h-8 rounded-lg px-2.5 text-xs gap-1.5'
  return 'h-9 rounded-xl px-3 text-xs sm:text-sm gap-2'
})
</script>

<template>
  <SelectRoot v-model="internalValue" :disabled="disabled">
    <SelectTrigger
      :aria-label="ariaLabel"
      :class="
        cn(
          'group inline-flex w-full items-center justify-between border border-input/90 bg-background/65 text-foreground shadow-xs backdrop-blur-md transition-all hover:bg-background/85 hover:border-primary/45 focus:outline-none focus:ring-2 focus:ring-ring/60 disabled:cursor-not-allowed disabled:opacity-50 cursor-pointer',
          triggerSizeClass,
          props.class,
        )
      "
    >
      <span class="flex items-center gap-1 min-w-0 truncate">
        <span v-if="prefix" class="shrink-0 text-muted-foreground">{{ prefix }}</span>
        <SelectValue :placeholder="placeholder" class="truncate">
          {{ selectedLabel || placeholder }}
        </SelectValue>
      </span>
      <ChevronDown
        class="h-3.5 w-3.5 shrink-0 text-muted-foreground transition-transform duration-150 group-data-[state=open]:rotate-180 group-data-[state=open]:text-primary"
      />
    </SelectTrigger>

    <SelectPortal>
      <SelectContent
        position="popper"
        :side-offset="6"
        align="start"
        :class="
          cn(
            'glass-overlay glass-select-content z-[70] min-w-[var(--reka-select-trigger-width)] max-h-64 overflow-hidden rounded-xl p-1',
            props.contentClass,
          )
        "
      >
        <SelectViewport class="max-h-60 overflow-y-auto no-scrollbar space-y-0.5 p-0.5">
          <SelectItem
            v-for="opt in options"
            :key="String(opt.value)"
            :value="String(opt.value)"
            :disabled="opt.disabled"
            class="relative flex w-full cursor-pointer select-none items-center justify-between gap-2 rounded-lg px-2.5 py-1.5 text-xs sm:text-sm text-foreground outline-none transition-colors data-[highlighted]:bg-primary/12 data-[highlighted]:text-primary data-[state=checked]:bg-primary/15 data-[state=checked]:font-medium data-[state=checked]:text-primary data-[disabled]:pointer-events-none data-[disabled]:opacity-45"
          >
            <SelectItemText class="truncate">{{ opt.label }}</SelectItemText>
            <SelectItemIndicator class="shrink-0 text-primary">
              <Check class="h-3.5 w-3.5" />
            </SelectItemIndicator>
          </SelectItem>
        </SelectViewport>
      </SelectContent>
    </SelectPortal>
  </SelectRoot>
</template>
