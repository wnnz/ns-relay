<script setup lang="ts">
import { computed, nextTick, ref, useId, watch } from 'vue'
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui'
import { ChevronDown, ChevronLeft, ChevronRight, CornerDownLeft } from 'lucide-vue-next'
import Button from './Button.vue'
import Input from './Input.vue'

const props = withDefaults(
  defineProps<{
    currentPage: number
    totalPages?: number
    hasMore?: boolean
    disabled?: boolean
  }>(),
  {
    disabled: false,
  },
)

const emit = defineEmits<{
  go: [page: number]
}>()

const uid = useId()
const inputId = `ns-page-jump-${uid}`
const jumpOpen = ref(false)
const jumpInput = ref(String(props.currentPage))

const resolvedTotal = computed(() =>
  props.totalPages && props.totalPages > 0 ? Math.max(props.currentPage, props.totalPages) : 0,
)

const visible = computed(() => {
  if (resolvedTotal.value > 0) return resolvedTotal.value > 1
  return props.currentPage > 1 || Boolean(props.hasMore)
})

const canPrev = computed(() => !props.disabled && props.currentPage > 1)
const canNext = computed(() => {
  if (props.disabled) return false
  if (resolvedTotal.value > 0) return props.currentPage < resolvedTotal.value
  return Boolean(props.hasMore)
})

const quickPages = computed(() => {
  const cur = props.currentPage
  const total = resolvedTotal.value
  const set = new Set<number>([1])
  const upper = total > 0 ? total : cur + (props.hasMore ? 4 : 0)
  for (let p = Math.max(1, cur - 3); p <= Math.min(upper, cur + 3); p++) {
    set.add(p)
  }
  if (total > 0) {
    set.add(total)
    if (total >= 10) set.add(Math.round(total / 2))
  } else if (props.hasMore) {
    set.add(cur + 5)
  }
  return Array.from(set)
    .filter((p) => p >= 1 && (total === 0 || p <= total))
    .sort((a, b) => a - b)
    .slice(0, 12)
})

const quickGridClass = computed(() => {
  const count = quickPages.value.length
  if (count <= 2) return 'grid-cols-2'
  if (count === 3) return 'grid-cols-3'
  return 'grid-cols-4'
})

const inputPlaceholder = computed(() =>
  resolvedTotal.value > 0 ? `1 - ${resolvedTotal.value}` : '页码',
)

watch(jumpOpen, (isOpen) => {
  if (!isOpen) return
  jumpInput.value = String(props.currentPage)
  if (typeof window !== 'undefined' && !window.matchMedia('(pointer: fine)').matches) {
    return
  }
  void nextTick(() => {
    const el = document.getElementById(inputId) as HTMLInputElement | null
    el?.focus()
    el?.select()
  })
})

function onJumpInput(raw: string) {
  jumpInput.value = raw.replace(/[^\d]/g, '')
}

function stepJumpInput(delta: number) {
  const base = Number(jumpInput.value) || props.currentPage
  let next = Math.max(1, base + delta)
  if (resolvedTotal.value > 0) {
    next = Math.min(resolvedTotal.value, next)
  }
  jumpInput.value = String(next)
}

function goTo(target: number) {
  let next = Math.max(1, Math.floor(target))
  if (resolvedTotal.value > 0) {
    next = Math.min(resolvedTotal.value, next)
  }
  jumpOpen.value = false
  if (next !== props.currentPage) {
    emit('go', next)
  }
}

function submitJump() {
  const parsed = Number(jumpInput.value)
  if (!Number.isFinite(parsed) || parsed < 1) return
  goTo(parsed)
}
</script>

<template>
  <nav
    v-if="visible"
    aria-label="分页导航"
    class="ml-auto flex items-center justify-end gap-1.5"
  >
    <Button
      size="sm"
      variant="secondary"
      class="h-7 rounded-lg px-2.5 text-xs"
      :disabled="!canPrev"
      aria-label="上一页"
      @click="goTo(currentPage - 1)"
    >
      <ChevronLeft class="h-3.5 w-3.5" />
      <span class="hidden min-[360px]:inline">上一页</span>
    </Button>

    <PopoverRoot v-model:open="jumpOpen">
      <PopoverTrigger as-child>
        <button
          type="button"
          :disabled="disabled"
          class="glass-pill inline-flex h-7 items-center gap-1 rounded-lg px-2.5 font-mono text-xs text-foreground hover:border-primary/45 transition-colors cursor-pointer disabled:opacity-50"
          title="点击快速跳转页码"
          aria-label="快速跳转页码"
        >
          <span>
            {{
              resolvedTotal > 0
                ? `第 ${currentPage} / ${resolvedTotal} 页`
                : `第 ${currentPage} 页`
            }}
          </span>
          <ChevronDown class="h-3 w-3 text-muted-foreground" />
        </button>
      </PopoverTrigger>

      <PopoverPortal>
        <PopoverContent
          side="top"
          align="center"
          :side-offset="6"
          :collision-padding="12"
          class="glass-overlay z-[70] w-52 rounded-2xl p-3 shadow-xl focus:outline-none space-y-2"
        >
          <form class="flex items-center gap-1.5" @submit.prevent="submitJump">
            <Input
              :id="inputId"
              :model-value="jumpInput"
              type="text"
              inputmode="numeric"
              pattern="[0-9]*"
              name="ns-page-jump"
              no-autofill
              :placeholder="inputPlaceholder"
              class="h-8 rounded-lg px-2.5 font-mono text-xs text-center flex-1"
              @update:model-value="onJumpInput"
              @keydown.up.prevent="stepJumpInput(1)"
              @keydown.down.prevent="stepJumpInput(-1)"
            />
            <Button type="submit" size="sm" class="h-8 px-2.5 shrink-0">
              <CornerDownLeft class="h-3.5 w-3.5" />
              跳转
            </Button>
          </form>

          <div class="grid gap-1.5" :class="quickGridClass">
            <button
              v-for="p in quickPages"
              :key="p"
              type="button"
              class="inline-flex h-7 items-center justify-center rounded-lg font-mono text-xs transition-colors cursor-pointer"
              :class="
                p === currentPage
                  ? 'bg-primary text-primary-foreground font-semibold shadow-xs'
                  : 'border border-border/65 bg-background/55 text-muted-foreground hover:bg-accent hover:text-foreground'
              "
              @click="goTo(p)"
            >
              {{ p }}
            </button>
          </div>
        </PopoverContent>
      </PopoverPortal>
    </PopoverRoot>

    <Button
      size="sm"
      variant="secondary"
      class="h-7 rounded-lg px-2.5 text-xs"
      :disabled="!canNext"
      aria-label="下一页"
      @click="goTo(currentPage + 1)"
    >
      <span class="hidden min-[360px]:inline">下一页</span>
      <ChevronRight class="h-3.5 w-3.5" />
    </Button>
  </nav>
</template>
