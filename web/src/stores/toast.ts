import { ref } from 'vue'
import { defineStore } from 'pinia'

export interface ToastItem {
  id: number
  title: string
  description?: string
  variant: 'default' | 'success' | 'error'
}

export const useToastStore = defineStore('toast', () => {
  const items = ref<ToastItem[]>([])
  let seq = 1

  function push(title: string, opts?: { description?: string; variant?: ToastItem['variant']; duration?: number }) {
    const id = seq++
    items.value.push({
      id,
      title,
      description: opts?.description,
      variant: opts?.variant ?? 'default',
    })
    const ms = opts?.duration ?? 3600
    window.setTimeout(() => dismiss(id), ms)
  }

  function dismiss(id: number) {
    items.value = items.value.filter((t) => t.id !== id)
  }

  return { items, push, dismiss }
})
