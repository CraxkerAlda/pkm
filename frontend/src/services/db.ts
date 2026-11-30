export interface SyncRecord {
  uuid: string;            
  serverId?: string | number;
  type: 'CREATE' | 'UPDATE' | 'DELETE';
  entity: string;          
  payload: any;            
  status: 'pending' | 'synced' | 'error';
  errorMessage?: string;
  updatedAt: number;
}

const DB_NAME = 'PokemonTacticsDB';
const DB_VERSION = 4;
const STORE_NAME = 'sync_queue';
const CACHE_STORE_NAME = 'local_cache';
const NOTES_STORE_NAME = 'offline_notes';

export const openDB = (): Promise<IDBDatabase> => {
  return openDatabase(true);
};

const openDatabase = (allowRecovery: boolean): Promise<IDBDatabase> => {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DB_NAME, DB_VERSION);

    request.onupgradeneeded = (event: any) => {
      const db = event.target.result;
      if (!db.objectStoreNames.contains(STORE_NAME)) {

        const store = db.createObjectStore(STORE_NAME, { keyPath: 'uuid' });
        store.createIndex('status', 'status', { unique: false });
        store.createIndex('updatedAt', 'updatedAt', { unique: false });
      }
      if (!db.objectStoreNames.contains(CACHE_STORE_NAME)) {
        db.createObjectStore(CACHE_STORE_NAME, { keyPath: 'key' });
      }
      if (!db.objectStoreNames.contains(NOTES_STORE_NAME)) {
        const notesStore = db.createObjectStore(NOTES_STORE_NAME, { keyPath: 'uuid' });
        notesStore.createIndex('status', 'status', { unique: false });
        notesStore.createIndex('updatedAt', 'updatedAt', { unique: false });
      }
    };

    request.onsuccess = (event: any) => {
      const db: IDBDatabase = event.target.result;
      db.onversionchange = () => db.close();
      const requiredStores = [STORE_NAME, CACHE_STORE_NAME, NOTES_STORE_NAME];
      const missingStore = requiredStores.some(store => !db.objectStoreNames.contains(store));
      if (missingStore && allowRecovery) {
        db.close();
        const deleteRequest = indexedDB.deleteDatabase(DB_NAME);
        deleteRequest.onsuccess = () => openDatabase(false).then(resolve, reject);
        deleteRequest.onerror = () => reject(deleteRequest.error);
        return;
      }
      if (missingStore) {
        db.close();
        reject(new Error('El esquema IndexedDB no contiene los almacenes requeridos'));
        return;
      }
      resolve(db);
    };
    request.onblocked = () => reject(new Error('IndexedDB está bloqueada por una pestaña antigua'));
    request.onerror = (event: any) => reject(event.target.error);
  });
};

// Guardar o actualizar una operación offline (CREATE o UPDATE)
export const saveOfflineRecord = async (
  type: 'CREATE' | 'UPDATE' | 'DELETE',
  entity: string,
  payload: any,
  existingUuid?: string,
  serverId?: string | number
): Promise<SyncRecord> => {
  const db = await openDB();
  const stores = entity === 'notes' ? [STORE_NAME, NOTES_STORE_NAME] : [STORE_NAME];
  const tx = db.transaction(stores, 'readwrite');

  const uuid = existingUuid || crypto.randomUUID();

  // IndexedDB no puede clonar proxies reactivos de Vue.
  const serializablePayload = JSON.parse(JSON.stringify(payload));

  const record: SyncRecord = {
    uuid,
    serverId,
    type,
    entity,
    payload: serializablePayload,
    status: 'pending',
    updatedAt: Date.now(),
  };

  return new Promise((resolve, reject) => {
    tx.objectStore(STORE_NAME).put(record);
    if (entity === 'notes') {
      if (type === 'DELETE') tx.objectStore(NOTES_STORE_NAME).delete(uuid);
      else tx.objectStore(NOTES_STORE_NAME).put(record);
    }
    tx.oncomplete = () => resolve(record);
    tx.onerror = (event: any) => reject(event.target.error);
  });
};

// Obtener todas las operaciones registradas localmente (pending, synced, error)
export const getAllOfflineRecords = async (): Promise<SyncRecord[]> => {
  const db = await openDB();
  const tx = db.transaction([STORE_NAME, NOTES_STORE_NAME], 'readonly');

  return new Promise((resolve, reject) => {
    const queueRequest = tx.objectStore(STORE_NAME).getAll();
    const notesRequest = tx.objectStore(NOTES_STORE_NAME).getAll();
    tx.oncomplete = () => {
      const records = new Map<string, SyncRecord>();
      for (const record of queueRequest.result.concat(notesRequest.result)) records.set(record.uuid, record);
      resolve([...records.values()]);
    };
    tx.onerror = (event: any) => reject(event.target.error);
  });
};

