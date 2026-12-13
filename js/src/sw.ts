import { CacheableResponsePlugin } from "workbox-cacheable-response";
import { clientsClaim } from "workbox-core";
import { ExpirationPlugin } from "workbox-expiration";
import {
  cleanupOutdatedCaches,
  createHandlerBoundToURL,
  precacheAndRoute,
} from "workbox-precaching";
import type { PrecacheEntry } from "workbox-precaching";
import { NavigationRoute, registerRoute } from "workbox-routing";
import { CacheFirst } from "workbox-strategies";

declare const self: ServiceWorkerGlobalScope & {
  __WB_MANIFEST: (PrecacheEntry | string)[];
};

interface PushPayload {
  title: string;
  body: string;
  tag: string;
  url: string;
}

const remoteImageMaxAgeSeconds = 7 * 24 * 60 * 60;

const mapTileMaxAgeSeconds = 30 * 24 * 60 * 60;

clientsClaim();

precacheAndRoute(self.__WB_MANIFEST);
cleanupOutdatedCaches();

registerRoute(
  new NavigationRoute(createHandlerBoundToURL("/index.html"), {
    denylist: [
      /^\/api\//u,
      /^\/auth\//u,
      /^\/swagger/u,
      /^\/openapi/u,
      /^\/oauth\//u,
      /^\/\.well-known\//u,
      /^\/mcp$/u,
      /^\/version$/u,
      /^\/healthz$/u,
      /^\/readyz$/u,
      /^\/metrics$/u,
    ],
  }),
);

const isMapTile = (url: URL) => url.hostname === "tiles.openfreemap.org";

registerRoute(
  ({ url }) => isMapTile(url),
  new CacheFirst({
    cacheName: "map-tiles",
    plugins: [
      new ExpirationPlugin({ maxAgeSeconds: mapTileMaxAgeSeconds, maxEntries: 500 }),
      new CacheableResponsePlugin({ statuses: [0, 200] }),
    ],
  }),
);

registerRoute(
  ({ request, sameOrigin, url }) =>
    request.destination === "image" && !sameOrigin && !isMapTile(url),
  new CacheFirst({
    cacheName: "remote-images",
    plugins: [
      new ExpirationPlugin({ maxAgeSeconds: remoteImageMaxAgeSeconds, maxEntries: 200 }),
      new CacheableResponsePlugin({ statuses: [0, 200] }),
    ],
  }),
);

const stringField = (value: unknown, key: string) => {
  if (typeof value !== "object" || value === null) {
    return null;
  }

  const field: unknown = Reflect.get(value, key);

  return typeof field === "string" ? field : null;
};

const parsePushPayload = (data: PushMessageData | null): PushPayload | null => {
  if (data === null) {
    return null;
  }

  let value: unknown = null;

  try {
    value = JSON.parse(data.text());
  } catch {
    return null;
  }

  const title = stringField(value, "title");
  const body = stringField(value, "body");
  const tag = stringField(value, "tag");
  const url = stringField(value, "url");

  if (title === null || body === null || tag === null || url === null) {
    return null;
  }

  return { title, body, tag, url };
};

const openUrl = async (url: string) => {
  const [existing] = await self.clients.matchAll({ type: "window" });

  if (existing === undefined) {
    await self.clients.openWindow(url);

    return;
  }

  const focused = await existing.focus();
  await focused.navigate(url);
};

self.addEventListener("message", (event) => {
  if (stringField(event.data, "type") === "SKIP_WAITING") {
    void self.skipWaiting();
  }
});

self.addEventListener("push", (event) => {
  const payload = parsePushPayload(event.data);

  if (payload === null) {
    return;
  }

  event.waitUntil(
    self.registration.showNotification(payload.title, {
      body: payload.body,
      tag: payload.tag,
      icon: "/pwa-192x192.png",
      badge: "/pwa-64x64.png",
      data: { url: payload.url },
    }),
  );
});

self.addEventListener("notificationclick", (event) => {
  event.notification.close();

  event.waitUntil(openUrl(stringField(event.notification.data, "url") ?? "/"));
});
