import { formatMoney, formatShortDate } from "@/lib/format";
import type { Budget, BudgetPeriodSpending } from "@/lib/types/api";

export function percentSpent(budget: Budget): number {
  const amount = Number(budget.amount);

  return amount > 0 ? Math.min(100, (Number(budget.spent) / amount) * 100) : 100;
}

export function remainingLabel(budget: Budget): string {
  const remaining = formatMoney(budget.remaining.replace(/^-/u, ""), budget.currency);

  return budget.over ? `${remaining} over` : `${remaining} left`;
}

export const overIndicator = "*:data-[slot=progress-indicator]:bg-destructive";

function lastDay(periodEnd: string): string {
  const [year = 1970, month = 1, day = 1] = periodEnd.split("-").map(Number);

  return new Date(Date.UTC(year, month - 1, day - 1)).toISOString().slice(0, 10);
}

export function dateRange(period: Pick<Budget, "periodStart" | "periodEnd">): string {
  return `${formatShortDate(period.periodStart)} – ${formatShortDate(lastDay(period.periodEnd))}`;
}

const monthFormatter = new Intl.DateTimeFormat(undefined, { month: "long", year: "numeric" });

export function monthName(periodStart: string): string {
  return monthFormatter.format(new Date(`${periodStart}T00:00:00`));
}

export function periodLabel(budget: Budget, periodsAgo = 0): string {
  const unit = budget.period === "weekly" ? "week" : "month";

  if (periodsAgo === 0) {
    return `This ${unit} · ${dateRange(budget)}`;
  }

  if (periodsAgo === 1) {
    return `Last ${unit} · ${dateRange(budget)}`;
  }

  if (budget.period === "monthly") {
    return monthName(budget.periodStart);
  }

  const year = budget.periodStart.slice(0, 4);

  return year === String(new Date().getFullYear())
    ? dateRange(budget)
    : `${dateRange(budget)}, ${year}`;
}

export function shortPeriodLabel(budget: Budget, period: BudgetPeriodSpending): string {
  if (budget.period === "monthly") {
    return monthName(period.periodStart);
  }

  const year = period.periodStart.slice(0, 4);
  const week = `Week of ${formatShortDate(period.periodStart)}`;

  return year === String(new Date().getFullYear()) ? week : `${week}, ${year}`;
}
