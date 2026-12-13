import { useSyncExternalStore } from "react";

import { parseSummaryRange } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";

const storageKey = "fin.summary-range";

const listeners = new Set<() => void>();

function subscribe(onChange: () => void): () => void {
  listeners.add(onChange);
  globalThis.addEventListener("storage", onChange);

  return () => {
    listeners.delete(onChange);
    globalThis.removeEventListener("storage", onChange);
  };
}

export function useSummaryRange() {
  const range = useSyncExternalStore(subscribe, () =>
    parseSummaryRange(globalThis.localStorage.getItem(storageKey)),
  );

  return {
    range,
    setRange: (next: SummaryRange) => {
      globalThis.localStorage.setItem(storageKey, next);

      for (const listener of listeners) {
        listener();
      }
    },
  };
}
