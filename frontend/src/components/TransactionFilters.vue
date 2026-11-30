<template>
  <Card>
    <CardHeader>
      <CardTitle class="text-lg">Filtros</CardTitle>
    </CardHeader>
    <CardContent>
      <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6">
        <!-- Tipo -->
        <div>
          <Label for="type" class="mb-1">Tipo</Label>
          <Select
            :model-value="localFilters.type"
            @update:model-value="handleTypeChange"
          >
            <SelectTrigger id="type">
              <SelectValue placeholder="Todos os tipos" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="">Todos os tipos</SelectItem>
              <SelectItem value="INCOME">Receitas</SelectItem>
              <SelectItem value="EXPENSE">Despesas</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <!-- Conta -->
        <div>
          <Label for="account" class="mb-1">Conta</Label>
          <Select v-model="localFilters.accountId" @update:model-value="handleChange">
            <SelectTrigger id="account">
              <SelectValue placeholder="Todas as contas" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="">Todas as contas</SelectItem>
              <SelectItem
                v-for="account in accounts"
                :key="account.account_id"
                :value="account.account_id"
              >
                {{ account.name }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <!-- Categoria -->
        <div>
          <Label for="category" class="mb-1">Categoria</Label>
          <CategorySelect
            input-id="category"
            :model-value="localFilters.categoryId || ''"
            placeholder="Buscar categoria..."
            empty-label="Todas as categorias"
            @update:model-value="handleCategoryChange"
          />
        </div>

        <!-- Mês/Ano -->
        <div>
          <Label for="monthYear" class="mb-1">Mês/Ano</Label>
          <Select
            :model-value="localFilters.monthYear || ''"
            @update:model-value="handleMonthYearChange"
          >
            <SelectTrigger id="monthYear">
              <SelectValue placeholder="Todos os meses" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="">Todos os meses</SelectItem>
              <SelectItem
                v-for="option in monthYearOptions"
                :key="option.value"
                :value="option.value"
              >
                {{ option.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <!-- Data Inicial -->
        <div>
          <Label for="startDate" class="mb-1">Data Inicial</Label>
          <Input
            id="startDate"
            type="date"
            :value="localFilters.startDate || ''"
            @update:model-value="(val: string | number) => { localFilters.startDate = String(val); handleChange() }"
          />
        </div>

        <!-- Data Final -->
        <div>
          <Label for="endDate" class="mb-1">Data Final</Label>
          <Input
            id="endDate"
            type="date"
            :value="localFilters.endDate || ''"
            @update:model-value="(val: string | number) => { localFilters.endDate = String(val); handleChange() }"
          />
        </div>
      </div>

      <div class="mt-4 flex gap-2">
        <Button
          v-if="hasActiveFilters"
          variant="outline"
          size="sm"
          @click="clearFilters"
        >
          <X class="h-4 w-4 mr-2" />
          Limpar Filtros
        </Button>
      </div>
    </CardContent>
  </Card>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import CategorySelect from '@/components/CategorySelect.vue'
import { X } from 'lucide-vue-next'
import type { Account } from '@/api/types'
import type { AcceptableValue } from 'reka-ui'

export interface MonthYearOption {
  value: string
  label: string
}

interface Filters {
  type?: 'INCOME' | 'EXPENSE' | ''
  accountId?: string
  categoryId?: string
  monthYear?: string
  startDate?: string
  endDate?: string
}

interface Props {
  filters: Filters
  accounts: Account[]
  monthYearOptions?: MonthYearOption[]
}

const props = withDefaults(defineProps<Props>(), {
  monthYearOptions: () => [],
})

const emit = defineEmits<{
  'update:filters': [filters: Filters]
  'clear': []
}>()

const localFilters = ref<Filters>({ ...props.filters })

watch(() => props.filters, (newFilters) => {
  localFilters.value = { ...newFilters }
}, { deep: true })

const hasActiveFilters = computed(() => {
  return !!(
    localFilters.value.type ||
    localFilters.value.accountId ||
    localFilters.value.categoryId ||
    localFilters.value.monthYear ||
    localFilters.value.startDate ||
    localFilters.value.endDate
  )
})

function handleTypeChange(val: AcceptableValue) {
  if (val === null || val === undefined) {
    localFilters.value.type = undefined
  } else if (val === '' || val === 'INCOME' || val === 'EXPENSE') {
    localFilters.value.type = val as 'INCOME' | 'EXPENSE' | ''
  } else {
    const strVal = String(val)
    if (strVal === 'INCOME' || strVal === 'EXPENSE') {
      localFilters.value.type = strVal
    } else if (strVal === '') {
      localFilters.value.type = ''
    } else {
      localFilters.value.type = undefined
    }
  }
  handleChange()
}

function handleMonthYearChange(val: AcceptableValue) {
  if (val === null || val === undefined || val === '') {
    localFilters.value.monthYear = undefined
  } else {
    localFilters.value.monthYear = String(val)
  }
  handleChange()
}

function handleCategoryChange(value: string) {
  localFilters.value.categoryId = value || undefined
  handleChange()
}

function handleChange() {
  emit('update:filters', { ...localFilters.value })
}

function clearFilters() {
  localFilters.value = {}
  emit('clear')
}
</script>
