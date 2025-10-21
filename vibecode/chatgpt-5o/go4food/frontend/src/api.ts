const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8080'

export async function api<T>(path: string, opts: RequestInit = {}): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...(opts.headers||{}) },
    ...opts
  })
  if (!res.ok) throw new Error(await res.text())
  return res.json() as Promise<T>
}

export function post<T>(path: string, body: any) {
  return api<T>(path, { method: 'POST', body: JSON.stringify(body) })
}
export function put<T>(path: string, body: any) {
  return api<T>(path, { method: 'PUT', body: JSON.stringify(body) })
}
export function get<T>(path: string) {
  return api<T>(path)
}
