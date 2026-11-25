const NOMBRE_CACHE = "pokemon-tactics-v4";

self.addEventListener("install", function (evento) {
  console.log("Evento install del Service Worker Pokémon");
  evento.waitUntil(
    caches.open(NOMBRE_CACHE).then(function (cache) {
      return cache.addAll([
        "/",
        "/index.html",
        "/manifest.webmanifest",
        "/favicon.ico",
        "/icons/icon-192.png",
        "/icons/icon-512.png"
      ]).catch(() => undefined);
    })
  );
});

self.addEventListener("activate", (evento) => {
  console.log("Evento activate del Service Worker Pokémon");
  evento.waitUntil(
    caches.keys().then(function (nombreCaches) {
      return Promise.all(
        nombreCaches.map(function (nombreCache) {
          if (nombreCache !== NOMBRE_CACHE) {
            console.log("Borrando caché antigua:", nombreCache);
            return caches.delete(nombreCache);
          }
        })
      );
    })
  );
});

self.addEventListener("fetch", (evento) => {
  // Las mutaciones y respuestas de la API no deben ser cacheadas.
  if (evento.request.url.includes("/api/") || evento.request.method !== "GET") {
    return;
  }

  evento.respondWith(
    fetch(evento.request)
      .then(function (respuestaRed) {
        if (respuestaRed.ok && (respuestaRed.type === "basic" || respuestaRed.type === "cors")) {
          return caches.open(NOMBRE_CACHE).then(function (cache) {
            return cache.put(evento.request, respuestaRed.clone()).then(() => respuestaRed);
          });
        }
        return respuestaRed;
      })
      .catch(function () {
        return caches.match(evento.request).then(function (respuestaCache) {
          if (respuestaCache) return respuestaCache;
          if (evento.request.mode === "navigate") {
            return caches.match("/index.html").then((indexResponse) =>
              indexResponse || new Response("Aplicación no disponible sin conexión", {
                status: 503,
                statusText: "Offline Unavailable"
              })
            );
          }
          return new Response("Recurso no disponible sin conexión", {
            status: 503,
            statusText: "Offline Unavailable"
          });
        });
      })
  );
});
