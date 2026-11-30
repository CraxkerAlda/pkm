<script setup lang="ts">
import AppFrame from '@/components/AppFrame.vue'
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import axios from 'axios'
import { getAllOfflineRecords, getLocalCache, saveOfflineRecord, setLocalCache, updateRecordPayload } from '@/services/db'
import { processPendingSync } from '@/services/syncService'

interface PokemonBase {
  id: string 
  name: string
  types: string[]
}

interface TeamSlot {
  pokemon: PokemonBase | null
  ability: string | null
  item: string | null
  nature: string | null
  moves: string[] 
}

interface SavedTeam {
  teamId?: string
  teamName: string
  slots: TeamSlot[]
}

const pokemonCatalog = ref<PokemonBase[]>([])
const itemsList = ref<string[]>([])
const naturesList = ref<string[]>(['Jolly', 'Adamant', 'Timid', 'Modest', 'Bold', 'Calm', 'Careful', 'Relaxed', 'Impish'])

const dynamicAbilities = ref<string[]>([])
const dynamicMovesList = ref<string[]>([]) 

const isLoading = ref(true)
const isEditing = ref(false)
const teamName = ref<string>('')

const createEmptySlot = (): TeamSlot => ({
  pokemon: null,
  ability: null,
  item: null,
  nature: null,
  moves: []
})

const teamSlots = ref<TeamSlot[]>(
  Array.from({ length: 6 }, () => createEmptySlot())
)

const isDialogOpen = ref<boolean>(false)
const activeSlotIndex = ref<number | null>(null)

const draftPokemon = ref<PokemonBase | null>(null)
const draftAbility = ref<string | null>(null)
const draftItem = ref<string | null>(null)
const draftNature = ref<string | null>(null)

const draftMove1 = ref<string | null>(null)
const draftMove2 = ref<string | null>(null)
const draftMove3 = ref<string | null>(null)
const draftMove4 = ref<string | null>(null)

const lastSavedPayload = ref<SavedTeam | null>(null)
const savedTeams = ref<SavedTeam[]>([])
const selectedTeamId = ref<string | null>(null)
const offlineEditUuid = ref<string | null>(null)

const filteredMovesSlot1 = computed((): string[] => {
  return dynamicMovesList.value.filter(move => 
    move !== draftMove2.value && move !== draftMove3.value && move !== draftMove4.value
  )
})

const filteredMovesSlot2 = computed((): string[] => {
  return dynamicMovesList.value.filter(move => 
    move !== draftMove1.value && move !== draftMove3.value && move !== draftMove4.value
  )
})

const filteredMovesSlot3 = computed((): string[] => {
  return dynamicMovesList.value.filter(move => 
    move !== draftMove1.value && move !== draftMove2.value && move !== draftMove4.value
  )
})

const filteredMovesSlot4 = computed((): string[] => {
  return dynamicMovesList.value.filter(move => 
    move !== draftMove1.value && move !== draftMove2.value && move !== draftMove3.value
  )
})

const loadCatalogData = async () => {
  isLoading.value = true
  try {
    const resPokemon = await axios.get('/api/pokemon/catalog?page=1&limit=150')
    if (resPokemon.data && resPokemon.data.data) {
      pokemonCatalog.value = resPokemon.data.data.map((p: any) => ({
        id: p.pokemonId,
        name: p.pokemonName,
        types: p.typingTwo ? [p.typingOne, p.typingTwo] : [p.typingOne]
      }))
      await setLocalCache('pokemon-catalog-builder', pokemonCatalog.value)
    }
  } catch (error) {
    console.error("Error crítico al cargar el catálogo de Pokémon:", error)
    pokemonCatalog.value = await getLocalCache<PokemonBase[]>('pokemon-catalog-builder') || []
  }

  try {
    const resItems = await axios.get('/api/catalogs/items')
    if (resItems.data) {
      itemsList.value = resItems.data.map((i: any) => i.item || i.Item || 'Objeto sin nombre')
      await setLocalCache('items-catalog', itemsList.value)
    }
  } catch (error) {
    console.error("Error secundario al poblar los objetos:", error)
    itemsList.value = await getLocalCache<string[]>('items-catalog') || []
  }
  isLoading.value = false
}

onMounted(() => {
  loadCatalogData()
})

