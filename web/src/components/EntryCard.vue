<script setup lang="ts">
import { computed } from 'vue'
import { ArrowUpRight } from '@lucide/vue'
import type { Category, Entry } from '@/types/wiki'
import { categoryColor } from '@/utils/categoryColor'

const props = defineProps<{ entry: Entry; categories: Category[]; index: number }>()
const category = computed(() => props.categories.find((item) => item.id === props.entry.categoryId))
const title = computed(() => props.entry.title?.trim() || 'Untitled thought')
const preview = computed(() => props.entry.body.trim())
const dateLabel = computed(() =>
  new Intl.DateTimeFormat('en', { month: 'short', day: 'numeric' }).format(new Date(props.entry.updatedAt)),
)
</script>

<template>
  <RouterLink class="entry-card" :class="`card-tone-${index % 5}`" :to="`/entries/${entry.id}`">
    <div class="entry-card-topline">
      <span class="entry-date">{{ dateLabel }}</span>
      <ArrowUpRight :size="17" class="card-arrow" />
    </div>
    <h2>{{ title }}</h2>
    <p class="entry-preview">{{ preview }}</p>
    <div class="entry-card-footer">
      <span v-if="category" class="category-chip" :style="categoryColor(category.name)">
        <span class="chip-dot"></span>{{ category.name }}
      </span>
      <span v-else class="category-chip uncategorized">Uncategorized</span>
      <span class="card-tag-count" v-if="entry.tags.length">{{ entry.tags.length }} {{ entry.tags.length === 1 ? 'tag' : 'tags' }}</span>
    </div>
  </RouterLink>
</template>
