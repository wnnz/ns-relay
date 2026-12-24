import { apiRequest } from './http'
import type {
  MuteRule,
  PushConfigView,
  PushUpdateInput,
  ScanSummary,
  UpdateApplyResult,
  UpdateConfig,
  UpdateStatus,
  WebPushStatus,
  WatchHit,
  WatchOptions,
  WatchRule,
} from '@/types/extras'

export const extrasApi = {
  getPushConfig: () => apiRequest<PushConfigView>('/push/config'),
  updatePushConfig: (payload: PushUpdateInput) =>
    apiRequest<PushConfigView>('/push/config', {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  testPush: () => apiRequest<{ ok: boolean }>('/push/test', { method: 'POST' }),
  webPushStatus: () => apiRequest<WebPushStatus>('/push/webpush/status'),
  webPushSubscribe: (payload: { endpoint: string; keys: { p256dh: string; auth: string } }) =>
    apiRequest<WebPushStatus>('/push/webpush/subscribe', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  webPushUnsubscribe: (endpoint: string) =>
    apiRequest<WebPushStatus>('/push/webpush/subscribe', {
      method: 'DELETE',
      body: JSON.stringify({ endpoint }),
    }),

  listWatchRules: () => apiRequest<WatchRule[]>('/watch/rules'),
  createWatchRule: (payload: {
    name: string
    category: string
    keywords: string
    excludeKeywords: string
  }) =>
    apiRequest<WatchRule>('/watch/rules', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  updateWatchRule: (
    id: number,
    payload: {
      name: string
      category: string
      keywords: string
      excludeKeywords: string
      enabled: boolean
    },
  ) =>
    apiRequest<WatchRule>(`/watch/rules/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  deleteWatchRule: (id: number) =>
    apiRequest<{ ok: boolean }>(`/watch/rules/${id}`, { method: 'DELETE' }),
  listWatchHits: () => apiRequest<WatchHit[]>('/watch/hits'),
  scanWatchNow: () => apiRequest<ScanSummary>('/watch/run', { method: 'POST' }),
  getWatchOptions: () => apiRequest<WatchOptions>('/watch/options'),
  saveWatchOptions: (payload: WatchOptions) =>
    apiRequest<WatchOptions>('/watch/options', {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),

  listMuteRules: () => apiRequest<MuteRule[]>('/mute/rules'),
  createMuteRule: (kind: MuteRule['kind'], pattern: string) =>
    apiRequest<MuteRule>('/mute/rules', {
      method: 'POST',
      body: JSON.stringify({ kind, pattern }),
    }),
  deleteMuteRule: (id: number) =>
    apiRequest<{ ok: boolean }>(`/mute/rules/${id}`, { method: 'DELETE' }),

  getUpdateStatus: () => apiRequest<UpdateStatus>('/system/update'),
  checkUpdate: () => apiRequest<UpdateStatus>('/system/update/check', { method: 'POST' }),
  saveUpdateConfig: (payload: UpdateConfig) =>
    apiRequest<UpdateStatus>('/system/update/config', {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  applyUpdate: () => apiRequest<UpdateApplyResult>('/system/update/apply', { method: 'POST' }),
}
