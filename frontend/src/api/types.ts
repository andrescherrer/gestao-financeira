/**
 * Tipos da API
 */

export interface User {
  user_id: string
  email: string
  first_name: string
  last_name: string
  full_name: string
}

export interface LoginRequest {
  email: string
  password: string
}

export interface LoginResponse {
  token: string
  user: User
}

export interface RegisterRequest {
  email: string
  password: string
  first_name: string
  last_name: string
}

export interface RegisterResponse {
  message: string
  data: {
    user_id: string
    email: string
    first_name: string
    last_name: string
    full_name: string
  }
}

export interface Account {
  account_id: string
  user_id: string
  name: string
  type: 'BANK' | 'WALLET' | 'INVESTMENT' | 'CREDIT_CARD'
  balance: string
  currency: 'BRL' | 'USD' | 'EUR'
  context: 'PERSONAL' | 'BUSINESS'
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface CreateAccountRequest {
  name: string
  type: 'BANK' | 'WALLET' | 'INVESTMENT' | 'CREDIT_CARD'
  initial_balance: number // Backend espera float64, não string
  currency: 'BRL' | 'USD' | 'EUR' // Backend espera obrigatório
  context: 'PERSONAL' | 'BUSINESS'
}

export interface ListAccountsResponse {
  accounts: Account[]
  count: number
}

export interface Transaction {
  transaction_id: string
  account_id: string
  user_id: string
  type: 'INCOME' | 'EXPENSE'
  amount: string
  currency: 'BRL' | 'USD' | 'EUR'
  description: string
  date: string
  category_id?: string | null
  external_id?: string | null
  created_at: string
  updated_at: string
}

export interface CreateTransactionRequest {
  account_id: string
  type: 'INCOME' | 'EXPENSE'
  amount: number // Backend espera float64
  currency: 'BRL' | 'USD' | 'EUR' // Backend exige obrigatório
  description: string
  date: string // ISO 8601 format: YYYY-MM-DD
  category_id?: string
}

export interface OfxPreviewRow {
  fitid: string
  date: string
  amount: number
  type: 'INCOME' | 'EXPENSE'
  description: string
  currency: string
  is_duplicate: boolean
  suggested_category_id?: string | null
  suggested_category_name: string
  suggested_new_category: boolean
  include: boolean
}

export interface OfxPreviewResponse {
  preview_id: string
  account_id: string
  currency: string
  transactions: OfxPreviewRow[]
  total: number
  duplicates: number
}

export interface OfxConfirmItem {
  fitid: string
  include: boolean
  category_id?: string | null
  category_name?: string | null
  date?: string
  amount?: number
  type?: 'INCOME' | 'EXPENSE'
  description?: string
  currency?: string
  is_duplicate?: boolean
}

export interface OfxConfirmRequest {
  preview_id: string
  account_id: string
  currency?: string
  items: OfxConfirmItem[]
}

export interface OfxConfirmResponse {
  imported: number
  skipped_duplicates: number
  skipped_by_user: number
  categories_created: number
  errors: Array<{ fitid: string; message: string }>
}

export interface ListTransactionsResponse {
  transactions: Transaction[]
  count: number
}

export interface Category {
  category_id: string
  user_id: string
  name: string
  slug: string
  description: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface CreateCategoryRequest {
  name: string
  description?: string
}

export interface UpdateCategoryRequest {
  name?: string
  description?: string
}

export interface ListCategoriesResponse {
  categories: Category[]
  count: number
}

export interface Budget {
  budget_id: string
  user_id: string
  category_id: string
  amount: number
  currency: 'BRL' | 'USD' | 'EUR'
  period_type: 'MONTHLY' | 'YEARLY'
  year: number
  month?: number
  context: 'PERSONAL' | 'BUSINESS'
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface CreateBudgetRequest {
  category_id: string
  amount: number
  currency: 'BRL' | 'USD' | 'EUR'
  period_type: 'MONTHLY' | 'YEARLY'
  year: number
  month?: number
  context: 'PERSONAL' | 'BUSINESS'
}

export interface UpdateBudgetRequest {
  amount?: number
  currency?: 'BRL' | 'USD' | 'EUR'
  period_type?: 'MONTHLY' | 'YEARLY'
  year?: number
  month?: number
  context?: 'PERSONAL' | 'BUSINESS'
  is_active?: boolean
}

export interface ListBudgetsResponse {
  budgets: Budget[]
  total: number
}

export interface BudgetProgress {
  budget_id: string
  category_id: string
  budgeted: number
  spent: number
  remaining: number
  percentage_used: number
  currency: 'BRL' | 'USD' | 'EUR'
  is_exceeded: boolean
  period_type: 'MONTHLY' | 'YEARLY'
  year: number
  month?: number
}

export interface Investment {
  investment_id: string
  user_id: string
  account_id: string
  type: 'STOCK' | 'FUND' | 'CDB' | 'TREASURY' | 'CRYPTO' | 'OTHER'
  name: string
  ticker?: string
  purchase_date: string
  purchase_amount: string
  current_value: string
  currency: 'BRL' | 'USD' | 'EUR'
  quantity?: string
  context: 'PERSONAL' | 'BUSINESS'
  return_absolute: string
  return_percentage: number
  created_at: string
  updated_at: string
}

export interface CreateInvestmentRequest {
  account_id: string
  type: 'STOCK' | 'FUND' | 'CDB' | 'TREASURY' | 'CRYPTO' | 'OTHER'
  name: string
  ticker?: string
  purchase_date: string // YYYY-MM-DD
  purchase_amount: number
  currency: 'BRL' | 'USD' | 'EUR'
  quantity?: number
  context: 'PERSONAL' | 'BUSINESS'
}

export interface UpdateInvestmentRequest {
  current_value?: number
  quantity?: number
}

export interface ListInvestmentsResponse {
  investments: Investment[]
  count: number
  pagination?: {
    page: number
    limit: number
    total: number
    total_pages: number
    has_next: boolean
    has_prev: boolean
  }
}

export interface Goal {
  goal_id: string
  user_id: string
  name: string
  target_amount: string
  current_amount: string
  currency: 'BRL' | 'USD' | 'EUR'
  deadline: string
  context: 'PERSONAL' | 'BUSINESS'
  status: 'IN_PROGRESS' | 'COMPLETED' | 'OVERDUE' | 'CANCELLED'
  progress: number
  remaining_days: number
  created_at: string
  updated_at: string
}

export interface CreateGoalRequest {
  name: string
  target_amount: number
  currency: 'BRL' | 'USD' | 'EUR'
  deadline: string // YYYY-MM-DD
  context: 'PERSONAL' | 'BUSINESS'
}

export interface AddContributionRequest {
  amount: number
}

export interface UpdateProgressRequest {
  amount: number
}

export interface ListGoalsResponse {
  goals: Goal[]
  count: number
  pagination?: {
    page: number
    limit: number
    total: number
    total_pages: number
    has_next: boolean
    has_prev: boolean
  }
}

// Re-export report types from reports.ts
export type {
  MonthlyReport,
  MonthlyCategorySummary,
  AnnualReport,
  MonthlyBreakdown,
  MonthlySummary,
  CategoryReport,
  CategorySummary,
  IncomeVsExpenseReport,
  PeriodSummary,
} from './reports'

// Notification types
export interface Notification {
  notification_id: string
  user_id: string
  title: string
  message: string
  type: 'INFO' | 'WARNING' | 'SUCCESS' | 'ERROR'
  status: 'UNREAD' | 'READ' | 'ARCHIVED'
  read_at?: string | null
  metadata?: Record<string, any>
  created_at: string
  updated_at: string
}

export interface CreateNotificationRequest {
  title: string
  message: string
  type: 'INFO' | 'WARNING' | 'SUCCESS' | 'ERROR'
  metadata?: Record<string, any>
}

export interface ListNotificationsResponse {
  notifications: Notification[]
  total: number
  page: number
  page_size: number
  total_pages: number
}

