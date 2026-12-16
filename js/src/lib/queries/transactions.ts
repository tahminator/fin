import { keepPreviousData, useQueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";
import { invalidateFinanceData } from "@/lib/queries/invalidate";
import { flattenPages, nextPage, pageSize } from "@/lib/queries/pagination";
import { summaryWindow } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";
import type { TransactionSearch } from "@/lib/transaction-search";

export function useTransactions(
  accountId: string | undefined,
  excludeAccountId: string[] = [],
  search: TransactionSearch = {},
) {
  const excludeAccountType: "investment"[] = ["investment"];
  const query =
    accountId === undefined
      ? { pageSize, excludeAccountId, excludeAccountType, ...search }
      : { pageSize, accountId, excludeAccountId, excludeAccountType, ...search };

  return $api.useInfiniteQuery(
    "get",
    "/api/transactions",
    { params: { query } },
    {
      pageParamName: "page",
      initialPageParam: 1,
      getNextPageParam: nextPage,
      select: (data) => flattenPages(data),
    },
  );
}

export function useCategoryTransactions(category: string, excludeAccountId: string[]) {
  const excludeAccountType: "investment"[] = ["investment"];

  return $api.useInfiniteQuery(
    "get",
    "/api/transactions",
    { params: { query: { pageSize, category, excludeAccountId, excludeAccountType } } },
    {
      pageParamName: "page",
      initialPageParam: 1,
      getNextPageParam: nextPage,
      select: (data) => flattenPages(data),
    },
  );
}

export function useSubscriptionTransactions(subscriptionId: string) {
  return $api.useInfiniteQuery(
    "get",
    "/api/transactions",
    { params: { query: { pageSize, subscriptionId } } },
    {
      pageParamName: "page",
      initialPageParam: 1,
      getNextPageParam: nextPage,
      select: (data) => flattenPages(data),
    },
  );
}

export function useTransactionLocations(
  accountId: string | undefined,
  excludeAccountId: string[],
  range: SummaryRange,
) {
  const excludeAccountType: "investment"[] = ["investment"];
  const window = summaryWindow(range);
  const query =
    accountId === undefined
      ? { excludeAccountId, excludeAccountType, ...window }
      : { accountId, excludeAccountId, excludeAccountType, ...window };

  return $api.useQuery(
    "get",
    "/api/transactions/locations",
    { params: { query } },
    { placeholderData: keepPreviousData },
  );
}

export function useTransaction(transactionId: string) {
  return $api.useQuery("get", "/api/transactions/{transactionId}", {
    params: { path: { transactionId } },
  });
}

export function useSetTransactionCategory() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/transactions/{transactionId}/category", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}

export function useSetTransactionExcluded() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/transactions/{transactionId}/excluded", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}

export function useSetTransactionNote() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/transactions/{transactionId}/note", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}

export function useSetTransactionSubscription() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/transactions/{transactionId}/subscription", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}
