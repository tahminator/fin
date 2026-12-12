import { useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";

const budgetsPageSize = 100;

async function invalidateBudgets(queryClient: QueryClient): Promise<void> {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: ["get", "/api/budgets"] }),
    queryClient.invalidateQueries({ queryKey: ["get", "/api/notifications"] }),
  ]);
}

export function useBudgets() {
  return $api.useQuery(
    "get",
    "/api/budgets",
    { params: { query: { pageSize: budgetsPageSize } } },
    {
      select: (page) =>
        page.items.toSorted((left, right) => Number(right.over) - Number(left.over)),
    },
  );
}

export function useCreateBudget() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/budgets", {
    onSuccess: () => invalidateBudgets(queryClient),
  });
}

export function useUpdateBudget() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/budgets/{budgetId}", {
    onSuccess: () => invalidateBudgets(queryClient),
  });
}

export function useDeleteBudget() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/budgets/{budgetId}", {
    onSuccess: () => invalidateBudgets(queryClient),
  });
}
