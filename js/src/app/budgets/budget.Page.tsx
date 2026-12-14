import { Outlet, useParams } from "react-router";

import { BudgetPeriods } from "@/app/budgets/_components/budget-periods";
import { BudgetSummarySkeleton } from "@/app/budgets/_components/budget-summary";
import { EditBudgetButton } from "@/app/budgets/_components/edit-budget-button";
import { DetailPanel } from "@/components/detail-panel";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { formatCategory } from "@/lib/format";
import { useDetailTitle } from "@/lib/hooks/use-detail-title";
import { useBudget, useBudgetHistory } from "@/lib/queries/budgets";

function BudgetView({ budgetId }: { budgetId: string }) {
  const budget = useBudget(budgetId);
  const history = useBudgetHistory(budgetId);
  const fallbackTitle = useDetailTitle("Budget");

  if (budget.isPending || (budget.data !== null && history.isPending)) {
    return (
      <DetailPanel title={fallbackTitle} backLabel="Budgets" backTo="/budgets">
        <BudgetSummarySkeleton />
      </DetailPanel>
    );
  }

  if (budget.isError) {
    return (
      <DetailPanel title={fallbackTitle} backLabel="Budgets" backTo="/budgets">
        <ErrorState error={budget.error} onRetry={budget.refetch} />
      </DetailPanel>
    );
  }

  if (history.isError && budget.data !== null) {
    return (
      <DetailPanel title={fallbackTitle} backLabel="Budgets" backTo="/budgets">
        <ErrorState error={history.error} onRetry={history.refetch} />
      </DetailPanel>
    );
  }

  if (budget.data === null) {
    return (
      <DetailPanel title={fallbackTitle} backLabel="Budgets" backTo="/budgets">
        <EmptyState title="Budget not found" description="It may have been deleted." />
      </DetailPanel>
    );
  }

  return (
    <DetailPanel
      title={formatCategory(budget.data.category)}
      backLabel="Budgets"
      backTo="/budgets"
      trailing={<EditBudgetButton budget={budget.data} />}
    >
      <BudgetPeriods budget={budget.data} history={history.data ?? []} />
    </DetailPanel>
  );
}

export function BudgetPage() {
  const { budgetId = "" } = useParams();

  return (
    <>
      <BudgetView budgetId={budgetId} />
      <Outlet />
    </>
  );
}
