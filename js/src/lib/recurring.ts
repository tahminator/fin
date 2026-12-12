import type { RecurringCadence, RecurringSeries } from "@/lib/types/api";

const dayMs = 24 * 60 * 60 * 1000;

const lapsedAfterDays = 14;

const daysPerMonth = 30.44;

const cadenceDays: Record<RecurringCadence, number> = {
  weekly: 7,
  biweekly: 14,
  monthly: daysPerMonth,
  quarterly: 91.31,
  yearly: 365.25,
};

function localDate(time: number): string {
  const date = new Date(time);
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");

  return `${date.getFullYear()}-${month}-${day}`;
}

function isLapsed(series: RecurringSeries, now: number): boolean {
  return series.nextExpected < localDate(now - lapsedAfterDays * dayMs);
}

export interface RecurringGroups {
  bills: RecurringSeries[];
  income: RecurringSeries[];
  lapsed: RecurringSeries[];
}

export function groupRecurring(items: RecurringSeries[], now: number): RecurringGroups {
  const active = items.filter((series) => !isLapsed(series, now));

  return {
    bills: active.filter((series) => series.direction === "outflow"),
    income: active.filter((series) => series.direction === "inflow"),
    lapsed: items.filter((series) => isLapsed(series, now)),
  };
}

export interface MonthlyTotal {
  currency: string;
  amount: string;
}

export function monthlyTotals(items: RecurringSeries[]): MonthlyTotal[] {
  const totals = new Map<string, number>();

  for (const series of items) {
    const amount = Math.abs(Number(series.typicalAmount));
    const monthly = (amount * daysPerMonth) / cadenceDays[series.cadence];

    totals.set(series.currency, (totals.get(series.currency) ?? 0) + monthly);
  }

  return [...totals].map(([currency, amount]) => ({ currency, amount: amount.toFixed(2) }));
}

export function formatCadence(cadence: RecurringCadence): string {
  return `${cadence.charAt(0).toUpperCase()}${cadence.slice(1)}`;
}

export function recurringCurrency(series: { currency: string }): string | null {
  return series.currency === "" ? null : series.currency;
}
