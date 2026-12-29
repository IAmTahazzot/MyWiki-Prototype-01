<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { BookOpen, CirclePlus, Folder, LayoutDashboard, Tags } from '@lucide/vue'
import { useWikiStore } from '@/stores/wiki'
import { categoryColor } from '@/utils/categoryColor'
import CategoryManagerDialog from '@/components/CategoryManagerDialog.vue'
import EntryEditorDialog from '@/components/EntryEditorDialog.vue'

const store = useWikiStore()
const router = useRouter()
const creatingEntry = ref(false)
const managingCategories = ref(false)
</script>

<template>
  <aside class="sidebar">
    <RouterLink class="brand rail-control" to="/" aria-label="Morrow home" data-tooltip="Morrow">
      <span class="brand-mark"><BookOpen :size="20" :stroke-width="2.1" /></span>
    </RouterLink>

    <div class="rail-group">
      <button class="rail-control new-entry-button" aria-label="New entry" data-tooltip="New entry" @click="creatingEntry = true">
        <CirclePlus :size="21" />
      </button>
      <RouterLink class="rail-control nav-link" to="/" aria-label="Dashboard" data-tooltip="Dashboard">
        <LayoutDashboard :size="20" />
      </RouterLink>
      <button class="rail-control nav-link" aria-label="Manage categories" data-tooltip="Manage categories" @click="managingCategories = true">
        <Tags :size="20" />
      </button>
    </div>

    <div v-if="store.categories.length" class="rail-divider"></div>
    <nav v-if="store.categories.length" class="category-nav" aria-label="Categories">
      <button
        v-for="category in store.categories"
        :key="category.id"
        class="rail-control category-rail-control"
        :class="{ selected: store.activeCategoryId === category.id && router.currentRoute.value.name === 'dashboard' }"
        :aria-label="category.name"
        :data-tooltip="category.name"
        @click="router.push('/'); store.setCategoryFilter(category.id)"
      >
        <Folder :size="18" :style="{ color: categoryColor(category.name).color }" />
      </button>
    </nav>

    <button class="rail-control rail-bottom" aria-label="Saved entries" :data-tooltip="`${store.entries.length} saved entries`">
      <span class="avatar">M</span>
    </button>
  </aside>

  <EntryEditorDialog
    v-if="creatingEntry"
    @close="creatingEntry = false"
    @saved="creatingEntry = false; router.push('/')"
  />
  <CategoryManagerDialog v-if="managingCategories" @close="managingCategories = false" />
</template>
