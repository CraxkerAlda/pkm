export interface SyncRecord {
  uuid: string;            
  serverId?: string | number;
  type: 'CREATE' | 'UPDATE';
  entity: string;          
  payload: any;            
  status: 'pending' | 'synced' | 'error';
  errorMessage?: string;
  updatedAt: number;
}

const DB_NAME = 'PokemonTacticsDB';
const DB_VERSION = 1;
const STORE_NAME = 'sync_queue';

export const openDB = (): Promise<IDBDatabase> => {
  return new Promise((resolve, reject) => {
    const request = indexedDB.open(DB_NAME, DB_VERSION);

    request.onupgradeneeded = (event: any) => {
      const db = event.target.result;
      if (!db.objectStoreNames.contains(STORE_NAME)) {

        const store = db.createObjectStore(STORE_NAME, { keyPath: 'uuid' });
        store.createIndex('status', 'status', { unique: false });
        store.createIndex('updatedAt', 'updatedAt', { unique: false });
      }
    };

    request.onsuccess = (event: any) => resolve(event.target.result);
    request.onerror = (event: any) => reject(event.target.error);
  });
};

// Guardar o actualizar una operación offline (CREATE o UPDATE)
export const saveOfflineRecord = async (
  type: 'CREATE' | 'UPDATE',
  entity: string,
  payload: any,
  existingUuid?: string,
  serverId?: string | number
): Promise<SyncRecord> => {
  const db = await openDB();
  const tx = db.transaction(STORE_NAME, 'readwrite');
  const store = tx.objectStore(STORE_NAME);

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
    const request = store.put(record);
    request.onsuccess = () => resolve(record);
    request.onerror = (e: any) => reject(e.target.error);
  });
};

// Obtener todas las operaciones registradas localmente (pending, synced, error)
export const getAllOfflineRecords = async (): Promise<SyncRecord[]> => {
  const db = await openDB();
  const tx = db.transaction(STORE_NAME, 'readonly');
  const store = tx.objectStore(STORE_NAME);

  return new Promise((resolve, reject) => {
    const request = store.getAll();
    request.onsuccess = () => resolve(request.result);
    request.onerror = (e: any) => reject(e.target.error);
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
  const tx = db.transaction(STORE_NAME, 'readwrite');
  const store = tx.objectStore(STORE_NAME);

  return new Promise((resolve, reject) => {
    const getReq = store.get(uuid);
    getReq.onsuccess = () => {
      const record: SyncRecord = getReq.result;
      if (record) {
        record.status = status;
        if (serverId !== undefined) record.serverId = serverId;
        if (errorMessage) record.errorMessage = errorMessage;
        record.updatedAt = Date.now();
        const putReq = store.put(record);
        putReq.onerror = (e: any) => reject(e.target.error);
        putReq.onsuccess = () => resolve();
        return;
      }
      resolve();
    };
    getReq.onerror = (e: any) => reject(e.target.error);
  });
};

export const updateRecordPayload = async (
  uuid: string,
  payload: any,
): Promise<void> => {
  const db = await openDB();
  const tx = db.transaction(STORE_NAME, 'readwrite');
  const store = tx.objectStore(STORE_NAME);

  return new Promise((resolve, reject) => {
    const request = store.get(uuid);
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
      const putRequest = store.put(record);
      putRequest.onsuccess = () => resolve();
      putRequest.onerror = (event: any) => reject(event.target.error);
    };
    request.onerror = (event: any) => reject(event.target.error);
  });
};
