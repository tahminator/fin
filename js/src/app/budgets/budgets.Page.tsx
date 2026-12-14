import { Outlet } from "react-router";

import { AddBudgetDialog } from "@/app/budgets/_components/add-budget-dialog";
import { AlertsCard } from "@/app/budgets/_components/alerts-card";
import { BudgetList, BudgetListSkeleton } from "@/app/budgets/_components/budget-list";
import { CustomCategoryList } from "@/app/budgets/_components/custom-category-list";
import { EmptyState } from "@/components/empty-state";
import { ErrorState } from "@/components/error-state";
import { PageHeader } from "@/components/page-header";
import { useBudgets } from "@/lib/queries/budgets";

function BudgetResults() {
  const budgets = useBudgets();

  if (budgets.isPending) {
    return <BudgetListSkeleton />;
  }

  if (budgets.isError) {
    return <ErrorState error={budgets.error} onRetry={budgets.refetch} />;
  }

  if (budgets.data.length === 0) {
    return (
      <EmptyState
        title="No budgets yet"
        description="Set a monthly or weekly limit for all spending or a single category."
        action={<AddBudgetDialog size="default" />}
      />
    );
  }

  return <BudgetList budgets={budgets.data} />;
}

export function BudgetsPage() {
  return (
    <>
      <PageHeader title="Budgets" actions={<AddBudgetDialog />} />
      <BudgetResults />
      <CustomCategoryList />
      <AlertsCard />
      <Outlet />
    </>
  );
}
