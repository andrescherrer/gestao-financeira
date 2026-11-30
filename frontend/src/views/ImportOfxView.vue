<template>
  <Layout>
    <div>
      <Breadcrumbs
        :items="[
          { label: 'Transações', to: '/transactions' },
          { label: 'Importar OFX' },
        ]"
      />

      <div class="mb-6">
        <h1 class="text-2xl sm:text-4xl font-bold mb-2">Importar OFX</h1>
        <p class="text-sm sm:text-base text-muted-foreground">
          Importe extratos bancários em OFX com sugestão automática de categorias
        </p>
      </div>

      <Card class="mb-6">
        <CardContent class="p-6 space-y-6">
          <!-- Step indicator -->
          <div class="flex gap-2 text-sm">
            <span :class="step >= 1 ? 'font-semibold text-foreground' : 'text-muted-foreground'">1. Arquivo</span>
            <span class="text-muted-foreground">→</span>
            <span :class="step >= 2 ? 'font-semibold text-foreground' : 'text-muted-foreground'">2. Revisar</span>
            <span class="text-muted-foreground">→</span>
            <span :class="step >= 3 ? 'font-semibold text-foreground' : 'text-muted-foreground'">3. Confirmar</span>
          </div>

          <div v-if="errorMessage" class="rounded-md border border-destructive p-3 text-destructive text-sm">
            {{ errorMessage }}
          </div>

          <!-- Step 1 -->
          <div v-if="step === 1" class="space-y-4">
            <div class="space-y-2">
              <Label>Conta de destino</Label>
              <select
                v-model="accountId"
                class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              >
                <option value="" disabled>Selecione uma conta</option>
                <option
                  v-for="account in accountsStore.accounts"
                  :key="account.account_id"
                  :value="account.account_id"
                >
                  {{ account.name }} ({{ account.currency }})
                </option>
              </select>
            </div>

            <div class="space-y-2">
              <Label>Arquivo OFX</Label>
              <Input
                type="file"
                accept=".ofx,.qfx,application/x-ofx,application/ofx,text/xml"
                @change="onFileChange"
              />
              <p v-if="selectedFile" class="text-sm text-muted-foreground">
                {{ selectedFile.name }} ({{ formatBytes(selectedFile.size) }})
              </p>
            </div>

            <div class="flex gap-3">
              <Button :disabled="!canPreview || isBusy" @click="handlePreview">
                <Loader2 v-if="isBusy" class="h-4 w-4 animate-spin" />
                <Upload v-else class="h-4 w-4" />
                Pré-visualizar
              </Button>
              <Button variant="outline" @click="router.push('/transactions')">Cancelar</Button>
            </div>
          </div>

          <!-- Step 2 -->
          <div v-else-if="step === 2 && preview" class="space-y-4">
            <div class="flex flex-wrap gap-3 text-sm text-muted-foreground">
              <span>{{ preview.total }} lançamentos</span>
              <span>{{ preview.duplicates }} duplicados</span>
              <span>{{ selectedCount }} selecionados</span>
            </div>

            <div class="overflow-x-auto rounded-md border">
              <table class="w-full text-sm">
                <thead class="bg-muted/50">
                  <tr class="text-left">
                    <th class="p-2">Incluir</th>
                    <th class="p-2">Data</th>
                    <th class="p-2">Descrição</th>
                    <th class="p-2">Tipo</th>
                    <th class="p-2">Valor</th>
                    <th class="p-2">Status</th>
                    <th class="p-2 min-w-[220px]">Categoria</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="row in editableRows"
                    :key="row.fitid"
                    class="border-t"
                    :class="{ 'opacity-60': row.is_duplicate }"
                  >
                    <td class="p-2">
                      <input
                        type="checkbox"
                        v-model="row.include"
                        :disabled="row.is_duplicate"
                      />
                    </td>
                    <td class="p-2 whitespace-nowrap">{{ formatDate(row.date) }}</td>
                    <td class="p-2">{{ row.description }}</td>
                    <td class="p-2">
                      <span :class="row.type === 'INCOME' ? 'text-green-700' : 'text-red-700'">
                        {{ row.type === 'INCOME' ? 'Receita' : 'Despesa' }}
                      </span>
                    </td>
                    <td class="p-2 whitespace-nowrap">
                      {{ formatMoney(row.amount, row.currency) }}
                    </td>
                    <td class="p-2">
                      <span v-if="row.is_duplicate" class="text-amber-700">Duplicada</span>
                      <button
                        v-else-if="!row.category_id || row.suggested_new_category"
                        type="button"
                        class="text-blue-700 underline-offset-2 hover:underline disabled:opacity-50"
                        :disabled="row.is_duplicate || !row.include"
                        @click="openCreateCategoryModal(row)"
                      >
                        Nova cat.
                      </button>
                      <span v-else class="text-muted-foreground">OK</span>
                    </td>
                    <td class="p-2 space-y-2">
                      <CategorySelect
                        :model-value="row.category_id || ''"
                        :disabled="row.is_duplicate || !row.include"
                        @update:model-value="(v) => onCategorySelect(row, v)"
                      />
                      <button
                        v-if="!row.category_id && !row.is_duplicate && row.include"
                        type="button"
                        class="text-xs text-blue-700 underline-offset-2 hover:underline"
                        @click="openCreateCategoryModal(row)"
                      >
                        Criar nova categoria
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div class="flex gap-3">
              <Button variant="outline" :disabled="isBusy" @click="step = 1">Voltar</Button>
              <Button :disabled="selectedCount === 0 || isBusy" @click="step = 3">
                Revisar confirmação
              </Button>
            </div>
          </div>

          <!-- Step 3 -->
          <div v-else-if="step === 3 && preview" class="space-y-4">
            <p>
              Confirmar importação de <strong>{{ selectedCount }}</strong> lançamento(s)
              na conta selecionada?
            </p>
            <ul class="text-sm text-muted-foreground list-disc pl-5 space-y-1">
              <li>Duplicados serão ignorados automaticamente</li>
              <li>Categorias novas serão criadas quando necessário</li>
            </ul>
            <div class="flex gap-3">
              <Button variant="outline" :disabled="isBusy" @click="step = 2">Voltar</Button>
              <Button :disabled="isBusy" @click="handleConfirm">
                <Loader2 v-if="isBusy" class="h-4 w-4 animate-spin" />
                <Check v-else class="h-4 w-4" />
                Confirmar importação
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>

      <Dialog :open="categoryModalOpen" @update:open="onCategoryModalOpenChange">
        <DialogContent class="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>Nova categoria</DialogTitle>
            <DialogDescription>
              Crie uma categoria e ela será aplicada a este lançamento do extrato.
            </DialogDescription>
          </DialogHeader>
          <div class="space-y-4 py-2">
            <div v-if="categoryModalError" class="rounded-md border border-destructive p-3 text-sm text-destructive">
              {{ categoryModalError }}
            </div>
            <div class="space-y-2">
              <Label for="new-category-name">Nome <span class="text-destructive">*</span></Label>
              <Input
                id="new-category-name"
                v-model="categoryModalName"
                placeholder="Ex: Alimentação"
                :disabled="categoryModalSaving"
                @keydown.enter.prevent="handleCreateCategory"
              />
            </div>
            <div class="space-y-2">
              <Label for="new-category-description">Descrição</Label>
              <Textarea
                id="new-category-description"
                v-model="categoryModalDescription"
                placeholder="Opcional"
                :rows="3"
                :disabled="categoryModalSaving"
              />
            </div>
          </div>
          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              :disabled="categoryModalSaving"
              @click="closeCreateCategoryModal"
            >
              Cancelar
            </Button>
            <Button
              type="button"
              :disabled="categoryModalSaving || !categoryModalName.trim()"
              @click="handleCreateCategory"
            >
              <Loader2 v-if="categoryModalSaving" class="h-4 w-4 animate-spin" />
              Criar e selecionar
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  </Layout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import Layout from '@/components/layout/Layout.vue'
import Breadcrumbs from '@/components/Breadcrumbs.vue'
import CategorySelect from '@/components/CategorySelect.vue'
import { Card, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { useAccountsStore } from '@/stores/accounts'
import { useTransactionsStore } from '@/stores/transactions'
import { useCategoriesStore } from '@/stores/categories'
import { toast } from '@/components/ui/toast'
import { Check, Loader2, Upload } from 'lucide-vue-next'
import type { OfxPreviewResponse, OfxPreviewRow } from '@/api/types'

interface EditableRow extends OfxPreviewRow {
  category_id?: string | null
  category_name: string
}

const router = useRouter()
const accountsStore = useAccountsStore()
const transactionsStore = useTransactionsStore()
const categoriesStore = useCategoriesStore()

const step = ref(1)
const accountId = ref('')
const selectedFile = ref<File | null>(null)
const preview = ref<OfxPreviewResponse | null>(null)
const editableRows = ref<EditableRow[]>([])
const errorMessage = ref<string | null>(null)

const categoryModalOpen = ref(false)
const categoryModalSaving = ref(false)
const categoryModalError = ref<string | null>(null)
const categoryModalName = ref('')
const categoryModalDescription = ref('')
const categoryModalRowFitid = ref<string | null>(null)

const isBusy = computed(() => transactionsStore.isLoading || categoryModalSaving.value)

const canPreview = computed(() => !!accountId.value && !!selectedFile.value)
const selectedCount = computed(
  () => editableRows.value.filter((r) => r.include && !r.is_duplicate).length,
)

onMounted(async () => {
  if (accountsStore.accounts.length === 0) {
    await accountsStore.listAccounts()
  }
  if (categoriesStore.categories.length === 0) {
    await categoriesStore.listCategories(true)
  }
})

function onFileChange(event: Event) {
  const input = event.target as HTMLInputElement
  selectedFile.value = input.files?.[0] || null
}

function onCategorySelect(row: EditableRow, value: string) {
  row.category_id = value || null
  if (value) {
    const cat = categoriesStore.categories.find((c) => c.category_id === value)
    if (cat) {
      row.category_name = cat.name
      row.suggested_new_category = false
    }
  }
}

function openCreateCategoryModal(row: EditableRow) {
  categoryModalRowFitid.value = row.fitid
  categoryModalName.value = (row.category_name || row.suggested_category_name || row.description || '').trim()
  categoryModalDescription.value = ''
  categoryModalError.value = null
  categoryModalOpen.value = true
}

function closeCreateCategoryModal() {
  categoryModalOpen.value = false
  categoryModalRowFitid.value = null
  categoryModalError.value = null
  categoryModalSaving.value = false
}

function onCategoryModalOpenChange(open: boolean) {
  if (!open) {
    closeCreateCategoryModal()
    return
  }
  categoryModalOpen.value = true
}

async function handleCreateCategory() {
  const name = categoryModalName.value.trim()
  if (name.length < 2) {
    categoryModalError.value = 'Nome deve ter no mínimo 2 caracteres'
    return
  }

  const targetFitid = categoryModalRowFitid.value
  if (!targetFitid) return

  categoryModalSaving.value = true
  categoryModalError.value = null
  try {
    const category = await categoriesStore.createCategory({
      name,
      description: categoryModalDescription.value.trim() || undefined,
    })

    const row = editableRows.value.find((r) => r.fitid === targetFitid)
    if (row) {
      row.category_id = category.category_id
      row.category_name = category.name
      row.suggested_new_category = false
      row.suggested_category_id = category.category_id
      row.suggested_category_name = category.name
    }

    toast.success('Categoria criada', {
      description: `"${category.name}" foi selecionada neste lançamento.`,
    })
    closeCreateCategoryModal()
  } catch (err: any) {
    const { translateError } = await import('@/utils/errorTranslations')
    const rawError =
      err.response?.data?.error ||
      err.response?.data?.message ||
      err.message ||
      'Erro ao criar categoria'
    categoryModalError.value = translateError(rawError)
  } finally {
    categoryModalSaving.value = false
  }
}

async function handlePreview() {
  errorMessage.value = null
  if (!accountId.value || !selectedFile.value) return
  try {
    const result = await transactionsStore.previewOfxImport(accountId.value, selectedFile.value)
    preview.value = result
    editableRows.value = result.transactions.map((row) => ({
      ...row,
      category_id: row.suggested_category_id || null,
      category_name: row.suggested_category_name,
      include: row.include && !row.is_duplicate,
    }))
    step.value = 2
  } catch (err: any) {
    errorMessage.value = transactionsStore.error || err.message || 'Falha ao ler OFX'
  }
}

async function handleConfirm() {
  errorMessage.value = null
  if (!preview.value) return
  try {
    const result = await transactionsStore.confirmOfxImport({
      preview_id: preview.value.preview_id,
      account_id: accountId.value,
      currency: preview.value.currency,
      items: editableRows.value.map((row) => ({
        fitid: row.fitid,
        include: row.include && !row.is_duplicate,
        category_id: row.category_id || null,
        category_name: row.category_id ? null : row.category_name,
        date: row.date,
        amount: row.amount,
        type: row.type,
        description: row.description,
        currency: row.currency || preview.value?.currency,
        is_duplicate: row.is_duplicate,
      })),
    })

    toast.success(
      `Importadas ${result.imported}. Duplicadas: ${result.skipped_duplicates}. Categorias criadas: ${result.categories_created}.`,
    )
    if (result.errors?.length) {
      toast.error(`${result.errors.length} lançamento(s) com erro`)
    }

    await accountsStore.refreshAccount(accountId.value).catch(() => undefined)
    await categoriesStore.listCategories(true).catch(() => undefined)
    await transactionsStore.listTransactions().catch(() => undefined)
    router.push('/transactions')
  } catch (err: any) {
    errorMessage.value = transactionsStore.error || err.message || 'Falha ao confirmar importação'
  }
}

function formatDate(dateString: string) {
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(dateString || '')
  if (match) {
    return `${match[3]}/${match[2]}/${match[1]}`
  }
  const date = new Date(dateString)
  if (Number.isNaN(date.getTime())) return dateString
  return new Intl.DateTimeFormat('pt-BR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  }).format(date)
}

function formatMoney(amount: number, currency: string) {
  return new Intl.NumberFormat('pt-BR', {
    style: 'currency',
    currency: currency || 'BRL',
  }).format(amount)
}

function formatBytes(size: number) {
  if (size < 1024) return `${size} B`
  if (size < 1024 * 1024) return `${(size / 1024).toFixed(1)} KB`
  return `${(size / (1024 * 1024)).toFixed(1)} MB`
}
</script>
