# PKM

Aplicación desacoplada para gestionar equipos Pokémon, con frontend Vue 3 + TypeScript + Vuetify y backend Go + Fiber. Incluye persistencia Firebird, sesiones Redis y soporte PWA Offline-First.

## Estructura

- `frontend/`: aplicación Vue 3, Vite, Vuetify y Service Worker.
- `backend/`: API Fiber, handlers, repositorios y dominio.
- `internal/web/`: salida generada para servir el frontend.

## Requisitos

- Go 1.24 o compatible con `go.mod`.
- Node.js y Yarn.
- Firebird 5.0.
- Redis.

## Configuración

1. Copia `.env.example` como `.env`.
2. Configura `DB_DSN`, Redis y `AI_HOST` para tu entorno.
3. No subas `.env` ni credenciales reales al repositorio.

## Desarrollo

Backend:

```bash
go run ./backend/cmd
```

Frontend:

```bash
cd frontend
yarn install
yarn dev
```

## Verificación

```bash
cd frontend
yarn type-check
yarn build

cd ..
go test ./...
```

## API de equipos

- `GET /api/teams`: lista los equipos del usuario autenticado.
- `POST /api/teams`: crea un equipo y acepta `client_uuid` para idempotencia offline.
- `PUT /api/teams/:id`: actualiza nombre y slots del equipo propio.
- `DELETE /api/teams/:id`: elimina el equipo propio y sus slots.

Las rutas de equipos requieren una sesión activa mediante cookie.

## Offline-First

El Service Worker usa Network First para navegación y assets, con fallback a `/index.html`. Las operaciones CREATE y UPDATE se almacenan en IndexedDB y se sincronizan al recuperar conectividad usando cookies de sesión y UUIDs de cliente.

## Seguridad

El repositorio no debe contener secretos, bases de datos locales, dependencias instaladas ni artefactos generados. Rota cualquier credencial que haya sido expuesta antes de este cambio.
