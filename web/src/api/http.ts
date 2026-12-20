import { ApiRequestError, type ApiEnvelope } from '@/types/api'

let onUnauthorized: (() => void) | null = null

export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn
}

export async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const isFormData = init.body instanceof FormData
  const headers = new Headers(init.headers)
  if (!isFormData && init.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const resp = await fetch(`/api/v1${path}`, {
    ...init,
    headers,
    credentials: 'include',
  })

  const payload = (await resp.json().catch(() => ({}))) as ApiEnvelope<T>
  if (!resp.ok || payload.error) {
    const code = payload.error?.code ?? 'HTTP_ERROR'
    const message = payload.error?.message ?? `请求失败 (${resp.status})`
    if (resp.status === 401 && code === 'UNAUTHORIZED' && onUnauthorized) {
      onUnauthorized()
    }
    throw new ApiRequestError(code, message, resp.status)
  }
  return payload.data as T
}
