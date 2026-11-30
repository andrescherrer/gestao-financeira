<template>
  <div ref="rootRef" class="relative w-full">
    <div class="relative">
      <Input
        :id="inputId"
        type="text"
        autocomplete="off"
        :disabled="isLoading || disabled"
        :placeholder="placeholder"
        :class="[errorClass, 'pr-9']"
        :value="inputValue"
        @focus="openDropdown"
        @input="onInput"
        @keydown="onKeydown"
        @blur="(e: Event) => $emit('blur', e)"
      />
      <button
        type="button"
        class="absolute inset-y-0 right-0 flex items-center px-2 text-muted-foreground"
        :disabled="isLoading || disabled"
        tabindex="-1"
        @mousedown.prevent="toggleDropdown"
      >
        <ChevronsUpDown class="h-4 w-4 opacity-50" />
      </button>
    </div>

    <div
      v-if="open"
      class="absolute z-50 mt-1 max-h-60 w-full overflow-auto rounded-md border bg-popover p-1 text-popover-foreground shadow-md"
    >
      <button
        v-if="showEmptyOption"
        type="button"
        class="flex w-full cursor-pointer items-center rounded-sm px-2 py-1.5 text-left text-sm outline-none hover:bg-accent hover:text-accent-foreground"
        :class="!modelValue ? 'bg-accent text-accent-foreground' : ''"
        @mousedown.prevent="selectCategory('')"
      >
        <span class="text-muted-foreground">{{ emptyLabel }}</span>
      </button>

      <button
        v-for="(category, index) in filteredCategories"
        :key="category.category_id"
        type="button"
        class="flex w-full cursor-pointer items-center rounded-sm px-2 py-1.5 text-left text-sm outline-none hover:bg-accent hover:text-accent-foreground"
        :class="{
          'bg-accent text-accent-foreground':
            category.category_id === modelValue || index === highlightedIndex,
        }"
        @mousedown.prevent="selectCategory(category.category_id)"
        @mouseenter="highlightedIndex = index"
      >
        {{ category.name }}
      </button>

      <div
        v-if="filteredCategories.length === 0"
        class="px-2 py-1.5 text-sm text-muted-foreground"
      >
        Nenhuma categoria encontrada
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useCategoriesStore } from '@/stores/categories'
import { Input } from '@/components/ui/input'
import { ChevronsUpDown } from 'lucide-vue-next'

interface Props {
  modelValue?: string
  placeholder?: string
  emptyLabel?: string
  showEmptyOption?: boolean
  disabled?: boolean
  error?: boolean
  inputId?: string
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: 'Buscar categoria...',
  emptyLabel: 'Selecione uma categoria',
  showEmptyOption: true,
  disabled: false,
  error: false,
  inputId: undefined,
})

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'blur': [event: Event]
}>()

const categoriesStore = useCategoriesStore()
const rootRef = ref<HTMLElement | null>(null)
const open = ref(false)
const searchQuery = ref('')
const highlightedIndex = ref(0)

const activeCategories = computed(() =>
  [...categoriesStore.categories]
    .filter((category) => category.is_active)
    .sort((a, b) => a.name.localeCompare(b.name, 'pt-BR', { sensitivity: 'base' })),
)

const selectedCategory = computed(() =>
  activeCategories.value.find((c) => c.category_id === props.modelValue),
)

const inputValue = computed(() => {
  if (open.value) return searchQuery.value
  return selectedCategory.value?.name || ''
})

const filteredCategories = computed(() => {
  const query = searchQuery.value.trim().toLocaleLowerCase('pt-BR')
  if (!query) return activeCategories.value
  return activeCategories.value.filter((category) =>
    category.name.toLocaleLowerCase('pt-BR').includes(query),
  )
})

const isLoading = computed(() => categoriesStore.isLoading)

const errorClass = computed(() => (props.error ? 'border-destructive' : ''))

watch(
  () => props.modelValue,
  () => {
    if (!open.value) {
      searchQuery.value = selectedCategory.value?.name || ''
    }
  },
)

watch(filteredCategories, () => {
  highlightedIndex.value = 0
})

onMounted(async () => {
  if (categoriesStore.categories.length === 0) {
    await categoriesStore.listCategories(true)
  }
  document.addEventListener('mousedown', onClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('mousedown', onClickOutside)
})

function onClickOutside(event: MouseEvent) {
  if (!rootRef.value?.contains(event.target as Node)) {
    closeDropdown()
  }
}

function openDropdown() {
  if (props.disabled || isLoading.value) return
  open.value = true
  searchQuery.value = ''
  highlightedIndex.value = 0
}

function closeDropdown() {
  open.value = false
  searchQuery.value = selectedCategory.value?.name || ''
}

function toggleDropdown() {
  if (open.value) {
    closeDropdown()
  } else {
    openDropdown()
  }
}

function onInput(event: Event) {
  const target = event.target as HTMLInputElement
  searchQuery.value = target.value
  open.value = true
  highlightedIndex.value = 0
}

function selectCategory(categoryId: string) {
  emit('update:modelValue', categoryId)
  open.value = false
  searchQuery.value =
    activeCategories.value.find((c) => c.category_id === categoryId)?.name || ''
}

function onKeydown(event: KeyboardEvent) {
  if (!open.value && (event.key === 'ArrowDown' || event.key === 'Enter')) {
    openDropdown()
    event.preventDefault()
    return
  }

  if (!open.value) return

  if (event.key === 'ArrowDown') {
    event.preventDefault()
    if (filteredCategories.value.length === 0) return
    highlightedIndex.value = (highlightedIndex.value + 1) % filteredCategories.value.length
  } else if (event.key === 'ArrowUp') {
    event.preventDefault()
    if (filteredCategories.value.length === 0) return
    highlightedIndex.value =
      (highlightedIndex.value - 1 + filteredCategories.value.length) %
      filteredCategories.value.length
  } else if (event.key === 'Enter') {
    event.preventDefault()
    const category = filteredCategories.value[highlightedIndex.value]
    if (category) {
      selectCategory(category.category_id)
    } else if (props.showEmptyOption && !searchQuery.value.trim()) {
      selectCategory('')
    }
  } else if (event.key === 'Escape') {
    event.preventDefault()
    closeDropdown()
  }
}
</script>
