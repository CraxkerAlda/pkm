<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import AppFrame from '@/components/AppFrame.vue'
import axios from 'axios'
import {
  getAllOfflineRecords,
  getLocalCache,
  removeOfflineRecord,
  removeSyncedRecords,
  saveOfflineRecord,
  setLocalCache,
  updateRecordPayload,
} from '@/services/db'
import { processPendingSync } from '@/services/syncService'

interface DemoNote {
  uuid: string
  serverId?: string
  text: string
  status: 'pending' | 'synced' | 'error'
  updatedAt: number
}

const notes = ref<DemoNote[]>([])
const text = ref('')
const editingUuid = ref<string | null>(null)
const isSaving = ref(false)
const isOnline = ref(navigator.onLine)
const editingIsPending = ref(false)

const displayNotes = computed(() => {
  const syncedNotes = notes.value.filter(note => note.status === 'synced')
  const visible = notes.value.filter(note => {
    if (note.status === 'synced') return true
    return !syncedNotes.some(synced =>
      synced.serverId === note.serverId ||
      synced.uuid === note.uuid ||
      synced.uuid === note.serverId ||
      synced.serverId === note.uuid ||
      synced.text.trim() === note.text.trim(),
    )
  })
  const unique = new Map<string, DemoNote>()
  for (const note of visible) {
    const key = note.serverId || note.uuid || `text:${note.text.trim()}`
    const existing = unique.get(key)
    if (!existing || note.status === 'synced') unique.set(key, note)
  }
  return [...unique.values()]
})

const loadNotes = async () => {
  const records = await getAllOfflineRecords()
  const localNotes: DemoNote[] = []
  let serverNotes: DemoNote[] = []
  const deletedIds = new Set(records
    .filter(record => record.entity === 'notes' && record.type === 'DELETE')
    .map(record => record.serverId || record.payload.id))
  if (navigator.onLine) {
    try {
      const response = await axios.get('/api/notes', { withCredentials: true })
      serverNotes = response.data.filter((note: any) => !deletedIds.has(note.id)).map((note: any) => ({
        uuid: note.id,
        serverId: note.id,
        text: note.text,
        status: 'synced',
        updatedAt: Date.now(),
      }))
    } catch {
      // Use the local cache below when the API is unavailable.
    }
  }
  for (const record of records) {
    if (record.entity !== 'notes' || record.type === 'DELETE') continue
    const recordServerId = record.serverId?.toString()
    const alreadyOnServer = serverNotes.some(serverNote =>
      serverNote.uuid === record.uuid ||
      serverNote.serverId === record.uuid ||
      Boolean(recordServerId && serverNote.serverId === recordServerId),
    )
    if (alreadyOnServer) {
      await removeOfflineRecord(record.uuid)
      continue
    }
    localNotes.push({
      uuid: record.uuid,
      serverId: recordServerId,
      text: record.payload.text,
      status: record.status,
      updatedAt: record.updatedAt,
    })
  }
  const cached = await getLocalCache<DemoNote[]>('demo-notes') || []
  const merged: DemoNote[] = []
  const addUnique = (note: DemoNote) => {
    const match = merged.find(existing =>
      existing.serverId === note.serverId ||
      existing.uuid === note.uuid ||
      existing.uuid === note.serverId ||
      existing.serverId === note.uuid,
    )
    if (match) Object.assign(match, note)
    else merged.push(note)
  }
  cached.forEach(addUnique)
  serverNotes.forEach(addUnique)
  localNotes.forEach(addUnique)
  notes.value = merged
}

const syncDemoNotes = async () => {
  if (!navigator.onLine) return
  await processPendingSync()
  await removeSyncedRecords('notes')
  await loadNotes()
  await setLocalCache('demo-notes', notes.value)
}

