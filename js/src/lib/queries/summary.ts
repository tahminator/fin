import { keepPreviousData } from "@tanstack/react-query";

import { $api } from "@/lib/api/client";
import { summaryWindow } from "@/lib/summary-range";
import type { SummaryRange } from "@/lib/summary-range";

export function useSummary(excludeAccountId: string[] = []) {
  return $api.useQuery(
    "get",
    "/api/summary",
    { params: { query: { excludeAccountId } } },
    { placeholderData: keepPreviousData },
  );
}

const excludeAccountType: "investment"[] = ["investment"];

export function useCashSummary(excludeAccountId: string[]) {
  return $api.useQuery(
    "get",
    "/api/summary",
    { params: { query: { excludeAccountId, excludeAccountType } } },
    { placeholderData: keepPreviousData },
  );
}

export function useCashFlow(excludeAccountId: string[], range: SummaryRange) {
  return $api.useQuery(
    "get",
    "/api/summary/cash-flow",
    { params: { query: { excludeAccountId, excludeAccountType, ...summaryWindow(range) } } },
    { placeholderData: keepPreviousData },
  );
}

export function useNetWorthHistory(excludeAccountId: string[], range: SummaryRange) {
  return $api.useQuery(
    "get",
    "/api/summary/net-worth",
    { params: { query: { excludeAccountId, excludeAccountType, ...summaryWindow(range) } } },
    { placeholderData: keepPreviousData },
  );
}

export function useCategorySpending(excludeAccountId: string[], range: SummaryRange) {
  return $api.useQuery(
    "get",
    "/api/summary/categories",
    { params: { query: { excludeAccountId, excludeAccountType, ...summaryWindow(range) } } },
    { placeholderData: keepPreviousData },
  );
}
