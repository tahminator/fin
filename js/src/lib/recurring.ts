import { formatShortDate } from "@/lib/format";
import type { RecurringCadence, RecurringSeries } from "@/lib/types/api";

const dayMs = 24 * 60 * 60 * 1000;

const lapsedAfterDays = 14;

const soonDays = 7;

const daysPerMonth = 30.44;

const cadenceDays: Record<RecurringCadence, number> = {
  weekly: 7,
  biweekly: 14,
  monthly: daysPerMonth,
  quarterly: 91.31,
  yearly: 365.25,
};

export function formatCadence(cadence: RecurringCadence): string {
  return `${cadence.charAt(0).toUpperCase()}${cadence.slice(1)}`;
}

export function recurringCurrency(series: { currency: string }): string | null {
  return series.currency === "" ? null : series.currency;
}

function localDate(time: number): string {
  const date = new Date(time);
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");

  return `${date.getFullYear()}-${month}-${day}`;
}

function midnight(date: string): number {
  return new Date(`${date}T00:00:00`).getTime();
}

function daysUntil(date: string, now: number): number {
  return Math.round((midnight(date) - midnight(localDate(now))) / dayMs);
}

function isLapsed(series: RecurringSeries, now: number): boolean {
  return daysUntil(series.nextExpected, now) < -lapsedAfterDays;
}

export function formatDue(date: string, now: number): string {
  const days = daysUntil(date, now);

  if (days < 0) {
    return `expected ${formatShortDate(date)}`;
  }

  if (days === 0) {
    return "today";
  }

  if (days === 1) {
    return "tomorrow";
  }

  if (days < soonDays) {
    return `in ${String(days)} days`;
  }

  return formatShortDate(date);
}

export function recurringSubtitle(series: RecurringSeries, now: number, lapsed: boolean): string {
  const when = lapsed
    ? `last ${formatShortDate(series.lastSeen)}`
    : formatDue(series.nextExpected, now);

  return `${formatCadence(series.cadence)} · ${when}`;
}

export function recurringKey(series: RecurringSeries): string {
  return `${series.direction}:${series.currency}:${series.merchant}:${series.firstSeen}`;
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

function monthlyAmount(series: RecurringSeries): number {
  return (Math.abs(Number(series.typicalAmount)) * daysPerMonth) / cadenceDays[series.cadence];
}

function monthlyTotal(items: RecurringSeries[]): string {
  return items.reduce((sum, series) => sum + monthlyAmount(series), 0).toFixed(2);
}

export interface RecurringSummary {
  currency: string;
  bills: string;
  income: string | null;
  next: RecurringSeries | null;
}

export function recurringSummaries(groups: RecurringGroups): RecurringSummary[] {
  const currencies = new Set([...groups.bills, ...groups.income].map((series) => series.currency));

  return [...currencies].map((currency) => {
    const bills = groups.bills.filter((series) => series.currency === currency);
    const income = groups.income.filter((series) => series.currency === currency);

    return {
      currency,
      bills: monthlyTotal(bills),
      income: income.length === 0 ? null : monthlyTotal(income),
      next: bills.at(0) ?? null,
    };
  });
}
