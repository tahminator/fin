import { useSyncExternalStore } from "react";

import { getPushDevice, pushSupported, subscribePushDevice } from "@/lib/pwa/push";
import { usePushConfig } from "@/lib/queries/push";

export type PushStatus = "unsupported" | "disabled" | "denied" | "off" | "on";

export function usePushStatus(): PushStatus | null {
  const config = usePushConfig();
  const device = useSyncExternalStore(subscribePushDevice, getPushDevice);

  if (!config.isSuccess) {
    return null;
  }

  if (!config.data.enabled) {
    return "disabled";
  }

  if (!pushSupported()) {
    return "unsupported";
  }

  if (device.permission === "denied") {
    return "denied";
  }

  if (device.subscription === undefined) {
    return null;
  }

  return device.subscription === null ? "off" : "on";
}
