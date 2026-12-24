<script setup lang="ts">
import { ref } from 'vue'
import { Code2, Eye, ImagePlus, Images, Link2, Loader2, PencilLine, Plus } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import ImageGalleryModal from './ImageGalleryModal.vue'
import StickerPickerPopover from './StickerPickerPopover.vue'

defineProps<{
  uploading: boolean
  previewMode: boolean
  nodeImageConfigured: boolean
  compact?: boolean
}>()

const emit = defineEmits<{
  'upload-files': [files: FileList]
  'insert-snippet': [snippet: string]
  'toggle-preview': []
}>()

const fileInput = ref<HTMLInputElement | null>(null)
const galleryOpen = ref(false)

function onPick(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files && input.files.length > 0) {
    emit('upload-files', input.files)
    input.value = ''
  }
}
</script>

<template>
  <div :class="compact ? 'inline-flex items-center gap-0.5' : 'flex flex-wrap items-center justify-between gap-2 pb-2'">
    <div class="flex items-center gap-1">
      <input
        ref="fileInput"
        type="file"
        accept="image/png,image/jpeg,image/gif,image/webp,image/avif"
        multiple
        class="hidden"
        @change="onPick"
      />
      <Button
        v-if="compact"
        size="icon"
        variant="ghost"
        class="h-7 w-7 text-muted-foreground hover:text-foreground"
        :disabled="uploading"
        :title="nodeImageConfigured ? '上传图片自动转为 NodeImage 链接' : '请先在设置页配置 NodeImage API Key'"
        @click="fileInput?.click()"
      >
        <Loader2 v-if="uploading" class="h-3.5 w-3.5 animate-spin" />
        <Plus v-else class="h-4 w-4" />
      </Button>
      <Button
        v-else
        size="sm"
        variant="secondary"
        :disabled="uploading"
        :title="nodeImageConfigured ? '上传图片自动转为 NodeImage 链接' : '请先在设置页配置 NodeImage API Key'"
        @click="fileInput?.click()"
      >
        <Loader2 v-if="uploading" class="h-3.5 w-3.5 animate-spin" />
        <ImagePlus v-else class="h-3.5 w-3.5 text-sky-500" />
        <span>{{ uploading ? '上传中...' : '传图' }}</span>
      </Button>
      <Button
        v-if="nodeImageConfigured"
        size="icon"
        variant="ghost"
        :class="compact ? 'h-7 w-7 text-muted-foreground' : 'h-8 w-8'"
        title="从 NodeImage 历史图库插入"
        aria-label="打开历史图库"
        @click="galleryOpen = true"
      >
        <Images class="h-3.5 w-3.5" />
      </Button>
      <StickerPickerPopover
        :compact="compact"
        @select="emit('insert-snippet', $event)"
      />
      <Button
        size="icon"
        variant="ghost"
        :class="compact ? 'h-7 w-7 text-muted-foreground' : 'h-8 w-8'"
        title="插入代码块"
        aria-label="插入代码块"
        @click="emit('insert-snippet', '\n```\n代码内容\n```\n')"
      >
        <Code2 class="h-3.5 w-3.5" />
      </Button>
      <Button
        size="icon"
        variant="ghost"
        :class="compact ? 'h-7 w-7 text-muted-foreground' : 'h-8 w-8'"
        title="插入链接"
        aria-label="插入链接"
        @click="emit('insert-snippet', '[链接说明](https://)')"
      >
        <Link2 class="h-3.5 w-3.5" />
      </Button>
    </div>

    <Button
      v-if="!compact"
      size="sm"
      variant="ghost"
      @click="emit('toggle-preview')"
    >
      <PencilLine v-if="previewMode" class="h-3.5 w-3.5" />
      <Eye v-else class="h-3.5 w-3.5" />
      <span>{{ previewMode ? '返回编辑' : '预览' }}</span>
    </Button>

    <ImageGalleryModal
      :open="galleryOpen"
      :insert-mode="true"
      @update:open="galleryOpen = $event"
      @select="emit('insert-snippet', `\n${$event}\n`)"
    />
  </div>
</template>
