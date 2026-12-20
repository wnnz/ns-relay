<template>
  <div
    class="glass-card rounded-2xl divide-y divide-border/50 overflow-hidden"
    aria-busy="true"
    aria-label="正在加载帖子列表"
  >
    <div v-for="n in 10" :key="n" class="flex items-center gap-3 px-3.5 py-2.5 animate-pulse">
      <div class="h-8 w-8 rounded-xl bg-muted shrink-0" />
      <div class="min-w-0 flex-1 space-y-1.5">
        <div class="h-4 w-3/4 rounded-md bg-muted" />
        <div class="flex items-center gap-2">
          <div class="h-3 w-10 rounded-md bg-muted/80" />
          <div class="h-3 w-16 rounded-md bg-muted/70" />
          <div class="h-3 w-12 rounded-md bg-muted/60" />
        </div>
      </div>
      <div class="h-5 w-10 rounded-md bg-muted/80 shrink-0" />
    </div>
  </div>
</template>
