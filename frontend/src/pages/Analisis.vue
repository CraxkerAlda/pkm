<script setup lang="ts">
import AppFrame from '@/components/AppFrame.vue'
import { ref, computed, onMounted } from 'vue'
import axios from 'axios'
import { getLocalCache, setLocalCache } from '@/services/db'

/* ============================================================
   INTERFACES
============================================================ */
interface PokemonMember {
  name: string
}

interface SavedTeam {
  id: string
  teamName: string
  members: PokemonMember[]
}

interface Recommendation {
  icon: string
  color: string
  title: string
  message: string
}

interface AIReport {
  status: string
  vulnerabilityPercent: number
  threats: string[]
  summary: string
  recommendations: Recommendation[]
}

/* ============================================================
   HELPER: IMAGEN AUTOMÁTICA DE POKÉMON
============================================================ */
const getPokemonImageUrl = (name: string): string => {
  if (!name) return ''
  const formattedName = name.toLowerCase().replace(/\s+/g, '-').replace(/[^a-z0-9-]/g, '')
  return `https://img.pokemondb.net/sprites/home/normal/${formattedName}.png`
}

/* ============================================================
   ESTADO REACTIVO
============================================================ */
const equiposDisponibles = ref<SavedTeam[]>([])
const selectedTeamId = ref<string | null>(null)
const isLoadingTeams = ref<boolean>(false)
const loading = ref<boolean>(false)
const report = ref<AIReport | null>(null)

const selectedTeam = computed<SavedTeam | null>(
  () => equiposDisponibles.value.find((team) => team.id === selectedTeamId.value) ?? null
)

/* ============================================================
   MÉTODOS HTTP & FLUJO
============================================================ */
const fetchUserTeams = async (): Promise<void> => {
  isLoadingTeams.value = true
  try {
    const response = await axios.get('/api/teams', { withCredentials: true })
    
    const teamsList = Array.isArray(response.data) 
      ? response.data 
      : (response.data?.data || response.data?.teams || [])

    const mappedTeams = teamsList.map((t: any) => ({
      id: t.teamId || t.teamID || t.id || t.TEAM_UUID,
      teamName: t.teamName || t.TEAM_NAME,
      members: t.slots
        ? t.slots.map((s: any) => ({
            name: s.pokemon?.name || s.pokemonName || 'Desconocido'
          }))
        : []
    }))
    equiposDisponibles.value = mappedTeams
    await setLocalCache('user-teams', mappedTeams)
  } catch (error) {
    console.error('Error al obtener la lista de equipos:', error)
    equiposDisponibles.value = await getLocalCache<SavedTeam[]>('user-teams') || []
  } finally {
    isLoadingTeams.value = false
  }
}

const analizarConIA = async (): Promise<void> => {
  if (!selectedTeam.value) return

  loading.value = true
  report.value = null

  try {
    const response = await axios.get(`/api/teams/analyze?teamId=${selectedTeam.value.id}`, {
      withCredentials: true,
      timeout: 180000
    })

    if (response.data) {
      report.value = response.data
    }
  } catch (error: any) {
    console.error('Error durante el escaneo de IA:', error)
    alert(error.response?.data || 'Ocurrió un error al procesar el análisis con el modelo LLM local.')
  } finally {
    loading.value = false
  }
}

const onTeamChange = (): void => {
  report.value = null
}

onMounted(() => {
  fetchUserTeams()
})
</script>