watch(draftPokemon, async (newPokemon) => {
  if (isEditing.value) {
    if (!newPokemon || !newPokemon.id) return
    try {
      const [resAbil, resMoves] = await Promise.all([
        axios.get(`/api/catalogs/abilities?pokemonId=${newPokemon.id}`),
        axios.get(`/api/catalogs/moves?pokemonId=${newPokemon.id}`)
      ])
      if (resAbil.data) dynamicAbilities.value = resAbil.data.map((a: any) => a.ability || a.Ability)
      if (resMoves.data) dynamicMovesList.value = resMoves.data
    } catch (e) {
      console.error("Error al recargar catálogos en edición:", e)
    }
    return
  }

  draftAbility.value = null
  draftMove1.value = null
  draftMove2.value = null
  draftMove3.value = null
  draftMove4.value = null
  dynamicAbilities.value = []
  dynamicMovesList.value = []
  
  if (!newPokemon || !newPokemon.id) return
  
  try {
    const [resAbil, resMoves] = await Promise.all([
      axios.get(`/api/catalogs/abilities?pokemonId=${newPokemon.id}`),
      axios.get(`/api/catalogs/moves?pokemonId=${newPokemon.id}`)
    ])
    if (resAbil.data) dynamicAbilities.value = resAbil.data.map((a: any) => a.ability || a.Ability || 'Habilidad Desconocida')
    if (resMoves.data) dynamicMovesList.value = resMoves.data
  } catch (error) {
    console.error("Error al cargar habilidades/movimientos del Pokémon:", error)
  }
})


const getPokemonImageUrl = (name: string): string => {
  const formattedName = name.toLowerCase().replace(/\s+/g, '-').replace(/[^a-z0-9-]/g, '')
  return `https://img.pokemondb.net/sprites/home/normal/${formattedName}.png`
}

const openSlotDialog = async (index: number) => {
  activeSlotIndex.value = index
  const slot = teamSlots.value[index]

  if (slot.pokemon) {
    isEditing.value = true
    draftPokemon.value = slot.pokemon
    draftAbility.value = slot.ability
    draftItem.value = slot.item
    draftNature.value = slot.nature

    try {
      const [resAbil, resMoves] = await Promise.all([
        axios.get(`/api/catalogs/abilities?pokemonId=${slot.pokemon.id}`),
        axios.get(`/api/catalogs/moves?pokemonId=${slot.pokemon.id}`)
      ])
      if (resAbil.data) dynamicAbilities.value = resAbil.data.map((a: any) => a.ability || a.Ability)
      if (resMoves.data) dynamicMovesList.value = resMoves.data
    } catch (e) {
      console.error(e)
    }

    draftMove1.value = slot.moves[0] || null
    draftMove2.value = slot.moves[1] || null
    draftMove3.value = slot.moves[2] || null
    draftMove4.value = slot.moves[3] || null
  } else {
    isEditing.value = false
    draftPokemon.value = null
  }

  isDialogOpen.value = true
}

const closeDialog = (): void => {
  isDialogOpen.value = false
  activeSlotIndex.value = null
  draftPokemon.value = null
  draftAbility.value = null
  draftItem.value = null
  draftNature.value = null
  draftMove1.value = null
  draftMove2.value = null
  draftMove3.value = null
  draftMove4.value = null
  isEditing.value = false
}

const confirmSlot = (): void => {
  if (activeSlotIndex.value === null || !draftPokemon.value) return

  const finalMoves: string[] = []
  if (draftMove1.value) finalMoves.push(draftMove1.value)
  if (draftMove2.value) finalMoves.push(draftMove2.value)
  if (draftMove3.value) finalMoves.push(draftMove3.value)
  if (draftMove4.value) finalMoves.push(draftMove4.value)

  teamSlots.value[activeSlotIndex.value] = {
    pokemon: draftPokemon.value,
    ability: draftAbility.value,
    item: draftItem.value,
    nature: draftNature.value,
    moves: finalMoves
  }

  closeDialog()
}

const removeSlot = (index: number): void => {
  teamSlots.value[index] = createEmptySlot()
}

const isFormValid = computed<boolean>(() => {
  return (
    draftPokemon.value !== null &&
    draftAbility.value !== null &&
    draftItem.value !== null &&
    draftNature.value !== null &&
    draftMove1.value !== null &&
    draftMove2.value !== null &&
    draftMove3.value !== null &&
    draftMove4.value !== null
  )
})

