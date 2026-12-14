import { spendingCategories } from "@/lib/categories";
import { formText } from "@/lib/form-data";
import type { BudgetBody, BudgetPeriod } from "@/lib/types/api";

export const allSpending = "ALL";

export const customPrefix = "custom:";

export function categoryValue(body: Pick<BudgetBody, "category" | "customCategoryId">): string {
  if (body.customCategoryId !== undefined && body.customCategoryId !== null) {
    return `${customPrefix}${body.customCategoryId}`;
  }

  return body.category ?? allSpending;
}

export const categories = spendingCategories;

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

  if (category.startsWith(customPrefix)) {
    return {
      category: null,
      customCategoryId: category.slice(customPrefix.length),
      period: periods.find((value) => value === period) ?? "monthly",
      amount,
      currency,
    };
  }

  return {
    category: categories.find((value) => value === category) ?? null,
    customCategoryId: null,
    period: periods.find((value) => value === period) ?? "monthly",
    amount,
    currency,
  };
}
