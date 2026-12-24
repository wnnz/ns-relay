<script setup lang="ts">
import { computed, type HTMLAttributes } from 'vue'
import { cn } from '@/lib/utils'

const props = defineProps<{
  modelValue?: string | number
  type?: string
  name?: string
  placeholder?: string
  autocomplete?: string
  secret?: boolean
  noAutofill?: boolean
  disabled?: boolean
  class?: HTMLAttributes['class']
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const blockAutofill = computed(() => Boolean(props.secret || props.noAutofill))
const resolvedType = computed(() => (props.secret ? 'text' : (props.type ?? 'text')))
const resolvedAutocomplete = computed(() => {
  if (props.autocomplete !== undefined) return props.autocomplete
  return blockAutofill.value ? 'off' : undefined
})
</script>

<template>
  <input
    :type="resolvedType"
    :name="name"
    :value="modelValue"
    :placeholder="placeholder"
    :autocomplete="resolvedAutocomplete"
    :autocorrect="blockAutofill ? 'off' : undefined"
    :autocapitalize="blockAutofill ? 'off' : undefined"
    :spellcheck="blockAutofill ? false : undefined"
    :data-1p-ignore="blockAutofill ? 'true' : undefined"
    :data-lpignore="blockAutofill ? 'true' : undefined"
    :data-bwignore="blockAutofill ? 'true' : undefined"
    :data-form-type="blockAutofill ? 'other' : undefined"
    :disabled="disabled"
    :class="
      cn(
        'flex h-10 w-full rounded-xl border border-input bg-background/60 px-3.5 py-2 text-sm text-foreground placeholder:text-muted-foreground/80 shadow-xs transition-colors [appearance:textfield] [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none focus-visible:outline-none focus-visible:border-ring focus-visible:ring-2 focus-visible:ring-ring/25 disabled:cursor-not-allowed disabled:opacity-50',
        props.secret && 'secret-input',
        props.class,
      )
    "
    @input="emit('update:modelValue', ($event.target as HTMLInputElement).value)"
  />
</template>
