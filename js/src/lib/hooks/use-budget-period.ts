import { useSearchParams } from "react-router";

import type { BudgetPeriodSpending } from "@/lib/types/api";

export function useBudgetPeriod(history: BudgetPeriodSpending[]) {
  const [searchParams, setSearchParams] = useSearchParams();
  const requested = history.findIndex(
    (period) => period.periodStart === searchParams.get("period"),
  );
  const selected = requested === -1 ? history.length - 1 : requested;

  const select = (index: number) => {
    const period = history[index];

    if (period === undefined) {
      return;
    }

    setSearchParams(index === history.length - 1 ? {} : { period: period.periodStart }, {
      replace: true,
      preventScrollReset: true,
    });
  };

  return {
    selected,
    periodsAgo: history.length - 1 - selected,
    select,
    previous:
      selected > 0
        ? () => {
            select(selected - 1);
          }
        : undefined,
    next:
      selected < history.length - 1
        ? () => {
            select(selected + 1);
          }
        : undefined,
  };
}
