import { useSyncExternalStore } from "react";

const storageKey = "fin.hidden-accounts";

const listeners = new Set<() => void>();

function subscribe(onChange: () => void): () => void {
  listeners.add(onChange);
  globalThis.addEventListener("storage", onChange);

  return () => {
    listeners.delete(onChange);
    globalThis.removeEventListener("storage", onChange);
  };
}

function readSnapshot(): string {
  return globalThis.localStorage.getItem(storageKey) ?? "";
}

export function useHiddenAccounts() {
  const snapshot = useSyncExternalStore(subscribe, readSnapshot);
  const hidden = snapshot === "" ? [] : snapshot.split(",");

  return {
    hidden,
    toggle: (accountId: string) => {
      const next = hidden.includes(accountId)
        ? hidden.filter((id) => id !== accountId)
        : [...hidden, accountId];

      globalThis.localStorage.setItem(storageKey, next.join(","));

      for (const listener of listeners) {
        listener();
      }
    },
  };
}
