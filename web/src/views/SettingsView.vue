<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { LogOut, Settings } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import SessionCredentialCard from '@/components/account/SessionCredentialCard.vue'
import AutoCheckinCard from '@/components/account/AutoCheckinCard.vue'
import PushConfigCard from '@/components/account/PushConfigCard.vue'
import WatchRulesCard from '@/components/account/WatchRulesCard.vue'
import MuteRulesCard from '@/components/account/MuteRulesCard.vue'
import NodeImageConfigCard from '@/components/account/NodeImageConfigCard.vue'
import AppearanceCard from '@/components/account/AppearanceCard.vue'
import UpdateCard from '@/components/account/UpdateCard.vue'
import PasswordUpdateCard from '@/components/account/PasswordUpdateCard.vue'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

type SettingsTab = 'account' | 'monitor' | 'filter' | 'appearance' | 'security' | 'update'
const activeTab = ref<SettingsTab>('account')

const tabs: Array<{ value: SettingsTab; label: string }> = [
  { value: 'account', label: '账号与签到' },
  { value: 'monitor', label: '推送与蹲鸡' },
  { value: 'filter', label: '净化与图床' },
  { value: 'appearance', label: '外观设置' },
  { value: 'security', label: '门禁安全' },
  { value: 'update', label: '版本更新' },
]

async function handleLogout() {
  await auth.logout()
  void router.replace('/login')
}
</script>

<template>
  <div class="w-full space-y-3">
    <PageHeader title="偏好与凭证中心" :icon="Settings" tone="violet">
      <template #title-extra>
        <Badge variant="outline" class="hidden min-[380px]:inline-flex shrink-0 font-mono text-[10px]">
          {{ auth.username }}
        </Badge>
      </template>

      <template #actions>
        <Button size="sm" variant="ghost" class="text-destructive" @click="handleLogout">
          <LogOut class="h-3.5 w-3.5" />
          退出
        </Button>
      </template>
    </PageHeader>

    <SegmentedTabs v-model="activeTab" :items="tabs" aria-label="设置分组" />

    <template v-if="activeTab === 'account'">
      <SessionCredentialCard />
      <AutoCheckinCard />
    </template>

    <template v-else-if="activeTab === 'monitor'">
      <PushConfigCard />
      <WatchRulesCard />
    </template>

    <template v-else-if="activeTab === 'filter'">
      <MuteRulesCard />
      <NodeImageConfigCard />
    </template>

    <template v-else-if="activeTab === 'appearance'">
      <AppearanceCard />
    </template>

    <template v-else-if="activeTab === 'security'">
      <PasswordUpdateCard />
    </template>

    <template v-else>
      <UpdateCard />
    </template>
  </div>
</template>
