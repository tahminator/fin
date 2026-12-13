import { useSyncExternalStore } from "react";

function subscribe(onChange: () => void): () => void {
  const observer = new MutationObserver(onChange);

  observer.observe(globalThis.document.documentElement, {
    attributes: true,
    attributeFilter: ["class"],
  });

  return () => {
    observer.disconnect();
  };
}

function isDark(): boolean {
  return globalThis.document.documentElement.classList.contains("dark");
}

export function useIsDark(): boolean {
  return useSyncExternalStore(subscribe, isDark);
}
