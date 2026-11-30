/**
 * Configurações de ambiente
 */
const configuredApiUrl = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1'

function resolveAbsoluteApiUrl(apiUrl: string): string {
  if (apiUrl.startsWith('http://') || apiUrl.startsWith('https://')) {
    return apiUrl
  }
  if (typeof window === 'undefined') {
    return apiUrl
  }
  const path = apiUrl.startsWith('/') ? apiUrl : `/${apiUrl}`
  return `${window.location.origin}${path}`
}

export const env = {
  apiUrl: configuredApiUrl,
  /** Absolute API URL (resolves relative paths against the current origin). */
  get absoluteApiUrl() {
    return resolveAbsoluteApiUrl(configuredApiUrl)
  },
  environment: import.meta.env.VITE_ENV || 'development',
  appName: import.meta.env.VITE_APP_NAME || 'Gestão Financeira',
  appVersion: import.meta.env.VITE_APP_VERSION || '1.0.0',
  sentryDsn: import.meta.env.VITE_SENTRY_DSN,
} as const

