<script setup lang="ts">
import { ref, watch } from 'vue'
import { Copy, Plus, RefreshCw, Trash2 } from 'lucide-vue-next'
import GlassDialog from '@/components/ui/GlassDialog.vue'
import Button from '@/components/ui/Button.vue'
import { imagesApi } from '@/api/images'
import { useToastStore } from '@/stores/toast'
import type { HostedImage } from '@/types/account'
import { ApiRequestError } from '@/types/api'

const props = defineProps<{
  open: boolean
  insertMode?: boolean
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  select: [markdown: string]
}>()

const toast = useToastStore()
const loading = ref(false)
const error = ref('')
const items = ref<HostedImage[]>([])

async function load() {
  loading.value = true
  error.value = ''
  try {
    items.value = await imagesApi.list()
  } catch (err) {
    error.value = err instanceof ApiRequestError ? err.message : '加载 NodeImage 图库失败'
  } finally {
    loading.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) void load()
  },
)

function toMarkdown(img: HostedImage): string {
  return img.markdown || `![${img.filename || 'image'}](${img.url})`
}

function choose(img: HostedImage) {
  const md = toMarkdown(img)
  if (props.insertMode) {
    emit('select', md)
    emit('update:open', false)
    toast.push('已插入图片 Markdown', { variant: 'success' })
    return
  }
  if (!navigator.clipboard) {
    toast.push('当前环境不支持自动复制', { variant: 'error' })
    return
  }
  void navigator.clipboard
    .writeText(md)
    .then(() => toast.push('已复制 Markdown 图片链接', { variant: 'success' }))
    .catch(() => toast.push('复制失败，请检查剪贴板权限', { variant: 'error' }))
}

async function remove(id: string) {
  try {
    await imagesApi.remove(id)
    items.value = items.value.filter((x) => x.id !== id)
    toast.push('已从 NodeImage 删除图片')
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '删除失败'
    toast.push('删除失败', { description: msg, variant: 'error' })
  }
}
</script>

<template>
  <GlassDialog
    :open="open"
    title="我的 NodeImage 图库"
    :description="insertMode ? '点击图片一键插入 Markdown 到编辑框' : '管理已上传至 NodeImage 的历史图片'"
    class="max-w-2xl"
    @update:open="emit('update:open', $event)"
  >
    <div class="space-y-3">
      <div class="flex justify-end">
        <Button size="sm" variant="secondary" :disabled="loading" @click="load">
          <RefreshCw class="h-3.5 w-3.5" :class="loading ? 'animate-spin' : ''" />
          刷新图库
        </Button>
      </div>

      <div v-if="loading && items.length === 0" class="py-8 text-center text-xs text-muted-foreground">
        正在读取 NodeImage 历史图片...
      </div>
      <div v-else-if="error" class="py-6 text-center text-xs text-destructive">
        {{ error }}
      </div>
      <div v-else-if="items.length === 0" class="py-8 text-center text-xs text-muted-foreground">
        暂无历史图片记录。
      </div>

      <div v-else class="grid grid-cols-2 sm:grid-cols-3 gap-2.5 max-h-[56dvh] overflow-y-auto pr-0.5">
        <div
          v-for="img in items"
          :key="img.id"
          class="group rounded-xl border border-border/70 bg-background/50 overflow-hidden flex flex-col"
        >
          <button
            type="button"
            class="aspect-video w-full overflow-hidden bg-muted/40 cursor-pointer"
            @click="choose(img)"
          >
            <img
              :src="`/api/v1/images/proxy?url=${encodeURIComponent(img.url)}`"
              :alt="img.filename"
              class="h-full w-full object-cover group-hover:scale-105 transition-transform"
              loading="lazy"
            />
          </button>
          <div class="flex items-center justify-between gap-1 px-2 py-1.5 text-[11px]">
            <button
              type="button"
              class="inline-flex items-center gap-1 text-primary hover:underline cursor-pointer truncate"
              @click="choose(img)"
            >
              <Plus v-if="insertMode" class="h-3 w-3 shrink-0" />
              <Copy v-else class="h-3 w-3 shrink-0" />
              <span class="truncate">{{ insertMode ? '插入' : '复制 MD' }}</span>
            </button>
            <button
              type="button"
              class="text-muted-foreground hover:text-destructive cursor-pointer shrink-0"
              aria-label="删除图片"
              @click="remove(img.id)"
            >
              <Trash2 class="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
      </div>
    </div>
  </GlassDialog>
</template>
