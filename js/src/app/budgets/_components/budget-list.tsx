import { ChevronRightIcon } from "lucide-react";
import { Link } from "react-router";

import {
  overIndicator,
  percentSpent,
  remainingLabel,
} from "@/app/budgets/_components/budget-progress";
import { ListRow, ListSection } from "@/components/list-section";
import { Progress } from "@/components/ui/progress";
import { Skeleton } from "@/components/ui/skeleton";
import { formatCategory, formatMoney, formatPeriod } from "@/lib/format";
import type { Budget } from "@/lib/types/api";
import { cn } from "@/lib/utils";

function BudgetRow({ budget }: { budget: Budget }) {
  const name = formatCategory(budget.category);

  return (
    <ListRow className="p-0 not-first:before:left-4">
      <Link
        to={`/budgets/${budget.id}`}
        state={{ title: name }}
        preventScrollReset
        className="flex w-full flex-col gap-2 px-4 py-3 text-left outline-none focus-visible:bg-fill active:bg-fill"
      >
        <span className="flex w-full items-baseline justify-between gap-3">
          <span className="min-w-0">
            <span className="block truncate type-body">{name}</span>
            <span className="block type-subheadline text-muted-foreground">
              {formatPeriod(budget.period)}
            </span>
          </span>
          <span className="flex shrink-0 items-center gap-1">
            <span
              className={cn("type-headline tabular-nums", budget.over ? "text-destructive" : null)}
            >
              {remainingLabel(budget)}
            </span>
            <ChevronRightIcon aria-hidden className="size-4 text-muted-foreground" />
          </span>
        </span>
        <Progress
          value={percentSpent(budget)}
          aria-label={`${name} spending`}
          className={budget.over ? overIndicator : undefined}
        />
        <span className="type-footnote text-muted-foreground tabular-nums">
          {formatMoney(budget.spent, budget.currency)} of{" "}
          {formatMoney(budget.amount, budget.currency)}
        </span>
      </Link>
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
