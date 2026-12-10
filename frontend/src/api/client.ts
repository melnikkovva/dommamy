export class ApiError extends Error {
  status: number
  constructor(message: string, status: number) {
    super(message)
    this.status = status
  }
}
export async function send<T>(method: string, url: string, body?: BodyInit, headers?: Record<string, string>): Promise<T> {
  const token = localStorage.getItem('auth_token')
  const mergedHeaders = { ...headers }
  if (token) {
    mergedHeaders['Authorization'] = 'Bearer ' + token
  }
  const res = await fetch(url, { method, body, headers: mergedHeaders })
  const text = await res.text()
  let data: any = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = null
    }
  }
  if (!res.ok) {
    if (res.status === 401 && url !== '/api/auth/login') {
      localStorage.removeItem('auth_token')
      localStorage.removeItem('auth_user')
      if (typeof window !== 'undefined' && window.location.pathname !== '/login') {
        window.location.replace('/login')
      }
    }
    throw new ApiError((data && data.error) || 'Ошибка сервера (код ' + res.status + ')', res.status)
  }
  return data as T
}
export function get<T>(url: string) {
  return send<T>('GET', url)
}
export async function getList<T>(url: string): Promise<T[]> {
  const data = await get<T[] | null>(url)
  return data || []
}
export function post<T>(url: string, body: unknown) {
  return send<T>('POST', url, JSON.stringify(body), { 'Content-Type': 'application/json' })
}
export function put<T>(url: string, body: unknown) {
  return send<T>('PUT', url, JSON.stringify(body), { 'Content-Type': 'application/json' })
}
export function upload<T>(url: string, file: File) {
  const form = new FormData()
  form.append('file', file)
  return send<T>('POST', url, form)
}
export async function downloadFile(url: string) {
  const token = localStorage.getItem('auth_token')
  const res = await fetch(url, { headers: token ? { Authorization: 'Bearer ' + token } : {} })
  if (!res.ok) {
    const text = await res.text()
    let data: any = null
    if (text) {
      try {
        data = JSON.parse(text)
      } catch {
        data = null
      }
    }
    if (res.status === 401 && url !== '/api/auth/login') {
      localStorage.removeItem('auth_token')
      localStorage.removeItem('auth_user')
      if (typeof window !== 'undefined' && window.location.pathname !== '/login') {
        window.location.replace('/login')
      }
    }
    throw new ApiError((data && data.error) || 'Ошибка сервера (код ' + res.status + ')', res.status)
  }
  const blobUrl = URL.createObjectURL(await res.blob())
  const filename = new URL(url, window.location.origin).pathname.split('/').pop() || 'check'
  const link = document.createElement('a')
  link.href = blobUrl
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  window.setTimeout(() => URL.revokeObjectURL(blobUrl), 1000)
}
export function remove<T>(url: string) {
  return send<T>('DELETE', url)
}
export function errorText(e: unknown) {
  return e instanceof Error ? e.message : 'Неизвестная ошибка'
}
