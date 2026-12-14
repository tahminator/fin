import type { QueryClient } from "@tanstack/react-query";

const financeQueryPaths = [
  "/api/summary",
  "/api/summary/cash-flow",
  "/api/summary/categories",
  "/api/summary/net-worth",
  "/api/connections",
  "/api/accounts",
  "/api/accounts/{accountId}",
  "/api/accounts/{accountId}/import",
  "/api/transactions",
  "/api/transactions/{transactionId}",
  "/api/budgets",
  "/api/custom-categories",
  "/api/budgets/{budgetId}/transactions",
  "/api/budgets/{budgetId}/history",
  "/api/subscriptions",
  "/api/subscriptions/{subscriptionId}",
  "/api/notifications",
] as const;

export async function invalidateFinanceData(queryClient: QueryClient): Promise<void> {
  await Promise.all(
    financeQueryPaths.map((path) => queryClient.invalidateQueries({ queryKey: ["get", path] })),
  );
}
