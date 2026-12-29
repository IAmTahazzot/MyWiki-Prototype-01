<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Search, SlidersHorizontal, X } from '@lucide/vue'
import { useWikiStore } from '@/stores/wiki'
import { categoryColor } from '@/utils/categoryColor'
import EntryCard from '@/components/EntryCard.vue'
import EntryEditorDialog from '@/components/EntryEditorDialog.vue'

const store = useWikiStore()
const showEditor = ref(false)
const searchDraft = ref(store.searchQuery)
let searchTimer: ReturnType<typeof setTimeout> | undefined

const allTags = computed(() => [...new Set(store.entries.flatMap((entry) => entry.tags))].sort())
const heading = computed(() => store.activeCategory?.name || (store.activeTag ? `#${store.activeTag}` : 'Your little corner'))
const subheading = computed(() =>
  store.activeCategory || store.activeTag
    ? 'A few things tucked away here.'
    : 'A space for everything you want to remember.',
)

onMounted(() => {
  void store.loadDashboard()
})

watch(searchDraft, (value) => {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    store.searchQuery = value
    void store.refreshEntries()
  }, 250)
})

  watch(
    () => store.sortBy,
    () => void store.refreshEntries(),
  )

function clearFilters() {
  store.activeCategoryId = ''
  store.activeTag = ''
  store.searchQuery = ''
  searchDraft.value = ''
  void store.refreshEntries()
}
</script>

<template>
  <div class="dashboard-page page-wrap">
    <header class="dashboard-header">
      <div class="greeting">
        <span class="eyebrow">YOUR SPACE, YOUR PACE</span>
        <h1>{{ heading }}<span class="heading-period">.</span></h1>
        <p>{{ subheading }}</p>
      </div>
      <div class="header-note"><span class="sparkle">✳</span> Keep the good stuff close.</div>
    </header>

    <section class="dashboard-toolbar" aria-label="Search and filter entries">
      <label class="search-field">
        <Search :size="18" />
        <input v-model="searchDraft" type="search" placeholder="Search your notes, tags, anything…" />
        <button v-if="searchDraft" class="search-clear" aria-label="Clear search" @click="searchDraft = ''"><X :size="15" /></button>
      </label>
      <div class="sort-control">
        <SlidersHorizontal :size="16" />
        <select v-model="store.sortBy" aria-label="Sort entries">
          <option value="recent">Recently updated</option>
          <option value="category">By category</option>
          <option value="tag">By tag</option>
        </select>
      </div>
    </section>

    <div class="filter-row">
      <span class="filter-label">FILTER BY</span>
      <button
        v-for="category in store.categories"
        :key="category.id"
        class="filter-chip"
        :class="{ active: store.activeCategoryId === category.id }"
        :style="store.activeCategoryId === category.id ? categoryColor(category.name) : {}"
        @click="store.setCategoryFilter(category.id)"
      >{{ category.name }}</button>
      <span v-if="allTags.length" class="filter-divider"></span>
      <button
        v-for="tag in allTags"
        :key="tag"
        class="tag-filter"
        :class="{ active: store.activeTag === tag }"
        @click="store.setTagFilter(tag)"
      >#{{ tag }}</button>
      <button v-if="store.activeCategoryId || store.activeTag" class="clear-filters" @click="clearFilters">Clear filters <X :size="13" /></button>
    </div>

    <div class="section-divider">
      <span>{{ store.entries.length }} {{ store.entries.length === 1 ? 'ENTRY' : 'ENTRIES' }}</span>
      <span class="divider-line"></span>
      <span class="section-caption">A collection of your thoughts</span>
    </div>

    <div v-if="store.loading && !store.entries.length" class="loading-state">
      <span class="loading-dot"></span> Gathering your thoughts…
    </div>
    <div v-else-if="store.error && !store.entries.length" class="error-state" role="alert">
      <strong>We couldn’t open your wiki.</strong>
      <span>{{ store.error }}</span>
      <button class="button-quiet" @click="store.loadDashboard()">Try again</button>
    </div>
    <template v-else-if="store.entries.length">
      <div class="entry-grid">
        <EntryCard
          v-for="(entry, index) in store.entries"
          :key="entry.id"
          :entry="entry"
          :categories="store.categories"
          :index="index"
        />
      </div>
      <div v-if="store.error" class="inline-error" role="alert">
        {{ store.error }}
        <button @click="store.refreshEntries()">Retry</button>
      </div>
      <div v-if="store.hasMore" class="load-more-wrap">
        <button class="button-quiet" :disabled="store.loading" @click="store.loadMoreEntries()">
          {{ store.loading ? 'Loading…' : 'Load more entries' }}
        </button>
      </div>
    </template>
    <div v-else class="empty-state">
      <div class="empty-illustration"><span>✦</span><span>✳</span><span>✧</span></div>
      <h2>{{ store.searchQuery || store.activeTag || store.activeCategoryId ? 'Nothing here just yet' : 'Start collecting your thoughts' }}</h2>
      <p>{{ store.searchQuery || store.activeTag || store.activeCategoryId ? 'Try another search or clear your filters.' : 'The best ideas are the ones you remember. Save your first note.' }}</p>
      <button v-if="store.searchQuery || store.activeTag || store.activeCategoryId" class="button-quiet" @click="clearFilters">Clear filters</button>
      <button v-else class="button-primary" @click="showEditor = true">Create your first entry</button>
    </div>
    <EntryEditorDialog v-if="showEditor" @close="showEditor = false" @saved="showEditor = false" />
  </div>
</template>
