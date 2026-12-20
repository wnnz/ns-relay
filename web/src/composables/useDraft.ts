import { watch, type Ref } from 'vue'

export function useDraft(keyFn: () => string, state: Ref<string>) {
  function restore() {
    try {
      const saved = localStorage.getItem(keyFn())
      if (saved !== null) state.value = saved
    } catch {
      // ignore storage errors
    }
  }

  function clear() {
    try {
      localStorage.removeItem(keyFn())
    } catch {
      // ignore storage errors
    }
  }

  watch(state, (val) => {
    try {
      const k = keyFn()
      if (val.trim()) localStorage.setItem(k, val)
      else localStorage.removeItem(k)
    } catch {
      // ignore storage errors
    }
  })

  restore()
  return { restore, clear }
}
