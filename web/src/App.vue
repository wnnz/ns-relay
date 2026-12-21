<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { ConfigProvider } from 'reka-ui'
import AppShell from '@/components/layout/AppShell.vue'
import ToastHost from '@/components/ui/ToastHost.vue'
import { useTheme } from '@/composables/useTheme'

useTheme()

const route = useRoute()
const isPublic = computed(() => Boolean(route.meta.public))
const keepAliveViews = ['FeedView', 'SearchView', 'NotificationsView', 'LibraryView']
</script>

<template>
  <ConfigProvider :scroll-body="false">
    <RouterView v-if="isPublic" />
    <AppShell v-else>
      <RouterView v-slot="{ Component }">
        <KeepAlive :include="keepAliveViews">
          <component :is="Component" />
        </KeepAlive>
      </RouterView>
    </AppShell>
    <ToastHost />
  </ConfigProvider>
</template>
