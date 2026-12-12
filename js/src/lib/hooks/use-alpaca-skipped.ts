import { useSyncExternalStore } from "react";

const listeners = new Set<() => void>();

function storageKey(userId: string): string {
  return `fin.alpaca-skipped.${userId}`;
}

function subscribe(onChange: () => void): () => void {
  listeners.add(onChange);
  globalThis.addEventListener("storage", onChange);

  return () => {
    listeners.delete(onChange);
    globalThis.removeEventListener("storage", onChange);
  };
}

export function useAlpacaSkipped(userId: string) {
  const skipped = useSyncExternalStore(
    subscribe,
    () => globalThis.localStorage.getItem(storageKey(userId)) === "true",
  );

  return {
    skipped,
    skip: () => {
      globalThis.localStorage.setItem(storageKey(userId), "true");

      for (const listener of listeners) {
        listener();
      }
    },
  };
}
