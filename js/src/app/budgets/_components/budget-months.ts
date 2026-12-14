import type { BudgetPeriodSpending } from "@/lib/types/api";

export interface MonthOption {
  key: string;
  label: string;
  index: number;
}

export interface YearOptions {
  year: string;
  months: MonthOption[];
}

const monthFormatter = new Intl.DateTimeFormat(undefined, { month: "long" });

export function monthKey(period: BudgetPeriodSpending): string {
  return period.periodStart.slice(0, 7);
}

export function monthOptions(history: BudgetPeriodSpending[]): YearOptions[] {
  const firsts = new Map<string, number>();

  for (const [index, period] of history.entries()) {
    if (!firsts.has(monthKey(period))) {
      firsts.set(monthKey(period), index);
    }
  }

  const years = new Map<string, MonthOption[]>();

  for (const [key, index] of [...firsts].toReversed()) {
    const year = key.slice(0, 4);
    const months = years.get(year) ?? [];

    months.push({ key, label: monthFormatter.format(new Date(`${key}-01T00:00:00`)), index });
    years.set(year, months);
  }

  return [...years].map(([year, months]) => ({ year, months }));
}
