import { apiRequest } from './http'
import type {
  AccountInfo,
  AutoCheckinState,
  CheckinResult,
  DirectMessageThread,
  NotificationCounts,
  NotificationResponse,
  UserCommentResult,
  UserDiscussionResult,
  UserProfile,
} from '@/types/account'

export const accountApi = {
  status: () => apiRequest<AccountInfo>('/account/status'),
  importCookie: (raw: string, userAgent = '') =>
    apiRequest<AccountInfo>('/account/cookie', {
      method: 'POST',
      body: JSON.stringify({ raw, userAgent }),
    }),
  unbind: () => apiRequest<{ bound: boolean }>('/account/cookie', { method: 'DELETE' }),
  healthCheck: () => apiRequest<AccountInfo>('/account/health-check', { method: 'POST' }),
  checkin: (random = true) =>
    apiRequest<CheckinResult>('/account/checkin', {
      method: 'POST',
      body: JSON.stringify({ random }),
    }),
  autoCheckinState: () => apiRequest<AutoCheckinState>('/account/auto-checkin'),
  updateAutoCheckin: (payload: { enabled: boolean; random: boolean; hour: number; minute: number }) =>
    apiRequest<AutoCheckinState>('/account/auto-checkin', {
      method: 'PUT',
      body: JSON.stringify(payload),
    }),
  notifications: (kind: 'reply' | 'at' | 'message' = 'reply') =>
    apiRequest<NotificationResponse>(`/notifications?kind=${encodeURIComponent(kind)}`),
  unreadCount: () => apiRequest<NotificationCounts>('/notifications/unread'),
  markNotificationsRead: (payload: { kind: 'reply' | 'at' | 'message'; ids?: number[]; all?: boolean }) =>
    apiRequest<NotificationCounts>('/notifications/read', {
      method: 'POST',
      body: JSON.stringify(payload),
    }),
  messageThread: (uid: number) => apiRequest<DirectMessageThread>(`/messages/${uid}`),
  sendMessage: (uid: number, content: string, markdown = false) =>
    apiRequest<DirectMessageThread>(`/messages/${uid}`, {
      method: 'POST',
      body: JSON.stringify({ content, markdown }),
    }),
  userProfile: (uid: number) => apiRequest<UserProfile>(`/users/${uid}`),
  resolveUserByName: (name: string) =>
    apiRequest<{ uid: number; username: string }>(`/users/by-name?name=${encodeURIComponent(name)}`),
  userPosts: (uid: number, page = 1) =>
    apiRequest<UserDiscussionResult>(`/users/${uid}/posts?page=${page}`),
  userComments: (uid: number, page = 1) =>
    apiRequest<UserCommentResult>(`/users/${uid}/comments?page=${page}`),
}
