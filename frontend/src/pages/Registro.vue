<template>
  <v-container class="h-100 pa-4" fluid>
    <v-row class="h-100 align-center justify-center">
      <v-sheet class="flex-1-1 px-4" color="transparent" max-width="500">
        
        <v-img 
          class="mx-auto mb-4" 
          height="60" 
          max-width="60" 
          src="https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/items/ultra-ball.png"
        />

        <div class="text-headline-small text-center mb-6 font-weight-bold text-blue-darken-3">
          Crear Cuenta de Entrenador
        </div>

        <v-alert
          v-if="errorMessage"
          type="error"
          variant="tonal"
          closable
          class="mb-4 text-body-medium rounded-lg"
          @click:close="errorMessage = ''"
        >
          {{ errorMessage }}
        </v-alert>

        <v-sheet border="opacity-25 thin" class="overflow-hidden pa-4" rounded="lg" elevation="2">
          <v-row dense>
            <v-col cols="12" sm="6">
              <v-text-field v-model="form.firstname" label="Nombre" variant="outlined" density="compact" hide-details class="mb-2" />
            </v-col>
            <v-col cols="12" sm="6">
              <v-text-field v-model="form.lastname" label="Apellido" variant="outlined" density="compact" hide-details class="mb-2" />
            </v-col>
            <v-col cols="12">
              <v-text-field v-model="form.email" label="Correo Electrónico" type="email" variant="outlined" density="compact" hide-details class="mb-2" />
            </v-col>
            <v-col cols="12">
              <v-text-field v-model="form.username" label="Nombre de Usuario" variant="outlined" density="compact" hide-details class="mb-2" />
            </v-col>
            <v-col cols="12">
              <v-text-field v-model="form.password" label="Contraseña" type="password" variant="outlined" density="compact" hide-details />
            </v-col>
          </v-row>

          <v-btn 
            class="text-none mt-4" 
            color="blue-darken-3" 
            rounded="lg" 
            text="Registrarme" 
            block 
            flat 
            @click="register"
          />
        </v-sheet>

        <div class="text-center text-body-medium mt-6">
          ¿Ya tienes cuenta?
          <router-link to="/login" class="text-decoration-none text-primary font-weight-medium">
            Inicia sesión
          </router-link>
        </div>
      </v-sheet>
    </v-row>
  </v-container>
</template>

<script lang="ts" setup>
import { saveOfflineRecord } from '@/services/db'
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'

const router = useRouter()
const errorMessage = ref('') // ref() usa .value

const form = reactive({
  firstname: '',
  lastname: '',
  email: '',
  username: '',
  password: ''
}) // reactive() NO usa .value

const register = async () => {
  errorMessage.value = ''

  if (!form.firstname.trim() || !form.lastname.trim() || !form.email.trim() || !form.username.trim() || !form.password.trim()) {
    errorMessage.value = 'Por favor, rellena todos los campos obligatorios.'
    return
  }

  // 1. Intenta enviar al servidor
  if (navigator.onLine) {
    try {
      const response = await axios.post("/api/profiles/", form)
      if (response.data === 'success' || response.status === 200 || response.status === 201) {
        router.push('/login')
        return
      }
    } catch (error: any) {
      console.warn("Error al registrar en servidor. Se guardará offline.", error)
    }
  }

  // 2. Fallback offline a IndexedDB (RF04)
  try {
    // Se pasa directamente 'form' o '{ ...form }' (SIN .value)
    await saveOfflineRecord('CREATE', 'profiles', JSON.parse(JSON.stringify(form)))
    alert('Registro guardado en IndexedDB (Modo Offline). Se enviará al restablecer la conexión.')
    router.push('/login')
  } catch (err) {
    errorMessage.value = 'Error al guardar el registro en IndexedDB local.'
  }
}
</script>
