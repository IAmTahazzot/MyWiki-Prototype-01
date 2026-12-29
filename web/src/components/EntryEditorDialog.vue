<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { X } from '@lucide/vue'
import { useWikiStore } from '@/stores/wiki'
import type { Entry, EntryInput } from '@/types/wiki'

const props = defineProps<{ entry?: Entry }>()
const emit = defineEmits<{ close: []; saved: [entry: Entry] }>()
const store = useWikiStore()

const title = ref(props.entry?.title ?? '')
const body = ref(props.entry?.body ?? '')
const categoryId = ref(props.entry?.categoryId ?? '')
const tagsInput = ref(props.entry?.tags.join(', ') ?? '')
const saving = ref(false)
const formError = ref('')
const isEditing = computed(() => Boolean(props.entry))

watch(
  () => store.categories,
  (categories) => {
    if (categoryId.value && !categories.some((category) => category.id === categoryId.value)) {
      categoryId.value = ''
    }
  },
)

async function saveEntry() {
  formError.value = ''
  if (!body.value.trim()) {
    formError.value = 'Add a little something to remember.'
    return
  }

  const input: EntryInput = {
    title: title.value.trim() || null,
    body: body.value.trim(),
    categoryId: categoryId.value || null,
    tags: tagsInput.value.split(',').map((tag) => tag.trim()).filter(Boolean),
  }

  saving.value = true
  try {
    const saved = props.entry
      ? await store.updateEntry(props.entry.id, input)
      : await store.createEntry(input)
    emit('saved', saved)
  } catch (cause) {
    formError.value = cause instanceof Error ? cause.message : 'Could not save your entry'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="dialog-backdrop" @click.self="emit('close')">
    <section class="editor-dialog" role="dialog" aria-modal="true" :aria-label="isEditing ? 'Edit entry' : 'New entry'">
      <header class="dialog-header">
        <div>
          <span class="eyebrow">{{ isEditing ? 'MAKE IT YOURS' : 'SAVE A THOUGHT' }}</span>
          <h2>{{ isEditing ? 'Edit entry' : 'New entry' }}</h2>
        </div>
        <button class="icon-button" aria-label="Close dialog" @click="emit('close')"><X :size="19" /></button>
      </header>
      <form class="entry-form" @submit.prevent="saveEntry">
        <label>
          <span>Title <small>optional</small></span>
          <input v-model="title" maxlength="200" placeholder="Give this thought a name" autofocus />
        </label>
        <label>
          <span>Your note</span>
          <textarea v-model="body" rows="8" placeholder="Write it down, get it out of your head…" required></textarea>
        </label>
        <div class="form-row">
          <label>
            <span>Category</span>
            <select v-model="categoryId">
              <option value="">No category</option>
              <option v-for="category in store.categories" :key="category.id" :value="category.id">
                {{ category.name }}
              </option>
            </select>
          </label>
          <label>
            <span>Tags <small>comma separated</small></span>
            <input v-model="tagsInput" placeholder="ideas, reading, work" />
          </label>
        </div>
        <p v-if="formError" class="form-error" role="alert">{{ formError }}</p>
        <footer class="dialog-actions">
          <button type="button" class="button-quiet" @click="emit('close')">Cancel</button>
          <button class="button-primary" :disabled="saving">{{ saving ? 'Saving…' : 'Save entry' }}</button>
        </footer>
      </form>
    </section>
  </div>
</template>
