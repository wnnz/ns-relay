import { apiRequest } from './http'
import type { GateAuthStatus } from '@/types/account'

export const authApi = {
  status: () => apiRequest<GateAuthStatus>('/auth/status'),
  setup: (username: string, password: string) =>
    apiRequest<GateAuthStatus>('/auth/setup', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  login: (username: string, password: string) =>
    apiRequest<GateAuthStatus>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  logout: () => apiRequest<{ ok: boolean }>('/auth/logout', { method: 'POST' }),
  changePassword: (currentPassword: string, newPassword: string) =>
    apiRequest<{ ok: boolean }>('/auth/password', {
      method: 'PUT',
      body: JSON.stringify({ currentPassword, newPassword }),
    }),
}
