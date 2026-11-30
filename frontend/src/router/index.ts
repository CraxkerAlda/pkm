import { createRouter, createWebHistory } from 'vue-router'
import Login from '@/pages/Login.vue'
import Registro from '@/pages/Registro.vue'
import Dashboard from '@/pages/Dashboard.vue'
import Teambuilder from '@/pages/Teambuilder.vue'
import Analisis from '@/pages/Analisis.vue'
import DemoOffline from '@/pages/DemoOffline.vue'
import { useAuthStore } from '../stores/auth'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      component: Dashboard,
      meta: { requiresAuth: true, requiresGuest: false },
    },
    {
      path: '/login',
      component: Login,
      meta: { requiresAuth: false, requiresGuest: true }, 
    },
    {
      path: '/registro',
      component: Registro,
      meta: { requiresAuth: false, requiresGuest: true }, 
    },
    {
      path: '/team-builder',
      component: Teambuilder,
      meta: { requiresAuth: true, requiresGuest: false },
    },
    {
      path: '/ai-labs',
      component: Analisis,
      meta: { requiresAuth: true, requiresGuest: false },
    },
    {
      path: '/demo-offline',
      component: DemoOffline,
      meta: { requiresAuth: true, requiresGuest: false },
    },
  ],
})

router.beforeEach(async (to, from, next) => {
  const authStore = useAuthStore()

  if (authStore.userAcc.id === '' && to.meta.requiresAuth && navigator.onLine) {
    console.log("Verificando sesión activa en el servidor...")
    await authStore.fetchProfile() 
  }
  const offlineSession = !navigator.onLine && authStore.hasPersistedSession()
  if (to.meta.requiresAuth && authStore.userAcc.id === '' && !offlineSession) {
    console.log('Intento no autorizado: Redirigiendo a /login')
    next('/login')
  } 
  else if (to.meta.requiresGuest && authStore.userAcc.id !== '') {
    console.log('Ya tienes sesión activa: Redirigiendo al inicio')
    next('/')
  } 
  else {
    next()
  }
})

export default router