const filledSlotsCount = computed<number>(() => teamSlots.value.filter((slot) => slot.pokemon !== null).length)

const isTeamReadyToSave = computed<boolean>(() => {
  const isNameValid = teamName.value.trim().length > 0
  const hasAtLeastOnePokemon = filledSlotsCount.value > 0
  return isNameValid && hasAtLeastOnePokemon
})

const syncStatusCount = ref<{ pending: number; error: number }>({ pending: 0, error: 0 })
const isSyncing = ref(false)

// Función para actualizar el conteo visual de registros en IndexedDB
const checkPendingSyncCount = async () => {
  try {
    const records = await getAllOfflineRecords()
    const pending = records.filter(r => r.status === 'pending').length
    const error = records.filter(r => r.status === 'error').length
    syncStatusCount.value = { pending, error }
  } catch (err) {
    console.error("Error al consultar IndexedDB:", err)
  }
}

const handleOnline = async () => {
  await processPendingSync()
  await checkPendingSyncCount()
}

const loadSavedTeams = async () => {
  try {
    const response = await axios.get('/api/teams', { withCredentials: true })
    savedTeams.value = Array.isArray(response.data) ? response.data : []
  } catch {
    const records = await getAllOfflineRecords()
    savedTeams.value = records
      .filter(record => record.entity === 'equipos' && record.type === 'CREATE' && record.status !== 'synced')
      .map(record => ({ ...record.payload, teamId: `offline:${record.uuid}` }))
  }
}

const editTeam = (team: SavedTeam) => {
  const teamId = team.teamId || null
  selectedTeamId.value = teamId
  const offlineTeam = teamId?.startsWith('offline:')
  offlineEditUuid.value = offlineTeam && teamId ? teamId.slice('offline:'.length) : null
  teamName.value = team.teamName
  teamSlots.value = JSON.parse(JSON.stringify(team.slots))
}

const deleteTeam = async () => {
  if (!selectedTeamId.value || selectedTeamId.value.startsWith('offline:')) return
  if (!confirm('¿Eliminar este equipo?')) return
  await axios.delete(`/api/teams/${selectedTeamId.value}`, { withCredentials: true })
  savedTeams.value = savedTeams.value.filter(team => team.teamId !== selectedTeamId.value)
  selectedTeamId.value = null
}

onMounted(() => {
  checkPendingSyncCount()
  loadSavedTeams()
  window.addEventListener('online', handleOnline)
})

onUnmounted(() => window.removeEventListener('online', handleOnline))

// Función para forzar la sincronización manual
const triggerManualSync = async () => {
  if (!navigator.onLine || isSyncing.value) {
    alert('Sigues sin conexión a Internet.')
    return
  }
  isSyncing.value = true
  try {
    const res = await processPendingSync()
    await checkPendingSyncCount()
    alert(`Sincronización finalizada: ${res.success} enviados con éxito, ${res.failed} fallidos.`)
  } finally {
    isSyncing.value = false
  }
}

// Guarda el equipo: Intenta primero vía API REST; si falla, lo envía a IndexedDB
const saveTeam = async () => {
  // 1. Construir el objeto del equipo
  const rawPayload: SavedTeam = {
    teamId: selectedTeamId.value?.startsWith('offline:') ? undefined : selectedTeamId.value || undefined,
    teamName: teamName.value.trim(),
    slots: teamSlots.value
  }

  // 2. IMPORTANTE: Desenvolver la reactividad de Vue 3 a un objeto plano para IndexedDB
  const payload = JSON.parse(JSON.stringify(rawPayload))

  isLoading.value = true

  // 3. Si hay red, intentamos enviar directamente al backend en Go
  const isOfflineTeam = selectedTeamId.value?.startsWith('offline:') ?? false
  if (navigator.onLine && !isOfflineTeam) {
    try {
      const response = selectedTeamId.value
        ? await axios.put(`/api/teams/${selectedTeamId.value}`, payload, { withCredentials: true })
        : await axios.post('/api/teams', payload, { withCredentials: true })
      if (response.status === 201 || response.status === 200) {
        alert('¡Equipo guardado y sincronizado con el servidor!')
        teamName.value = ''
        teamSlots.value = Array.from({ length: 6 }, () => createEmptySlot())
        selectedTeamId.value = null
        offlineEditUuid.value = null
        await loadSavedTeams()
        isLoading.value = false
        return
      }
    } catch (error: any) {
      console.warn("Servidor inalcanzable o error de red. Almacenando localmente...", error)
    }
  }

  // 4. RF04 / RF05: Fallback Offline a IndexedDB sin DataCloneError
  try {
    if (offlineEditUuid.value) {
      await updateRecordPayload(offlineEditUuid.value, payload)
    } else {
      const record = await saveOfflineRecord(selectedTeamId.value ? 'UPDATE' : 'CREATE', 'equipos', payload, undefined, selectedTeamId.value || undefined)
      if (record.type === 'CREATE') offlineEditUuid.value = record.uuid
    }
    await checkPendingSyncCount()
    alert('Modo Offline: El equipo se guardó en IndexedDB con estado PENDIENTE.')
    teamName.value = ''
    teamSlots.value = Array.from({ length: 6 }, () => createEmptySlot())
    selectedTeamId.value = null
  } catch (dbErr) {
    console.error("Error al guardar en IndexedDB:", dbErr)
    alert("Error al guardar localmente en IndexedDB.")
  } finally {
    isLoading.value = false
  }
}

