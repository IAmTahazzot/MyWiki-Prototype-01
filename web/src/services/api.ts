import type { Category, Entry, EntryInput, EntryListResponse } from '@/types/wiki'

const apiBaseUrl = (import.meta.env.VITE_API_BASE_URL || '/api/v1').replace(/\/$/, '')

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  if (init.body) headers.set('Content-Type', 'application/json')

  const response = await fetch(`${apiBaseUrl}${path}`, { ...init, headers })
  if (!response.ok) {
    let message = `Request failed (${response.status})`
    try {
      const payload = (await response.json()) as { message?: string }
      if (payload.message) message = payload.message
    } catch {
      // Keep the HTTP status message when an error response is not JSON.
    }
    throw new Error(message)
  }
  if (response.status === 204) return undefined as T
  return (await response.json()) as T
}

export const api = {
  listCategories: () => request<Category[]>('/categories'),
  createCategory: (name: string) =>
    request<Category>('/categories', { method: 'POST', body: JSON.stringify({ name }) }),
  updateCategory: (id: string, name: string) =>
    request<Category>(`/categories/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify({ name }),
    }),
  deleteCategory: (id: string) =>
    request<void>(`/categories/${encodeURIComponent(id)}`, { method: 'DELETE' }),
  listEntries: (params: URLSearchParams) =>
    request<EntryListResponse>(`/entries?${params.toString()}`),
  getEntry: (id: string) => request<Entry>(`/entries/${encodeURIComponent(id)}`),
  createEntry: (input: EntryInput) =>
    request<Entry>('/entries', { method: 'POST', body: JSON.stringify(input) }),
  updateEntry: (id: string, input: EntryInput) =>
    request<Entry>(`/entries/${encodeURIComponent(id)}`, {
      method: 'PUT',
      body: JSON.stringify(input),
    }),
  deleteEntry: (id: string) =>
    request<void>(`/entries/${encodeURIComponent(id)}`, { method: 'DELETE' }),
}
