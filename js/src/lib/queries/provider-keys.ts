import { useQuery, useQueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";

function providerKeysQueryOptions() {
  return $api.queryOptions("get", "/api/provider-keys");
}

export function useProviderKeys() {
  return useQuery(providerKeysQueryOptions());
}

export function useSavePlaidKeys() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/provider-keys/plaid", {
    onSuccess: (keys) => {
      queryClient.setQueryData(providerKeysQueryOptions().queryKey, keys);
      queryClient.removeQueries({ queryKey: ["post", "/api/connections/link-token"] });
    },
  });
}

export function useSaveAlpacaKeys() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/provider-keys/alpaca", {
    onSuccess: async (keys) => {
      queryClient.setQueryData(providerKeysQueryOptions().queryKey, keys);

      await queryClient.invalidateQueries({ queryKey: ["get", "/api/investments/performance"] });
    },
  });
}
