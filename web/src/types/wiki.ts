export interface Category {
  id: string
  name: string
  createdAt: string
  updatedAt: string
}

export interface Entry {
  id: string
  categoryId: string | null
  title: string | null
  body: string
  tags: string[]
  createdAt: string
  updatedAt: string
}

export interface EntryInput {
  categoryId: string | null
  title: string | null
  body: string
  tags: string[]
}

export interface EntryListResponse {
  items: Entry[]
  limit: number
  offset: number
}
