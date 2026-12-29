<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, MoreHorizontal, Pencil, Plus, Trash2, X } from '@lucide/vue'
import { useWikiStore } from '@/stores/wiki'
import { api } from '@/services/api'
import { categoryColor } from '@/utils/categoryColor'
import type { Category, Entry } from '@/types/wiki'
import EntryEditorDialog from '@/components/EntryEditorDialog.vue'

const route = useRoute()
const router = useRouter()
const store = useWikiStore()
const entry = ref<Entry | null>(null)
const category = ref<Category | null>(null)
const loading = ref(true)
const pageError = ref('')
const menuOpen = ref(false)
const editorOpen = ref(false)
const tagEditor = ref('')
const addingTag = ref(false)

const title = computed(() => entry.value?.title?.trim() || 'Untitled thought')
const dateLabel = computed(() =>
  entry.value
    ? new Intl.DateTimeFormat('en', { month: 'long', day: 'numeric', year: 'numeric' }).format(new Date(entry.value.updatedAt))
    : '',
)

async function loadEntry() {
  const id = String(route.params.id)
  loading.value = true
  pageError.value = ''
  try {
    entry.value = await api.getEntry(id)
    category.value = entry.value.categoryId
      ? (store.categories.find((item) => item.id === entry.value?.categoryId) ?? null)
      : null
    if (!store.categories.length) {
      await store.loadDashboard()
      category.value = entry.value.categoryId
        ? (store.categories.find((item) => item.id === entry.value?.categoryId) ?? null)
        : null
    }
  } catch (cause) {
    pageError.value = cause instanceof Error ? cause.message : 'Could not load entry'
  } finally {
    loading.value = false
  }
}

onMounted(() => void loadEntry())
watch(() => route.params.id, () => void loadEntry())
watch(() => store.categories, (categories) => {
  category.value = categories.find((item) => item.id === entry.value?.categoryId) ?? null
})

async function deleteEntry() {
  if (!entry.value || !window.confirm('Delete this entry? This can’t be undone.')) return
  try {
    await store.deleteEntry(entry.value.id)
    await router.push('/')
  } catch (cause) {
    pageError.value = cause instanceof Error ? cause.message : 'Could not delete entry'
  }
}

async function saveTags(nextTags: string[]) {
  if (!entry.value) return
  try {
    entry.value = await store.updateEntry(entry.value.id, {
      title: entry.value.title,
      body: entry.value.body,
      categoryId: entry.value.categoryId,
      tags: nextTags,
    })
    tagEditor.value = ''
    addingTag.value = false
  } catch (cause) {
    pageError.value = cause instanceof Error ? cause.message : 'Could not update tags'
  }
}

async function renameTag(oldTag: string) {
  const name = window.prompt('Rename tag', oldTag)
  if (!name?.trim() || name.trim().toLowerCase() === oldTag) return
  await saveTags(entry.value?.tags.map((tag) => (tag === oldTag ? name.trim() : tag)) ?? [])
}
</script>

<template>
  <div class="detail-page page-wrap">
    <div class="detail-topbar">
      <button class="back-link" @click="router.push('/')"><ArrowLeft :size="17" /> Back to your space</button>
      <div class="detail-menu-wrap">
        <button class="icon-button detail-menu-button" aria-label="Entry options" :aria-expanded="menuOpen" @click="menuOpen = !menuOpen">
          <MoreHorizontal :size="22" />
        </button>
        <div v-if="menuOpen" class="entry-menu">
          <button @click="editorOpen = true; menuOpen = false"><Pencil :size="15" /> Edit entry</button>
          <button class="danger-item" @click="deleteEntry"><Trash2 :size="15" /> Delete entry</button>
        </div>
      </div>
    </div>

    <div v-if="loading" class="loading-state"><span class="loading-dot"></span> Finding your note…</div>
    <div v-else-if="pageError" class="error-state" role="alert"><strong>Something went wrong.</strong><span>{{ pageError }}</span><button class="button-quiet" @click="loadEntry">Try again</button></div>
    <article v-else-if="entry" class="entry-detail">
      <div class="detail-meta">
        <span v-if="category" class="category-chip detail-category" :style="categoryColor(category.name)">
          <span class="chip-dot"></span>{{ category.name }}
        </span>
        <span v-else class="category-chip uncategorized detail-category">Uncategorized</span>
        <span class="meta-separator"></span>
        <span class="detail-date">Updated {{ dateLabel }}</span>
      </div>

      <div class="detail-tags" aria-label="Entry tags">
        <div v-for="tag in entry.tags" :key="tag" class="editable-tag">
          <button class="tag-label" @click="store.setTagFilter(tag); router.push('/')">#{{ tag }}</button>
          <button class="tag-action" :aria-label="`Rename ${tag}`" @click="renameTag(tag)"><Pencil :size="12" /></button>
          <button class="tag-action" :aria-label="`Delete ${tag}`" @click="saveTags(entry?.tags.filter((item) => item !== tag) ?? [])"><X :size="13" /></button>
        </div>
        <form v-if="addingTag" class="add-tag-form" @submit.prevent="saveTags([...entry.tags, tagEditor])">
          <input v-model="tagEditor" aria-label="New tag name" placeholder="tag name" autofocus />
          <button class="tag-action" aria-label="Save tag"><Plus :size="14" /></button>
          <button type="button" class="tag-action" aria-label="Cancel adding tag" @click="addingTag = false; tagEditor = ''"><X :size="13" /></button>
        </form>
        <button v-else class="add-tag-button" @click="addingTag = true"><Plus :size="13" /> Add tag</button>
      </div>

      <div class="detail-rule"></div>
      <h1>{{ title }}</h1>
      <div class="entry-body">{{ entry.body }}</div>
      <p class="detail-endmark">✳</p>
    </article>
    <EntryEditorDialog v-if="editorOpen && entry" :entry="entry" @close="editorOpen = false" @saved="editorOpen = false; loadEntry()" />
  </div>
</template>