<template>
<AppFrame>
  <v-container fluid class="lab-container pa-6">
    <!-- ENCABEZADO -->
    <div class="lab-header mb-6">
      <h1 class="lab-title">
        <v-icon color="#8A5CF6" size="34" class="mr-2">mdi-atom-variant</v-icon>
        Laboratorio Predictivo <span class="accent-text">IA</span>
      </h1>
      <p class="lab-subtitle">Escaneo de counters y sinergias potenciado por Qwen 3.5 & Llama.cpp</p>
    </div>

    <!-- PANEL DE SELECCIÓN -->
    <v-card class="scanner-card mb-6" elevation="0">
      <v-card-text class="pa-5">
        <v-row align="center">
          <v-col cols="12" md="7">
            <v-select
              v-model="selectedTeamId"
              :items="equiposDisponibles"
              item-title="teamName"
              item-value="id"
              label="Selecciona un equipo guardado"
              variant="outlined"
              density="comfortable"
              hide-details
              prepend-inner-icon="mdi-radar"
              bg-color="#fafafa"
              class="team-select"
              :loading="isLoadingTeams"
              @update:model-value="onTeamChange"
            />
          </v-col>

          <v-col cols="12" md="5" class="d-flex justify-md-end mt-3 mt-md-0">
            <v-btn
              size="large"
              class="analyze-btn font-weight-bold"
              :disabled="!selectedTeam || loading"
              block
              @click="analizarConIA"
            >
              <v-progress-circular v-if="loading" indeterminate size="22" width="3" class="mr-2" color="white" />
              <v-icon v-else start icon="mdi-brain" />
              {{ loading ? 'Escaneando con IA...' : 'Analizar con IA' }}
            </v-btn>
          </v-col>
        </v-row>

        <!-- FILA DE CONFIRMACIÓN DEL EQUIPO -->
        <v-expand-transition>
          <div v-if="selectedTeam" class="team-preview mt-5">
            <div class="text-caption text-uppercase preview-label mb-2">
              <v-icon size="16" color="#00B8D4" class="mr-1">mdi-eye-check</v-icon>
              Confirmar objetivos de escaneo
            </div>

            <div class="d-flex flex-wrap pa-2">
              <div v-for="member in selectedTeam.members" :key="member.name" class="member-chip mr-4 mb-3">
                <v-avatar size="56" color="white" class="member-avatar">
                  <v-img :src="getPokemonImageUrl(member.name)" :alt="member.name" cover />
                </v-avatar>
                <div class="member-name font-weight-bold mt-1">{{ member.name }}</div>
              </div>
            </div>
          </div>
        </v-expand-transition>
      </v-card-text>
    </v-card>

    <!-- ZONA DE RESULTADOS (CARGA / SKELETON) -->
    <div v-if="loading" class="result-zone">
      <v-card class="report-card" elevation="0">
        <v-card-text class="pa-6">
          <div class="d-flex align-center mb-4">
            <v-progress-circular indeterminate color="#8A5CF6" class="mr-3" />
            <span class="text-subtitle-1 font-weight-bold text-grey-darken-3">
              Procesando matriz táctica con Llama.cpp... Esto puede tomar unos segundos.
            </span>
          </div>
          <v-skeleton-loader type="heading" class="mb-4 skeleton-dark" />
          <v-skeleton-loader type="text@3" class="mb-4 skeleton-dark" />
          <v-skeleton-loader type="list-item-avatar-two-line@4" class="skeleton-dark" />
        </v-card-text>
      </v-card>
    </div>

    <!-- REPORTE DE RESULTADOS -->
    <v-expand-transition>
      <div v-if="report && !loading" class="result-zone">
        <v-card class="report-card" elevation="0">
          <v-card-title class="report-header d-flex align-center flex-wrap pa-5">
            <v-icon color="#00B8D4" class="mr-2">mdi-file-chart-outline</v-icon>
            <span class="font-weight-bold report-title">Reporte Predictivo Qwen v3.5</span>
            <v-spacer />
            <v-chip color="#8A5CF6" variant="flat" class="text-white font-weight-medium" prepend-icon="mdi-check-decagram">
              {{ report.status }}
            </v-chip>
          </v-card-title>

          <v-divider color="#e0e0e0" />

          <v-card-text class="pa-5">
            <div class="d-flex align-center mb-2">
              <v-icon color="#FF1C1C" class="mr-2">mdi-alert-octagon</v-icon>
              <span class="text-subtitle-1 font-weight-bold section-title">Vulnerabilidades Críticas</span>
            </div>

            <v-alert
              type="error"
              variant="tonal"
              border="start"
              class="mb-2 vuln-alert"
              icon="mdi-shield-alert-outline"
            >
              {{ report.summary }}
            </v-alert>

            <div class="d-flex align-center mt-3">
              <span class="text-caption threat-label mr-2">Nivel de amenaza:</span>
              <v-progress-linear
                :model-value="report.vulnerabilityPercent"
                height="10"
                rounded
                color="#FF1C1C"
                bg-color="#e0e0e0"
                class="flex-grow-1"
              />
              <span class="text-caption font-weight-bold ml-2 threat-percent">
                {{ report.vulnerabilityPercent }}%
              </span>
            </div>

            <div class="mt-3">
              <v-chip
                v-for="threat in report.threats"
                :key="threat"
                size="small"
                color="#FF1C1C"
                variant="flat"
                class="mr-2 text-white font-weight-bold"
                prepend-icon="mdi-skull-crossbones"
              >
                {{ threat }}
              </v-chip>
            </div>

            <v-divider color="#e0e0e0" class="my-5" />

            <div class="d-flex align-center mb-3">
              <v-icon color="#00B8D4" class="mr-2">mdi-lightbulb-on-outline</v-icon>
              <span class="text-subtitle-1 font-weight-bold section-title">Recomendaciones Tácticas</span>
            </div>

            <v-row>
              <v-col v-for="(rec, index) in report.recommendations" :key="index" cols="12" sm="6">
                <v-alert
                  variant="outlined"
                  class="rec-alert"
                  :style="{ borderColor: rec.color || '#00B8D4' }"
                >
                  <template #prepend>
                    <v-icon :color="rec.color || '#00B8D4'">{{ rec.icon || 'mdi-lightbulb-outline' }}</v-icon>
                  </template>
                  <div class="font-weight-bold rec-title" :style="{ color: rec.color || '#00B8D4' }">{{ rec.title }}</div>
                  <div class="rec-message mt-1">{{ rec.message }}</div>
                </v-alert>
              </v-col>
            </v-row>
          </v-card-text>
        </v-card>
      </div>
    </v-expand-transition>

    <div v-if="!loading && !report" class="idle-zone">
      <v-icon size="46" color="#3a3a3a">mdi-brain</v-icon>
      <p class="idle-text mt-2">Selecciona un equipo de tu lista y presiona "Analizar con IA" para iniciar el escaneo</p>
    </div>
  </v-container>
