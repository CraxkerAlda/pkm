<script setup lang="ts">
import AppFrame from '@/components/AppFrame.vue'
import { ref, computed, onMounted, watch } from 'vue'
import axios from 'axios'

/* ============================================================
   INTERFACES
============================================================ */
interface MoveUsage {
  name: string
  usagePercent: number
}

interface Pokemon {
  rank: number
  name: string
  type1: string
  type2: string | null
  usagePercent: number
  topMoves: MoveUsage[]
}

/* ============================================================
   ESTADO REACTIVO & PAGINACIÓN DINÁMICA
============================================================ */
const pokemonList = ref<Pokemon[]>([])
const searchQuery = ref<string>('')
const selectedPokemon = ref<Pokemon | null>(null)
const isLoading = ref(true)

// Variables de control de paginación sincronizadas con el Servidor
const currentPage = ref(1)
const itemsPerPage = ref(10) // Renderizar de 10 en 10 mantiene la interfaz limpia
const totalItems = ref(0)

/* ============================================================
   🔌 CONEXIÓN OPTIMIZADA CON EL BACKEND (FIBER + GORM)
============================================================ */
const loadPokemonCatalog = () => {
  isLoading.value = true
  axios.get(`/api/pokemon/catalog?page=${currentPage.value}&limit=${itemsPerPage.value}`)
    .then((response) => {
      // Almacenamos el total real de renglones en la BD para el paginador de Vuetify
      totalItems.value = response.data.total
      
      // Mapeamos el arreglo 'data' que ahora viene encapsulado desde Go
      pokemonList.value = response.data.data.map((item: any, index: number) => ({
        // Calcula el ranking continuo e impecable sin importar la página
        rank: ((currentPage.value - 1) * itemsPerPage.value) + index + 1,
        name: item.pokemonName,
        type1: item.typingOne,
        type2: item.typingTwo || null,
        usagePercent: item.viabilityCeiling,
        
        // 🔒 Mapeado blindado de los ataques competitivos
        topMoves: item.topMoves ? item.topMoves.map((m: any) => ({
          name: m.name || m.move || m.moveName || 'Ataque Desconocido', 
          usagePercent: m.usagePercent !== undefined ? m.usagePercent : m.percentUsage
        })) : []
      }))
      
      // Auto-selecciona la primera criatura de la nueva página cargada
      if (pokemonList.value.length > 0) {
        selectedPokemon.value = pokemonList.value[0]
      }
    })
    .catch((error) => {
      console.error("Error al cargar el catálogo de Pokémon:", error)
    })
    .finally(() => {
      isLoading.value = false
    })
}

// Escuchar cambios de página o tamaño desde la tabla para pedir nuevos bloques a Go
watch([currentPage, itemsPerPage], () => {
  loadPokemonCatalog()
})

onMounted(() => {
  loadPokemonCatalog()
})

/* ============================================================
   HELPER & COLORES 
============================================================ */
const getPokemonImageUrl = (name: string): string => {
  const formattedName = name.toLowerCase().replace(/\s+/g, '-').replace(/[^a-z0-9-]/g, '')
  return `https://img.pokemondb.net/sprites/home/normal/${formattedName}.png`
}

const typeColors: Record<string, string> = {
  Normal: '#A8A878', Fire: '#FF1C1C', Water: '#6890F0', Electric: '#F8D030',
  Grass: '#78C850', Ice: '#98D8D8', Fighting: '#C03028', Poison: '#A040A0',
  Ground: '#E0C068', Flying: '#A890F0', Psychic: '#F85888', Bug: '#A8B820',
  Rock: '#B8A038', Ghost: '#705898', Dragon: '#7038F8', Dark: '#705848',
  Steel: '#B8B8D0', Fairy: '#EE99AC'
}

const getTypeColor = (type: string | null): string => (type ? typeColors[type] ?? '#9e9e9e' : '#e0e0e0')

/* ============================================================
   TABLA Y SPARKLINE LÓGICA
============================================================ */
const tableHeaders = [
  { title: 'Top', key: 'rank', align: 'start' as const, width: 80 },
  { title: 'Nombre', key: 'name' },
  { title: 'Tipo 1', key: 'type1' },
  { title: 'Tipo 2', key: 'type2' },
  { title: '% de Uso', key: 'usagePercent', align: 'end' as const }
]

