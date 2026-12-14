import { useQueryClient } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";
import { invalidateFinanceData } from "@/lib/queries/invalidate";
import { flattenPages, nextPage, pageSize } from "@/lib/queries/pagination";

const excludeType: "investment"[] = ["investment"];

export function useCashAccounts() {
  return $api.useInfiniteQuery(
    "get",
    "/api/accounts",
    { params: { query: { pageSize, excludeType } } },
    {
      pageParamName: "page",
      initialPageParam: 1,
      getNextPageParam: nextPage,
      select: (data) => flattenPages(data),
    },
  );
}

export function useConnectionAccounts(connectionId: string) {
  return $api.useInfiniteQuery(
    "get",
    "/api/accounts",
    { params: { query: { pageSize, connectionId } } },
    {
      pageParamName: "page",
      initialPageParam: 1,
      getNextPageParam: nextPage,
      select: (data) => flattenPages(data),
    },
  );
}

export function useAllCashAccounts() {
  return $api.useQuery(
    "get",
    "/api/accounts",
    { params: { query: { pageSize: 100, excludeType } } },
    { select: (data) => data.items },
  );
}

export function useAccount(accountId: string) {
  return $api.useQuery("get", "/api/accounts/{accountId}", {
    params: { path: { accountId } },
  });
}

export function useSetAccountNickname() {
  const queryClient = useQueryClient();

  return $api.useMutation("put", "/api/accounts/{accountId}/nickname", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}

export function useAccountImport(accountId: string) {
  return $api.useQuery("get", "/api/accounts/{accountId}/import", {
    params: { path: { accountId } },
  });
}

export function useImportAccountTransactions() {
  const queryClient = useQueryClient();

  return $api.useMutation("post", "/api/accounts/{accountId}/import", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}

export function useClearAccountImport() {
  const queryClient = useQueryClient();

  return $api.useMutation("delete", "/api/accounts/{accountId}/import", {
    onSuccess: () => invalidateFinanceData(queryClient),
  });
}
