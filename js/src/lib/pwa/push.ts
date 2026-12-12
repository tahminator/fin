import type { PushSubscriptionBody } from "@/lib/types/api";

export interface PushDevice {
  permission: NotificationPermission;
  subscription: PushSubscription | null | undefined;
}

export function pushSupported(): boolean {
  return (
    "serviceWorker" in navigator && "PushManager" in globalThis && "Notification" in globalThis
  );
}

const listeners = new Set<() => void>();

let device: PushDevice = pushSupported()
  ? { permission: Notification.permission, subscription: undefined }
  : { permission: "default", subscription: null };

let watching = false;

export async function deviceSubscription(): Promise<PushSubscription | null> {
  if (!pushSupported()) {
    return null;
  }

  const registration = await navigator.serviceWorker.getRegistration();

  return registration === undefined ? null : registration.pushManager.getSubscription();
}

export async function refreshPushDevice(): Promise<void> {
  if (!pushSupported()) {
    return;
  }

  const subscription = await deviceSubscription().catch(() => null);

  device = { permission: Notification.permission, subscription };

  for (const listener of listeners) {
    listener();
  }
}

async function watchPermission(): Promise<void> {
  if (!("permissions" in navigator)) {
    return;
  }

  const status = await navigator.permissions.query({ name: "notifications" }).catch(() => null);

  status?.addEventListener("change", () => {
    void refreshPushDevice();
  });
}

function watch(): void {
  if (watching || !pushSupported()) {
    return;
  }

  watching = true;
  void refreshPushDevice();
  void watchPermission();

  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible") {
      void refreshPushDevice();
    }
  });
}

export function subscribePushDevice(onChange: () => void): () => void {
  listeners.add(onChange);
  watch();

  return () => {
    listeners.delete(onChange);
  };
}

export function getPushDevice(): PushDevice {
  return device;
}

function base64UrlToBytes(value: string): Uint8Array<ArrayBuffer> {
  const base64 = value.replaceAll("-", "+").replaceAll("_", "/");
  const padded = base64.padEnd(Math.ceil(base64.length / 4) * 4, "=");

  return Uint8Array.from(atob(padded), (char) => char.codePointAt(0) ?? 0);
}

export async function subscribeDevice(publicKey: string): Promise<PushSubscription | null> {
  const permission = await Notification.requestPermission();

  if (permission !== "granted") {
    return null;
  }

  const registration = await navigator.serviceWorker.ready;

  return registration.pushManager.subscribe({
    userVisibleOnly: true,
    applicationServerKey: base64UrlToBytes(publicKey),
  });
}

export async function unsubscribeDevice(): Promise<string | null> {
  const subscription = await deviceSubscription();

  if (subscription === null) {
    return null;
  }

  await subscription.unsubscribe();

  return subscription.endpoint;
}

export function subscriptionBody(subscription: PushSubscription): PushSubscriptionBody {
  const { keys } = subscription.toJSON();

  return {
    endpoint: subscription.endpoint,
    keys: { p256dh: keys?.["p256dh"] ?? "", auth: keys?.["auth"] ?? "" },
  };
}
