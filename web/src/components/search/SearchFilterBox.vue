<script setup lang="ts">
import { Loader2, Search, X } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import CategoryPills from '@/components/feed/CategoryPills.vue'
import type { Category } from '@/types/feed'

defineProps<{
  keyword: string
  categories: Category[]
  activeCategory: string
  activeCategoryName: string
  busy: boolean
}>()

const emit = defineEmits<{
  'update:keyword': [value: string]
  submit: []
  clear: []
  selectCategory: [slug: string]
}>()
</script>

<template>
  <section class="glass-card rounded-2xl p-4 space-y-3">
    <form class="flex items-center gap-2" @submit.prevent="emit('submit')">
      <div class="relative flex-1 min-w-0">
        <Input
          id="ns-page-search-input"
          :model-value="keyword"
          name="ns-page-search"
          no-autofill
          class="h-9 pr-9"
          :placeholder="`在「${activeCategoryName}」中搜索标题、关键词或作者...`"
          @update:model-value="emit('update:keyword', String($event))"
        />
        <Button
          v-if="keyword"
          variant="ghost"
          size="icon"
          aria-label="清空关键词"
          class="absolute right-1 top-1/2 -translate-y-1/2 h-7 w-7 rounded-md text-muted-foreground hover:text-foreground"
          @click="emit('clear')"
        >
          <X class="h-3.5 w-3.5" />
        </Button>
      </div>
      <Button type="submit" size="md" class="h-9 shrink-0" :disabled="!keyword.trim() || busy">
        <Loader2 v-if="busy" class="h-3.5 w-3.5 animate-spin" />
        <Search v-else class="h-3.5 w-3.5" />
        {{ busy ? '搜索中...' : '搜索' }}
      </Button>
    </form>

    <CategoryPills
      :categories="categories"
      :active="activeCategory"
      @select="emit('selectCategory', $event)"
    />
  </section>
</template>
