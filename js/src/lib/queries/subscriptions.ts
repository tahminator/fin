import { keepPreviousData, useQueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";
import { invalidateFinanceData } from "@/lib/queries/invalidate";

const excludeAccountType: "investment"[] = ["investment"];

export function useSubscriptions(excludeAccountId: string[]) {
  return $api.useQuery(
    "get",
    "/api/subscriptions",
    { params: { query: { excludeAccountId, excludeAccountType } } },
    { placeholderData: keepPreviousData },
  );
}

export function useSubscription(subscriptionId: string) {
  return $api.useQuery("get", "/api/subscriptions/{subscriptionId}", {
    params: { path: { subscriptionId } },
  });
}

export function useRemoveSubscription() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/subscriptions/{subscriptionId}", {
    onSuccess: () => {
      void invalidateFinanceData(queryClient);
    },
  });
}
