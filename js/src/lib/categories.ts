import type { BudgetCategory, TransactionCategory } from "@/lib/types/api";

export const spendingCategories = [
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

export const nonSpendingCategories = [
  "TRANSFER_OUT",
  "TRANSFER_IN",
  "INCOME",
  "LOAN_PAYMENTS",
  "LOAN_DISBURSEMENTS",
] as const satisfies readonly TransactionCategory[];

const transactionCategories: readonly TransactionCategory[] = [
  ...spendingCategories,
  ...nonSpendingCategories,
];

export function toTransactionCategory(value: string): TransactionCategory | null {
  return transactionCategories.find((category) => category === value) ?? null;
}
