import { defineStore } from 'pinia'
import { ref } from 'vue'
import axios from 'axios'
import { UserAccount } from '../models/UserAccount'

// Configuración global para que Axios siempre envíe las cookies de sesión a Go
axios.defaults.withCredentials = true
const SESSION_KEY = 'pkm.session'

const readPersistedUser = (): UserAccount => {
  try {
    const value = localStorage.getItem(SESSION_KEY)
    return value ? Object.assign(new UserAccount(), JSON.parse(value)) : new UserAccount()
  } catch {
    return new UserAccount()
  }
}

export const useAuthStore = defineStore('auth', () => {
  const userAcc = ref<UserAccount>(readPersistedUser())
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  const fetchProfile = async () => {
    isLoading.value = true
    error.value = null
    try {
      // Agregamos el .data para extraer el JSON real que envía tu backend en Go
      const response = await axios.get('/api/current-user-acc')
      userAcc.value = response.data
      localStorage.setItem(SESSION_KEY, JSON.stringify(userAcc.value))
      return true
    } catch (err) {
      const status = axios.isAxiosError(err) ? err.response?.status : undefined
      if (status === 401 || status === 403) {
        userAcc.value = new UserAccount()
        localStorage.removeItem(SESSION_KEY)
        error.value = 'No autorizado'
      } else if (userAcc.value.id) {
        error.value = 'Modo offline'
      }
      return false
    } finally {
      isLoading.value = false
    }
  }

  const hasPersistedSession = (): boolean => Boolean(userAcc.value.id || localStorage.getItem(SESSION_KEY))
  const clearSession = (): void => {
    userAcc.value = new UserAccount()
    localStorage.removeItem(SESSION_KEY)
  }

  return { userAcc, fetchProfile, hasPersistedSession, clearSession, isLoading, error }
})
