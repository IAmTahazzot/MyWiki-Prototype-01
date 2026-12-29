<script setup lang="ts">
import { ref } from 'vue'
import { Folder, Pencil, Plus, Save, Trash2, X } from '@lucide/vue'
import { useWikiStore } from '@/stores/wiki'
import { categoryColor } from '@/utils/categoryColor'

const emit = defineEmits<{ close: [] }>()
const store = useWikiStore()
const newName = ref('')
const editingId = ref('')
const editingName = ref('')
const saving = ref(false)
const error = ref('')

async function createCategory() {
  if (!newName.value.trim()) return
  saving.value = true
  error.value = ''
  try {
    await store.createCategory(newName.value)
    newName.value = ''
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Could not create category'
  } finally {
    saving.value = false
  }
}

function startRename(id: string, name: string) {
  editingId.value = id
  editingName.value = name
  error.value = ''
}

async function saveRename(id: string) {
  if (!editingName.value.trim()) return
  saving.value = true
  error.value = ''
  try {
    await store.renameCategory(id, editingName.value)
    editingId.value = ''
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Could not rename category'
  } finally {
    saving.value = false
  }
}

async function removeCategory(id: string, name: string) {
  if (!window.confirm(`Delete category “${name}”?`)) return
  saving.value = true
  error.value = ''
  try {
    await store.deleteCategory(id)
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : 'Could not delete category'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="dialog-backdrop" @click.self="emit('close')">
    <section class="category-dialog" role="dialog" aria-modal="true" aria-labelledby="category-dialog-title">
      <header class="dialog-header">
        <div>
          <span class="eyebrow">KEEP IT ORGANIZED</span>
          <h2 id="category-dialog-title">Categories</h2>
        </div>
        <button class="icon-button" aria-label="Close category manager" @click="emit('close')"><X :size="19" /></button>
      </header>

      <form class="category-create-form" @submit.prevent="createCategory">
        <input v-model="newName" maxlength="100" placeholder="Create a category…" aria-label="New category name" />
        <button class="button-primary" :disabled="saving || !newName.trim()"><Plus :size="16" /> Add</button>
      </form>

      <div class="category-manager-list">
        <div v-if="!store.categories.length" class="category-manager-empty">
          <Folder :size="22" />
          <span>No categories yet. Add one above to get started.</span>
        </div>
        <div v-for="category in store.categories" :key="category.id" class="category-manager-row">
          <span class="category-manager-icon" :style="categoryColor(category.name)"><Folder :size="17" /></span>
          <input
            v-if="editingId === category.id"
            v-model="editingName"
            class="category-rename-input"
            maxlength="100"
            :aria-label="`Rename ${category.name}`"
            @keydown.enter.prevent="saveRename(category.id)"
            @keydown.esc="editingId = ''"
          />
          <strong v-else class="category-manager-name">{{ category.name }}</strong>
          <div class="category-manager-actions">
            <template v-if="editingId === category.id">
              <button class="category-manager-action save" :aria-label="`Save ${category.name}`" :disabled="saving" @click="saveRename(category.id)"><Save :size="15" /></button>
              <button class="category-manager-action" aria-label="Cancel rename" @click="editingId = ''"><X :size="15" /></button>
            </template>
            <template v-else>
              <button class="category-manager-action" :aria-label="`Rename ${category.name}`" :disabled="saving" @click="startRename(category.id, category.name)"><Pencil :size="15" /></button>
              <button class="category-manager-action delete" :aria-label="`Delete ${category.name}`" :disabled="saving" @click="removeCategory(category.id, category.name)"><Trash2 :size="15" /></button>
            </template>
          </div>
        </div>
      </div>

      <p v-if="error" class="form-error" role="alert">{{ error }}</p>
      <footer class="category-dialog-footer">{{ store.categories.length }} {{ store.categories.length === 1 ? 'category' : 'categories' }}</footer>
    </section>
  </div>
</template>
