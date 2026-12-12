import { formText } from "@/lib/form-data";
import type { BudgetBody, BudgetCategory, BudgetPeriod } from "@/lib/types/api";

export const allSpending = "ALL";

export const categories = [
  "BANK_FEES",
  "ENTERTAINMENT",
  "FOOD_AND_DRINK",
  "GENERAL_MERCHANDISE",
  "GENERAL_SERVICES",
  "GOVERNMENT_AND_NON_PROFIT",
  "HOME_IMPROVEMENT",
  "MEDICAL",
  "PERSONAL_CARE",
  "RENT_AND_UTILITIES",
  "TRANSPORTATION",
  "TRAVEL",
  "OTHER",
] as const satisfies readonly BudgetCategory[];

export const periods = ["monthly", "weekly"] as const satisfies readonly BudgetPeriod[];

const amountPattern = /^\d{1,15}(?:\.\d{1,4})?$/u;

const currencyPattern = /^[A-Z]{3}$/u;

export function parseBudget(form: FormData): BudgetBody | Error {
  const amount = formText(form, "amount");
  const currency = formText(form, "currency").toUpperCase();

  if (!amountPattern.test(amount) || Number(amount) <= 0) {
    return new Error("Enter an amount greater than zero, with up to 4 decimal places.");
  }

  if (!currencyPattern.test(currency)) {
    return new Error("Enter a 3-letter currency code, like USD.");
  }

  const category = formText(form, "category");
  const period = formText(form, "period");

  return {
    category: categories.find((value) => value === category) ?? null,
    period: periods.find((value) => value === period) ?? "monthly",
    amount,
    currency,
  };
}
