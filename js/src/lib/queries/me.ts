import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "react-router";

import { $api } from "@/lib/api/client";
import { useRemovePushDevice } from "@/lib/queries/push";

export function meQueryOptions() {
  return $api.queryOptions("get", "/api/me");
}

export function useMe() {
  return useQuery({ ...meQueryOptions(), staleTime: "static" });
}

export function useAcceptTerms() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/me/terms", {
    onSuccess: (user) => {
      queryClient.setQueryData(meQueryOptions().queryKey, user);
    },
  });
}

export function useLogout() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const removePushDevice = useRemovePushDevice();

  return $api.useMutation("post", "/api/auth/logout", {
    onMutate: () => removePushDevice().catch(() => null),
    onSuccess: async () => {
      queryClient.clear();

      await navigate("/login", { replace: true });
    },
  });
}
