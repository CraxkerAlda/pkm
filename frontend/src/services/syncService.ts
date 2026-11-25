import { getAllOfflineRecords, updateRecordStatus } from './db';

export const processPendingSync = async (): Promise<{ success: number; failed: number }> => {
  if (!navigator.onLine) {
    console.warn('Sincronización abortada: Sin conexión a Internet');
    return { success: 0, failed: 0 };
  }

  const records = await getAllOfflineRecords();
  const pendingRecords = records.filter(r => r.status === 'pending' || r.status === 'error');

  let success = 0;
  let failed = 0;

  for (const record of pendingRecords) {
    try {
      let response: Response | undefined;
      const headers = { 'Content-Type': 'application/json' };
      const bodyData = { ...record.payload, client_uuid: record.uuid };

      // Determinar la URL correcta según la entidad
      let endpoint = '';
      if (record.entity === 'equipos' || record.entity === 'teams') {
        endpoint = '/api/teams';
      } else if (record.entity === 'profiles') {
        endpoint = '/api/profiles/';
      }

      if (!endpoint) {
        throw new Error(`Entidad no soportada: ${record.entity}`);
      }

      const requestOptions: RequestInit = {
        headers,
        credentials: 'include',
        body: JSON.stringify(bodyData),
      };

      if (record.type === 'CREATE') {
        response = await fetch(endpoint, {
          ...requestOptions,
          method: 'POST',
        });
      } else if (record.type === 'UPDATE') {
        const targetId = record.serverId || record.payload.teamId || record.payload.id;
        if (!targetId) throw new Error('La actualización no tiene identificador de servidor');
        response = await fetch(`${endpoint}/${targetId}`, {
          ...requestOptions,
          method: 'PUT',
        });
      }

      if (response && (response.status === 200 || response.status === 201)) {
        const contentType = response.headers.get('content-type') || '';
        const data = contentType.includes('application/json') ? await response.json() : undefined;
        const serverId = data?.id ?? data?.teamId ?? record.serverId;
        await updateRecordStatus(record.uuid, 'synced', serverId);
        success++;
      } else {
        await updateRecordStatus(record.uuid, 'error', undefined, `HTTP Error ${response?.status}`);
        failed++;
      }
    } catch (err: any) {
      await updateRecordStatus(record.uuid, 'error', undefined, err.message || 'Error de conexión');
      failed++;
    }
  }

  return { success, failed };
};
