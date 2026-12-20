<script setup lang="ts">
import { ref } from 'vue'
import { ImageIcon, Images, Trash2, UploadCloud } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import Input from '@/components/ui/Input.vue'
import ImageGalleryModal from '@/components/compose/ImageGalleryModal.vue'
import { imagesApi } from '@/api/images'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

const ns = useNsAccountStore()
const toast = useToastStore()
const apiKey = ref('')
const saving = ref(false)
const galleryOpen = ref(false)
const testResult = ref<string | null>(null)

async function saveKey() {
  if (!apiKey.value.trim()) return
  saving.value = true
  try {
    await imagesApi.saveKey(apiKey.value.trim())
    apiKey.value = ''
    await ns.refreshNodeImage()
    toast.push('NodeImage API Key 已加密保存', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '保存失败'
    toast.push('保存失败', { description: msg, variant: 'error' })
  } finally {
    saving.value = false
  }
}

async function clearKey() {
  await imagesApi.deleteKey()
  await ns.refreshNodeImage()
  toast.push('已清除已保存的 NodeImage API Key')
}

async function testUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  try {
    const res = await imagesApi.upload(file)
    testResult.value = res.markdown
    toast.push('NodeImage 传图测试成功', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '测试失败'
    toast.push('传图测试失败', { description: msg, variant: 'error' })
  } finally {
    input.value = ''
  }
}
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-3.5">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2.5">
        <GlassIconBadge :icon="ImageIcon" tone="blue" size="sm" />
        <h2 class="text-sm font-semibold">NodeImage 官方图床配置</h2>
      </div>
      <Badge :variant="ns.nodeImage.configured ? 'success' : 'warning'">
        {{ ns.nodeImage.configured ? `已配置 (${ns.nodeImage.source})` : '未配置' }}
      </Badge>
    </div>

    <p class="text-xs text-muted-foreground leading-relaxed">
      配置你的 <code>nodeimage.com</code> API Key 后，发帖框与评论框均可一键选图、拖拽或 Ctrl+V 粘贴截图，自动上传并转为 Markdown 链接。
    </p>

    <div class="flex flex-col sm:flex-row gap-2">
      <Input
        v-model="apiKey"
        name="ns-nodeimage-key"
        secret
        placeholder="输入新的 NodeImage API Key（AES-256-GCM 加密存储）"
        class="h-9 font-mono text-xs flex-1"
      />
      <Button size="md" :disabled="saving || !apiKey.trim()" @click="saveKey">
        {{ saving ? '保存中...' : '保存 Key' }}
      </Button>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <label
        v-if="ns.nodeImage.configured"
        class="inline-flex h-8 items-center gap-1.5 rounded-lg px-3 text-xs font-medium glass-pill cursor-pointer hover:bg-accent"
      >
        <UploadCloud class="h-3.5 w-3.5 text-sky-500" />
        上传测试图
        <input type="file" accept="image/*" class="hidden" @change="testUpload" />
      </label>
      <Button
        v-if="ns.nodeImage.configured"
        size="sm"
        variant="secondary"
        @click="galleryOpen = true"
      >
        <Images class="h-3.5 w-3.5" />
        我的图库
      </Button>
      <Button
        v-if="ns.nodeImage.configured && ns.nodeImage.source === 'vault'"
        size="sm"
        variant="ghost"
        class="text-destructive"
        @click="clearKey"
      >
        <Trash2 class="h-3.5 w-3.5" />
        清除密钥
      </Button>
    </div>

    <p v-if="testResult" class="rounded-xl bg-muted p-2.5 font-mono text-xs break-all">
      {{ testResult }}
    </p>

    <ImageGalleryModal :open="galleryOpen" @update:open="galleryOpen = $event" />
  </section>
</template>
