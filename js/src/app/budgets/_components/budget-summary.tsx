import {
  overIndicator,
  percentSpent,
  periodLabel,
  remainingLabel,
} from "@/app/budgets/_components/budget-progress";
import { ListSkeleton, LoadingRegion, SummaryCardSkeleton } from "@/components/skeletons";
import { Card, CardContent } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { formatCategory, formatMoney } from "@/lib/format";
import type { Budget } from "@/lib/types/api";
import { cn } from "@/lib/utils";

export function BudgetSummary({ budget }: { budget: Budget }) {
  return (
    <Card>
      <CardContent className="flex flex-col gap-3">
        <div>
          <p className="type-subheadline text-muted-foreground">{periodLabel(budget)}</p>
          <p className="truncate tabular-nums">
            <span className="type-large-title font-bold">
              {formatMoney(budget.spent, budget.currency)}
            </span>{" "}
            <span className="type-body text-muted-foreground">
              of {formatMoney(budget.amount, budget.currency)}
            </span>
          </p>
        </div>
        <Progress
          value={percentSpent(budget)}
          aria-label={`${formatCategory(budget.category)} spending`}
          className={budget.over ? overIndicator : undefined}
        />
        <p
          className={cn(
            "type-headline tabular-nums",
            budget.over ? "text-destructive" : "text-muted-foreground",
          )}
        >
          {remainingLabel(budget)}
        </p>
      </CardContent>
    </Card>
  );
}

export function BudgetSummarySkeleton() {
  return (
    <LoadingRegion label="Loading budget">
      <SummaryCardSkeleton />
      <ListSkeleton header rows={4} leading="badge" />
    </LoadingRegion>
  );
}
