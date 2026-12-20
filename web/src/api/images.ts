import { apiRequest } from './http'
import type { HostedImage, NodeImageStatus, UploadedImage } from '@/types/account'

export const imagesApi = {
  status: () => apiRequest<NodeImageStatus>('/images/config'),
  saveKey: (apiKey: string) =>
    apiRequest<NodeImageStatus>('/images/config', {
      method: 'POST',
      body: JSON.stringify({ apiKey }),
    }),
  deleteKey: () => apiRequest<NodeImageStatus>('/images/config', { method: 'DELETE' }),
  upload: (file: File) => {
    const fd = new FormData()
    fd.append('image', file)
    return apiRequest<UploadedImage>('/images/upload', {
      method: 'POST',
      body: fd,
    })
  },
  list: () => apiRequest<HostedImage[]>('/images'),
  remove: (id: string) => apiRequest<{ ok: boolean }>(`/images/${encodeURIComponent(id)}`, { method: 'DELETE' }),
}
