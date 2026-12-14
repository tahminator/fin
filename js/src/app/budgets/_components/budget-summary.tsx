import { ChevronLeftIcon, ChevronRightIcon } from "lucide-react";
import type { ReactNode } from "react";

import {
  overIndicator,
  percentSpent,
  remainingLabel,
} from "@/app/budgets/_components/budget-progress";
import { ListSkeleton, LoadingRegion, SummaryCardSkeleton } from "@/components/skeletons";
import { Button } from "@/components/ui/button";
import { Card, CardContent } from "@/components/ui/card";
import { Progress } from "@/components/ui/progress";
import { formatCategory, formatMoney } from "@/lib/format";
import type { Budget } from "@/lib/types/api";
import { cn } from "@/lib/utils";

interface BudgetSummaryProps {
  budget: Budget;
  picker: ReactNode;
  onPrevious: (() => void) | undefined;
  onNext: (() => void) | undefined;
}

export function BudgetSummary({ budget, picker, onPrevious, onNext }: BudgetSummaryProps) {
  const unit = budget.period === "weekly" ? "week" : "month";

  return (
    <Card className="animate-in duration-200 fade-in motion-reduce:animate-none">
      <CardContent className="flex flex-col gap-3">
        <div className="flex items-center gap-1">
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={`Previous ${unit}`}
            disabled={onPrevious === undefined}
            onClick={onPrevious}
            className="-ml-2"
          >
            <ChevronLeftIcon />
          </Button>
          <div className="flex min-w-0 flex-1 justify-center">{picker}</div>
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label={`Next ${unit}`}
            disabled={onNext === undefined}
            onClick={onNext}
            className="-mr-2"
          >
            <ChevronRightIcon />
          </Button>
        </div>
        <div>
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
