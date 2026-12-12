import { useSyncExternalStore } from "react";

const secondMs = 1000;

const listeners = new Set<() => void>();

let deadline = 0;

let seconds = 0;

let timer: ReturnType<typeof setInterval> | null = null;

function tick(): void {
  seconds = Math.max(0, Math.ceil((deadline - Date.now()) / secondMs));

  if (seconds === 0 && timer !== null) {
    clearInterval(timer);
    timer = null;
  }

  for (const listener of listeners) {
    listener();
  }
}

function start(duration: number): void {
  deadline = Date.now() + duration * secondMs;
  timer ??= setInterval(tick, secondMs);
  tick();
}

function subscribe(onChange: () => void): () => void {
  listeners.add(onChange);

  return () => {
    listeners.delete(onChange);
  };
}

function getSeconds(): number {
  return seconds;
}

export function useTestPushCooldown() {
  return { seconds: useSyncExternalStore(subscribe, getSeconds), start };
}
