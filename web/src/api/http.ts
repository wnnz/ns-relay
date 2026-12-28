import { ApiRequestError, type ApiEnvelope } from '@/types/api'

const DEFAULT_TIMEOUT_MS = 45_000

export interface ApiRequestOptions extends RequestInit {
  timeoutMs?: number
}

let onUnauthorized: (() => void) | null = null

export function setUnauthorizedHandler(fn: () => void) {
  onUnauthorized = fn
}

export async function apiRequest<T>(path: string, init: ApiRequestOptions = {}): Promise<T> {
  const { timeoutMs = DEFAULT_TIMEOUT_MS, signal: externalSignal, ...fetchInit } = init
  const isFormData = fetchInit.body instanceof FormData
  const headers = new Headers(fetchInit.headers)
  if (!isFormData && fetchInit.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const controller = new AbortController()
  let timedOut = false
  const timer =
    timeoutMs > 0
      ? window.setTimeout(() => {
          timedOut = true
          controller.abort()
        }, timeoutMs)
      : null

  const onExternalAbort = () => controller.abort()
  if (externalSignal) {
    if (externalSignal.aborted) {
      controller.abort()
    } else {
      externalSignal.addEventListener('abort', onExternalAbort, { once: true })
    }
  }

  let resp: Response
  try {
    resp = await fetch(`/api/v1${path}`, {
      ...fetchInit,
      headers,
      credentials: 'include',
      signal: controller.signal,
    })
  } catch (err) {
    if (timedOut) {
      throw new ApiRequestError('TIMEOUT', '请求超时，请稍后重试', 408)
    }
    throw err
  } finally {
    if (timer !== null) window.clearTimeout(timer)
    externalSignal?.removeEventListener('abort', onExternalAbort)
  }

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
