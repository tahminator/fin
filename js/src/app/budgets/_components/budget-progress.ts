import { formatMoney, formatShortDate } from "@/lib/format";
import type { Budget } from "@/lib/types/api";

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

export function periodLabel(budget: Budget): string {
  const current = budget.period === "weekly" ? "This week" : "This month";

  return `${current} · ${formatShortDate(budget.periodStart)} – ${formatShortDate(lastDay(budget.periodEnd))}`;
}
