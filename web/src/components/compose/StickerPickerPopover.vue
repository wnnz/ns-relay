<script setup lang="ts">
import { computed, ref } from 'vue'
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui'
import { Smile } from 'lucide-vue-next'
import {
  STICKER_GROUPS,
  stickerShortcode,
  stickerThumbUrl,
  type StickerGroup,
  type StickerItem,
} from '@/lib/stickers'

defineProps<{
  compact?: boolean
}>()

const emit = defineEmits<{
  select: [shortcode: string]
}>()

const open = ref(false)
const activeGroupId = ref<StickerGroup['id']>('ac')

const activeGroup = computed(
  () => STICKER_GROUPS.find((g) => g.id === activeGroupId.value) ?? STICKER_GROUPS[0]!,
)

function pickSticker(item: StickerItem, event: MouseEvent) {
  emit('select', stickerShortcode(activeGroup.value.id, item.code))
  if (!event.shiftKey) {
    open.value = false
  }
}
</script>

<template>
  <PopoverRoot v-model:open="open">
    <PopoverTrigger as-child>
      <button
        type="button"
        :class="
          compact
            ? 'inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer'
            : 'inline-flex h-8 w-8 items-center justify-center rounded-lg text-muted-foreground hover:bg-accent hover:text-foreground transition-colors cursor-pointer'
        "
        title="插入表情（按住 Shift 可连续选择）"
        aria-label="插入表情"
      >
        <Smile class="h-3.5 w-3.5" />
      </button>
    </PopoverTrigger>

    <PopoverPortal>
      <PopoverContent
        side="top"
        align="start"
        :side-offset="6"
        :collision-padding="12"
        class="glass-overlay z-[70] w-[min(360px,calc(100vw-1.5rem))] rounded-2xl p-2.5 shadow-xl focus:outline-none space-y-2"
      >
        <div class="flex items-center justify-between gap-2">
          <div class="glass-pill inline-flex h-8 items-center rounded-xl p-[3px] gap-0.5" role="tablist" aria-label="表情分组">
            <button
              v-for="g in STICKER_GROUPS"
              :key="g.id"
              type="button"
              role="tab"
              :aria-selected="activeGroupId === g.id"
              class="inline-flex h-[26px] items-center rounded-lg px-2.5 text-xs font-medium leading-none whitespace-nowrap transition-colors cursor-pointer"
              :class="
                activeGroupId === g.id
                  ? 'bg-primary text-primary-foreground shadow-xs'
                  : 'text-muted-foreground hover:text-foreground'
              "
              @click="activeGroupId = g.id"
            >
              {{ g.label }}
            </button>
          </div>
          <span class="hidden min-[360px]:inline text-[10.5px] text-muted-foreground pr-1">
            Shift 连选
          </span>
        </div>

        <div class="grid grid-cols-6 gap-1.5 max-h-60 overflow-y-auto p-0.5">
          <button
            v-for="item in activeGroup.items"
            :key="`${activeGroup.id}-${item.code}`"
            type="button"
            :title="`:${activeGroup.id}${item.code}:`"
            class="inline-flex h-12 items-center justify-center rounded-lg p-1 transition-transform hover:scale-105 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring cursor-pointer"
            :class="
              activeGroup.whiteTile
                ? 'bg-white/92 hover:bg-white shadow-2xs'
                : 'bg-background/45 hover:bg-accent/75'
            "
            @click="pickSticker(item, $event)"
          >
            <img
              :src="stickerThumbUrl(activeGroup, item)"
              :alt="`${activeGroup.id}${item.code}`"
              loading="lazy"
              class="h-9 w-9 object-contain select-none pointer-events-none"
            />
          </button>
        </div>
      </PopoverContent>
    </PopoverPortal>
  </PopoverRoot>
</template>