</AppFrame>
</template>

<style scoped>
.lab-container {
  background-color: #ffffff;
  min-height: 100vh;
}

.lab-title {
  display: flex;
  align-items: center;
  font-size: 1.9rem;
  font-weight: 800;
  color: #232323;
}

.accent-text {
  color: #00b8d4;
  margin-left: 6px;
}

.lab-subtitle {
  color: #6b6b6b;
  margin-top: 2px;
  margin-left: 46px;
}

.scanner-card,
.report-card {
  background-color: #ffffff;
  border: 1px solid #e5e5e5;
  border-radius: 14px;
  box-shadow: 0 2px 14px rgba(0, 184, 212, 0.08);
}

.team-select :deep(input),
.team-select :deep(.v-label) {
  color: #232323 !important;
}

.analyze-btn {
  background: linear-gradient(135deg, #ff1c1c, #8a5cf6);
  color: #ffffff !important;
  letter-spacing: 0.4px;
}

.preview-label {
  color: #00b8d4;
  letter-spacing: 1px;
}

.member-chip {
  text-align: center;
  width: 90px;
}

.member-avatar {
  border: 1px solid #e5e5e5;
}

.member-name {
  font-size: 0.78rem;
  color: #3a3a3a;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.skeleton-dark {
  background-color: transparent;
}

.skeleton-dark :deep(.v-skeleton-loader__bone) {
  background: linear-gradient(90deg, #eeeeee 25%, #f7f7f7 37%, #eeeeee 63%);
  background-size: 400% 100%;
  animation: skeleton-shine 1.4s ease infinite;
}

@keyframes skeleton-shine {
  0% {
    background-position: 100% 50%;
  }
  100% {
    background-position: 0 50%;
  }
}

.report-header {
  background-color: #fafafa;
  border-radius: 14px 14px 0 0;
}

.report-title {
  color: #232323;
}

.section-title {
  color: #232323;
}

.vuln-alert {
  background-color: rgba(255, 28, 28, 0.06) !important;
  color: #232323 !important;
}

.threat-label {
  color: #6b6b6b;
}

.threat-percent {
  color: #ff1c1c;
}

.rec-alert {
  background-color: #fafafa;
  border-radius: 10px;
  height: 100%;
}

.rec-title {
  font-size: 0.9rem;
}

.rec-message {
  color: #5a5a5a;
  font-size: 0.85rem;
}

.idle-zone {
  text-align: center;
  padding: 48px 0;
}

.idle-text {
  color: #9a9a9a;
}
</style>
