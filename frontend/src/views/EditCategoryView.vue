<template>
  <Layout>
    <div>
      <Breadcrumbs
        :items="[
          { label: 'Categorias', to: '/categories' },
          { label: category?.name || 'Editar', to: `/categories/${categoryId}` },
          { label: 'Editar' },
        ]"
      />

      <div class="mb-6">
        <h1 class="text-4xl font-bold mb-2">Editar Categoria</h1>
        <p class="text-muted-foreground">
          Atualize o nome e a descrição da categoria
        </p>
      </div>

      <div v-if="categoriesStore.isLoading && !initialValues" class="flex items-center justify-center py-12">
        <div class="text-center">
          <Loader2 class="mx-auto h-12 w-12 text-primary mb-4 animate-spin" />
          <p class="text-muted-foreground">Carregando categoria...</p>
        </div>
      </div>

      <Card
        v-else-if="categoriesStore.error && !initialValues"
        class="mb-6 border-destructive"
      >
        <CardContent class="p-4">
          <div class="flex items-center gap-2 mb-4">
            <AlertCircle class="h-4 w-4 text-destructive" />
            <p class="text-destructive">{{ categoriesStore.error }}</p>
          </div>
          <div class="flex gap-3">
            <Button variant="destructive" @click="handleRetry">
              Tentar novamente
            </Button>
            <Button variant="outline" @click="goBack">
              Voltar
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card v-else-if="initialValues">
        <CardHeader>
          <CardTitle>Informações da Categoria</CardTitle>
          <CardDescription>
            Altere o título e salve para aplicar as mudanças
          </CardDescription>
        </CardHeader>
        <CardContent>
          <CategoryForm
            ref="formRef"
            :initial-values="initialValues"
            :validation-schema="validationSchema"
            :is-submitting="isSubmitting"
            :error="error"
            submit-label="Salvar Alterações"
            @submit="handleSubmit"
            @cancel="goBack"
          />
        </CardContent>
      </Card>
    </div>
  </Layout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { toTypedSchema } from '@vee-validate/zod'
import { useCategoriesStore } from '@/stores/categories'
import Layout from '@/components/layout/Layout.vue'
import Breadcrumbs from '@/components/Breadcrumbs.vue'
import CategoryForm from '@/components/CategoryForm.vue'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { AlertCircle, Loader2 } from 'lucide-vue-next'
import { createCategorySchema } from '@/validations/category'
import type { CreateCategoryFormData, UpdateCategoryFormData } from '@/validations/category'
import type { UpdateCategoryRequest } from '@/api/types'

const route = useRoute()
const router = useRouter()
const categoriesStore = useCategoriesStore()
const formRef = ref<InstanceType<typeof CategoryForm> | null>(null)

const isSubmitting = ref(false)
const error = ref<string | null>(null)
const validationSchema = toTypedSchema(createCategorySchema)

const categoryId = computed(() => route.params.id as string)
const category = computed(() => categoriesStore.currentCategory)

const initialValues = computed<Partial<CreateCategoryFormData> | null>(() => {
  if (!category.value || category.value.category_id !== categoryId.value) {
    return null
  }
  return {
    name: category.value.name,
    description: category.value.description || '',
  }
})

onMounted(async () => {
  await loadCategory()
})

watch(
  () => route.params.id,
  async (newId) => {
    if (newId) {
      await loadCategory()
    }
  },
)

async function loadCategory() {
  if (!categoryId.value) return
  error.value = null
  try {
    await categoriesStore.getCategory(categoryId.value)
  } catch {
    // Erro tratado na store
  }
}

async function handleSubmit(values: CreateCategoryFormData | UpdateCategoryFormData) {
  error.value = null
  isSubmitting.value = true

  try {
    if (!values.name?.trim()) {
      throw new Error('Nome é obrigatório')
    }

    const payload: UpdateCategoryRequest = {
      name: values.name.trim(),
      description: values.description?.trim() || '',
    }

    const updated = await categoriesStore.updateCategory(categoryId.value, payload)

    const { toast } = await import('@/components/ui/toast')
    toast.success('Categoria atualizada!', {
      description: `O título agora é "${updated.name}".`,
    })

    router.push(`/categories/${categoryId.value}`)
  } catch (err: any) {
    const { translateError } = await import('@/utils/errorTranslations')
    const rawError =
      err.response?.data?.error ||
      err.response?.data?.message ||
      err.message ||
      'Erro ao atualizar categoria. Tente novamente.'
    const errorMessage = translateError(rawError)

    const { toast } = await import('@/components/ui/toast')
    toast.error('Erro ao atualizar categoria', {
      description: errorMessage,
    })

    error.value = errorMessage
  } finally {
    isSubmitting.value = false
  }
}

function goBack() {
  router.push(`/categories/${categoryId.value}`)
}

function handleRetry() {
  categoriesStore.clearError()
  loadCategory()
}
</script>
