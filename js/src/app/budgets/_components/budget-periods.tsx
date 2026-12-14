import { BudgetHistoryChart } from "@/app/budgets/_components/budget-history-chart";
import { BudgetPeriodPicker } from "@/app/budgets/_components/budget-period-picker";
import { BudgetSummary } from "@/app/budgets/_components/budget-summary";
import { BudgetTransactions } from "@/app/budgets/_components/budget-transactions";
import { useBudgetPeriod } from "@/lib/hooks/use-budget-period";
import { useHorizontalSwipe } from "@/lib/hooks/use-horizontal-swipe";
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
  const swipe = useHorizontalSwipe(period.next, period.previous);

  return (
    <>
      <div {...swipe} className="flex touch-pan-y flex-col gap-6">
        <BudgetSummary
          key={period.selected}
          budget={shown}
          picker={
            <BudgetPeriodPicker
              budget={shown}
              history={history}
              selected={period.selected}
              onSelect={period.select}
            />
          }
          onPrevious={period.previous}
          onNext={period.next}
        />
        <BudgetHistoryChart
          budget={budget}
          history={history}
          selected={period.selected}
          onSelect={period.select}
        />
      </div>
      <BudgetTransactions budget={shown} periodsAgo={period.periodsAgo} />
    </>
  );
}