const filteredPokemon = computed<Pokemon[]>(() => {
  const query = searchQuery.value.trim().toLowerCase()
  if (!query) return pokemonList.value
  return pokemonList.value.filter((p) => p.name.toLowerCase().includes(query))
})

const selectPokemon = (_event: Event, row: { item: Pokemon }): void => {
  selectedPokemon.value = row.item
}

const sparklineValues = computed<number[]>(() =>
  selectedPokemon.value ? selectedPokemon.value.topMoves.map((m) => m.usagePercent) : []
)

const sparklineLabels = computed<string[]>(() =>
  selectedPokemon.value ? selectedPokemon.value.topMoves.map((m) => `${m.usagePercent}%`) : []
)
</script>

<template>
<AppFrame>
  <v-container fluid class="dashboard pa-6">
    <!-- ENCABEZADO -->
    <v-row align="center" class="mb-2" no-gutters>
      <v-col cols="12" md="7">
        <h1 class="dashboard-title">
          <v-icon color="#FF1C1C" size="34" class="mr-2">mdi-pokeball</v-icon>
          Meta Competitivo <span class="accent-text">Showdown</span>
        </h1>
        <p class="dashboard-subtitle">Ranking de uso y sets del formato actual</p>
      </v-col>

      <v-col cols="12" md="5" class="mt-3 mt-md-0">
        <v-text-field
          v-model="searchQuery"
          label="Buscar Pokémon"
          placeholder="Ej. Kingambit"
          variant="outlined"
          density="comfortable"
          hide-details
          bg-color="#fafafa"
          prepend-inner-icon="mdi-magnify"
          clearable
        />
      </v-col>
    </v-row>

    <v-divider class="my-6" color="#e0e0e0" />

    <!-- CONTENIDO PRINCIPAL -->
    <v-row>
      <!-- TABLA -->
      <v-col cols="12" md="7">
        <v-card class="table-card" elevation="0">
          <v-data-table
            v-model:page="currentPage"
            v-model:items-per-page="itemsPerPage"
            :headers="tableHeaders"
            :items="filteredPokemon"
            :items-length="totalItems"
            :loading="isLoading"
            item-value="rank"
            hover
            class="usage-table"
            @click:row="selectPokemon"
          >
            <template #item.rank="{ item }">
              <v-chip size="small" color="#FF1C1C" variant="flat" class="font-weight-bold">
                #{{ item.rank }}
              </v-chip>
            </template>

            <template #item.name="{ item }">
              <div class="d-flex align-center">
                <v-avatar size="34" color="white" class="mr-2 pokemon-avatar">
                  <v-img :src="getPokemonImageUrl(item.name)" :alt="item.name" cover />
                </v-avatar>
                <span class="font-weight-medium text-grey-darken-4">{{ item.name }}</span>
              </div>
            </template>

            <template #item.type1="{ item }">
              <v-chip size="small" :color="getTypeColor(item.type1)" variant="flat" class="text-white">
                {{ item.type1 }}
              </v-chip>
            </template>

            <template #item.type2="{ item }">
              <v-chip
                v-if="item.type2"
                size="small"
                :color="getTypeColor(item.type2)"
                variant="flat"
                class="text-white"
              >
                {{ item.type2 }}
              </v-chip>
              <span v-else class="text-grey">—</span>
            </template>

            <template #item.usagePercent="{ item }">
              <span class="font-weight-bold text-grey-darken-4">{{ item.usagePercent.toFixed(2) }}%</span>
            </template>
          </v-data-table>
        </v-card>
      </v-col>

      <!-- PANEL DE DETALLES -->
      <v-col cols="12" md="5">
        <v-card v-if="selectedPokemon" class="detail-card" elevation="0">
          <div class="detail-header pa-5 d-flex align-center">
            <v-avatar size="80" color="white" class="mr-4 pokemon-avatar-lg">
              <v-img :src="getPokemonImageUrl(selectedPokemon.name)" :alt="selectedPokemon.name" cover />
            </v-avatar>

            <div>
              <div class="text-h5 font-weight-bold text-grey-darken-4">
                {{ selectedPokemon.name }}
              </div>
              <div class="mt-1">
                <v-chip
                  size="small"
                  class="mr-1 text-white"
                  :color="getTypeColor(selectedPokemon.type1)"
                  variant="flat"
                >
                  {{ selectedPokemon.type1 }}
                </v-chip>
                <v-chip
                  v-if="selectedPokemon.type2"
                  size="small"
                  class="text-white"
                  :color="getTypeColor(selectedPokemon.type2)"
                  variant="flat"
                >
                  {{ selectedPokemon.type2 }}
                </v-chip>
              </div>
            </div>
          </div>

          <v-divider color="#e0e0e0" />

          <v-card-text class="pt-5">
            <div class="d-flex align-center justify-space-between mb-1">
              <span class="text-subtitle-1 font-weight-bold text-grey-darken-4">
                <v-icon color="#FF1C1C" size="20" class="mr-1">mdi-chart-bar</v-icon>
                Movimientos más usados
              </span>
              <v-chip size="small" color="grey-darken-2" variant="outlined">
                Uso general: {{ selectedPokemon.usagePercent.toFixed(2) }}%
              </v-chip>
            </div>

            <v-sparkline
              :model-value="sparklineValues"
              :labels="sparklineLabels"
              type="bar"
              color="#FF1C1C"
              label-size="4"
              padding="16"
              line-width="8"
              gradient-direction="top"
              :gradient="['#FF1C1C', '#ff6b5c']"
              smooth="0"
              auto-draw
            />

            <v-list class="mt-2 moves-list" density="compact" bg-color="transparent">
              <v-list-item v-for="move in selectedPokemon.topMoves" :key="move.name">
                <template #prepend>
                  <v-icon size="18" color="#FF1C1C">mdi-sword</v-icon>
                </template>
                <v-list-item-title class="text-grey-darken-4 font-weight-medium">
                  {{ move.name }}
                </v-list-item-title>
                <template #append>
                  <span class="font-weight-bold text-grey-darken-3">{{ move.usagePercent }}%</span>
                </template>
              </v-list-item>
            </v-list>
          </v-card-text>
        </v-card>

        <v-card v-else class="detail-card d-flex align-center justify-center" height="300" elevation="0">
          <div class="text-center text-grey-darken-1">
            <v-icon size="48" color="grey-lighten-1">mdi-cursor-default-click-outline</v-icon>
            <p class="mt-2">Selecciona un Pokémon de la tabla</p>
          </div>
        </v-card>
      </v-col>
    </v-row>
  </v-container>
  </AppFrame>
