import { useMutation } from "@tanstack/react-query";

import { $api, fetchClient } from "@/lib/api/client";
import { ProblemError } from "@/lib/errors";
import {
  refreshPushDevice,
  subscribeDevice,
  subscriptionBody,
  unsubscribeDevice,
} from "@/lib/pwa/push";

function parseRetryAfter(value: string | null): number | null {
  const seconds = Math.trunc(Number(value ?? ""));

  return Number.isFinite(seconds) && seconds > 0 ? seconds : null;
}

async function sendTestPush() {
  const { data, error, response } = await fetchClient.request("post", "/api/push/test");

  if (error !== undefined) {
    throw new ProblemError(error, parseRetryAfter(response.headers.get("Retry-After")));
  }

  return data;
}

export function usePushConfig() {
  return $api.useQuery("get", "/api/push/config", undefined, { staleTime: "static" });
}

export function useSavePushSubscription() {
  return $api.useMutation("put", "/api/push/subscriptions");
}

export function useDeletePushSubscription() {
  return $api.useMutation("delete", "/api/push/subscriptions");
}

export function useRemovePushDevice(): () => Promise<void> {
  const remove = useDeletePushSubscription();

  return async () => {
    const endpoint = await unsubscribeDevice();

    await refreshPushDevice();

    if (endpoint !== null) {
      await remove.mutateAsync({ params: { query: { endpoint } } });
    }
  };
}

export function useEnablePush() {
  const config = usePushConfig();
  const save = useSavePushSubscription();

  return useMutation({
    mutationFn: async () => {
      const publicKey = config.data?.publicKey ?? null;

      if (publicKey === null) {
        throw new Error("Push notifications aren’t set up on this server.");
      }

      const subscription = await subscribeDevice(publicKey);

      if (subscription !== null) {
        await save.mutateAsync({ body: subscriptionBody(subscription) });
      }
    },
    onError: () => unsubscribeDevice().catch(() => null),
    onSettled: () => refreshPushDevice(),
  });
}

export function useDisablePush() {
  const removeDevice = useRemovePushDevice();

  return useMutation({
    mutationFn: removeDevice,
    onSettled: () => refreshPushDevice(),
  });
}

export function useTestPush() {
  return useMutation({ mutationFn: sendTestPush });
}