// Marcar un registro como sincronizado o con error
export const updateRecordStatus = async (
  uuid: string,
  status: 'synced' | 'error',
  serverId?: string | number,
  errorMessage?: string
): Promise<void> => {
  const db = await openDB();
  const tx = db.transaction([STORE_NAME, NOTES_STORE_NAME], 'readwrite');

  return new Promise((resolve, reject) => {
    const getReq = tx.objectStore(STORE_NAME).get(uuid);
    getReq.onsuccess = () => {
      const record: SyncRecord = getReq.result;
      if (record) {
        record.status = status;
        if (serverId !== undefined) record.serverId = serverId;
        if (errorMessage) record.errorMessage = errorMessage;
        record.updatedAt = Date.now();
        tx.objectStore(STORE_NAME).put(record);
        if (record.type === 'DELETE') tx.objectStore(NOTES_STORE_NAME).delete(record.uuid);
        else tx.objectStore(NOTES_STORE_NAME).put(record);
        tx.oncomplete = () => resolve();
        return;
      }
      resolve();
    };
    getReq.onerror = (e: any) => reject(e.target.error);
  });
};

export const setLocalCache = async (key: string, value: any): Promise<void> => {
  const db = await openDB();
  const tx = db.transaction(CACHE_STORE_NAME, 'readwrite');
  const request = tx.objectStore(CACHE_STORE_NAME).put({
    key,
    value: JSON.parse(JSON.stringify(value)),
    updatedAt: Date.now(),
  });
  return new Promise((resolve, reject) => {
    request.onsuccess = () => resolve();
    request.onerror = (event: any) => reject(event.target.error);
  });
};

export const getLocalCache = async <T>(key: string): Promise<T | undefined> => {
  const db = await openDB();
  const request = db.transaction(CACHE_STORE_NAME, 'readonly')
    .objectStore(CACHE_STORE_NAME)
    .get(key);
  return new Promise((resolve, reject) => {
    request.onsuccess = () => resolve(request.result?.value as T | undefined);
    request.onerror = (event: any) => reject(event.target.error);
  });
};

export const updateRecordPayload = async (
  uuid: string,
  payload: any,
): Promise<void> => {
  const db = await openDB();
  const tx = db.transaction([STORE_NAME, NOTES_STORE_NAME], 'readwrite');

  return new Promise((resolve, reject) => {
    const request = tx.objectStore(STORE_NAME).get(uuid);
    request.onsuccess = () => {
      const record: SyncRecord = request.result;
      if (!record) {
        reject(new Error('Operación offline no encontrada'));
        return;
      }
      record.payload = JSON.parse(JSON.stringify(payload));
      record.status = 'pending';
      record.errorMessage = undefined;
      record.updatedAt = Date.now();
      tx.objectStore(STORE_NAME).put(record);
      tx.objectStore(NOTES_STORE_NAME).put(record);
      tx.oncomplete = () => resolve();
      tx.onerror = (event: any) => reject(event.target.error);
    };
    request.onerror = (event: any) => reject(event.target.error);
  });
};

export const removeOfflineRecord = async (uuid: string): Promise<void> => {
  const db = await openDB();
  const tx = db.transaction([STORE_NAME, NOTES_STORE_NAME], 'readwrite');
  tx.objectStore(STORE_NAME).delete(uuid);
  tx.objectStore(NOTES_STORE_NAME).delete(uuid);
  return new Promise((resolve, reject) => {
    tx.oncomplete = () => resolve();
    tx.onerror = (event: any) => reject(event.target.error);
  });
};

export const removeSyncedRecords = async (entity: string): Promise<void> => {
  const db = await openDB();
  const tx = db.transaction([STORE_NAME, NOTES_STORE_NAME], 'readwrite');
  const queueRequest = tx.objectStore(STORE_NAME).getAll();
  queueRequest.onsuccess = () => {
    for (const record of queueRequest.result as SyncRecord[]) {
      if (record.entity === entity && record.status === 'synced') {
        tx.objectStore(STORE_NAME).delete(record.uuid);
        tx.objectStore(NOTES_STORE_NAME).delete(record.uuid);
      }
    }
  };
  return new Promise((resolve, reject) => {
    tx.oncomplete = () => resolve();
    tx.onerror = (event: any) => reject(event.target.error);
  });
};
