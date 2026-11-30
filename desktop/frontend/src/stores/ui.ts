import { defineStore } from 'pinia'
import { ref } from 'vue'

export interface ToastMessage {
  id: string
  type: 'success' | 'error' | 'warning' | 'info'
  title: string
  message?: string
}

const DARK_KEY = 'artisan_desktop_dark'
const MUTE_KEY = 'artisan_desktop_muted'

function readBoolStorage(key: string, fallback = false): boolean {
  try {
    const raw = window.localStorage.getItem(key)
    if (raw === null) return fallback
    return raw === 'true'
  } catch {
    return fallback
  }
}

function writeBoolStorage(key: string, value: boolean): void {
  try {
    window.localStorage.setItem(key, String(value))
  } catch {
    // Ignora falha de acesso ao localStorage em ambientes restritos.
  }
}

export const useUIStore = defineStore('ui', () => {
  const darkMode = ref<boolean>(readBoolStorage(DARK_KEY, false))
  const muted = ref<boolean>(readBoolStorage(MUTE_KEY, false))
  const sidebarCollapsed = ref<boolean>(false)
  const toasts = ref<ToastMessage[]>([])

  function applyThemeClass(isDark: boolean): void {
    if (typeof document !== 'undefined') {
      document.documentElement.classList.toggle('dark', isDark)
    }
  }

  applyThemeClass(darkMode.value)

  function toggleDarkMode(): void {
    darkMode.value = !darkMode.value
    writeBoolStorage(DARK_KEY, darkMode.value)
    applyThemeClass(darkMode.value)
  }

  function toggleMute(): void {
    muted.value = !muted.value
    writeBoolStorage(MUTE_KEY, muted.value)
  }

  function toggleSidebar(): void {
    sidebarCollapsed.value = !sidebarCollapsed.value
  }

  function pushToast(toast: Omit<ToastMessage, 'id'>, durationMs = 4500): string {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
    toasts.value.push({ ...toast, id })
    if (durationMs > 0) {
      setTimeout(() => {
        dismissToast(id)
      }, durationMs)
    }
    return id
  }

  function dismissToast(id: string): void {
    toasts.value = toasts.value.filter((item) => item.id !== id)
  }

  return {
    darkMode,
    muted,
    sidebarCollapsed,
    toasts,
    toggleDarkMode,
    toggleMute,
    toggleSidebar,
    pushToast,
    dismissToast,
  }
})
