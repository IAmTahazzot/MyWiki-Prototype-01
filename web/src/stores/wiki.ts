import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { api } from '@/services/api'
import type { Category, Entry, EntryInput } from '@/types/wiki'

export const useWikiStore = defineStore('wiki', () => {
  const categories = ref<Category[]>([])
  const entries = ref<Entry[]>([])
  const activeCategoryId = ref('')
  const activeTag = ref('')
  const searchQuery = ref('')
  const sortBy = ref<'recent' | 'category' | 'tag'>('recent')
  const loading = ref(false)
  const error = ref('')
  const hasMore = ref(false)

  const activeCategory = computed(
    () => categories.value.find((category) => category.id === activeCategoryId.value) ?? null,
  )

  async function loadCategories() {
    categories.value = await api.listCategories()
  }

  async function loadEntries() {
    loading.value = true
    error.value = ''
    try {
      const params = entryParams()
      if (searchQuery.value.trim()) params.set('q', searchQuery.value.trim())
      if (activeCategoryId.value) params.set('category_id', activeCategoryId.value)
      if (activeTag.value) params.set('tag', activeTag.value)
      params.set('offset', '0')
      const response = await api.listEntries(params)
      entries.value = response.items
      hasMore.value = response.items.length === response.limit
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : 'Could not load entries'
    } finally {
      loading.value = false
    }
  }

  function entryParams() {
    return new URLSearchParams({ limit: '100', sort: sortBy.value })
  }

  async function loadMoreEntries() {
    if (!hasMore.value || loading.value) return
    loading.value = true
    error.value = ''
    try {
      const params = entryParams()
      params.set('offset', String(entries.value.length))
      if (searchQuery.value.trim()) params.set('q', searchQuery.value.trim())
      if (activeCategoryId.value) params.set('category_id', activeCategoryId.value)
      if (activeTag.value) params.set('tag', activeTag.value)
      const response = await api.listEntries(params)
      entries.value = [...entries.value, ...response.items]
      hasMore.value = response.items.length === response.limit
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : 'Could not load more entries'
    } finally {
      loading.value = false
    }
  }

  async function loadDashboard() {
    error.value = ''
    try {
      await Promise.all([loadCategories(), loadEntries()])
    } catch (cause) {
      error.value = cause instanceof Error ? cause.message : 'Could not load your wiki'
    }
  }

  async function refreshEntries() {
    await loadEntries()
  }

  async function createCategory(name: string) {
    const category = await api.createCategory(name.trim())
    categories.value = [...categories.value, category].sort((a, b) =>
      a.name.localeCompare(b.name),
    )
    return category
  }

  async function renameCategory(id: string, name: string) {
    const category = await api.updateCategory(id, name.trim())
    categories.value = categories.value
      .map((item) => (item.id === id ? category : item))
      .sort((a, b) => a.name.localeCompare(b.name))
  }

  async function deleteCategory(id: string) {
    await api.deleteCategory(id)
    categories.value = categories.value.filter((category) => category.id !== id)
    if (activeCategoryId.value === id) activeCategoryId.value = ''
    await refreshEntries()
  }

  async function createEntry(input: EntryInput) {
    const entry = await api.createEntry(input)
    await refreshEntries()
    return entry
  }

  async function updateEntry(id: string, input: EntryInput) {
    const entry = await api.updateEntry(id, input)
    await refreshEntries()
    return entry
  }

  async function deleteEntry(id: string) {
    await api.deleteEntry(id)
    entries.value = entries.value.filter((entry) => entry.id !== id)
  }

  function setCategoryFilter(id: string) {
    activeCategoryId.value = activeCategoryId.value === id ? '' : id
    activeTag.value = ''
    void refreshEntries()
  }

  function setTagFilter(tag: string) {
    activeTag.value = activeTag.value === tag ? '' : tag
    void refreshEntries()
  }

  return {
    categories,
    entries,
    activeCategoryId,
    activeCategory,
    activeTag,
    searchQuery,
    sortBy,
    loading,
    error,
    hasMore,
    loadDashboard,
    refreshEntries,
    loadMoreEntries,
    createCategory,
    renameCategory,
    deleteCategory,
    createEntry,
    updateEntry,
    deleteEntry,
    setCategoryFilter,
    setTagFilter,
  }
})
