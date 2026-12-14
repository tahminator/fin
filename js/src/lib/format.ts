import type { BudgetPeriod, SubscriptionFrequency } from "@/lib/types/api";

const fallbackCurrency = "USD";

const decimalPattern = /^-?\d+(?:\.\d+)?$/u;

function isDecimal(value: string): value is `${number}` {
  return decimalPattern.test(value);
}

export function formatMoney(amount: string, currency: string | null): string {
  if (!isDecimal(amount)) {
    return amount;
  }

  const formatter = new Intl.NumberFormat(undefined, {
    style: "currency",
    currency: currency ?? fallbackCurrency,
  });

  return formatter.format(amount);
}

export function formatAmountInput(amount: string): string {
  const [whole = amount, fraction = ""] = amount.split(".");

  return `${whole}.${fraction.replace(/0+$/u, "").padEnd(2, "0")}`;
}

export function isNegative(amount: string): boolean {
  return amount.startsWith("-");
}

export type ChangeTone = "up" | "down" | "flat";

export function changeTone(amount: string): ChangeTone {
  if (Number(amount) === 0) {
    return "flat";
  }

  return isNegative(amount) ? "down" : "up";
}

export function formatSignedMoney(amount: string, currency: string | null): string {
  const formatted = formatMoney(amount, currency);

  return isNegative(amount) || Number(amount) === 0 ? formatted : `+${formatted}`;
}

export function formatPercent(percent: string): string {
  return `${isNegative(percent) || Number(percent) === 0 ? "" : "+"}${percent}%`;
}

export function formatShares(quantity: string): string {
  return `${quantity} ${quantity === "1" ? "share" : "shares"}`;
}

export function formatDate(date: string): string {
  const formatter = new Intl.DateTimeFormat(undefined, { dateStyle: "medium" });

  return formatter.format(new Date(`${date}T00:00:00`));
}

export function formatCategory(category: string | null): string {
  if (category === null) {
    return "All spending";
  }

  const words = category.toLowerCase().replaceAll("_", " ").trim();

  return `${words.charAt(0).toUpperCase()}${words.slice(1)}`;
}

export function formatBudgetName(budget: {
  category: string | null;
  customCategoryName: string | null;
}): string {
  return budget.customCategoryName ?? formatCategory(budget.category);
}

export const uncategorized = "UNCATEGORIZED";

export function formatSpendingCategory(category: string | null): string {
  return category === null || category === uncategorized
    ? "Uncategorized"
    : formatCategory(category);
}

export function formatPeriod(period: BudgetPeriod): string {
  return period === "monthly" ? "Monthly" : "Weekly";
}

const frequencyLabels: Record<SubscriptionFrequency, string> = {
  WEEKLY: "Weekly",
  BIWEEKLY: "Every 2 weeks",
  SEMI_MONTHLY: "Twice a month",
  MONTHLY: "Monthly",
  ANNUALLY: "Yearly",
  UNKNOWN: "Recurring",
};

export function formatFrequency(frequency: SubscriptionFrequency): string {
  return frequencyLabels[frequency];
}

export function formatShortDate(date: string): string {
  const formatter = new Intl.DateTimeFormat(undefined, { month: "short", day: "numeric" });

  return formatter.format(new Date(`${date}T00:00:00`));
}

export function formatTime(timestamp: string): string {
  const formatter = new Intl.DateTimeFormat(undefined, { timeStyle: "short" });

  return formatter.format(new Date(timestamp));
}

export function formatDateTime(timestamp: string): string {
  const formatter = new Intl.DateTimeFormat(undefined, { dateStyle: "medium", timeStyle: "short" });

  return formatter.format(new Date(timestamp));
}

const minuteMs = 60_000;

const ageUnits = [
  { suffix: "y", ms: 365 * 24 * 60 * minuteMs },
  { suffix: "w", ms: 7 * 24 * 60 * minuteMs },
  { suffix: "d", ms: 24 * 60 * minuteMs },
  { suffix: "h", ms: 60 * minuteMs },
] as const;

export function formatAge(timestamp: string, now: number): string {
  const elapsed = Math.max(0, now - new Date(timestamp).getTime());

  for (const unit of ageUnits) {
    if (elapsed >= unit.ms) {
      return `${Math.floor(elapsed / unit.ms)}${unit.suffix}`;
    }
  }

  return `${Math.max(1, Math.floor(elapsed / minuteMs))}m`;
}
