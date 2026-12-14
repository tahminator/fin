import { useQueryClient } from "@tanstack/react-query";
import type { QueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";
import { flattenPages, nextPage, pageSize } from "@/lib/queries/pagination";

const budgetsPageSize = 100;

async function invalidateBudgets(queryClient: QueryClient): Promise<void> {
  await Promise.all([
    queryClient.invalidateQueries({ queryKey: ["get", "/api/budgets"] }),
    queryClient.invalidateQueries({ queryKey: ["get", "/api/budgets/{budgetId}/transactions"] }),
    queryClient.invalidateQueries({ queryKey: ["get", "/api/budgets/{budgetId}/history"] }),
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

export function useBudget(budgetId: string) {
  return $api.useQuery(
    "get",
    "/api/budgets",
    { params: { query: { pageSize: budgetsPageSize } } },
    { select: (page) => page.items.find((budget) => budget.id === budgetId) ?? null },
  );
}

export function useBudgetHistory(budgetId: string) {
  return $api.useQuery(
    "get",
    "/api/budgets/{budgetId}/history",
    { params: { path: { budgetId } } },
    { select: (history) => history.periods },
  );
}

export function useBudgetTransactions(budgetId: string, period: string) {
  return $api.useInfiniteQuery(
    "get",
    "/api/budgets/{budgetId}/transactions",
    { params: { path: { budgetId }, query: { pageSize, period } } },
    {
      pageParamName: "page",
      initialPageParam: 1,
      getNextPageParam: nextPage,
      select: (data) => flattenPages(data),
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
