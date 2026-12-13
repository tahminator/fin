import { useRegisterSW } from "virtual:pwa-register/react";

const updateCheckIntervalMs = 60 * 60 * 1000;

function watchForUpdates(registration: ServiceWorkerRegistration) {
  const check = () => {
    void registration.update();
  };

  setInterval(check, updateCheckIntervalMs);

  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible") {
      check();
    }
  });
}

export function useAppUpdate() {
  const {
    needRefresh: [needRefresh, setNeedRefresh],
    updateServiceWorker,
  } = useRegisterSW({
    onRegisteredSW(_url, registration) {
      if (registration !== undefined) {
        watchForUpdates(registration);
      }
    },
  });

  return {
    needRefresh,
    dismiss: () => {
      setNeedRefresh(false);
    },
    reload: () => {
      void updateServiceWorker(true);
    },
  };
}
