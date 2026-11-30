<template>
  <v-app id="inspire">
    <v-navigation-drawer v-model="drawer">
      <template v-slot:prepend>
        <v-list-item
          lines="two"
          :prepend-avatar="authStore.userAcc.imgsrc || 'https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/items/poke-ball.png'"
          subtitle="Entrenador Activo"
          :title="authStore.userAcc.firstname ? `${authStore.userAcc.firstname} ${authStore.userAcc.lastname}` : 'Cargando...'"
        ></v-list-item>
      </template>
      
      <v-divider></v-divider>

      <v-list density="compact" nav>
        <v-list-item prepend-icon="mdi-format-list-numbered" title="Dashboard" to="/"></v-list-item>
        <v-list-item prepend-icon="mdi-pokemon-go" title="Armador de Equipos" to="/team-builder"></v-list-item>
        <v-list-item prepend-icon="mdi-brain" title="Análisis IA" to="/ai-labs"></v-list-item>
        <v-list-item prepend-icon="mdi-wifi-off" title="Demo Offline" to="/demo-offline"></v-list-item>
      </v-list>
      <template v-slot:append>
        <div class="pa-2">
          <v-btn
            prepend-icon="mdi-logout"
            color="red-darken-2"
            variant="text"
            block
            class="justify-start text-none"
            @click="handleLogout"
          >
            Cerrar Sesión
          </v-btn>
        </div>
      </template>
    </v-navigation-drawer>

    <v-app-bar color="red-darken-2" flat>
      <v-app-bar-nav-icon @click="drawer = !drawer"></v-app-bar-nav-icon>
      <v-app-bar-title>Pokémon </v-app-bar-title>
      <v-app-bar-title class="font-weight-bold">Showdown Champions Lab</v-app-bar-title>
    </v-app-bar>

    <v-main class="bg-grey-lighten-4">
      <v-container fluid>
        <slot></slot>
      </v-container>
    </v-main>
  </v-app>
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'
import { useAuthStore } from '@/stores/auth'

const drawer = ref(true)

const router = useRouter()
const authStore = useAuthStore()

const handleLogout = () => {
  axios.post('/api/logout')
    .then((response) => {
      if (response.data === 'success') {
        authStore.clearSession()
        router.push('/login')
      }
    })
    .catch((error) => {
      console.error("Error al intentar cerrar sesión: ", error)
    })
}
</script>
