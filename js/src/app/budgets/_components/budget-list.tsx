import { EditBudgetDialog } from "@/app/budgets/_components/edit-budget-dialog";
import { ListRow, ListSection } from "@/components/list-section";
import { Progress } from "@/components/ui/progress";
import { Skeleton } from "@/components/ui/skeleton";
import { formatCategory, formatMoney, formatPeriod } from "@/lib/format";
import type { Budget } from "@/lib/types/api";
import { cn } from "@/lib/utils";

function percentSpent(budget: Budget): number {
  const amount = Number(budget.amount);

  return amount > 0 ? Math.min(100, (Number(budget.spent) / amount) * 100) : 100;
}

function remainingLabel(budget: Budget): string {
  const remaining = formatMoney(budget.remaining.replace(/^-/u, ""), budget.currency);

  return budget.over ? `${remaining} over` : `${remaining} left`;
}

function BudgetRow({ budget }: { budget: Budget }) {
  const name = formatCategory(budget.category);

  return (
    <ListRow className="p-0 not-first:before:left-4">
      <EditBudgetDialog budget={budget}>
        <button
          type="button"
          aria-label={`Edit ${name} budget`}
          className="flex w-full flex-col gap-2 px-4 py-3 text-left outline-none focus-visible:bg-fill active:bg-fill"
        >
          <span className="flex w-full items-baseline justify-between gap-3">
            <span className="min-w-0">
              <span className="block truncate type-body">{name}</span>
              <span className="block type-subheadline text-muted-foreground">
                {formatPeriod(budget.period)}
              </span>
            </span>
            <span
              className={cn(
                "shrink-0 type-headline tabular-nums",
                budget.over ? "text-destructive" : null,
              )}
            >
              {remainingLabel(budget)}
            </span>
          </span>
          <Progress
            value={percentSpent(budget)}
            aria-label={`${name} spending`}
            className={budget.over ? "*:data-[slot=progress-indicator]:bg-destructive" : undefined}
          />
          <span className="type-footnote text-muted-foreground tabular-nums">
            {formatMoney(budget.spent, budget.currency)} of{" "}
            {formatMoney(budget.amount, budget.currency)}
          </span>
        </button>
      </EditBudgetDialog>
    </ListRow>
  );
}

export function BudgetList({ budgets }: { budgets: Budget[] }) {
  return (
    <ListSection label="Budgets">
      {budgets.map((budget) => (
        <BudgetRow key={budget.id} budget={budget} />
      ))}
    </ListSection>
  );
}

function BudgetRowSkeleton() {
  return (
    <ListRow className="flex-col items-stretch gap-2 py-3 not-first:before:left-4">
      <div className="flex justify-between">
        <div className="flex flex-col gap-1.5">
          <Skeleton className="h-4 w-32" />
          <Skeleton className="h-3 w-16" />
        </div>
        <Skeleton className="h-4 w-20" />
      </div>
      <Skeleton className="h-1.5 w-full" />
      <Skeleton className="h-3 w-28" />
    </ListRow>
  );
}

export function BudgetListSkeleton() {
  return (
    <ListSection>
      <BudgetRowSkeleton />
      <BudgetRowSkeleton />
    </ListSection>
  );
}