const saveNote = async () => {
  const value = text.value.trim()
  if (!value) return
  isSaving.value = true
  try {
    if (editingUuid.value && editingIsPending.value) {
      await updateRecordPayload(editingUuid.value, { text: value })
    } else if (editingUuid.value && navigator.onLine) {
      try {
        await axios.put(`/api/notes/${editingUuid.value}`, { text: value }, { withCredentials: true })
      } catch {
        await saveOfflineRecord('UPDATE', 'notes', { text: value }, undefined, editingUuid.value)
      }
    } else if (editingUuid.value) {
      await saveOfflineRecord('UPDATE', 'notes', { text: value }, undefined, editingUuid.value)
    } else {
      if (navigator.onLine) {
        try {
          await axios.post('/api/notes', { text: value }, { withCredentials: true })
        } catch {
          await saveOfflineRecord('CREATE', 'notes', { text: value })
        }
      } else {
        await saveOfflineRecord('CREATE', 'notes', { text: value })
      }
    }
    text.value = ''
    editingUuid.value = null
    editingIsPending.value = false
    await loadNotes()
    await setLocalCache('demo-notes', notes.value)
    await syncDemoNotes()
  } finally {
    isSaving.value = false
  }
}

const editNote = (note: DemoNote) => {
  editingUuid.value = note.uuid
  editingIsPending.value = note.status !== 'synced'
  text.value = note.text
}

const deleteNote = async (note: DemoNote) => {
  const records = await getAllOfflineRecords()
  const serverId = note.serverId || note.uuid
  const localRecord = records.find(record =>
    record.entity === 'notes' && (record.uuid === note.uuid || record.serverId === serverId),
  )
  try {
    if (localRecord?.type === 'CREATE' && !localRecord.serverId) {
      await removeOfflineRecord(note.uuid)
    } else if (navigator.onLine) {
      try {
        await axios.delete(`/api/notes/${serverId}`, { withCredentials: true })
        if (localRecord) await removeOfflineRecord(localRecord.uuid)
      } catch {
        await saveOfflineRecord('DELETE', 'notes', { id: serverId }, serverId, serverId)
      }
    } else {
      await saveOfflineRecord('DELETE', 'notes', { id: serverId }, serverId, serverId)
    }
    notes.value = notes.value.filter(item => item.uuid !== note.uuid)
    await setLocalCache('demo-notes', notes.value)
  } finally {
    if (editingUuid.value === note.uuid) {
      editingUuid.value = null
      editingIsPending.value = false
      text.value = ''
    }
  }
}

const handleOnline = () => syncDemoNotes()
const handleOffline = () => { isOnline.value = false }
const handleConnection = () => {
  isOnline.value = navigator.onLine
  if (isOnline.value) handleOnline()
}

onMounted(async () => {
  await loadNotes()
  await syncDemoNotes()
  window.addEventListener('online', handleOnline)
  window.addEventListener('online', handleConnection)
  window.addEventListener('offline', handleOffline)
})

onUnmounted(() => {
  window.removeEventListener('online', handleOnline)
  window.removeEventListener('online', handleConnection)
  window.removeEventListener('offline', handleOffline)
})
</script>

<template>
  <AppFrame>
    <v-container class="pa-6" fluid>
      <v-card class="mx-auto" max-width="720">
        <v-card-title>Demo Offline-First</v-card-title>
        <v-card-subtitle>
          {{ isOnline ? 'Online' : 'Offline' }} · Los cambios se guardan en IndexedDB
        </v-card-subtitle>
        <v-card-text>
          <v-text-field
            v-model="text"
            label="Nota de prueba"
            variant="outlined"
            clearable
            @keyup.enter="saveNote"
          />
          <v-btn color="primary" :loading="isSaving" @click="saveNote">
            {{ editingUuid ? 'Actualizar nota' : 'Guardar nota' }}
          </v-btn>
          <v-btn class="ml-2" variant="outlined" :disabled="!isOnline" @click="syncDemoNotes">
            Sincronizar
          </v-btn>
        </v-card-text>
        <v-list v-if="notes.length">
          <v-list-item v-for="note in displayNotes" :key="note.serverId || note.uuid" :title="note.text">
            <template #prepend>
              <v-chip :color="note.status === 'pending' ? 'warning' : 'success'" size="small">
                {{ note.status }}
              </v-chip>
            </template>
            <template #append>
              <v-btn icon="mdi-pencil" variant="text" @click="editNote(note)" />
              <v-btn icon="mdi-delete" color="error" variant="text" @click="deleteNote(note)" />
            </template>
          </v-list-item>
        </v-list>
        <v-alert v-else class="ma-4" type="info" variant="tonal">
          No hay notas guardadas todavía.
        </v-alert>
      </v-card>
    </v-container>
  </AppFrame>
</template>