</template>

<style scoped>
.dashboard {
  background-color: #ffffff;
  min-height: 100vh;
}

.dashboard-title {
  display: flex;
  align-items: center;
  font-size: 1.9rem;
  font-weight: 800;
  color: #232323;
}

.accent-text {
  color: #ff1c1c;
  margin-left: 6px;
}

.dashboard-subtitle {
  color: #6b6b6b;
  margin-top: 2px;
  margin-left: 46px;
}

.table-card,
.detail-card {
  background-color: #ffffff;
  border: 1px solid #e5e5e5;
  border-radius: 14px;
  box-shadow: 0 2px 10px rgba(35, 35, 35, 0.06);
}

.usage-table :deep(tbody tr) {
  cursor: pointer;
}

.usage-table :deep(tbody tr:hover) {
  background-color: #fff5f5;
}

.usage-table :deep(thead th) {
  background-color: #fafafa !important;
  color: #232323 !important;
  font-weight: 700 !important;
}

.pokemon-avatar,
.pokemon-avatar-lg {
  border: 1px solid #eaeaea;
}

.detail-header {
  background-color: #fafafa;
  border-radius: 14px 14px 0 0;
}

.moves-list :deep(.v-list-item) {
  border-bottom: 1px solid #f0f0f0;
}

.moves-list :deep(.v-list-item:last-child) {
  border-bottom: none;
}
</style>