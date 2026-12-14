import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";
import { invalidateFinanceData } from "@/lib/queries/invalidate";

export function useCustomCategories() {
  return $api.useQuery("get", "/api/custom-categories", {}, { select: (list) => list.items ?? [] });
}

export function useCreateCustomCategory() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/custom-categories", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}

export function useUpdateCustomCategory() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/custom-categories/{categoryId}", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}

export function useDeleteCustomCategory() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/custom-categories/{categoryId}", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}

export function useSetTransactionCustomCategory() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/transactions/{transactionId}/custom-category", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}
