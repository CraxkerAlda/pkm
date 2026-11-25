<template>
  <v-container class="h-100 pa-4" fluid>
    <v-row class="h-100 align-center justify-center">
      <v-sheet class="flex-1-1 px-4" color="transparent" max-width="420">
        
        <v-img 
          class="mx-auto mb-4" 
          height="80" 
          max-width="80" 
          src="https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/items/master-ball.png"
        />

        <div class="text-headline-small text-center mb-8 font-weight-bold text-red-darken-2">
          Showdown Champions Lab
        </div>

        <v-sheet border="opacity-25 thin" class="overflow-hidden" rounded="lg" elevation="2">
          <v-text-field 
            v-model="credentials.username" 
            placeholder="Nombre de usuario" 
            class="ma-3" 
            prepend-inner-icon="mdi-account"
            variant="solo" 
            hide-details
          />
          <v-divider></v-divider>
          <v-text-field 
            v-model="credentials.password" 
            placeholder="Contraseña" 
            type="password" 
            class="ma-3" 
            prepend-inner-icon="mdi-lock"
            variant="solo" 
            hide-details
          />
        </v-sheet>

        <div class="py-2">
          <div class="d-flex justify-end align-center">
            <a class="text-decoration-none text-primary text-body-medium font-weight-medium cursor-pointer">
              ¿Olvidaste tu contraseña?
            </a>
          </div>
        </div>

        <v-btn 
          class="text-none mb-6" 
          color="red-darken-2" 
          rounded="lg" 
          size="large"
          text="Ingresar al Laboratorio" 
          block 
          flat 
          @click="login"
        />

        <div class="text-center text-body-medium">
          ¿No tienes una cuenta?
          <router-link to="/registro" class="text-decoration-none text-primary font-weight-medium">
            Regístrate aquí
          </router-link>
        </div>
      </v-sheet>
    </v-row>
  </v-container>
</template>

<script lang="ts" setup>
import { reactive } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore() 

const credentials = reactive({ username: '', password: '' })

const login = () => {
  axios.post("/api/login", credentials)
    .then(async (response) => {
      if (response.data === 'success') {
        await authStore.fetchProfile()
        
        // Ahora que authStore.userAcc ya tiene los datos reales, 
        // el guardián te dejará pasar al Dashboard sin rebotarte
        router.push('/')
      }
    })
    .catch((error) => {
      console.error("Error en las credenciales: ", error)
      // Aquí podrías poner una alerta visual si el usuario o contraseña están mal
    })
}
</script>