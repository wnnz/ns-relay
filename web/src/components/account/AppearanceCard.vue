<script setup lang="ts">
import { ref, watch } from 'vue'
import { Check, Orbit, Palette, RotateCcw, Terminal } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import Input from '@/components/ui/Input.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import { ACCENT_PRESETS, DEFAULT_ACCENT_HEX, normalizeHex } from '@/lib/themeAccent'
import { SKINS, type SkinId } from '@/lib/skins'
import { usePreferencesStore, type GlassIntensity, type ThemeMode } from '@/stores/preferences'

const prefs = usePreferencesStore()
const hexInput = ref(prefs.accentColor)

watch(
  () => prefs.accentColor,
  (val) => {
    hexInput.value = val
  },
)

function skinIcon(id: SkinId) {
  if (id === 'codex') return Terminal
  if (id === 'antigravity') return Orbit
  return Palette
}

function onColorPickerInput(event: Event) {
  prefs.setAccentColor((event.target as HTMLInputElement).value)
}

function commitHexInput() {
  const valid = normalizeHex(hexInput.value)
  if (valid) prefs.setAccentColor(valid)
  else hexInput.value = prefs.accentColor
}
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-4">
    <div class="flex items-center gap-2.5">
      <GlassIconBadge :icon="Palette" tone="violet" size="sm" />
      <h2 class="text-sm font-semibold">外观、皮肤伪装与主题色</h2>
    </div>

    <div class="space-y-2">
      <p class="text-xs font-medium text-muted-foreground">
        {{
          prefs.canUseDisguiseSkin
            ? '界面皮肤与桌面伪装（也可点击侧边栏顶部外观图标快速切换）'
            : '界面皮肤（伪装模式仅支持桌面端使用，手机和平板端固定为默认毛玻璃）'
        }}
      </p>
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
        <button
          v-for="s in SKINS"
          :key="s.id"
          type="button"
          :disabled="s.id !== 'default' && !prefs.canUseDisguiseSkin"
          class="flex items-center gap-3 rounded-xl border p-3 text-left transition-[color,background-color,border-color,box-shadow] duration-150"
          :class="
            s.id !== 'default' && !prefs.canUseDisguiseSkin
              ? 'glass-pill opacity-50 cursor-not-allowed text-muted-foreground'
              : prefs.skin === s.id
                ? 'border-primary bg-primary/12 text-foreground shadow-xs cursor-pointer'
                : 'glass-pill text-foreground hover:border-primary/35 cursor-pointer'
          "
          @click="prefs.setSkin(s.id)"
        >
          <span
            class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-white shadow-xs"
            :style="{ backgroundColor: s.swatchLight }"
          >
            <component :is="skinIcon(s.id)" class="h-4 w-4" />
          </span>
          <div class="min-w-0 flex-1">
            <p class="text-xs font-semibold truncate">{{ s.name }}</p>
            <p class="text-[11px] text-muted-foreground truncate">
              {{ s.id !== 'default' && !prefs.canUseDisguiseSkin ? '仅桌面端可用' : s.description }}
            </p>
          </div>
          <Check v-if="prefs.skin === s.id" class="h-4 w-4 shrink-0 text-primary" />
        </button>
      </div>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 pt-3 border-t border-border/60">
      <div class="space-y-2">
        <p class="text-xs font-medium text-muted-foreground">主题模式</p>
        <div class="grid grid-cols-3 gap-1.5">
          <Button
            v-for="m in ([['system', '跟随系统'], ['light', '浅色'], ['dark', '深色']] as [ThemeMode, string][])"
            :key="m[0]"
            size="sm"
            :variant="prefs.theme === m[0] ? 'default' : 'secondary'"
            @click="prefs.theme = m[0]"
          >
            {{ m[1] }}
          </Button>
        </div>
      </div>

      <div class="space-y-2">
        <p class="text-xs font-medium text-muted-foreground">毛玻璃模糊层次</p>
        <div class="grid grid-cols-3 gap-1.5">
          <Button
            v-for="g in ([['subtle', '清透'], ['balanced', '质感'], ['vivid', '深磨砂']] as [GlassIntensity, string][])"
            :key="g[0]"
            size="sm"
            :variant="prefs.glass === g[0] ? 'default' : 'secondary'"
            @click="prefs.glass = g[0]"
          >
            {{ g[1] }}
          </Button>
        </div>
      </div>
    </div>

    <div class="pt-3 border-t border-border/60 space-y-2.5">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <p class="text-xs font-medium text-muted-foreground">
          自定义主题色{{ prefs.skin === 'default' ? '（自动适配浅色与深色对比度）' : '（当前使用伪装皮肤预设配色，切回默认毛玻璃即生效）' }}
        </p>
        <Button
          v-if="prefs.accentColor !== DEFAULT_ACCENT_HEX"
          size="sm"
          variant="ghost"
          class="h-7 px-2 text-xs text-muted-foreground"
          @click="prefs.resetAccentColor()"
        >
          <RotateCcw class="h-3 w-3" />
          恢复默认
        </Button>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          v-for="preset in ACCENT_PRESETS"
          :key="preset.id"
          type="button"
          :title="`${preset.name} (${preset.hex})`"
          :aria-label="`选择主题色 ${preset.name}`"
          class="inline-flex h-8 items-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium transition-colors cursor-pointer"
          :class="
            prefs.accentColor === preset.hex
              ? 'border-primary bg-primary/12 text-foreground shadow-xs'
              : 'glass-pill text-muted-foreground hover:text-foreground'
          "
          @click="prefs.setAccentColor(preset.hex)"
        >
          <span
            class="inline-flex h-4 w-4 items-center justify-center rounded-md text-white shadow-xs"
            :style="{ backgroundColor: preset.hex }"
          >
            <Check v-if="prefs.accentColor === preset.hex" class="h-3 w-3" />
          </span>
          <span>{{ preset.name }}</span>
        </button>

        <div class="flex items-center gap-1.5">
          <label
            class="glass-pill inline-flex h-8 items-center gap-1.5 rounded-lg px-2 text-xs font-medium text-foreground cursor-pointer"
            title="自定义任意主题色"
          >
            <input
              type="color"
              :value="prefs.accentColor"
              aria-label="拾取自定义主题色"
              class="h-4 w-4 cursor-pointer rounded-md border-0 bg-transparent p-0"
              @input="onColorPickerInput"
            />
            <span>自定义</span>
          </label>
          <Input
            v-model="hexInput"
            name="ns-theme-hex"
            no-autofill
            placeholder="#1d5fa7"
            class="h-8 w-24 rounded-lg px-2 font-mono text-xs uppercase"
            @blur="commitHexInput"
            @keydown.enter.prevent="commitHexInput"
          />
        </div>
      </div>

      <div class="glass-panel rounded-xl px-3 py-2 flex flex-wrap items-center gap-2.5 text-xs">
        <span class="text-muted-foreground">实时预览：</span>
        <Badge variant="default">高亮标签</Badge>
        <span class="font-medium text-link underline underline-offset-3">柔和深色链接示例</span>
        <span class="ml-auto font-mono text-[11px] text-muted-foreground">{{ prefs.accentColor }}</span>
      </div>
    </div>
  </section>
</template>
