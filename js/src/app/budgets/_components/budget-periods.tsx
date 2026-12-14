import { BudgetHistoryChart } from "@/app/budgets/_components/budget-history-chart";
import { BudgetSummary } from "@/app/budgets/_components/budget-summary";
import { BudgetTransactions } from "@/app/budgets/_components/budget-transactions";
import { useBudgetPeriod } from "@/lib/hooks/use-budget-period";
import type { Budget, BudgetPeriodSpending } from "@/lib/types/api";

export function BudgetPeriods({
  budget,
  history,
}: {
  budget: Budget;
  history: BudgetPeriodSpending[];
}) {
  const period = useBudgetPeriod(history);
  const shown = { ...budget, ...history[period.selected] };

  return (
    <>
      <BudgetSummary
        budget={shown}
        periodsAgo={period.periodsAgo}
        onPrevious={period.previous}
        onNext={period.next}
      />
      <BudgetHistoryChart
        budget={budget}
        history={history}
        selected={period.selected}
        onSelect={period.select}
      />
      <BudgetTransactions budget={shown} periodsAgo={period.periodsAgo} />
    </>
  );
}
