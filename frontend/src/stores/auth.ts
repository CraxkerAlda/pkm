import { defineStore } from 'pinia'
import { ref } from 'vue'
import axios from 'axios'
import { UserAccount } from '../models/UserAccount'

// Configuración global para que Axios siempre envíe las cookies de sesión a Go
axios.defaults.withCredentials = true

export const useAuthStore = defineStore('auth', () => {
  const userAcc = ref<UserAccount>(new UserAccount())
  const isLoading = ref(false)
  const error = ref<string | null>(null)

  const fetchProfile = async () => {
    isLoading.value = true
    error.value = null
    try {
      // Agregamos el .data para extraer el JSON real que envía tu backend en Go
      const response = await axios.get('/api/current-user-acc')
      userAcc.value = response.data
    } catch (err) {
      userAcc.value = new UserAccount()
      error.value = 'No autorizado'
    } finally {
      isLoading.value = false
    }
  }

  return { userAcc, fetchProfile, isLoading, error }
})