</script>

<template>
<AppFrame>
  <v-container fluid class="team-builder pa-6">
    <!-- ENCABEZADO -->
  <!-- ENCABEZADO DE TEAMBUILDER -->
  <v-row align="center" class="mb-4" no-gutters>
    <v-col cols="12" md="5">
      <v-text-field
        v-model="teamName"
        label="Nombre del equipo"
        placeholder="Ej. Regulation G - Balance"
        variant="outlined"
        density="comfortable"
        hide-details
        bg-color="#f4f4f5"
        class="team-name-field"
      >
        <template #prepend-inner>
          <v-icon color="#FF1C1C">mdi-shield-star</v-icon>
        </template>
      </v-text-field>
    </v-col>

    <!-- SECCIÓN DE BOTONES E INDICADORES OFFLINE -->
    <v-col cols="12" md="7" class="d-flex justify-md-end mt-3 mt-md-0 align-center">
      <!-- Indicador visual del estado de sincronización (RF09 / RF07) -->
      <v-chip
        v-if="syncStatusCount.pending > 0"
        class="mr-3 font-weight-bold"
        color="warning"
        variant="flat"
        prepend-icon="mdi-cloud-sync-outline"
        @click="triggerManualSync"
      >
        {{ syncStatusCount.pending }} Pendiente(s)
      </v-chip>

      <v-chip
        v-if="syncStatusCount.error > 0"
        class="mr-3 font-weight-bold"
        color="error"
        variant="flat"
        prepend-icon="mdi-cloud-alert"
        @click="triggerManualSync"
      >
        {{ syncStatusCount.error }} Error(es), reintentar
      </v-chip>

      <v-chip class="mr-3" color="grey-darken-2" variant="outlined" size="large">
        {{ filledSlotsCount }} / 6 completados
      </v-chip>

      <v-btn
        size="large"
        color="#FF1C1C"
        class="font-weight-bold save-btn"
        prepend-icon="mdi-content-save-check"
        :disabled="!isTeamReadyToSave"
        @click="saveTeam"
      >
        Guardar Equipo
      </v-btn>
    </v-col>
  </v-row>

  <v-row v-if="savedTeams.length" align="center" class="mb-4" no-gutters>
    <v-col cols="12" md="5">
      <v-select
        v-model="selectedTeamId"
        :items="savedTeams"
        item-title="teamName"
        item-value="teamId"
        label="Equipo guardado"
        variant="outlined"
        density="comfortable"
        clearable
        @update:model-value="(id) => { const team = savedTeams.find((item) => item.teamId === id); if (team) editTeam(team) }"
      />
    </v-col>
    <v-btn
      v-if="selectedTeamId && !selectedTeamId.startsWith('offline:')"
      class="ml-3"
      color="error"
      variant="outlined"
      prepend-icon="mdi-delete"
      @click="deleteTeam"
    >
      Eliminar
    </v-btn>
  </v-row>

    <v-divider class="mb-6" color="#e0e0e0" />

    <!-- CUADRÍCULA DE 6 ESPACIOS -->
    <v-row dense>
      <v-col
        v-for="(slot, index) in teamSlots"
        :key="index"
        cols="12"
        sm="6"
        md="4"
      >
        <!-- ESPACIO VACÍO -->
        <v-card
          v-if="!slot.pokemon"
          class="slot-card slot-empty d-flex flex-column align-center justify-center"
          height="320"
          variant="outlined"
          @click="openSlotDialog(index)"
        >
          <v-icon size="52" color="#FF1C1C">mdi-plus-circle-outline</v-icon>
          <span class="text-grey-darken-1 mt-2 font-weight-medium">
            Añadir Pokémon
          </span>
        </v-card>

        <!-- ESPACIO OCUPADO -->
        <v-card v-else class="slot-card slot-filled" height="320">
          <div class="d-flex align-center pa-4 pb-2">
            <v-avatar size="72" color="white" class="mr-3 flex-shrink-0">
              <v-img
                :src="getPokemonImageUrl(slot.pokemon.name)"
                :alt="slot.pokemon.name"
                cover
              />
            </v-avatar>

            <div class="flex-grow-1 overflow-hidden">
              <div class="text-h6 font-weight-bold text-truncate text-grey-darken-4">
                {{ slot.pokemon.name }}
              </div>
              <div>
                <v-chip
                  v-for="type in slot.pokemon.types"
                  :key="type"
                  size="x-small"
                  class="mr-1 mt-1"
                  color="grey-darken-3"
                  variant="flat"
                >
                  {{ type }}
                </v-chip>
              </div>
            </div>
          </div>

          <v-divider color="#e0e0e0" />

          <div class="px-4 pt-2 chip-block">
            <v-chip
              size="small"
              class="mr-1 mb-1"
              color="#FF1C1C"
              variant="elevated"
              prepend-icon="mdi-star-four-points"
            >
              {{ slot.ability }}
            </v-chip>
            <v-chip
              size="small"
              class="mr-1 mb-1"
              color="grey-darken-1"
              variant="elevated"
              prepend-icon="mdi-flask"
            >
              {{ slot.item }}
            </v-chip>
            <v-chip
              size="small"
              class="mb-1"
              color="grey-darken-1"
              variant="elevated"
              prepend-icon="mdi-heart-outline"
            >
              {{ slot.nature }}
            </v-chip>
          </div>

          <div class="px-4 pt-1">
            <div class="text-caption font-weight-bold text-grey-darken-2 mb-1">
              Ataques Equipados:
            </div>
            <div class="d-flex flex-wrap gap-1">
              <v-chip
                v-for="(move, mIndex) in slot.moves"
                :key="mIndex"
                size="x-small"
                variant="outlined"
                color="#FF1C1C"
                class="mr-1 mb-1 font-weight-medium"
              >
                {{ move }}
              </v-chip>
            </div>
          </div>

          <v-card-actions class="pt-0">
            <v-spacer />
            <v-btn
              size="small"
              variant="text"
              color="grey-darken-2"
              prepend-icon="mdi-pencil"
              @click="openSlotDialog(index)"
            >
              Editar
            </v-btn>
            <v-btn
              size="small"
              variant="text"
              color="#FF1C1C"
              prepend-icon="mdi-close-circle"
              @click="removeSlot(index)"
            >
              Quitar
            </v-btn>
          </v-card-actions>
        </v-card>
      </v-col>
    </v-row>

    <!-- MODAL DE SELECCIÓN Y CONFIGURACIÓN -->
    <v-dialog v-model="isDialogOpen" max-width="650" persistent>
      <v-card class="dialog-card">
        <v-card-title class="d-flex align-center py-4 dialog-header">
          <v-icon color="#FF1C1C" class="mr-2">mdi-pokeball</v-icon>
          <span class="font-weight-bold">Configurar espacio</span>
          <v-spacer />
          <v-btn icon="mdi-close" variant="text" size="small" @click="closeDialog" />
        </v-card-title>

        <v-divider color="#e0e0e0" />

        <v-card-text class="pt-4 pb-2">
          <v-row dense>
            <!-- SECCIÓN IZQUIERDA: ATRIBUTOS BÁSICOS -->
            <v-col cols="12" md="6">
              <div class="text-subtitle-2 font-weight-bold mb-2 text-grey-darken-3">Atributos Básicos</div>
              <v-select
                v-model="draftPokemon"
                :items="pokemonCatalog"
                item-title="name"
                item-value="id"
                return-object
                label="Elegir Pokémon"
                variant="outlined"
                density="comfortable"
                prepend-inner-icon="mdi-magnify"
                class="mb-2"
                :readonly="isEditing" 
              >
                <template #item="{ props: itemProps, item }">
                  <v-list-item v-bind="itemProps">
                    <template #prepend>
                      <v-avatar size="36" color="white" class="mr-2">
                        <v-img :src="getPokemonImageUrl(item.name)" cover />
                      </v-avatar>
                    </template>
                  </v-list-item>
                </template>
              </v-select>

              <v-select
                v-model="draftAbility"
                :items="dynamicAbilities"
                label="Habilidad"
                variant="outlined"
                density="comfortable"
                :disabled="!draftPokemon"
                prepend-inner-icon="mdi-star-four-points"
                class="mb-2"
              />

              <v-select
                v-model="draftItem"
                :items="itemsList"
                label="Objeto"
                variant="outlined"
                density="comfortable"
                :disabled="!draftPokemon"
                prepend-inner-icon="mdi-flask"
                class="mb-2"
              />

              <v-select
                v-model="draftNature"
                :items="naturesList"
                label="Naturaleza"
                variant="outlined"
                density="comfortable"
                :disabled="!draftPokemon"
                prepend-inner-icon="mdi-heart-outline"
                class="mb-2"
              />
            </v-col>

            <!-- SECCIÓN DERECHA: 4 SELECTORES EXCLUSIVOS -->
            <v-col cols="12" md="6">
              <div class="text-subtitle-2 font-weight-bold mb-2 text-grey-darken-3">Equipar Ataques (Únicos)</div>
              
              <v-autocomplete
                v-model="draftMove1"
                :items="filteredMovesSlot1"
                label="Movimiento 1"
                variant="outlined"
                density="comfortable"
                :disabled="!draftPokemon"
                prepend-inner-icon="mdi-sword"
                class="mb-2"
                clearable
              />

              <v-autocomplete
                v-model="draftMove2"
                :items="filteredMovesSlot2"
                label="Movimiento 2"
                variant="outlined"
                density="comfortable"
                :disabled="!draftPokemon"
                prepend-inner-icon="mdi-sword"
                class="mb-2"
                clearable
              />

              <v-autocomplete
                v-model="draftMove3"
                :items="filteredMovesSlot3"
                label="Movimiento 3"
                variant="outlined"
                density="comfortable"
                :disabled="!draftPokemon"
                prepend-inner-icon="mdi-sword"
                class="mb-2"
                clearable
              />

              <v-autocomplete
                v-model="draftMove4"
                :items="filteredMovesSlot4"
                label="Movimiento 4"
                variant="outlined"
                density="comfortable"
                :disabled="!draftPokemon"
                prepend-inner-icon="mdi-sword"
                class="mb-2"
                clearable
              />
            </v-col>
          </v-row>
        </v-card-text>

        <v-divider color="#e0e0e0" />

        <v-card-actions class="pa-4">
          <v-spacer />
          <v-btn variant="text" color="grey-darken-2" @click="closeDialog">
            Cancelar
          </v-btn>
          
          <v-btn
            color="#FF1C1C"
            class="font-weight-bold"
            variant="elevated"
            :disabled="!isFormValid"
            @click="confirmSlot"
          >
            Confirmar
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </v-container>
</AppFrame>
</template>

<style scoped>
.team-builder {
  background-color: #ffffff;
  min-height: 100vh;
}
.team-name-field :deep(input) {
  color: #232323;
}
.save-btn {
  letter-spacing: 0.5px;
}
.slot-card {
  border-radius: 14px;
  transition: transform 0.15s ease, border-color 0.15s ease, box-shadow 0.15s ease;
}
.slot-empty {
  background-color: #fafafa;
  border: 2px dashed #d0d0d0 !important;
  cursor: pointer;
}
.slot-empty:hover {
  border-color: #ff1c1c !important;
  background-color: #fff5f5;
  transform: translateY(-2px);
}
.slot-filled {
  background-color: #ffffff;
  border: 1px solid #e5e5e5;
  box-shadow: 0 2px 10px rgba(35, 35, 35, 0.06);
}
.chip-block {
  min-height: 40px;
}
.dialog-card {
  background-color: #ffffff;
}
.dialog-header {
  background-color: #fafafa;
  color: #232323;
}
.gap-1 {
  gap: 4px;
}
</style>
