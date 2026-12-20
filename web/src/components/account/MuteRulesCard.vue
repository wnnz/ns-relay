<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Filter, Plus, X } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import GlassSelect from '@/components/ui/GlassSelect.vue'
import { extrasApi } from '@/api/extras'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import type { MuteRule } from '@/types/extras'

const ns = useNsAccountStore()
const toast = useToastStore()
const kind = ref<MuteRule['kind']>('keyword')
const pattern = ref('')

const kindLabel: Record<MuteRule['kind'], string> = {
  keyword: '关键词',
  category: '板块',
  author: '作者',
}

const kindOptions: Array<{ value: MuteRule['kind']; label: string }> = [
  { value: 'keyword', label: '标题关键词' },
  { value: 'author', label: '特定作者' },
  { value: 'category', label: '隐藏广场板块' },
]

const categoryOptions = computed(() =>
  ns.categories
    .filter((x) => x.slug !== 'all')
    .map((c) => ({ value: c.slug, label: `${c.name} (${c.slug})` })),
)

watch(kind, () => {
  pattern.value = ''
})

async function addRule() {
  const val = pattern.value.trim()
  if (!val) return
  await extrasApi.createMuteRule(kind.value, val)
  await ns.refreshMuteRules()
  pattern.value = ''
  toast.push('已添加内容净化规则', { variant: 'success' })
}

async function removeRule(id: number) {
  await extrasApi.deleteMuteRule(id)
  await ns.refreshMuteRules()
}
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-3">
    <div class="flex items-center gap-2.5">
      <GlassIconBadge :icon="Filter" tone="violet" size="sm" />
      <h2 class="text-sm font-semibold">内容净化（关键词 / 板块 / 作者屏蔽）</h2>
    </div>
    <p class="text-xs text-muted-foreground">
      规则保存在 PostgreSQL 中多端同步，广场流会自动隐藏命中项（支持随时一键临时展开查看）。
    </p>

    <div class="flex flex-col sm:flex-row gap-2">
      <GlassSelect
        v-model="kind"
        :options="kindOptions"
        aria-label="屏蔽类型"
        class="sm:w-36 shrink-0 text-xs"
      />

      <GlassSelect
        v-if="kind === 'category'"
        v-model="pattern"
        :options="categoryOptions"
        placeholder="选择要从广场隐藏的板块..."
        aria-label="选择屏蔽板块"
        class="flex-1 text-xs"
      />
      <Input
        v-else
        v-model="pattern"
        name="ns-mute-pattern"
        no-autofill
        :placeholder="kind === 'keyword' ? '输入屏蔽关键词（如 推广、抽奖）' : '输入作者用户名'"
        class="h-9 flex-1 text-xs"
        @keydown.enter.prevent="addRule"
      />
      <Button size="md" :disabled="!pattern.trim()" @click="addRule">
        <Plus class="h-3.5 w-3.5" />
        添加
      </Button>
    </div>

    <div v-if="ns.muteRules.length > 0" class="flex flex-wrap gap-1.5 pt-1">
      <span
        v-for="rule in ns.muteRules"
        :key="rule.id"
        class="glass-pill inline-flex items-center gap-1.5 rounded-lg px-2.5 py-1 text-xs"
      >
        <span class="text-[10px] text-primary font-medium">{{ kindLabel[rule.kind] }}</span>
        <span>{{ rule.pattern }}</span>
        <button
          type="button"
          class="text-muted-foreground hover:text-destructive cursor-pointer"
          aria-label="移除屏蔽规则"
          @click="removeRule(rule.id)"
        >
          <X class="h-3 w-3" />
        </button>
      </span>
    </div>
  </section>
</template>
